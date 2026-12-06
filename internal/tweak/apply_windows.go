//go:build windows

package tweak

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"unsafe"

	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"
	"golang.org/x/sys/windows/svc"
	"golang.org/x/sys/windows/svc/mgr"
)

// build is the build number of Windows, such as 22631.
var build = func() uint32 {
	_, _, b := windows.RtlGetNtVersionNumbers()
	return b & 0xffff
}()

// Read reads from Windows whether a tweak is applied.
func Read(t *Tweak) State {
	if t.MinBuild != 0 && build < t.MinBuild {
		return Unavailable
	}
	switch {
	case t.Service != nil:
		return readService(t.Service)
	case t.Special == PowerPlan:
		return readPowerPlan()
	case t.Special == Hibernation:
		return readHibernation()
	}
	cur := make([]Data, len(t.Values))
	for i, v := range t.Values {
		cur[i] = readValue(v)
	}
	return t.StateOf(cur)
}

// Set applies a tweak (on) or puts back the default of Windows (off).
func Set(t *Tweak, on bool) error {
	if t.MinBuild != 0 && build < t.MinBuild {
		return errors.New("not on this version of Windows")
	}
	var err error
	switch {
	case t.Service != nil:
		err = setService(t.Service, on)
	case t.Special == PowerPlan:
		err = setPowerPlan(on)
	case t.Special == Hibernation:
		err = setHibernation(on)
	default:
		for _, v := range t.Values {
			d := v.Off
			if on {
				d = v.On
			}
			if err = writeValue(v, d); err != nil {
				break
			}
		}
	}
	if t.Notify {
		notifyColors()
	}
	return err
}

// Registry values.

func hive(r Root) registry.Key {
	if r == HKCU {
		return registry.CURRENT_USER
	}
	return registry.LOCAL_MACHINE
}

// unknownKind is a value of a type that no tweak uses: it equals nothing.
const unknownKind Kind = -1

func readValue(v Value) Data {
	k, err := registry.OpenKey(hive(v.Root), v.Key, registry.QUERY_VALUE|registry.WOW64_64KEY)
	if err != nil {
		return Absent
	}
	defer k.Close()
	n, _, err := k.GetIntegerValue(v.Name)
	if err == nil {
		return DW(uint32(n))
	}
	if errors.Is(err, registry.ErrNotExist) {
		return Absent
	}
	if s, _, err := k.GetStringValue(v.Name); err == nil {
		return SZ(s)
	}
	return Data{Kind: unknownKind}
}

func writeValue(v Value, d Data) error {
	root := hive(v.Root)
	if d.Absent {
		k, err := registry.OpenKey(root, v.Key, registry.SET_VALUE|registry.WOW64_64KEY)
		if errors.Is(err, registry.ErrNotExist) {
			return nil // nothing to remove
		}
		if err != nil {
			return fmt.Errorf(`%s\%s: %w`, v.Root, v.Key, err)
		}
		err = k.DeleteValue(v.Name)
		k.Close()
		if err != nil && !errors.Is(err, registry.ErrNotExist) {
			return fmt.Errorf("%s: %w", v, err)
		}
		// Remove the keys the tweak made, as long as they are empty
		// (DeleteKey fails for a key with subkeys).
		key := v.Key
		for range v.RemoveKeys {
			if registry.DeleteKey(root, key) != nil {
				break
			}
			i := strings.LastIndexByte(key, '\\')
			if i < 0 {
				break
			}
			key = key[:i]
		}
		return nil
	}
	k, _, err := registry.CreateKey(root, v.Key, registry.SET_VALUE|registry.WOW64_64KEY)
	if err != nil {
		return fmt.Errorf(`%s\%s: %w`, v.Root, v.Key, err)
	}
	defer k.Close()
	if d.Kind == DWORD {
		err = k.SetDWordValue(v.Name, d.DW)
	} else {
		err = k.SetStringValue(v.Name, d.SZ)
	}
	if err != nil {
		return fmt.Errorf("%s: %w", v, err)
	}
	return nil
}

var (
	user32                  = windows.NewLazySystemDLL("user32.dll")
	procSendMessageTimeoutW = user32.NewProc("SendMessageTimeoutW")
)

// notifyColors tells all windows that the colours of Windows changed, as
// Settings does, so that dark mode shows at once.
func notifyColors() {
	p, _ := syscall.UTF16PtrFromString("ImmersiveColorSet")
	var result uintptr
	procSendMessageTimeoutW.Call(0xffff, 0x001A, 0, uintptr(unsafe.Pointer(p)), // HWND_BROADCAST, WM_SETTINGCHANGE
		0x0002, 1000, uintptr(unsafe.Pointer(&result))) // SMTO_ABORTIFHUNG
}

// Services.

func readService(s *Service) State {
	m, err := mgr.Connect()
	if err != nil {
		return Unavailable
	}
	defer m.Disconnect()
	h, err := m.OpenService(s.Name)
	if err != nil {
		return Unavailable
	}
	defer h.Close()
	c, err := h.Config()
	if err != nil {
		return Unavailable
	}
	return s.State(c.StartType)
}

