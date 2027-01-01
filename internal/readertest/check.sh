#!/bin/bash
# Usage: check.sh <program>
# Reads a window in the way of a screen reader, and uses it: through AT-SPI on Linux, UI Automation on Windows and the
# accessibility API of macOS. On Linux, it needs a display, a D-Bus session, at-spi2-core and python3-gi with gir1.2-atspi-2.0.
set -u
program=$1
here=$(cd "$(dirname "$0")" && pwd)
work=$(mktemp -d)
case "$(uname -s)" in
Darwin) swiftc -o "$work/check" "$here/check.swift" || exit 1 ;;
Linux) # say that a screen reader is running
	gdbus call --session --dest org.a11y.Bus --object-path /org/a11y/bus --method org.freedesktop.DBus.Properties.Set \
		org.a11y.Status ScreenReaderEnabled '<true>' >/dev/null || exit 1 ;;
esac
"$program" >"$work/out" 2>&1 & pid=$!
case "$(uname -s)" in
Darwin) "$work/check" "$pid" "$work/out" ;;
Linux) /usr/bin/python3 "$here/check.py" "$work/out" ;;
*) powershell -NoProfile -ExecutionPolicy Bypass -File "$(cygpath -w "$here/check.ps1")" "$(cygpath -w "$work/out")" ;;
esac
status=$?
kill $pid 2>/dev/null; wait $pid 2>/dev/null
echo "--- the application said:"; cat "$work/out"
exit $status
