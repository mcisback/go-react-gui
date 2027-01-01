#!/bin/bash
# Usage: check.sh <folder for screenshots>
# Creates a project on a real desktop, runs "greg dev", and changes a stylesheet and code. Then it opens the inspector.
set -eu
repo=$(cd "$(dirname "$0")/../.." && pwd)
mkdir -p "$1"; shots=$(cd "$1" && pwd)
source=$(cygpath -m "$repo" 2>/dev/null || echo "$repo")
work=$(mktemp -d); cd "$work"
(cd "$repo" && go build -o "$work/greg.exe" ./greg)
./greg.exe new DesktopTODOListApp -framework "$source" -no-git
cd DesktopTODOListApp
../greg.exe doctor

shot() {
	case "$(uname -s)" in
	Darwin) screencapture -x "$shots/$1" ;;
	*) powershell -NoProfile -Command "Add-Type -AssemblyName System.Windows.Forms, System.Drawing
		\$b = [System.Windows.Forms.Screen]::PrimaryScreen.Bounds
		\$i = New-Object System.Drawing.Bitmap \$b.Width, \$b.Height
		[System.Drawing.Graphics]::FromImage(\$i).CopyFromScreen(0, 0, 0, 0, \$i.Size)
		\$i.Save('$(cygpath -w "$shots/$1")')" ;;
	esac
}
# wait_for <text> fails if it does not appear in the output.
wait_for() {
	for _ in $(seq 1 240); do
		if grep -q "$1" ../log; then echo "PASS: $1"; return; fi
		sleep .25
	done
	echo "FAIL: no \"$1\""; cat ../log; exit 1
}
../greg.exe dev >../log 2>&1 & pid=$!
trap 'kill $pid 2>/dev/null || true' EXIT
wait_for "started after"; sleep 3; shot greg-1.png
# macOS and Windows have different versions of sed.
cat >"$work/change.go" <<'GO'
package main

import (
	"os"
	"strings"
)

func main() {
	b, err := os.ReadFile(os.Args[1])
	if err != nil || !strings.Contains(string(b), os.Args[2]) {
		panic("nothing to change")
	}
	os.WriteFile(os.Args[1], []byte(strings.Replace(string(b), os.Args[2], os.Args[3], 1)), 0o644)
}
GO
go build -o "$work/change.exe" "$work/change.go"
change() { "$work/change.exe" "$@"; }
change styles/app.scss "background-color: var(--surface);" "background-color: #7c3aed;"
wait_for "styles applied"; sleep 1; shot greg-2.png
change app.go "Welcome to" "Changed:"
wait_for "started again"; sleep 3; shot greg-3.png
cat ../log

# The same with the inspector, which opens a second window next to the first one.
kill $pid; sleep 1
../greg.exe dev -inspector >../log 2>&1 & pid=$!
wait_for "started after"; sleep 4; shot greg-inspector.png
if grep -q "inspector:" ../log; then echo "FAIL: the inspector did not open"; cat ../log; exit 1; fi
