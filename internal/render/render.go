// Package render defines the drawing commands that connect the scene to a
// rendering backend, and the tessellation of shapes into triangles. It does not
// depend on any graphics library.
package render

import (
	"image"

	"github.com/mcisback/go-react-gui/internal/geom"
	"github.com/mcisback/go-react-gui/internal/text"
)

// Color is a color with straight (not premultiplied) alpha. The zero Color
// means "not set" and draws nothing.
type Color struct{ R, G, B, A uint8 }

// IsSet reports whether c is anything but the zero Color.
func (c Color) IsSet() bool { return c != Color{} }

// WithAlpha returns c with its alpha replaced; a ranges from 0 to 1.
func (c Color) WithAlpha(a float64) Color {
	c.A = uint8(max(0, min(1, a))*255 + 0.5)
	return c
}

// Fade returns c with its alpha multiplied by f.
func (c Color) Fade(f float64) Color {
	if f >= 1 {
		return c
	}
	return c.WithAlpha(float64(c.A) / 255 * f)
}

// Gradient is a linear gradient over the bounds of a shape. The zero Gradient
// means "not set".
type Gradient struct {
	From, To   Color
	Horizontal bool // left to right instead of top to bottom
}

// Shadow is a soft shadow behind a box. The zero Shadow means "not set".
type Shadow struct {
	Color            Color
	OffsetX, OffsetY float64
	Blur             float64
}

// Bitmap is an image together with the identity used to cache its texture.
type Bitmap struct{ Img image.Image }

// Op selects what a Command draws.
type Op uint8

const (
	OpFill Op = iota
	OpStroke
	OpShadow
	OpText
	OpImage
	OpPushClip
	OpPopClip
)

// Command is one drawing operation in logical window coordinates.
type Command struct {
	Op       Op
	Rect     geom.Rect
	Radius   float64
	Width    float64 // stroke width, or shadow blur
	Color    Color
	Gradient Gradient
	Opacity  float64 // images only; other colors are already faded

	Text string // a single line; Rect.X is its start, Rect.Y its baseline
	Font text.Font

	Bitmap *Bitmap
}
