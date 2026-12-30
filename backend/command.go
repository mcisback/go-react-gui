package backend

import "github.com/mcisback/go-react-gui/geom"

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

// Kind selects what a Command draws.
type Kind uint8

const (
	// KindFill fills Rect, rounded by Radius. If Gradient is set, the color
	// changes linearly from Color to ColorTo across Rect.
	KindFill Kind = iota
	// KindStroke draws a border of the given Width inside the edge of Rect,
	// whose outer corners are rounded by Radius. It is at least one physical
	// pixel wide.
	KindStroke
	// KindShadow fills Rect like KindFill, but with an edge that fades over a
	// distance of Width to either side.
	KindShadow
	// KindText draws Glyphs in Color. Rect, Text and the order of the glyphs are
	// informative.
	KindText
	// KindImage draws the part of Texture given by Source, scaled to Rect and
	// multiplied by the alpha of Color. The pixels around Source belong to the
	// texture and may be used for filtering.
	KindImage
	// KindClip limits the following commands to Rect. It replaces the previous
	// limit. Every frame starts without one.
	KindClip
)

// Gradient is the direction of a color gradient.
type Gradient uint8

const (
	GradientNone       Gradient = iota
	GradientVertical            // Color at the top, ColorTo at the bottom
	GradientHorizontal          // Color on the left, ColorTo on the right
)

// Region is a part of a texture in pixels.
type Region struct{ X, Y, W, H uint16 }

// Glyph is a character to be copied from a texture pixel by pixel.
type Glyph struct {
	X, Y   int32 // top-left corner in the window in physical pixels
	Source Region
}

// Command is one drawing operation. Commands are plain values in one slice, in
// drawing order, so that neither side has to allocate per command. Backends
// should align the edges of rectangles to physical pixels by rounding the edges,
// not the sizes, so that adjacent rectangles stay adjacent.
type Command struct {
	Rect    geom.Rect
	Radius  float64
	Width   float64
	Color   Color
	ColorTo Color
	// Texture holds the glyphs or the image. For shapes it is optional: if it is
	// set, the pixels from (0, 0) to (2, 2) of the texture are white, so that
	// shapes can be drawn together with the text.
	Texture  Texture
	Source   Region
	Kind     Kind
	Gradient Gradient
	Glyphs   []Glyph
	Text     string
}
