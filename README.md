# tweak4win

> [!WARNING]
> **Use at your own risk.** tweak4win changes the registry, services and
> power settings of Windows, many of them for every user of the computer.
> It is alpha software and has not been run on many computers yet. A
> setting can turn off something you need: a search in Start and Explorer
> that becomes slow, printing that stops working, apps from the Store that
> no longer show notifications, Copilot or Edge features that are gone.
> Some changes only show after a restart.
>
> - Make the restore point it offers before the first change, and make sure
>   System Protection is on, or you may have no way back.
> - Read what a setting does before you tick it. Do not apply a whole
>   preset on a computer you depend on without reading its list.
> - Do not use it on a computer that is managed by your work or school:
>   it can undo or conflict with their policies.
> - There is no warranty; see the [license](LICENSE).

Makes Windows faster, more private and look the way you like, in one window
with a list of settings per tab, like O&O ShutUp10++ does for privacy.
Every row shows whether its setting is applied, read from Windows each time
the window opens; a click on its box applies it or puts back the default of
Windows, at once. Written in Go with
[Windigo](https://github.com/rodrigocfd/windigo).

![tweak4win](screenshot.png)

## Using it

Download `tweak4win-<version>-amd64.exe` from the
[releases](https://github.com/maussoft/tweak4win/releases) and run it. It
needs the rights of an administrator, so Windows asks for them. It is not
installed: keep the exe somewhere and run it again when you want to see or
change the settings.

The window has three tabs:

- Performance: visual effects, apps that run in the background, games,
  the power plan, services, the disk, the network and shutdown.
- Privacy: diagnostic data, ads and suggestions, search and activity
  history, Copilot and Recall, Edge and app permissions.
- Theme: dark mode, accent colours, the taskbar and Explorer.

Each row has a box, ticked when the setting is applied, and these columns:

- Recommended (Performance and Privacy): Yes for a setting without a
  downside worth mentioning, Limited for one with a downside for some
  people, No for one that is only for people who know they want it. Green,
  yellow and red, as in O&O ShutUp10++.
- Status: Applied, Not applied, Partly applied (some of its values),
  Other value (set to something else, by someone else) or Not available (not
  on this computer or this version of Windows).
- Takes effect: now, after you sign out and in again, or after a restart.
  The line under the list says when a restart or sign-out is still needed.

Select a row to see what the setting does, what it costs, whether it is for
every user or only for you, and exactly which registry values, service or
power setting it changes.

The buttons at the bottom:

- Apply recommended, and Apply recommended and limited (Performance and
  Privacy): apply those settings and leave the rest as they are.
- Dark, Light and Windows 10 style (Theme): presets. Windows 10 style puts
  the Start button on the left, brings back the full right-click menu and
  the compact view in Explorer, opens Explorer at This PC and shows This PC
  on the desktop.
- Undo all: puts back the default of Windows for every setting of the tab.
- Restore point: makes a restore point of Windows.

Before the first change, tweak4win asks whether to make a restore point.
With one, System Restore can put back the settings as they were, also when
tweak4win is gone. Windows makes at most one restore point a day for a
program; tweak4win lifts that limit while it makes one and puts it back
afterwards. System Protection must be on for the drive of Windows.

A button lists what it is going to change and asks first. Changes are made
one at a time; closing the window stops after the current one.

## How it works

Nothing is remembered: the state of each setting is read from Windows when
the window opens and after each change, so a setting that Settings, a group
policy or another tool changed shows up as it is. tweak4win keeps no files.

Most settings are registry values. Undoing one puts back the default of
Windows: for a policy the value is removed, for a normal setting its default
is written. A value that is not there counts as the default. Settings with
"HKCU" are for the user that runs tweak4win, the others for every user.

A few settings are no registry value:

- Services (SysMain, Windows Search, Downloaded Maps Manager, Print
  Spooler, Connected User Experiences and Telemetry) are set to Disabled
  and stopped. Undo sets the start type of Windows back and starts them.
- The power plan is set with `PowerSetActiveScheme`; undo chooses Balanced.
  Computers with Modern Standby have no High performance plan and show it
  as not available.
- Hibernation is turned off and on with `powercfg /hibernate`.

The list of settings, with what each one changes, is in
`internal/tweak`: `performance.go`, `privacy.go` and `theme.go`.

Not done:

- No settings that make Windows less safe, such as turning off Memory
  integrity, Defender or the mitigations for Spectre, even though they
  can make games faster.
- No export and import of a list of settings, as O&O ShutUp10++ has.
- Settings for the current user are only changed for the account that runs
  tweak4win. When you run it with the password of another, administrator,
  account, those are changed for that account.
- Settings that take effect after a sign-out are not applied to the
  Explorer that runs now: sign out, or restart Explorer yourself.

## Security

- tweak4win only writes the registry values, services and power settings
  in its list, and shows each of them before you change it.
- It uses no network. The link to this page opens in your browser.

## Install

Download `tweak4win-<version>-amd64.exe` from the
[releases](https://github.com/maussoft/tweak4win/releases), or
`tweak4win-<version>-arm64.exe` for Windows on ARM.

Each release has a `SHA256SUMS` file. To check a download, compare its hash
with the one listed there, for example in PowerShell:

    Get-FileHash tweak4win-<version>-amd64.exe

The exes are signed with a Certum code signing certificate issued to
Maussoft B.V. To check, right-click the file in Explorer, choose Properties
and open the "Digital Signatures" tab. SmartScreen may warn about a new
release until enough people have downloaded it ("More info", "Run anyway").

It runs on 64-bit Windows 10 and 11.

## Data

tweak4win keeps no log. When you record a problem in bugs4win, tweak4win sends to
it what you do and what it does, with pictures of its windows, until you stop the
recording. What you type in password boxes is left out.

## Build (on Linux)

Install the tools once:

    sudo apt install jq wine
    go install github.com/tc-hib/go-winres@latest

    go test ./...
    ./run.sh --demo

`run.sh` builds `tweak4win.exe` and runs it with Wine. `--demo` shows a
Windows 11 that was used for a while and pretends to change it: nothing is
changed. Without `--demo` the registry settings are read from and written
to the registry of Wine, and the services, the power plan, hibernation and
the settings of Windows 11 show as not available. Wine has no groups in its
lists, so there the category is in front of each title.
`TWEAK4WIN_THEME=dark ./run.sh --demo` shows the dark colours.

`./screenshot.sh` makes the picture in this readme, with `--demo`
in Wine and the title bar of Windows 11 drawn around it.

`go test ./...` checks the list of settings: unique IDs, presets that name
settings of their own tab, values that differ between applied and not
applied, and how the state of a setting is read from its values.

The icon is `winres/icon.svg`. After changing it, run `go run ./tools/genicon`
(needs Inkscape) to render the PNG files next to it.

## Release

    ./release.sh          # 0.1.0 -> 0.1.1 (build, the default)
    ./release.sh minor    # 0.1.1 -> 0.2.0
    ./release.sh major    # 0.2.0 -> 1.0.0
    ./release.sh exe      # only build the exes of the current version

`release.sh` needs a clean working tree. It raises the version in
`winres/winres.json`, runs the tests, builds and signs the portable exes for
amd64 and arm64 and `dist/SHA256SUMS`, commits and pushes the version bump
and creates the GitHub release with those three files. It needs `gh` and
[ssctl](https://github.com/mevdschee/simplysign-go), see the top of the
script.

## Layout

- `internal/tweak`: the settings. `tweak.go` is what a setting is and how
  its state is read, `performance.go`, `privacy.go` and `theme.go` the
  tabs, `apply_windows.go` reads and changes Windows and `restore.go` makes
  the restore point.
- `internal/ui`: the window. `app.go` is the tabs and lists, `backend.go`
  what it does to Windows (and the demo that only pretends), `theme.go`
  light and dark.
- `cmd/tweak4win`: the program.
- `tools/genicon`: renders the icon.
