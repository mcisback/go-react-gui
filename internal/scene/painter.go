package scene

import (
	"math"

	"github.com/mcisback/go-react-gui/backend"
	"github.com/mcisback/go-react-gui/geom"
	"github.com/mcisback/go-react-gui/internal/layout"
)

// Painter draws the content of a box that has its own Draw function. Its origin is the
// top-left corner of the box, and lengths are in logical units. It is valid only during
// the call.
type Painter struct {
	// Width and Height are the size of the box.
	Width, Height float64
	// Color is the text color at this place.
	Color backend.Color

	p     *painter
	n     *Node
	r     geom.Rect
	in    *inherited
	mesh  *backend.Mesh
	pixel float64 // size of a physical pixel
}

func (p *painter) custom(n *Node, r geom.Rect, in *inherited) {
	// A copy, so that only boxes that draw themselves cost an allocation.
	own := *in
	c := &Painter{Width: r.W, Height: r.H, Color: in.color, p: p, n: n, r: r, in: &own, pixel: 1 / p.canvas.scale}
	if m := in.matrix; m != nil {
		c.pixel /= max(0.1, math.Sqrt(math.Abs(m.A*m.D-m.B*m.C)))
	}
	p.host.guard(func() { n.box.Draw(c) })
	c.flush()
}

func (c *Painter) add(cmd backend.Command) {
	c.flush()
	c.p.canvas.add(cmd)
}

// flush adds the collected triangles to the commands.
func (c *Painter) flush() {
	if c.mesh != nil && len(c.mesh.Indices) > 0 {
		c.p.canvas.add(backend.Command{Kind: backend.KindMesh, Rect: c.r, Mesh: c.mesh, Color: white(c.in.opacity)})
	}
	c.mesh = nil
}

func (c *Painter) place(r geom.Rect) geom.Rect {
	r.X, r.Y = r.X+c.r.X, r.Y+c.r.Y
	return r
}

// Token returns a color of the theme, such as "primary".
func (c *Painter) Token(name string) backend.Color {
	color, _, _ := c.n.ctx.Theme.Token(name)
	return color
}

// Rect fills a rectangle, whose corners can be rounded.
func (c *Painter) Rect(r geom.Rect, radius float64, color backend.Color) {
	if r = c.place(r); color.A > 0 && visible(r, c.in) {
		c.add(backend.Command{Kind: backend.KindFill, Rect: r, Radius: radius, Color: color.Fade(c.in.opacity)})
	}
}

// Border draws a line inside the edge of a rectangle.
func (c *Painter) Border(r geom.Rect, radius, width float64, color backend.Color) {
	if r = c.place(r); color.A > 0 && visible(r, c.in) {
		c.add(backend.Command{Kind: backend.KindStroke, Rect: r, Radius: radius, Width: width, Color: color.Fade(c.in.opacity)})
	}
}

// Image draws a bitmap, stretched to a rectangle.
func (c *Painter) Image(b *Bitmap, r geom.Rect) {
	if r = c.place(r); visible(r, c.in) {
		if t, source := c.p.canvas.texture(b); t != 0 {
			c.add(backend.Command{Kind: backend.KindImage, Rect: r, Texture: t, Source: source, Color: white(c.in.opacity)})
		}
	}
}

// TextOptions describe a text that a Painter draws. Unset fields are taken from the box.
type TextOptions struct {
	Size   float64
	Weight int
	Color  backend.Color
	// Align places the text to the right of the position (AlignStart), centers it there,
	// or places it to the left (AlignEnd).
	Align layout.Align
	// Middle centers the text vertically at the position, instead of putting its top there.
	Middle bool
}

func (c *Painter) font(o *TextOptions) (l layoutOf) {
	f, _ := c.n.font()
	if o.Size > 0 {
		f.Size = o.Size
	}
	if o.Weight > 0 {
		f.Weight = int16(o.Weight)
	}
	return func(s string) *textLayout { return c.p.host.text.Layout(s, f, 0, math.Inf(1), 0) }
}

