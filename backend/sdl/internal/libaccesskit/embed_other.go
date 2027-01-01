//go:build !((linux || darwin || windows) && (amd64 || arm64))

package libaccesskit

var compressed []byte
