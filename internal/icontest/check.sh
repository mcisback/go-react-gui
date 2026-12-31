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

for backend in sdl ebitengine; do
	"$test" -backend $backend -icon icon.png -seconds 9 & pid=$!
	sleep 6; screenshot "running-$backend.png"; wait $pid
	"$test" -look "running-$backend.png" || failed=1
done
"$test" -seconds 7 & pid=$!
sleep 5; screenshot default.png; wait $pid
start
sleep 7; screenshot packaged.png
"$test" -look packaged.png || failed=1
exit $failed
