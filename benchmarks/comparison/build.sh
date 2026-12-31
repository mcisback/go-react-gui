#!/bin/bash
# Usage: build.sh <folder for the results> [name ...]
# Builds the same small application with each framework, for the comparison in the README. It works on Linux and needs
# everything that the frameworks need: Go; a C compiler, and the headers of X11 and OpenGL for Fyne; WebKitGTK for Wails
# (webkitgtk-6.0) and Tauri (webkit2gtk-4.1), and Rust for Tauri. Electron is downloaded.
set -eu
electron=45.8.3
here=$(cd "$(dirname "$0")" && pwd)
mkdir -p "$1"; out=$(cd "$1" && pwd); shift
[ $# -gt 0 ] || set -- goreactgui fyne wails tauri electron
for name in "$@"; do
	rm -rf "${out:?}/$name"; mkdir "$out/$name"
	cp -r "$here/$name/." "$out/$name"
	cd "$out/$name"
	case $name in
	goreactgui)
		sed -i "s#=> ../../..#=> $here/../..#" go.mod
		go mod tidy 2>/dev/null; CGO_ENABLED=0 go build -trimpath -ldflags "-s -w" -o counter . ;;
	fyne) go mod tidy 2>/dev/null; CGO_ENABLED=1 go build -trimpath -ldflags "-s -w" -o counter . ;;
	wails)
		cp "$here/web/index.html" .
		go mod tidy 2>/dev/null; CGO_ENABLED=1 go build -tags production -trimpath -ldflags "-s -w" -o counter . 2>/dev/null ;;
	tauri)
		# The profile in Cargo.toml is the one that Tauri recommends for small applications.
		cp -r "$here/web" dist; mkdir -p src-tauri/icons
		python3 -c "
import struct, zlib
n = 256; chunk = lambda t, d: struct.pack('>I', len(d)) + t + d + struct.pack('>I', zlib.crc32(t + d))
open('src-tauri/icons/icon.png', 'wb').write(b'\x89PNG\r\n\x1a\n' + chunk(b'IHDR', struct.pack('>IIBBBBB', n, n, 8, 6, 0, 0, 0)) + chunk(b'IDAT', zlib.compress((b'\0' + b'\x20\x60\xff\xff' * n) * n)) + chunk(b'IEND', b''))"
		(cd src-tauri && cargo build -q --release --features custom-protocol)
		mv src-tauri/target/release/counter .; rm -rf src-tauri/target ;;
	electron)
		arch=$(uname -m); arch=${arch/aarch64/arm64}; arch=${arch/x86_64/x64}
		curl -fsSL -o e.zip "https://github.com/electron/electron/releases/download/v$electron/electron-v$electron-linux-$arch.zip"
		mkdir app; mv main.js package.json app/; cp "$here/web/index.html" app/
		python3 -m zipfile -e e.zip dist; rm e.zip; chmod +x dist/electron dist/chrome_crashpad_handler ;;
	esac
	echo "$name is built"
done
cc -O2 -o "$out/visible" "$here/visible.c" -lX11