// MeasureText returns the size of a text on one line.
func (c *Painter) MeasureText(s string, o TextOptions) (w, h float64) {
	l := c.font(&o)(s)
	return l.W, l.H
}

// Text draws a line of text.
func (c *Painter) Text(x, y float64, s string, o TextOptions) {
	color := o.Color
	if !color.IsSet() {
		color = c.Color
	}
	if color = color.Fade(c.in.opacity); color.A == 0 || s == "" {
		return
	}
	l := c.font(&o)(s)
	switch o.Align {
	case layout.AlignCenter:
		x -= l.W / 2
	case layout.AlignEnd:
		x -= l.W
	}
	if o.Middle {
		y -= l.H / 2
	}
	r := c.place(geom.Rect{X: x, Y: y, W: l.W, H: l.LineHeight})
	if !visible(r, c.in) {
		return
	}
	c.flush()
	size := o.Size
	if size == 0 {
		size = c.n.shown.Text.Size
	}
	for i, line := range l.Lines {
		c.p.canvas.text(r, r.Y+float64(i)*l.LineHeight+l.Baseline, line, size, color)
	}
}

// Clip limits what draw draws to a rectangle.
func (c *Painter) Clip(r geom.Rect, draw func()) {
	r = c.place(r)
	if c.in.matrix != nil {
		r = c.in.matrix.Bounds(r)
	}
	outer := c.in.clip
	c.in.clip = outer.Intersect(r)
	if !c.in.clip.Empty() {
		c.add(backend.Command{Kind: backend.KindClip, Rect: c.in.clip})
		draw()
		c.add(backend.Command{Kind: backend.KindClip, Rect: outer})
	}
	c.in.clip = outer
}

func (c *Painter) vertex(x, y float64, color backend.Color) uint32 {
	c.mesh.Vertices = append(c.mesh.Vertices, backend.MeshVertex{X: float32(x + c.r.X), Y: float32(y + c.r.Y), Color: color})
	return uint32(len(c.mesh.Vertices) - 1)
}

func (c *Painter) triangle(a, b, d uint32) { c.mesh.Indices = append(c.mesh.Indices, a, b, d) }

func (c *Painter) begin() {
	if c.mesh == nil {
		c.mesh = &backend.Mesh{}
	}
}

// Line draws a straight line.
func (c *Painter) Line(x0, y0, x1, y1, width float64, color backend.Color) {
	p := Path{}
	p.MoveTo(x0, y0)
	p.LineTo(x1, y1)
	c.Stroke(&p, width, color)
}

// Polyline connects points with lines.
func (c *Painter) Polyline(points []geom.Point, width float64, color backend.Color) {
	c.Stroke(&Path{parts: []part{{points: points}}}, width, color)
}

// Area fills the space between a line of points, from left to right, and the height y. The
// color fades to the second one there.
func (c *Painter) Area(points []geom.Point, y float64, top, bottom backend.Color) {
	if len(points) < 2 {
		return
	}
	c.begin()
	var a, b uint32
	for i, p := range points {
		d, e := c.vertex(p.X, p.Y, top), c.vertex(p.X, y, bottom)
		if i > 0 {
			c.triangle(a, b, d)
			c.triangle(b, d, e)
		}
		a, b = d, e
	}
}

