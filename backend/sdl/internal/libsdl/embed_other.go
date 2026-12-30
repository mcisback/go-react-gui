//go:build !((linux || darwin || windows) && (amd64 || arm64))

package libsdl

var compressed []byte
