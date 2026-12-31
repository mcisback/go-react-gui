//go:build !darwin

package ebitengine

import (
	"image"

	"github.com/hajimehoshi/ebiten/v2"
)

// setIcon sets the icon of the window. The system chooses from the sizes.
func setIcon(scaled func(sizes ...int) []*image.NRGBA) {
	var images []image.Image
	for _, img := range scaled(16, 24, 32, 48, 64, 128) {
		images = append(images, img)
	}
	ebiten.SetWindowIcon(images)
}