func setService(s *Service, on bool) error {
	m, err := mgr.Connect()
	if err != nil {
		return err
	}
	defer m.Disconnect()
	h, err := m.OpenService(s.Name)
	if err != nil {
		return fmt.Errorf("service %s: %w", s.Name, err)
	}
	defer h.Close()
	start := s.Start
	if on {
		start = windows.SERVICE_DISABLED
	}
	// Only the start type changes; the rest of the configuration stays.
	nc := uint32(windows.SERVICE_NO_CHANGE)
	if err := windows.ChangeServiceConfig(h.Handle, nc, start, nc, nil, nil, nil, nil, nil, nil, nil); err != nil {
		return fmt.Errorf("service %s: %w", s.Name, err)
	}
	if on {
		h.Control(svc.Stop) // it may not be running, which is fine
		return nil
	}
	if s.Start == windows.SERVICE_AUTO_START {
		info := windows.SERVICE_DELAYED_AUTO_START_INFO{}
		if s.Delayed {
			info.IsDelayedAutoStartUp = 1
		}
		windows.ChangeServiceConfig2(h.Handle, windows.SERVICE_CONFIG_DELAYED_AUTO_START_INFO, (*byte)(unsafe.Pointer(&info)))
		h.Start() // it may be running already
	}
	return nil
}

// The power plan.

var (
	powrprof                  = windows.NewLazySystemDLL("powrprof.dll")
	procPowerGetActiveScheme  = powrprof.NewProc("PowerGetActiveScheme")
	procPowerSetActiveScheme  = powrprof.NewProc("PowerSetActiveScheme")
	procPowerReadFriendlyName = powrprof.NewProc("PowerReadFriendlyName")

	highPerformance = windows.GUID{Data1: 0x8c5e7fda, Data2: 0xe8bf, Data3: 0x4a96, Data4: [8]byte{0x9a, 0x85, 0xa6, 0xe2, 0x3a, 0x8c, 0x63, 0x5c}}
	balanced        = windows.GUID{Data1: 0x381b4222, Data2: 0xf694, Data3: 0x41f0, Data4: [8]byte{0x96, 0x85, 0xff, 0x5b, 0xb2, 0x60, 0xdf, 0x2e}}
)

func schemeExists(g *windows.GUID) bool {
	var size uint32
	r, _, _ := procPowerReadFriendlyName.Call(0, uintptr(unsafe.Pointer(g)), 0, 0, 0, uintptr(unsafe.Pointer(&size)))
	return r == 0
}

func readPowerPlan() State {
	if procPowerGetActiveScheme.Find() != nil || !schemeExists(&highPerformance) {
		return Unavailable
	}
	var p *windows.GUID
	if r, _, _ := procPowerGetActiveScheme.Call(0, uintptr(unsafe.Pointer(&p))); r != 0 || p == nil {
		return Unavailable
	}
	active := *p
	windows.LocalFree(windows.Handle(unsafe.Pointer(p)))
	switch active {
	case highPerformance:
		return On
	case balanced:
		return Off
	}
	return Other
}

func setPowerPlan(on bool) error {
	g := balanced
	if on {
		g = highPerformance
	}
	if err := procPowerSetActiveScheme.Find(); err != nil {
		return err
	}
	if r, _, _ := procPowerSetActiveScheme.Call(0, uintptr(unsafe.Pointer(&g))); r != 0 {
		return fmt.Errorf("cannot change the power plan: %w", syscall.Errno(r))
	}
	return nil
}

// Hibernation.

const keyPower = `SYSTEM\CurrentControlSet\Control\Power`

func readHibernation() State {
	d := readValue(Value{Root: HKLM, Key: keyPower, Name: "HibernateEnabled"})
	switch {
	case d.Absent || d.Kind != DWORD:
		return Unavailable
	case d.DW == 0:
		return On
	case d.DW == 1:
		return Off
	}
	return Other
}

func setHibernation(on bool) error {
	arg := "on"
	if on {
		arg = "off"
	}
	system, err := windows.GetSystemDirectory()
	if err != nil {
		return err
	}
	_, err = run(context.Background(), filepath.Join(system, "powercfg.exe"), "/hibernate", arg)
	return err
}

// Programs.

// RestorePoint makes a restore point of Windows.
func RestorePoint(ctx context.Context) error {
	system, err := windows.GetSystemDirectory()
	if err != nil {
		return err
	}
	_, err = run(ctx, filepath.Join(system, `WindowsPowerShell\v1.0\powershell.exe`),
		"-NoProfile", "-NonInteractive", "-ExecutionPolicy", "Bypass", "-EncodedCommand", Encode(RestoreScript))
	return err
}

// run starts a program without a window and waits for it. An error
// carries the start of what the program wrote.
func run(ctx context.Context, exe string, args ...string) ([]byte, error) {
	cmd := exec.CommandContext(ctx, exe, args...)
	var stdout, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: windows.CREATE_NO_WINDOW}
	if err := cmd.Run(); err != nil {
		msg := firstLines(stderr.String(), 4)
		if msg == "" {
			msg = firstLines(stdout.String(), 4)
		}
		if msg == "" {
			return nil, err
		}
		return nil, errors.New(msg)
	}
	return stdout.Bytes(), nil
}

// firstLines keeps the start of an error: PowerShell adds where in the
// script it happened, which tells the user nothing.
func firstLines(s string, n int) string {
	var keep []string
	for _, l := range strings.Split(strings.ReplaceAll(s, "\r", ""), "\n") {
		if l = strings.TrimSpace(l); l != "" {
			keep = append(keep, l)
		}
		if len(keep) == n {
			break
		}
	}
	return strings.Join(keep, " ")
}
