#!/bin/bash
# Usage: screenshot.sh <file.png>
# Takes a picture of the whole screen on Windows and macOS.
set -eu
case "$(uname -s)" in
Darwin) screencapture -x "$1" ;;
*)
	powershell -NoProfile -Command "Add-Type -AssemblyName System.Windows.Forms, System.Drawing
		\$b = [System.Windows.Forms.Screen]::PrimaryScreen.Bounds
		\$i = New-Object System.Drawing.Bitmap \$b.Width, \$b.Height
		[System.Drawing.Graphics]::FromImage(\$i).CopyFromScreen(0, 0, 0, 0, \$i.Size)
		\$i.Save('$(cygpath -w "$1")')"
	;;
esac
