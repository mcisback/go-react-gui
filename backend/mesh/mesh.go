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

// outline tells how finely the edge of a rounded rectangle is divided.
type outline struct {
	corner int // segments of a quarter circle
	side   int // additional points on each straight side, an even number
	// near is the part at each end of a side over which the points are spread; 0 means all of it.
	near float64
}

func (o outline) points() uint32 { return uint32(4 * (o.corner + 1 + o.side)) }

// direction returns the direction away from the shape at a point of a corner.
func (o outline) direction(corner, i int) (x, y float64) {
	sin, cos := math.Sincos((float64(corner) - 1 + float64(i)/float64(o.corner)) * math.Pi / 2)
	return cos, sin
}

// loop appends the outline of a rounded rectangle. Loops that are divided in the same way
// have matching vertices and can be joined by ring.
func (m *Mesh) loop(r geom.Rect, radius float64, o outline, s *shade, alpha float64) uint32 {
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
		for i := 0; i <= o.corner; i++ {
			sin, cos := math.Sincos((float64(c) - 1 + float64(i)/float64(o.corner)) * math.Pi / 2)
			x, y := center[0]+radius*cos, center[1]+radius*sin
			cr, cg, cb, ca := s.at(x, y, alpha)
			m.Vertices = append(m.Vertices, Vertex{float32(x), float32(y), cr, cg, cb, ca, white, white})
		}
		if o.side > 0 {
			m.side(center, corners[(c+1)%4], radius, c, o, s, alpha)
		}
	}
	return first
}

// side appends the points of the straight side between two corners, given by their centers.
func (m *Mesh) side(from, to [2]float64, radius float64, corner int, o outline, s *shade, alpha float64) {
	dx, dy := o.direction(corner, o.corner)
	x0, y0, x1, y1 := from[0]+radius*dx, from[1]+radius*dy, to[0]+radius*dx, to[1]+radius*dy
	half := math.Hypot(x1-x0, y1-y0) / 2
	near := 1.0
	if o.near > 0 && half > 0 {
		near = min(1, o.near/half)
	}
	for i := 1; i <= o.side; i++ {
		k := near * float64(i) / float64(o.side)
		if i > o.side/2 {
			k = 1 - near*float64(o.side+1-i)/float64(o.side)
		}
		x, y := x0+(x1-x0)*k, y0+(y1-y0)*k
		cr, cg, cb, ca := s.at(x, y, alpha)
		m.Vertices = append(m.Vertices, Vertex{float32(x), float32(y), cr, cg, cb, ca, white, white})
	}
}

func (m *Mesh) ring(a, b uint32, o outline) {
	n := o.points()
	for i := range n {
		j := (i + 1) % n
		m.Indices = append(m.Indices, a+i, a+j, b+i, b+i, a+j, b+j)
	}
}

