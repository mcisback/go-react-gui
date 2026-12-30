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
	// Zoom is by how much the result will be enlarged. The rim gets thinner
	// accordingly, so that it is one pixel wide in the end. 0 means 1.
	Zoom float64
}

// rim returns half the width of the rim.
func (m *Mesh) rim() float64 {
	if m.Zoom > 0 {
		return 0.5 / m.Zoom
	}
	return 0.5
}

// Reset empties the mesh but keeps its memory.
func (m *Mesh) Reset() { m.Vertices, m.Indices = m.Vertices[:0], m.Indices[:0] }

type shade struct {
	color    backend.Color
	gradient *backend.Gradient
	bounds   geom.Rect
}

// position returns where a point lies on the gradient, from 0 to 1.
func (s *shade) position(x, y float64) float64 {
	sin, cos := math.Sincos(s.gradient.Angle * math.Pi / 180)
	length := math.Abs(s.bounds.W*sin) + math.Abs(s.bounds.H*cos)
	if length == 0 {
		return 0
	}
	cx, cy := s.bounds.X+s.bounds.W/2, s.bounds.Y+s.bounds.H/2
	return ((x-cx)*sin-(y-cy)*cos)/length + 0.5
}

func (s *shade) at(x, y, alpha float64) (r, g, b, a float32) {
	c := s.color
	cr, cg, cb, ca := float64(c.R), float64(c.G), float64(c.B), float64(c.A)
	if s.gradient != nil && len(s.gradient.Stops) > 0 {
		stops := s.gradient.Stops
		t := s.position(x, y)
		i := 0
		for i < len(stops)-2 && t > stops[i+1].At {
			i++
		}
		p, q := stops[i], stops[min(i+1, len(stops)-1)]
		k := 0.0
		if q.At > p.At {
			k = max(0, min(1, (t-p.At)/(q.At-p.At)))
		} else if t >= q.At {
			k = 1
		}
		// Mixed with premultiplied alpha.
		pa, qa := float64(p.Color.A)*(1-k), float64(q.Color.A)*k
		if sum := pa + qa; sum > 0 {
			mix := func(a, b uint8) float64 { return (float64(a)*pa + float64(b)*qa) / sum }
			cr, cg, cb = mix(p.Color.R, q.Color.R), mix(p.Color.G, q.Color.G), mix(p.Color.B, q.Color.B)
			ca = sum * ca / 255
		} else {
			ca = 0
		}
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

// Fill adds a filled rounded rectangle, given in physical pixels. The gradient may be
// nil.
func (m *Mesh) Fill(r geom.Rect, radius float64, c backend.Color, g *backend.Gradient) {
	if r.Empty() {
		return
	}
	radius = min(radius, r.W/2, r.H/2)
	s := &shade{c, g, r}
	segs := segments(radius)
	rim := m.rim()
	outer := m.loop(r.Inset(-rim), radius+rim, segs, s, 0)
	inner := m.loop(r.Inset(rim), radius-rim, segs, s, 1)
	m.ring(outer, inner, segs)
	if g == nil || len(g.Stops) == 2 && g.Stops[0].At == 0 && g.Stops[1].At == 1 {
		// Colors between the vertices are interpolated by the GPU.
		m.fan(inner, segs)
		return
	}
	m.slices(inner, segs, s)
}

// slices fills a loop in strips between the stops of a gradient, since colors change
// evenly only there.
func (m *Mesh) slices(loop uint32, segs int, s *shade) {
	type point struct{ x, y, t float64 }
	var polygon []point
	for _, v := range m.Vertices[loop : loop+uint32(4*(segs+1))] {
		x, y := float64(v.X), float64(v.Y)
		polygon = append(polygon, point{x, y, s.position(x, y)})
	}
	// keep returns the part of a convex polygon on one side of a position.
	keep := func(in []point, at float64, above bool) (out []point) {
		inside := func(p point) bool { return p.t >= at == above || p.t == at }
		for i, p := range in {
			q := in[(i+1)%len(in)]
			if inside(p) {
				out = append(out, p)
			}
			if inside(p) != inside(q) {
				k := (at - p.t) / (q.t - p.t)
				out = append(out, point{p.x + (q.x-p.x)*k, p.y + (q.y-p.y)*k, at})
			}
		}
		return out
	}
	stops := s.gradient.Stops
	for i := 0; i <= len(stops); i++ {
		part := polygon
		if i > 0 {
			part = keep(part, stops[i-1].At, true)
		}
		if i < len(stops) {
			part = keep(part, stops[i].At, false)
		}
		if len(part) < 3 || i > 0 && i < len(stops) && stops[i-1].At == stops[i].At {
			continue
		}
		first := uint32(len(m.Vertices))
		for _, p := range part {
			// Evaluated slightly inside of the strip, where two stops share a
			// position.
			strip := *s
			g := *s.gradient
			switch {
			case i == 0:
				g.Stops = []backend.GradientStop{{Color: stops[0].Color}, {Color: stops[0].Color, At: 1}}
			case i == len(stops):
				g.Stops = []backend.GradientStop{{Color: stops[i-1].Color}, {Color: stops[i-1].Color, At: 1}}
			default:
				g.Stops = stops[i-1 : i+1]
			}
			strip.gradient = &g
			r, gr, b, a := strip.at(p.x, p.y, 1)
			m.Vertices = append(m.Vertices, Vertex{float32(p.x), float32(p.y), r, gr, b, a, white, white})
		}
		for j := uint32(1); j < uint32(len(part))-1; j++ {
			m.Indices = append(m.Indices, first, first+j, first+j+1)
		}
	}
}

// Stroke adds a border of the given width that lies inside r.
func (m *Mesh) Stroke(r geom.Rect, radius, width float64, c backend.Color) {
	if r.Empty() || width <= 0 {
		return
	}
	if 2*width >= min(r.W, r.H) {
		m.Fill(r, radius, c, nil)
		return
	}
	radius = min(radius, r.W/2, r.H/2)
	s := &shade{color: c, bounds: r}
	segs := segments(radius)
	rim := m.rim()
	offsets := [4]float64{-rim, rim, width - rim, width + rim}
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
		m.Fill(r, radius, c, nil)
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
