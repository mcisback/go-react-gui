package scene

import (
	"fmt"
	"math"
	"strconv"

	"github.com/mcisback/go-react-gui/geom"
)

// maxSteps limits the number of lines that form an arc. A circle with a radius of 20,000 pixels needs fewer, but extreme
// scales and sizes would ask for so many that the memory ends.
const maxSteps = 2048

// Path is a shape of lines and curves. The zero Path is empty.
type Path struct {
	parts []part
}

type part struct {
	points []geom.Point
	closed bool
}

func (p *Path) last() *part {
	if len(p.parts) == 0 {
		p.parts = append(p.parts, part{points: []geom.Point{{}}})
	}
	return &p.parts[len(p.parts)-1]
}

func (p *Path) end() geom.Point {
	l := p.last()
	return l.points[len(l.points)-1]
}

// MoveTo begins another part of the path.
func (p *Path) MoveTo(x, y float64) {
	p.parts = append(p.parts, part{points: []geom.Point{{X: x, Y: y}}})
}

// LineTo adds a straight line.
func (p *Path) LineTo(x, y float64) {
	if l := p.last(); l.closed {
		start := l.points[0]
		p.MoveTo(start.X, start.Y)
	}
	l := p.last()
	if e := l.points[len(l.points)-1]; e.X != x || e.Y != y {
		l.points = append(l.points, geom.Point{X: x, Y: y})
	}
}

// curveSteps is how many lines stand in for a curve.
const curveSteps = 12

// QuadTo adds a quadratic curve with one control point.
func (p *Path) QuadTo(cx, cy, x, y float64) {
	a := p.end()
	p.CubeTo(a.X+(cx-a.X)*2/3, a.Y+(cy-a.Y)*2/3, x+(cx-x)*2/3, y+(cy-y)*2/3, x, y)
}

// CubeTo adds a cubic curve with two control points.
func (p *Path) CubeTo(cx, cy, dx, dy, x, y float64) {
	a := p.end()
	for i := 1; i <= curveSteps; i++ {
		t := float64(i) / curveSteps
		u := 1 - t
		k0, k1, k2, k3 := u*u*u, 3*u*u*t, 3*u*t*t, t*t*t
		p.LineTo(k0*a.X+k1*cx+k2*dx+k3*x, k0*a.Y+k1*cy+k2*dy+k3*y)
	}
}

// Arc adds a part of a circle. Angles are in degrees, clockwise from the right. It is
// connected with what came before by a line.
func (p *Path) Arc(cx, cy, radius, from, to float64) { p.ellipse(cx, cy, radius, radius, 0, from, to) }

func (p *Path) ellipse(cx, cy, rx, ry, turned, from, to float64) {
	steps := max(2, int(min(math.Ceil(math.Abs(to-from)/360*max(24, math.Sqrt(max(rx, ry))*14)), maxSteps)))
	sin, cos := math.Sincos(turned * math.Pi / 180)
	for i := range steps + 1 {
		s, c := math.Sincos((from + (to-from)*float64(i)/float64(steps)) * math.Pi / 180)
		x, y := rx*c, ry*s
		x, y = cx+x*cos-y*sin, cy+x*sin+y*cos
		if i == 0 && len(p.parts) == 0 {
			p.MoveTo(x, y)
		} else {
			p.LineTo(x, y)
		}
	}
}

// Circle adds a closed circle.
func (p *Path) Circle(cx, cy, radius float64) {
	p.MoveTo(cx+radius, cy)
	p.Arc(cx, cy, radius, 0, 360)
	p.Close()
}

// Close connects the end of the current part with its start.
func (p *Path) Close() {
	l := p.last()
	if n := len(l.points); n > 1 && near(l.points[0], l.points[n-1]) {
		l.points = l.points[:n-1]
	}
	l.closed = true
}

func near(a, b geom.Point) bool { return math.Abs(a.X-b.X) < 1e-6 && math.Abs(a.Y-b.Y) < 1e-6 }

// scaled returns the path enlarged and moved.
func (p *Path) scaled(k, x, y float64) *Path {
	out := &Path{parts: make([]part, len(p.parts))}
	for i, s := range p.parts {
		q := part{points: make([]geom.Point, len(s.points)), closed: s.closed}
		for j, pt := range s.points {
			q.points[j] = geom.Point{X: pt.X*k + x, Y: pt.Y*k + y}
		}
		out.parts[i] = q
	}
	return out
}

