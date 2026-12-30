// Package mesh turns the shapes of drawing commands into triangles. Backends that
// draw triangles can use it instead of implementing rounded corners, borders,
// shadows and antialiasing themselves. It does not depend on any graphics library.
package mesh

import (
	"math"

	"github.com/mcisback/go-react-gui/backend"
	"github.com/mcisback/go-react-gui/geom"
)

// Vertex is a position in physical pixels, a premultiplied color to multiply with
// the texture, and a position in the texture in pixels.
type Vertex struct{ X, Y, R, G, B, A, U, V float32 }

// white is a position in the white corner of a texture; see backend.Command.
const white = 1.5

// Mesh accumulates triangles. Edges are antialiased by a one-pixel rim that
// fades to transparent, so shapes need neither shaders nor multisampling and
// can all be submitted in a single draw call. An edge that lies on a pixel
// boundary stays perfectly sharp, because the rim then falls between the
// centers of two pixels.
type Mesh struct {
	Vertices []Vertex
	Indices  []uint32
}

// Reset empties the mesh but keeps its memory.
func (m *Mesh) Reset() { m.Vertices, m.Indices = m.Vertices[:0], m.Indices[:0] }

type shade struct {
	from, to backend.Color
	gradient backend.Gradient
	bounds   geom.Rect
}

func (s *shade) at(x, y, alpha float64) (r, g, b, a float32) {
	cr, cg, cb, ca := float64(s.from.R), float64(s.from.G), float64(s.from.B), float64(s.from.A)
	if s.gradient != backend.GradientNone {
		t := 0.0
		if s.gradient == backend.GradientHorizontal {
			t = (x - s.bounds.X) / s.bounds.W
		} else {
			t = (y - s.bounds.Y) / s.bounds.H
		}
		t = max(0, min(1, t))
		cr += (float64(s.to.R) - cr) * t
		cg += (float64(s.to.G) - cg) * t
		cb += (float64(s.to.B) - cb) * t
		ca += (float64(s.to.A) - ca) * t
	}
	k := ca / 255 * alpha
	return float32(cr / 255 * k), float32(cg / 255 * k), float32(cb / 255 * k), float32(k)
}

// segments is the number of line segments used for a quarter circle.
func segments(radius float64) int {
	if radius < 0.5 {
		return 1
	}
	return max(2, min(32, int(math.Ceil(math.Sqrt(radius)*1.6))))
}

// loop appends the outline of a rounded rectangle. Loops with the same number
// of segments have matching vertices and can be joined by ring.
func (m *Mesh) loop(r geom.Rect, radius float64, segs int, s *shade, alpha float64) uint32 {
	first := uint32(len(m.Vertices))
	if r.W < 0 {
		r.X, r.W = r.X+r.W/2, 0
	}
	if r.H < 0 {
		r.Y, r.H = r.Y+r.H/2, 0
	}
	radius = max(0, min(radius, r.W/2, r.H/2))
	corners := [4][2]float64{
		{r.X + r.W - radius, r.Y + radius},
		{r.X + r.W - radius, r.Y + r.H - radius},
		{r.X + radius, r.Y + r.H - radius},
		{r.X + radius, r.Y + radius},
	}
	for c, center := range corners {
		for i := 0; i <= segs; i++ {
			sin, cos := math.Sincos((float64(c) - 1 + float64(i)/float64(segs)) * math.Pi / 2)
			x, y := center[0]+radius*cos, center[1]+radius*sin
			cr, cg, cb, ca := s.at(x, y, alpha)
			m.Vertices = append(m.Vertices, Vertex{float32(x), float32(y), cr, cg, cb, ca, white, white})
		}
	}
	return first
}

func (m *Mesh) ring(a, b uint32, segs int) {
	n := uint32(4 * (segs + 1))
	for i := range n {
		j := (i + 1) % n
		m.Indices = append(m.Indices, a+i, a+j, b+i, b+i, a+j, b+j)
	}
}

func (m *Mesh) fan(a uint32, segs int) {
	for i := uint32(1); i < uint32(4*(segs+1))-1; i++ {
		m.Indices = append(m.Indices, a, a+i, a+i+1)
	}
}

// Fill adds a filled rounded rectangle, given in physical pixels. The color to is
// used only with a gradient.
func (m *Mesh) Fill(r geom.Rect, radius float64, from, to backend.Color, g backend.Gradient) {
	if r.Empty() {
		return
	}
	radius = min(radius, r.W/2, r.H/2)
	s := &shade{from, to, g, r}
	segs := segments(radius)
	outer := m.loop(r.Inset(-0.5), radius+0.5, segs, s, 0)
	inner := m.loop(r.Inset(0.5), radius-0.5, segs, s, 1)
	m.ring(outer, inner, segs)
	m.fan(inner, segs)
}

// Stroke adds a border of the given width that lies inside r.
func (m *Mesh) Stroke(r geom.Rect, radius, width float64, c backend.Color) {
	if r.Empty() || width <= 0 {
		return
	}
	if 2*width >= min(r.W, r.H) {
		m.Fill(r, radius, c, c, backend.GradientNone)
		return
	}
	radius = min(radius, r.W/2, r.H/2)
	s := &shade{from: c, bounds: r}
	segs := segments(radius)
	offsets := [4]float64{-0.5, 0.5, width - 0.5, width + 0.5}
	alphas := [4]float64{0, 1, 1, 0}
	var prev uint32
	for i, d := range offsets {
		at := m.loop(r.Inset(d), max(0, radius-d), segs, s, alphas[i])
		if i > 0 {
			m.ring(prev, at, segs)
		}
		prev = at
	}
}

// Shadow adds a soft rounded rectangle whose edge fades out over blur pixels on
// either side of r. The falloff approximates a gaussian.
func (m *Mesh) Shadow(r geom.Rect, radius, blur float64, c backend.Color) {
	if r.Empty() {
		return
	}
	if blur < 1 {
		m.Fill(r, radius, c, c, backend.GradientNone)
		return
	}
	const steps = 8
	s := &shade{from: c, bounds: r}
	segs := segments(radius + blur)
	inside := min(blur, r.W/2, r.H/2)
	var prev uint32
	for i := range steps + 1 {
		t := float64(i) / steps
		d := -blur + t*(blur+inside)
		at := m.loop(r.Inset(d), max(0, radius-d), segs, s, t*t*(3-2*t))
		if i > 0 {
			m.ring(prev, at, segs)
		}
		prev = at
	}
	m.fan(prev, segs)
}