// Stroke draws the outline of a path with round ends.
func (c *Painter) Stroke(path *Path, width float64, color backend.Color) {
	if color.A == 0 || width <= 0 {
		return
	}
	c.begin()
	half := width / 2
	rim := c.pixel / 2
	if half < rim {
		// Thinner than a pixel: keep the width, but let it fade.
		color = color.Fade(half / rim)
		half = rim
	}
	clear := color
	clear.A = 0
	inner, outer := half-rim, half+rim
	for _, s := range path.parts {
		points := s.points
		n := len(points)
		if n == 1 {
			c.disc(points[0], inner, outer, color, clear)
			continue
		}
		// Each point has four vertices across the line.
		var previous, first [4]uint32
		for i, pt := range points {
			var in, out geom.Point // directions
			if i > 0 || s.closed {
				in = direction(points[(i+n-1)%n], pt)
			}
			if i < n-1 || s.closed {
				out = direction(pt, points[(i+1)%n])
			}
			if i == 0 && !s.closed {
				in = out
			}
			if i == n-1 && !s.closed {
				out = in
			}
			if in.X*out.X+in.Y*out.Y < 0 && i > 0 {
				// At a sharp turn, the edges of the two lines would cross. Both end here
				// instead, with a round corner.
				nx, ny := -in.Y, in.X
				row := [4]uint32{
					c.vertex(pt.X+nx*outer, pt.Y+ny*outer, clear), c.vertex(pt.X+nx*inner, pt.Y+ny*inner, color),
					c.vertex(pt.X-nx*inner, pt.Y-ny*inner, color), c.vertex(pt.X-nx*outer, pt.Y-ny*outer, clear),
				}
				c.strip(previous, row)
				c.disc(pt, inner, outer, color, clear)
				nx, ny = -out.Y, out.X
				previous = [4]uint32{
					c.vertex(pt.X+nx*outer, pt.Y+ny*outer, clear), c.vertex(pt.X+nx*inner, pt.Y+ny*inner, color),
					c.vertex(pt.X-nx*inner, pt.Y-ny*inner, color), c.vertex(pt.X-nx*outer, pt.Y-ny*outer, clear),
				}
				continue
			}
			nx, ny := -(in.Y+out.Y)/2, (in.X+out.X)/2
			if l := nx*nx + ny*ny; l > 1e-6 {
				k := min(1/l, 6) // of a mitered corner, but not endless
				nx, ny = nx*k, ny*k
			} else {
				nx, ny = -in.Y, in.X
			}
			row := [4]uint32{
				c.vertex(pt.X+nx*outer, pt.Y+ny*outer, clear), c.vertex(pt.X+nx*inner, pt.Y+ny*inner, color),
				c.vertex(pt.X-nx*inner, pt.Y-ny*inner, color), c.vertex(pt.X-nx*outer, pt.Y-ny*outer, clear),
			}
			if i == 0 {
				first = row
			} else {
				c.strip(previous, row)
			}
			previous = row
		}
		if s.closed {
			c.strip(previous, first)
			continue
		}
		if half > rim {
			c.cap(points[0], direction(points[1], points[0]), inner, outer, color, clear)
			c.cap(points[n-1], direction(points[n-2], points[n-1]), inner, outer, color, clear)
		}
	}
}

func direction(a, b geom.Point) geom.Point {
	x, y := b.X-a.X, b.Y-a.Y
	l := math.Hypot(x, y)
	if l == 0 {
		return geom.Point{X: 1}
	}
	return geom.Point{X: x / l, Y: y / l}
}

func (c *Painter) strip(a, b [4]uint32) {
	for i := range 3 {
		c.triangle(a[i], a[i+1], b[i])
		c.triangle(a[i+1], b[i], b[i+1])
	}
}

// fan draws a part of a disc around p, beginning at an angle.
func (c *Painter) fan(p geom.Point, from, angle, inner, outer float64, color, clear backend.Color) {
	steps := max(4, int(min(angle*math.Sqrt(outer/c.pixel)*0.9, maxSteps)))
	center := c.vertex(p.X, p.Y, color)
	var a, b uint32
	for i := range steps + 1 {
		sin, cos := math.Sincos(from + angle*float64(i)/float64(steps))
		d, e := c.vertex(p.X+cos*inner, p.Y+sin*inner, color), c.vertex(p.X+cos*outer, p.Y+sin*outer, clear)
		if i > 0 {
			c.triangle(center, a, d)
			c.triangle(a, b, d)
			c.triangle(b, d, e)
		}
		a, b = d, e
	}
}

func (c *Painter) cap(p, dir geom.Point, inner, outer float64, color, clear backend.Color) {
	c.fan(p, math.Atan2(dir.Y, dir.X)-math.Pi/2, math.Pi, inner, outer, color, clear)
}

