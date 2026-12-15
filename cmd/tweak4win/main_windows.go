// Command tweak4win makes Windows faster, more private and look the way
// you like, like O&O ShutUp10++ does for privacy alone.
//
// Its manifest asks for the rights of an administrator, so Windows asks
// for them when it starts. --demo shows what it does and
// touches nothing.
//
// It is built with -ldflags -H=windowsgui: a program with a window, which
// Windows gives no console.
package main

import (
	"fmt"
	"os"
	"runtime"
	"runtime/debug"
	"strings"

	"github.com/maussoft/tweak4win/internal/diag"
	"github.com/maussoft/tweak4win/internal/trust"
	"github.com/maussoft/tweak4win/internal/ui"
	"github.com/rodrigocfd/windigo/co"
	wui "github.com/rodrigocfd/windigo/ui"
	"github.com/rodrigocfd/windigo/win"
)

// version is set at build time by release.sh (-ldflags -X main.version=...).
var version = "dev"

func main() {
	demo := false
	for _, arg := range os.Args[1:] {
		switch strings.ToLower(arg) {
		case "--demo", "-demo", "/demo":
			demo = true
		default:
			wui.MsgError(nil, "tweak4win", "Unknown option: "+arg, "The only option is --demo, which shows the window and changes nothing.")
			os.Exit(2)
		}
	}

	runtime.LockOSThread() // the Win32 GUI is single-threaded
	if !demo {
		diag.Start("tweak4win", version, trust.Verify)
	}
	defer func() {
		if r := recover(); r != nil {
			diag.Crash(r, debug.Stack())
			wui.MsgError(nil, "tweak4win", "tweak4win crashed", fmt.Sprintf("%v\n\n%s", r, debug.Stack()))
			os.Exit(2)
		}
	}()
	win.CoInitializeEx(co.COINIT_APARTMENTTHREADED | co.COINIT_DISABLE_OLE1DDE)
	defer win.CoUninitialize()

	diag.Exit(ui.Run(version, demo))
}