// ParsePath reads a path in the notation of SVG, such as "M4 12h16M12 4v16".
func ParsePath(d string) (*Path, error) {
	p := &Path{}
	i := 0
	skip := func() {
		for i < len(d) && (d[i] == ' ' || d[i] == ',' || d[i] == '\n' || d[i] == '\t' || d[i] == '\r') {
			i++
		}
	}
	more := func() bool {
		skip()
		return i < len(d) && (d[i] == '-' || d[i] == '+' || d[i] == '.' || d[i] >= '0' && d[i] <= '9')
	}
	var fault error
	number := func() float64 {
		skip()
		start := i
		dot, digits := false, false
		for ; i < len(d); i++ {
			c := d[i]
			switch {
			case c >= '0' && c <= '9':
				digits = true
				continue
			case c == '.' && !dot:
				dot = true
				continue
			case (c == '-' || c == '+') && i == start:
				continue
			case (c == 'e' || c == 'E') && digits && i+1 < len(d):
				i++ // and its sign or first digit
				continue
			}
			break
		}
		v, err := strconv.ParseFloat(d[start:i], 64)
		if err != nil && fault == nil {
			fault = fmt.Errorf("path %q: a number is missing at position %d", d, start+1)
		}
		return v
	}
	flag := func() bool {
		skip()
		if i < len(d) && (d[i] == '0' || d[i] == '1') {
			i++
			return d[i-1] == '1'
		}
		if fault == nil {
			fault = fmt.Errorf("path %q: 0 or 1 is missing at position %d", d, i+1)
		}
		return false
	}

	var control geom.Point // of the previous curve, for S and T
	previous := byte(0)
	for skip(); i < len(d) && fault == nil; skip() {
		op := d[i]
		i++
		relative := op >= 'a'
		kind := op &^ 0x20
		if len(p.parts) == 0 && kind != 'M' {
			return nil, fmt.Errorf("path %q must begin with M", d)
		}
		if kind == 'Z' {
			p.Close()
			previous = kind
			continue
		}
		for first := true; first || more(); first = false {
			at := geom.Point{}
			if len(p.parts) > 0 {
				if at = p.end(); p.last().closed {
					at = p.last().points[0]
				}
			}
			base := geom.Point{}
			if relative {
				base = at
			}
			point := func() geom.Point {
				x := number()
				return geom.Point{X: base.X + x, Y: base.Y + number()}
			}
			switch kind {
			case 'M':
				if q := point(); first {
					p.MoveTo(q.X, q.Y)
				} else {
					p.LineTo(q.X, q.Y)
				}
			case 'L':
				q := point()
				p.LineTo(q.X, q.Y)
			case 'H':
				p.LineTo(base.X+number(), at.Y)
			case 'V':
				p.LineTo(at.X, base.Y+number())
			case 'C', 'S':
				a := at
				if kind == 'C' {
					a = point()
				} else if previous == 'C' || previous == 'S' {
					a = geom.Point{X: 2*at.X - control.X, Y: 2*at.Y - control.Y}
				}
				b := point()
				q := point()
				p.CubeTo(a.X, a.Y, b.X, b.Y, q.X, q.Y)
				control = b
			case 'Q', 'T':
				a := at
				if kind == 'Q' {
					a = point()
				} else if previous == 'Q' || previous == 'T' {
					a = geom.Point{X: 2*at.X - control.X, Y: 2*at.Y - control.Y}
				}
				q := point()
				p.QuadTo(a.X, a.Y, q.X, q.Y)
				control = a
			case 'A':
				rx, ry, turned := math.Abs(number()), math.Abs(number()), number()
				large, sweep := flag(), flag()
				p.svgArc(at, rx, ry, turned, large, sweep, point())
			default:
				return nil, fmt.Errorf("path %q: unknown command %q", d, string(op))
			}
			previous = kind
			if fault != nil {
				break
			}
		}
	}
	return p, fault
}

// svgArc converts the arc of SVG, which is given by its ends, as described in the
// appendix of the specification.
func (p *Path) svgArc(a geom.Point, rx, ry, turned float64, large, sweep bool, b geom.Point) {
	if rx == 0 || ry == 0 || near(a, b) {
		p.LineTo(b.X, b.Y)
		return
	}
	sin, cos := math.Sincos(turned * math.Pi / 180)
	dx, dy := (a.X-b.X)/2, (a.Y-b.Y)/2
	x, y := cos*dx+sin*dy, -sin*dx+cos*dy
	if l := x*x/(rx*rx) + y*y/(ry*ry); l > 1 {
		rx, ry = rx*math.Sqrt(l), ry*math.Sqrt(l)
	}
	k := math.Sqrt(max(0, (rx*rx*ry*ry-rx*rx*y*y-ry*ry*x*x)/(rx*rx*y*y+ry*ry*x*x)))
	if large == sweep {
		k = -k
	}
	cx1, cy1 := k*rx*y/ry, -k*ry*x/rx
	cx, cy := cos*cx1-sin*cy1+(a.X+b.X)/2, sin*cx1+cos*cy1+(a.Y+b.Y)/2
	from := math.Atan2((y-cy1)/ry, (x-cx1)/rx) * 180 / math.Pi
	to := math.Atan2((-y-cy1)/ry, (-x-cx1)/rx) * 180 / math.Pi
	if sweep && to < from {
		to += 360
	} else if !sweep && to > from {
		to -= 360
	}
	p.ellipse(cx, cy, rx, ry, turned, from, to)
}