func (c *Painter) disc(p geom.Point, inner, outer float64, color, clear backend.Color) {
	c.fan(p, 0, 2*math.Pi, inner, outer, color, clear)
}

// Circle fills a circle.
func (c *Painter) Circle(x, y, radius float64, color backend.Color) {
	if color.A == 0 || radius <= 0 {
		return
	}
	c.begin()
	clear := color
	clear.A = 0
	c.disc(geom.Point{X: x, Y: y}, max(0, radius-c.pixel/2), radius+c.pixel/2, color, clear)
}

// Fill fills each part of a path. Parts must not cross themselves, and there are no holes.
func (c *Painter) Fill(path *Path, color backend.Color) {
	if color.A == 0 {
		return
	}
	c.begin()
	clear := color
	clear.A = 0
	for _, s := range path.parts {
		points := s.points
		if n := len(points); n > 1 && near(points[0], points[n-1]) {
			points = points[:n-1]
		}
		n := len(points)
		if n < 3 {
			continue
		}
		area := 0.0
		for i, a := range points {
			b := points[(i+1)%n]
			area += a.X*b.Y - b.X*a.Y
		}
		out := c.pixel / 2
		if area < 0 {
			out = -out
		}
		// The edge fades over one pixel, half of it inside.
		ids := make([]uint32, n)
		var first, previous [2]uint32
		for i, p := range points {
			in, next := direction(points[(i+n-1)%n], p), direction(p, points[(i+1)%n])
			nx, ny := (in.Y+next.Y)/2, -(in.X+next.X)/2
			if l := nx*nx + ny*ny; l > 1e-6 {
				k := min(1/l, 4)
				nx, ny = nx*k, ny*k
			}
			ids[i] = c.vertex(p.X-nx*out, p.Y-ny*out, color)
			row := [2]uint32{ids[i], c.vertex(p.X+nx*out, p.Y+ny*out, clear)}
			if i == 0 {
				first = row
			} else {
				c.triangle(previous[0], previous[1], row[0])
				c.triangle(previous[1], row[0], row[1])
			}
			previous = row
		}
		c.triangle(previous[0], previous[1], first[0])
		c.triangle(previous[1], first[0], first[1])
		c.clipEars(points, ids, area)
	}
}

// clipEars divides a polygon into triangles.
func (c *Painter) clipEars(points []geom.Point, ids []uint32, area float64) {
	rest := make([]int, len(points))
	for i := range rest {
		rest[i] = i
	}
	cross := func(a, b, d geom.Point) float64 { return (b.X-a.X)*(d.Y-a.Y) - (b.Y-a.Y)*(d.X-a.X) }
	if area < 0 {
		old := cross
		cross = func(a, b, d geom.Point) float64 { return -old(a, b, d) }
	}
	for len(rest) > 3 {
		found := false
	search:
		for i := range rest {
			n := len(rest)
			ia, ib, id := rest[(i+n-1)%n], rest[i], rest[(i+1)%n]
			a, b, d := points[ia], points[ib], points[id]
			if cross(a, b, d) < 0 {
				continue
			}
			for _, j := range rest {
				if j == ia || j == ib || j == id {
					continue
				}
				if q := points[j]; cross(a, b, q) > 0 && cross(b, d, q) > 0 && cross(d, a, q) > 0 {
					continue search
				}
			}
			c.triangle(ids[ia], ids[ib], ids[id])
			rest = append(rest[:i], rest[i+1:]...)
			found = true
			break
		}
		if !found {
			return // it crosses itself
		}
	}
	c.triangle(ids[rest[0]], ids[rest[1]], ids[rest[2]])
}

// FillIcon is like Icon, but fills the parts of the path.
func (c *Painter) FillIcon(path *Path, x, y, size float64, color backend.Color) {
	c.Fill(path.scaled(size/24, x, y), color)
}

// Icon draws a path made for a square of 24 units with lines of the given width there,
// scaled to a square of the given size.
func (c *Painter) Icon(path *Path, x, y, size, width float64, color backend.Color) {
	c.Stroke(path.scaled(size/24, x, y), width*size/24, color)
}
