#!/bin/bash
# Usage: greg/release.sh <version> <folder>
# Builds greg for all systems, as it can be downloaded from a release.
set -euo pipefail
version=$1
mkdir -p "$2"
out=$(cd "$2" && pwd)
cd "$(dirname "$0")/.."
temp=$(mktemp -d)
trap 'rm -rf "$temp"' EXIT

for target in darwin/arm64 darwin/amd64 linux/arm64 linux/amd64 windows/arm64 windows/amd64; do
	name=greg-${target/\//-}
	program=greg
	case $target in windows/*) program=greg.exe ;; esac
	mkdir "$temp/$name"
	CGO_ENABLED=0 GOOS=${target%/*} GOARCH=${target#*/} go build -trimpath \
		-ldflags "-s -w -X github.com/mcisback/go-react-gui/internal/greg.release=$version" -o "$temp/$name/$program" ./greg
	cp LICENSE THIRD_PARTY_LICENSES.md "$temp/$name/"
	case $target in
	windows/*) (cd "$temp" && python3 -m zipfile -c "$out/$name.zip" "$name/") ;;
	*) tar czf "$out/$name.tar.gz" -C "$temp" "$name" ;;
	esac
done
cd "$out"
sha256sum greg-*.tar.gz greg-*.zip >checksums.txt
cat checksums.txt