func (m *Mesh) fan(a uint32, o outline) {
	for i := uint32(1); i < o.points()-1; i++ {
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
	o := outline{corner: segments(radius)}
	rim := m.rim()
	outer := m.loop(r.Inset(-rim), radius+rim, o, s, 0)
	inner := m.loop(r.Inset(rim), radius-rim, o, s, 1)
	m.ring(outer, inner, o)
	if g == nil || len(g.Stops) == 2 && g.Stops[0].At == 0 && g.Stops[1].At == 1 {
		// Colors between the vertices are interpolated by the GPU.
		m.fan(inner, o)
		return
	}
	m.slices(inner, o, s)
}

// slices fills a loop in strips between the stops of a gradient, since colors change
// evenly only there.
func (m *Mesh) slices(loop uint32, o outline, s *shade) {
	type point struct{ x, y, t float64 }
	var polygon []point
	for _, v := range m.Vertices[loop : loop+o.points()] {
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
	m.StrokeGradient(r, radius, width, c, nil)
}

// StrokeGradient is like Stroke, but the colors may come from a gradient across r.
func (m *Mesh) StrokeGradient(r geom.Rect, radius, width float64, c backend.Color, g *backend.Gradient) {
	if r.Empty() || width <= 0 {
		return
	}
	if 2*width >= min(r.W, r.H) {
		m.Fill(r, radius, c, g)
		return
	}
	radius = min(radius, r.W/2, r.H/2)
	s := &shade{c, g, r}
	o := outline{corner: segments(radius)}
	if g != nil {
		o.side = 12 // colors change along the sides, too
	}
	rim := m.rim()
	offsets := [4]float64{-rim, rim, width - rim, width + rim}
	alphas := [4]float64{0, 1, 1, 0}
	var prev uint32
	for i, d := range offsets {
		at := m.loop(r.Inset(d), max(0, radius-d), o, s, alphas[i])
		if i > 0 {
			m.ring(prev, at, o)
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
	o := outline{corner: segments(radius + blur)}
	inside := min(blur, r.W/2, r.H/2)
	var prev uint32
	for i := range steps + 1 {
		t := float64(i) / steps
		d := -blur + t*(blur+inside)
		at := m.loop(r.Inset(d), max(0, radius-d), o, s, t*t*(3-2*t))
		if i > 0 {
			m.ring(prev, at, o)
		}
		prev = at
	}
	m.fan(prev, o)
}

// ShadowAround is like Shadow, but leaves out the rounded rectangle h of the element that throws it, so that it does not
// shine through a translucent one.
func (m *Mesh) ShadowAround(r geom.Rect, radius, blur float64, c backend.Color, h geom.Rect, corner float64) {
	if d := h.X - r.X; blur < 1 && d >= 1 && r.Inset(d) == h { // a plain ring
		m.Stroke(r, radius, d, c)
		return
	}
	blur = max(blur, 0.5) // a hard edge, antialiased
	// How far the shadow reaches beyond the element.
	reach := blur + max(h.X-r.X, h.Y-r.Y, r.X+r.W-h.X-h.W, r.Y+r.H-h.Y-h.H)
	if r.Empty() || reach <= 0 {
		return
	}
	radius = min(radius, r.W/2, r.H/2)
	inside := min(blur, r.W/2, r.H/2)
	strength := func(x, y float64) float32 {
		// The distance from the edge of a rounded rectangle, negative inside.
		qx, qy := math.Abs(x-r.X-r.W/2)-r.W/2+radius, math.Abs(y-r.Y-r.H/2)-r.H/2+radius
		d := math.Hypot(max(qx, 0), max(qy, 0)) + min(max(qx, qy), 0) - radius
		t := max(0, min(1, (blur-d)/(blur+inside)))
		return float32(t * t * (3 - 2*t))
	}
	corner = max(0, min(corner, h.W/2, h.H/2))
	s := &shade{color: c, bounds: r}
	o := outline{corner: segments(corner + reach), side: 12, near: reach + blur}
	steps := max(8, min(120, int(math.Ceil(4*reach/blur))))
	rim := m.rim()
	var prev uint32
	for i := range steps + 2 {
		d := -rim
		if i > 0 {
			d = rim + (reach-rim)*float64(i-1)/float64(steps)
		}
		at := m.loop(h.Inset(-d), max(0, corner+d), o, s, 1)
		for j := at; j < at+o.points(); j++ {
			v := &m.Vertices[j]
			var k float32
			if i > 0 {
				k = strength(float64(v.X), float64(v.Y))
			}
			v.R, v.G, v.B, v.A = v.R*k, v.G*k, v.B*k, v.A*k
		}
		if i > 0 {
			m.ring(prev, at, o)
		}
		prev = at
	}
}

// Lens adds a rounded rectangle whose vertices say in U and V from how far away the picture behind it is to be taken, in
// pixels. In the middle, that is 0. In a rim of the given width, light is bent as by the round edge of a thick piece of
// glass: the closer a point is to the edge, the further inside lies what is visible there.
func (m *Mesh) Lens(r geom.Rect, radius, width float64, alpha uint8) {
	first := len(m.Vertices)
	c := backend.Color{R: 255, G: 255, B: 255, A: alpha}
	radius, width = min(radius, r.W/2, r.H/2), min(width, r.W/2, r.H/2)
	if width < 1 {
		m.Fill(r, radius, c, nil)
		for i := first; i < len(m.Vertices); i++ {
			m.Vertices[i].U, m.Vertices[i].V = 0, 0
		}
		return
	}
	const steps = 12
	s := &shade{color: c, bounds: r}
	o := outline{corner: max(8, segments(radius))}
	rim := m.rim()
	var prev uint32
	for i := range steps + 2 {
		d, visible := -rim, 0.0
		if i > 0 {
			k := float64(i-1) / steps
			d, visible = rim+(width-rim)*k*k, 1 // closer together where more happens
		}
		at := m.loop(r.Inset(d), max(0, radius-d), o, s, visible)
		t := 1 - max(0, d)/width
		bend := width * t * t
		for corner := range 4 {
			for j := range o.corner + 1 {
				x, y := o.direction(corner, j)
				v := &m.Vertices[int(at)+corner*(o.corner+1)+j]
				v.U, v.V = float32(-x*bend), float32(-y*bend)
			}
		}
		if i > 0 {
			m.ring(prev, at, o)
		}
		prev = at
	}
	m.fan(prev, o)
}
