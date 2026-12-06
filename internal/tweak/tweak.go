// Package tweak is what tweak4win can change in Windows: the settings on
// its tabs, how to tell whether each one is applied and how to apply it
// and undo it.
//
// A tweak is applied or not applied, and that is read from Windows each
// time, never remembered: a setting that someone else changed shows up as
// it is. Undoing a tweak puts back the default of Windows, which for a
// policy means that the policy is removed.
//
// Most tweaks are registry values. A few are a service that is turned off,
// the power plan or hibernation. This file and the catalogs have no
// Windows code, so that they can be tested anywhere.
package tweak

import (
	"fmt"
	"strings"
)

// Level is how much tweak4win recommends a tweak, as O&O ShutUp10++ does:
// green, yellow and red.
type Level int

const (
	Recommended    Level = iota // no downside worth mentioning
	Limited                     // a downside for some people, read the text
	NotRecommended              // only if you know you want it
	Neutral                     // a matter of taste (the Theme tab)
)

func (l Level) String() string {
	switch l {
	case Recommended:
		return "Yes"
	case Limited:
		return "Limited"
	case NotRecommended:
		return "No"
	}
	return ""
}

// Effect is when a change is noticed.
type Effect int

const (
	Now Effect = iota
	SignOut
	Restart
)

func (e Effect) String() string {
	switch e {
	case SignOut:
		return "After sign-out"
	case Restart:
		return "After restart"
	}
	return "Now"
}

// State is whether a tweak is applied.
type State int

const (
	Unknown     State = iota // not read yet
	Off                      // not applied: the default of Windows
	On                       // applied
	Partly                   // some of its values are applied, others not
	Other                    // a value that is neither, set by someone else
	Unavailable              // not on this computer or this version of Windows
)

func (s State) String() string {
	switch s {
	case Off:
		return "Not applied"
	case On:
		return "Applied"
	case Partly:
		return "Partly applied"
	case Other:
		return "Other value"
	case Unavailable:
		return "Not available"
	}
	return ""
}

// Root is a registry hive.
type Root int

const (
	HKLM Root = iota // for every user
	HKCU             // for the user that runs tweak4win
)

func (r Root) String() string {
	if r == HKCU {
		return "HKCU"
	}
	return "HKLM"
}

// Kind is the type of a registry value.
type Kind int

const (
	DWORD Kind = iota
	String
)

// Data is the content of a registry value, or that it is not there.
type Data struct {
	Kind   Kind
	DW     uint32
	SZ     string
	Absent bool
}

// DW is a REG_DWORD.
func DW(n uint32) Data { return Data{Kind: DWORD, DW: n} }

// SZ is a REG_SZ.
func SZ(s string) Data { return Data{Kind: String, SZ: s} }

// Absent is a value that is not there: Windows uses its built-in default.
var Absent = Data{Absent: true}

// Equal reports whether two values are the same.
func (d Data) Equal(o Data) bool {
	if d.Absent || o.Absent {
		return d.Absent == o.Absent
	}
	if d.Kind != o.Kind {
		return false
	}
	if d.Kind == DWORD {
		return d.DW == o.DW
	}
	return d.SZ == o.SZ
}

func (d Data) String() string {
	switch {
	case d.Absent:
		return "(not set)"
	case d.Kind == DWORD:
		if d.DW > 0xffff {
			return fmt.Sprintf("0x%x", d.DW)
		}
		return fmt.Sprint(d.DW)
	}
	return fmt.Sprintf("%q", d.SZ)
}

// Value is one registry value of a tweak.
type Value struct {
	Root    Root
	Key     string
	Name    string // "" is the default value of the key
	On, Off Data   // applied, and the default of Windows

	// RemoveKeys is how many levels of the key are removed when the tweak
	// is undone, for a tweak whose key must not exist at all; only keys
	// that are empty then are removed.
	RemoveKeys int
}

func (v Value) String() string {
	name := v.Name
	if name == "" {
		name = "(Default)"
	}
	return fmt.Sprintf(`%s\%s\%s`, v.Root, v.Key, name)
}

// state is the state of one value, given what is in the registry. A value
// that is not there is the default of Windows, so not applied, unless
// "not there" is what the tweak makes of it.
func (v Value) state(cur Data) State {
	switch {
	case cur.Equal(v.On):
		return On
	case cur.Absent, cur.Equal(v.Off):
		return Off
	}
	return Other
}

// Service is a service that the tweak turns off.
type Service struct {
	Name    string
	Start   uint32 // the start type of Windows: 2 automatic, 3 manual
	Delayed bool   // automatic, delayed start
}

// Special is a tweak that is neither registry values nor a service.
type Special int

const (
	NoSpecial   Special = iota
	PowerPlan           // the High performance power plan
	Hibernation         // hibernation off (powercfg /hibernate off)
)

// Tweak is one setting on a tab.
type Tweak struct {
	ID       string // stable, never shown
	Category string
	Title    string
	About    string // what it does, and what it costs
	Level    Level
	Effect   Effect
	MinBuild uint32 // the oldest build of Windows that has it, 0 for any

	Values  []Value
	Service *Service
	Special Special

	// Notify tells the windows that are open that the colours of Windows
	// changed, so that dark mode and accent colours show at once.
	Notify bool
}

// AllUsers reports whether a tweak changes the computer rather than only
// the user that runs tweak4win.
func (t *Tweak) AllUsers() bool {
	if t.Service != nil || t.Special != NoSpecial {
		return true
	}
	for _, v := range t.Values {
		if v.Root == HKLM {
			return true
		}
	}
	return false
}

