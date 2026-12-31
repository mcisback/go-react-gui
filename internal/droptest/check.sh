#!/bin/bash
# Usage: check.sh <program> sdl|ebitengine
# Drags with the real mouse: something inside of the window, and files from another application into it.
# On Linux, it needs X11, xdotool and GTK for Python.
set -u
program=$1 backend=$2
here=$(cd "$(dirname "$0")" && pwd)
work=$(mktemp -d)
echo a >"$work/a file.txt"; echo b >"$work/größer.txt"

# mouse drag x1 y1 x2 y2, and mouse files x y file ..., with positions on the screen.
case "$(uname -s)" in
Darwin) swiftc -o "$work/mouse" "$here/mouse.swift" || exit 1; mouse() { "$work/mouse" "$@"; } ;;
MINGW* | MSYS* | CYGWIN*)
	mouse() {
		local args=()
		for a in "$@"; do [ -e "$a" ] && a=$(cygpath -w "$a"); args+=("$a"); done
		powershell -NoProfile -STA -ExecutionPolicy Bypass -File "$(cygpath -w "$here/mouse.ps1")" "${args[@]}"
	} ;;
*) mouse() { /usr/bin/python3 "$here/mouse.py" "$@"; } ;;
esac

"$program" -backend "$backend" >"$work/out" 2>&1 & pid=$!
for _ in $(seq 1 60); do grep -q "^window:" "$work/out" && break; sleep 0.5; done
read -r _ x y <<<"$(grep "^window:" "$work/out")"
if [ -z "${y:-}" ]; then echo "FAIL: no window"; cat "$work/out"; exit 1; fi
status=0
expect() {
	for _ in 1 2 3 4 5 6; do grep -q "$1" "$work/out" && echo "PASS: $2" && return; sleep 0.5; done
	echo "FAIL: $2"; status=1
}
mouse drag $((x + 100)) $((y + 60)) $((x + 300)) $((y + 50)); expect "^moved: card" "dragged inside of the window"
mouse files $((x + 200)) $((y + 160)) "$work/a file.txt" "$work/größer.txt"
expect '^files: a file.txt|gr.*er.txt at \(19\|20\)[0-9], 1[56][0-9]$' "files from another application"
[ "$backend" = sdl ] && expect "^over" "seen before they were dropped"
kill $pid 2>/dev/null; wait $pid 2>/dev/null
echo "--- $backend at $x, $y:"; cat "$work/out"
exit $status
