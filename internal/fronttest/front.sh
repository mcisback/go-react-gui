#!/bin/bash
# Usage: front.sh <program> front|behind [arguments]
# Starts another application, then the program, and checks which one is in front. It needs a real
# desktop; on Linux, X11 with a window manager and xdotool.
set -u
program=$1 want=$2; shift 2
here=$(cd "$(dirname "$0")" && pwd)

case "$(uname -s)" in
Darwin)
	# The windows of all applications from front to back, and the application with the focus.
	look() { swift "$here/look.swift"; }
	open -a Calculator ;;
MINGW* | MSYS* | CYGWIN*)
	look() { powershell -NoProfile -ExecutionPolicy Bypass -File "$(cygpath -w "$here/look.ps1")"; }
	powershell -NoProfile -Command "Start-Process mspaint" ;;
*)
	look() { n=$(xdotool getwindowname "$(xdotool getactivewindow)"); echo "focus: $n"; echo "front: $n"; }
	xdotool -h >/dev/null || exit 1
	"$program" -title "Other application" -seconds 30 & ;;
esac
sleep 6
echo "--- before"; look
"$program" -seconds 16 "$@" & pid=$!
sleep 4
echo "--- after"; now=$(look); echo "$now"
if [ "$want" = front ]; then
	if [ "$(uname -s)" = Darwin ]; then
		open -a Calculator; sleep 2
		echo "--- the other application was chosen again"; later=$(look); echo "$later"
		grep -q "^front:.*Calculator" <<<"$later" && echo "PASS: not pinned" || { echo "FAIL: pinned"; exit 1; }
	fi
	grep -qi "(pinned).*front test\|front test (pinned)" <<<"$now" && echo "FAIL: pinned" && exit 1
	grep -qi "^front:.*front *test" <<<"$now" && grep -qi "^focus:.*front *test" <<<"$now" && echo "PASS: in front, with the focus" || { echo "FAIL: not in front"; kill $pid; exit 1; }
	wait $pid
	exit 0
else
	wait $pid
	! grep -qi "^focus:.*front *test" <<<"$now" && echo "PASS: did not take the focus" && exit 0
fi
echo "FAIL: wanted $want"; exit 1
