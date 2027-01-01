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

// Darken returns c mixed with black; f ranges from 0 to 1.
func (c Color) Darken(f float64) Color {
	k := 1 - max(0, min(1, f))
	c.R, c.G, c.B = uint8(float64(c.R)*k+0.5), uint8(float64(c.G)*k+0.5), uint8(float64(c.B)*k+0.5)
	return c
}

// Fade returns c with its alpha multiplied by f.
func (c Color) Fade(f float64) Color {
	if f >= 1 {
		return c
	}
	return c.WithAlpha(float64(c.A) / 255 * f)
}

// Kind selects what a Command does.
type Kind uint8

const (
	// KindFill fills Rect, rounded by Radius, with Color. If Gradient is set, it
	// replaces the color, except for its alpha.
	KindFill Kind = iota
	// KindStroke draws a border of the given Width inside the edge of Rect,
	// whose outer corners are rounded by Radius. It is at least one physical
	// pixel wide. A Gradient replaces the color, as for KindFill.
	KindStroke
	// KindShadow fills Rect like KindFill, but with an edge that fades over a
	// distance of Width to either side. See KindHole.
	KindShadow
	// KindText draws Glyphs in Color, which means that it multiplies the pixels of Texture by it. Emoji
	// are glyphs with colors, drawn in white. Rect, Text and the order of the glyphs are informative.
	// Text is empty if the same text is drawn by another command.
	KindText
	// KindImage draws the part of Texture given by Source, scaled to Rect and
	// multiplied by the alpha of Color. The pixels around Source belong to the
	// texture and may be used for filtering.
	KindImage
	// KindClip limits the following commands to Rect. It replaces the previous
	// limit and is not affected by transformations. Every frame starts without
	// one.
	KindClip
	// KindTransform applies Matrix to the shapes, text and images that follow. It
	// replaces the previous one; nil means none.
	KindTransform
	// KindLayer collects the commands up to the matching KindLayerEnd in an image
	// of its own. It is then blurred by Width, multiplied by the alpha of Color,
	// and drawn. Everything outside of Rect, which is not affected by
	// transformations, may be left out. Layers can be nested.
	KindLayer
	KindLayerEnd
	// KindBackdrop blurs what has been drawn so far inside of Rect, rounded by
	// Radius. Width is the standard deviation, as for KindLayer. Within a layer
	// it only sees that layer. Bend is the width of a rim in which the picture is distorted,
	// as by the edge of a lens. The alpha of Color says how much of it is visible.
	KindBackdrop
	// KindMesh draws the triangles of Mesh, multiplied by the alpha of Color. Rect is
	// informative.
	KindMesh
	// KindHole leaves out Rect, rounded by Radius, when the next KindShadow is drawn. It is
	// the shape of the element that throws the shadow, which would otherwise shine through
	// a translucent one.
	KindHole
)

// Gradient is a linear color gradient across a shape. An angle of 0 points up and 90 to
// the right. The first and last color reach exactly into the corners.
type Gradient struct {
	Angle float64
	Stops []GradientStop // at least two, sorted
}

// GradientStop is a color at a position from 0 to 1.
type GradientStop struct {
	Color Color
	At    float64
}

// Matrix maps x, y to A*x + C*y + X, B*x + D*y + Y, in logical units.
type Matrix struct{ A, B, C, D, X, Y float64 }

// Identity changes nothing.
var Identity = Matrix{A: 1, D: 1}

// Mul returns the matrix that applies n first and then m.
func (m Matrix) Mul(n Matrix) Matrix {
	return Matrix{
		m.A*n.A + m.C*n.B, m.B*n.A + m.D*n.B,
		m.A*n.C + m.C*n.D, m.B*n.C + m.D*n.D,
		m.A*n.X + m.C*n.Y + m.X, m.B*n.X + m.D*n.Y + m.Y,
	}
}

// Apply maps a point.
func (m Matrix) Apply(x, y float64) (float64, float64) {
	return m.A*x + m.C*y + m.X, m.B*x + m.D*y + m.Y
}

// Bounds returns the smallest rectangle around the image of r.
func (m Matrix) Bounds(r geom.Rect) geom.Rect {
	x0, y0 := m.Apply(r.X, r.Y)
	x1, y1 := x0, y0
	for _, p := range [...][2]float64{{r.X + r.W, r.Y}, {r.X, r.Y + r.H}, {r.X + r.W, r.Y + r.H}} {
		x, y := m.Apply(p[0], p[1])
		x0, y0, x1, y1 = min(x0, x), min(y0, y), max(x1, x), max(y1, y)
	}
	return geom.Rect{X: x0, Y: y0, W: x1 - x0, H: y1 - y0}
}

// Mesh is a set of triangles. It is not modified after it was part of a command.
type Mesh struct {
	Vertices []MeshVertex
	Indices  []uint32 // three per triangle
}

// MeshVertex is a corner of a triangle, in logical units. Colors change gradually between
// the corners.
type MeshVertex struct {
	X, Y  float32
	Color Color
}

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
	Rect   geom.Rect
	Radius float64
	Width  float64
	Color  Color
	// Texture holds the glyphs or the image. For shapes it is optional: if it is
	// set, the pixels from (0, 0) to (2, 2) of the texture are white, so that
	// shapes can be drawn together with the text.
	Texture  Texture
	Source   Region
	Kind     Kind
	Bend     float32
	Gradient *Gradient
	Matrix   *Matrix
	Mesh     *Mesh
	Glyphs   []Glyph
	Text     string
}