// StateOf combines the state of the values of a tweak, given what is in
// the registry, in the order of t.Values.
func (t *Tweak) StateOf(cur []Data) State {
	if len(cur) != len(t.Values) || len(cur) == 0 {
		return Unknown
	}
	on, off := 0, 0
	for i, v := range t.Values {
		switch v.state(cur[i]) {
		case On:
			on++
		case Off:
			off++
		default:
			return Other
		}
	}
	switch {
	case on == len(cur):
		return On
	case off == len(cur):
		return Off
	}
	return Partly
}

// ServiceState is the state of a service tweak, given the start type of
// the service.
func (s *Service) State(start uint32) State {
	switch start {
	case 4: // disabled
		return On
	case s.Start:
		return Off
	}
	return Other
}

// Changes describes what a tweak changes, for the text under the list.
func (t *Tweak) Changes() []string {
	var lines []string
	for _, v := range t.Values {
		lines = append(lines, fmt.Sprintf("%s = %s (default %s)", v, v.On, v.Off))
	}
	if s := t.Service; s != nil {
		start := "Automatic"
		switch {
		case s.Start == 3:
			start = "Manual"
		case s.Delayed:
			start = "Automatic (delayed start)"
		}
		lines = append(lines, fmt.Sprintf("Service %s: Disabled (default %s)", s.Name, start))
	}
	switch t.Special {
	case PowerPlan:
		lines = append(lines, "Power plan: High performance (default Balanced)")
	case Hibernation:
		lines = append(lines, "powercfg /hibernate off (undo: powercfg /hibernate on)")
	}
	return lines
}

// Preset is a button on a tab that applies some tweaks and undoes others.
type Preset struct {
	Name string
	Set  map[string]bool // tweak ID: applied or not
}

// Tab is one tab of the window.
type Tab struct {
	Name     string
	Subtitle string
	Tweaks   []*Tweak
	Presets  []Preset
	Levels   bool // show the Recommended column
}

// Find returns the tweak with an ID.
func (tab *Tab) Find(id string) *Tweak {
	for _, t := range tab.Tweaks {
		if t.ID == id {
			return t
		}
	}
	return nil
}

// Categories returns the categories of a tab, in the order they first
// appear.
func (tab *Tab) Categories() []string {
	var cats []string
	seen := map[string]bool{}
	for _, t := range tab.Tweaks {
		if !seen[t.Category] {
			seen[t.Category] = true
			cats = append(cats, t.Category)
		}
	}
	return cats
}

// ByLevel is a preset that applies the tweaks up to a level, and leaves
// the rest as they are.
func ByLevel(name string, tweaks []*Tweak, max Level) Preset {
	p := Preset{Name: name, Set: map[string]bool{}}
	for _, t := range tweaks {
		if t.Level <= max {
			p.Set[t.ID] = true
		}
	}
	return p
}

// Tabs are the tabs of the window, in order.
func Tabs() []*Tab {
	perf := &Tab{Name: "Performance", Levels: true, Tweaks: performance,
		Subtitle: "Settings that make Windows faster or that stop work in the background. The ticked ones are applied; a click changes Windows at once."}
	perf.Presets = []Preset{
		ByLevel("Apply &recommended", perf.Tweaks, Recommended),
		ByLevel("Apply recommended and &limited", perf.Tweaks, Limited),
	}
	priv := &Tab{Name: "Privacy", Levels: true, Tweaks: privacy,
		Subtitle: "Settings that send less to Microsoft and show fewer ads and suggestions. The ticked ones are applied; a click changes Windows at once."}
	priv.Presets = []Preset{
		ByLevel("Apply &recommended", priv.Tweaks, Recommended),
		ByLevel("Apply recommended and &limited", priv.Tweaks, Limited),
	}
	theme := &Tab{Name: "Theme", Tweaks: theme, Presets: themePresets,
		Subtitle: "How Windows looks. Choose a preset below or tick what you like; a click changes Windows at once."}
	return []*Tab{perf, priv, theme}
}

// Lookup checks a catalog: IDs are unique and every preset names tweaks
// of its own tab. It returns the problems it found.
func Lookup(tabs []*Tab) []string {
	var problems []string
	ids := map[string]bool{}
	for _, tab := range tabs {
		for _, t := range tab.Tweaks {
			if ids[t.ID] {
				problems = append(problems, "duplicate ID "+t.ID)
			}
			ids[t.ID] = true
			kinds := 0
			if len(t.Values) > 0 {
				kinds++
			}
			if t.Service != nil {
				kinds++
			}
			if t.Special != NoSpecial {
				kinds++
			}
			if kinds != 1 {
				problems = append(problems, t.ID+": needs exactly one of values, service or special")
			}
			for _, v := range t.Values {
				if v.On.Equal(v.Off) {
					problems = append(problems, t.ID+": "+v.String()+" is the same applied and not applied")
				}
				if v.On.Absent {
					problems = append(problems, t.ID+": "+v.String()+" cannot be applied by removing it")
				}
				if strings.HasPrefix(v.Key, `\`) || strings.HasSuffix(v.Key, `\`) || strings.Contains(v.Key, `\\`) {
					problems = append(problems, t.ID+": bad key "+v.Key)
				}
			}
			if t.Title == "" || t.About == "" || t.Category == "" {
				problems = append(problems, t.ID+": needs a title, a text and a category")
			}
		}
		for _, p := range tab.Presets {
			if len(p.Set) == 0 {
				problems = append(problems, tab.Name+": preset "+p.Name+" is empty")
			}
			for id := range p.Set {
				if tab.Find(id) == nil {
					problems = append(problems, tab.Name+": preset "+p.Name+" names "+id+", which is not on the tab")
				}
			}
		}
	}
	return problems
}
