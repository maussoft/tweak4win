#!/bin/bash
#
# go install github.com/tc-hib/go-winres@latest
# sudo apt install wine
#
# Cross compiles tweak4win.exe for Windows and runs it with Wine:
#
#   ./run.sh --demo       # made-up states, nothing is changed
#   ./run.sh              # reads and changes the registry of Wine
#
# Without --demo the registry tweaks work on the registry of Wine, which
# is harmless; the services, the power plan and hibernation show as not
# available. TWEAK4WIN_THEME=dark shows the dark colours.
set -e
cd "$(dirname "$0")"

missing=
command -v go >/dev/null || missing="$missing go"
command -v wine >/dev/null || missing="$missing wine"
winres=$(command -v go-winres || echo ~/go/bin/go-winres)
[ -x "$winres" ] || missing="$missing go-winres"
if [ -n "$missing" ]; then
	echo "missing:$missing" >&2
	echo "install with: sudo apt install golang wine" >&2
	echo "              go install github.com/tc-hib/go-winres@latest" >&2
	exit 1
fi

"$winres" make --in winres/winres.json --arch amd64 --out cmd/tweak4win/rsrc
GOOS=windows GOARCH=amd64 go build -ldflags=-H=windowsgui -o tweak4win.exe ./cmd/tweak4win
exec wine tweak4win.exe "$@"
