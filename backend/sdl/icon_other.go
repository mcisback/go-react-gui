//go:build !windows

package sdl

import (
	"image"
	"runtime"
)

func iconSizes(float64) []int {
	if runtime.GOOS == "darwin" {
		return []int{512}
	}
	return []int{128, 256}
}

type nativeIcon struct{}

func (nativeIcon) set(w windowPtr, images []*image.NRGBA) { setIcon(w, images) }
func (nativeIcon) free()                                  {}
