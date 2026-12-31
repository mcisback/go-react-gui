#!/bin/bash
# Usage: check.sh <folder for the results>
# Checks on Windows and macOS that icons appear in the task bar or Dock, and that packaged
# applications have theirs in the Explorer or Finder. It needs a real desktop.
set -eu
here=$(cd "$(dirname "$0")" && pwd)
mkdir -p "$1"; cd "$1"
repo=$here/../..
test=$PWD/icontest.exe
(cd "$repo" && go build -o "$test" ./internal/icontest && go build -o "$test.tool.exe" ./cmd/goreactgui)
"$test" -make icon.png
failed=0

case "$(uname -s)" in
Darwin)
	screenshot() { screencapture -x "$1"; }
	(cd "$repo" && "$test.tool.exe" package -name "Icon Test" -icon "$OLDPWD/icon.png" -version 1.2.3 -o "$OLDPWD" ./internal/icontest)
	app="Icon Test.app"
	codesign --verify --strict --verbose "$app"
	plutil -lint "$app/Contents/Info.plist"
	iconutil -c iconset -o icon.iconset "$app/Contents/Resources/icon.icns"; ls icon.iconset
	# As the Finder shows it.
	cat >look.swift <<'SWIFT'
import AppKit
let icon = NSWorkspace.shared.icon(forFile: CommandLine.arguments[1])
let bitmap = NSBitmapImageRep(bitmapDataPlanes: nil, pixelsWide: 128, pixelsHigh: 128, bitsPerSample: 8, samplesPerPixel: 4,
  hasAlpha: true, isPlanar: false, colorSpaceName: .deviceRGB, bytesPerRow: 0, bitsPerPixel: 0)!
NSGraphicsContext.current = NSGraphicsContext(bitmapImageRep: bitmap)
icon.draw(in: NSRect(x: 0, y: 0, width: 128, height: 128))
try! bitmap.representation(using: .png, properties: [:])!.write(to: URL(fileURLWithPath: CommandLine.arguments[2]))
SWIFT
	swift look.swift "$PWD/$app" file.png
	start() { open "$app"; }
	;;
*)
	screenshot() {
		powershell -NoProfile -Command "Add-Type -AssemblyName System.Windows.Forms, System.Drawing
			\$b = [System.Windows.Forms.Screen]::PrimaryScreen.Bounds
			\$i = New-Object System.Drawing.Bitmap \$b.Width, \$b.Height
			[System.Drawing.Graphics]::FromImage(\$i).CopyFromScreen(0, 0, 0, 0, \$i.Size)
			\$i.Save('$(cygpath -w "$PWD/$1")')"
	}
	(cd "$repo" && "$test.tool.exe" package -name "Icon Test" -icon "$OLDPWD/icon.png" -version 1.2.3 -o "$OLDPWD" ./internal/icontest)
	app="Icon Test.exe"
	# As the Explorer shows it.
	powershell -NoProfile -Command "Add-Type -AssemblyName System.Drawing
		\$f = '$(cygpath -w "$PWD/$app")'
		[System.Drawing.Icon]::ExtractAssociatedIcon(\$f).ToBitmap().Save('$(cygpath -w "$PWD/file.png")')
		\$v = (Get-Item \$f).VersionInfo
		Write-Output ('description: ' + \$v.FileDescription + ', version: ' + \$v.ProductVersion)" | tee version.txt
	grep -q "description: Icon Test, version: 1.2.3" version.txt || { echo "FAIL: wrong description"; failed=1; }
	start() { "./$app" & }
	;;
esac
"$test" -look file.png -whole || failed=1

# visible takes screenshots until the icon is there, and says how long that took. A machine that is busy may need a
# while to open the first window, so one picture after a fixed time proves nothing.
visible() {
	local begin=$SECONDS result
	while sleep 1; screenshot "$1"; ! result=$("$test" -look "$1"); do
		if [ $((SECONDS - begin)) -ge 25 ]; then echo "$result"; return 1; fi
	done
	echo "$result, after $((SECONDS - begin)) s"
}
# gone waits until the icon of the program before has disappeared, so that it is not mistaken for the next one. The Dock
# may keep it.
gone() {
	for _ in 1 2 3 4 5; do
		screenshot gone.png; "$test" -look gone.png >/dev/null || break
		sleep 1
	done
	rm -f gone.png
}

for run in sdl ebitengine sdl-again sdl-once-more; do
	"$test" -backend "${run%%-*}" -icon icon.png -seconds 60 & pid=$!
	visible "running-$run.png" || failed=1
	kill $pid || true; wait $pid || true
	gone
done
"$test" -seconds 7 & pid=$!
sleep 5; screenshot default.png; wait $pid
start
visible packaged.png || failed=1
exit $failed
