package render

import (
	"math"

	"github.com/mcisback/go-react-gui/internal/geom"
)

// Vertex is a position in physical pixels and a premultiplied color.
type Vertex struct{ X, Y, R, G, B, A float32 }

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
	color    Color
	gradient Gradient
	bounds   geom.Rect
}

func (s *shade) at(x, y, alpha float64) (r, g, b, a float32) {
	cr, cg, cb, ca := float64(s.color.R), float64(s.color.G), float64(s.color.B), float64(s.color.A)
	if s.gradient != (Gradient{}) {
		t := 0.0
		if s.gradient.Horizontal {
			t = (x - s.bounds.X) / s.bounds.W
		} else {
			t = (y - s.bounds.Y) / s.bounds.H
		}
		t = max(0, min(1, t))
		f, o := s.gradient.From, s.gradient.To
		mix := func(a, b uint8) float64 { return float64(a) + (float64(b)-float64(a))*t }
		cr, cg, cb, ca = mix(f.R, o.R), mix(f.G, o.G), mix(f.B, o.B), mix(f.A, o.A)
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
			m.Vertices = append(m.Vertices, Vertex{float32(x), float32(y), cr, cg, cb, ca})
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

// Fill adds a filled rounded rectangle, given in physical pixels.
func (m *Mesh) Fill(r geom.Rect, radius float64, c Color, g Gradient) {
	if r.Empty() {
		return
	}
	radius = min(radius, r.W/2, r.H/2)
	s := &shade{c, g, r}
	segs := segments(radius)
	outer := m.loop(r.Inset(-0.5), radius+0.5, segs, s, 0)
	inner := m.loop(r.Inset(0.5), radius-0.5, segs, s, 1)
	m.ring(outer, inner, segs)
	m.fan(inner, segs)
}

// Stroke adds a border of the given width that lies inside r.
func (m *Mesh) Stroke(r geom.Rect, radius, width float64, c Color) {
	if r.Empty() || width <= 0 {
		return
	}
	if 2*width >= min(r.W, r.H) {
		m.Fill(r, radius, c, Gradient{})
		return
	}
	radius = min(radius, r.W/2, r.H/2)
	s := &shade{color: c, bounds: r}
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
func (m *Mesh) Shadow(r geom.Rect, radius, blur float64, c Color) {
	if r.Empty() {
		return
	}
	if blur < 1 {
		m.Fill(r, radius, c, Gradient{})
		return
	}
	const steps = 8
	s := &shade{color: c, bounds: r}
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
