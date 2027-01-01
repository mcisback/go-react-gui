package layout

import (
	"math"

	"github.com/mcisback/go-react-gui/geom"
)

// flow returns the children that take up room, which are all but the absolute ones.
func (n *Node) flow() []*Node {
	for i, c := range n.Children {
		if c.Style.Absolute {
			out := append(make([]*Node, 0, len(n.Children)), n.Children[:i]...)
			for _, c := range n.Children[i:] {
				if !c.Style.Absolute {
					out = append(out, c)
				}
			}
			return out
		}
	}
	return n.Children
}

// inLines reports whether children are placed in several lines.
func (n *Node) inLines() bool { return n.Style.Wrap || n.Style.Columns > 0 || n.Style.MinColumn > 0 }

// lines places children from left to right in as many lines as necessary, either in
// columns of equal width or with their own width. It returns the border boxes relative to
// the content box, and the size of the content.
func (n *Node) lines(st *scratch, c Constraint) ([]geom.Rect, geom.Size) {
	kids := n.flow()
	rects := make([]geom.Rect, len(kids))
	gap := n.Style.Gap
	knownW := inf
	if c.ExactW {
		knownW = c.W
	}

	columns := n.Style.Columns
	if min := n.Style.MinColumn; columns <= 0 && min > 0 {
		columns = max(1, len(kids))
		if !math.IsInf(c.W, 1) {
			columns = max(1, int((c.W+gap)/(min+gap)))
		}
	}
	column := 0.0
	if columns > 0 {
		if math.IsInf(c.W, 1) || !c.ExactW {
			for _, ch := range kids {
				cc, _ := n.childConstraint(ch, Constraint{W: c.W, H: inf}, knownW, inf)
				w := ch.measure(st, cc).W + ch.Style.Margin.Horizontal()
				span := float64(max(1, min(ch.Style.Span, columns)))
				column = max(column, (w-gap*(span-1))/span)
			}
			if !math.IsInf(c.W, 1) {
				column = min(column, (c.W-gap*float64(columns-1))/float64(columns))
			}
		} else {
			column = (c.W - gap*float64(columns-1)) / float64(columns)
		}
		column = max(0, column)
	}

	var size geom.Size
	for first := 0; first < len(kids); {
		// Find out what fits into the line, and how wide everything is.
		used, grow, cells, last := 0.0, 0.0, 0, first
		for ; last < len(kids); last++ {
			ch := kids[last]
			var w float64
			if columns > 0 {
				span := max(1, min(ch.Style.Span, columns))
				if cells+span > columns {
					break
				}
				cells += span
				w = column*float64(span) + gap*float64(span-1)
			} else {
				cc, lim := n.childConstraint(ch, Constraint{W: c.W, H: inf}, knownW, inf)
				if b, ok := ch.Style.basis(true).resolve(knownW); ok {
					w = clamp(max(0, b), lim.minW, lim.maxW)
				} else {
					w = clamp(ch.measure(st, cc).W, lim.minW, lim.maxW)
				}
				w += ch.Style.Margin.Horizontal()
				if last > first && used+gap+w > c.W+0.01 {
					break
				}
				grow += ch.Style.grow(true)
			}
			if last > first {
				used += gap
			}
			rects[last] = geom.Rect{X: used, Y: size.H, W: w}
			used += w
		}
		if free := c.W - used; columns <= 0 && grow > 0 && free > 0 && c.ExactW {
			shift := 0.0
			for i := first; i < last; i++ {
				extra := free * kids[i].Style.grow(true) / grow
				rects[i].X += shift
				rects[i].W += extra
				shift += extra
			}
			used = c.W
		}
		// The highest one determines the height of the line.
		height := 0.0
		for i := first; i < last; i++ {
			m := kids[i].Style.Margin
			cc, lim := n.childConstraint(kids[i], Constraint{W: rects[i].W, H: inf, ExactW: true}, rects[i].W, inf)
			cc.W, cc.ExactW = max(0, rects[i].W-m.Horizontal()), true
			rects[i].H = clamp(kids[i].measure(st, cc).H, lim.minH, lim.maxH) + m.Vertical()
			height = max(height, rects[i].H)
		}
		start, between := 0.0, 0.0
		if columns <= 0 && c.ExactW {
			start, between = n.justify(c.W-used, last-first)
		}
		for i := first; i < last; i++ {
			r, m := &rects[i], kids[i].Style.Margin
			r.X += start + between*float64(i-first)
			switch n.alignOf(kids[i]) {
			case AlignStretch:
				if _, fixed := kids[i].Style.Height.resolve(inf); !fixed && kids[i].Style.Aspect == 0 {
					r.H = height
				}
			case AlignCenter:
				r.Y += (height - r.H) / 2
			case AlignEnd:
				r.Y += height - r.H
			}
			r.X, r.Y = r.X+m.Left, r.Y+m.Top
			r.W, r.H = max(0, r.W-m.Horizontal()), max(0, r.H-m.Vertical())
		}
		size.W = max(size.W, used)
		size.H += height
		if first = last; first < len(kids) {
			size.H += gap
		}
	}
	return rects, size
}

// stacked measures children that lie on top of each other.
func (n *Node) stacked(st *scratch, c Constraint) (s geom.Size) {
	for _, ch := range n.flow() {
		b := n.within(st, ch, c)
		s.W, s.H = max(s.W, b.W+ch.Style.Margin.Horizontal()), max(s.H, b.H+ch.Style.Margin.Vertical())
	}
	return s
}

// within returns the size of a child that has the whole content box to itself.
func (n *Node) within(st *scratch, ch *Node, c Constraint) geom.Size {
	s := &ch.Style
	knownW, knownH := inf, inf
	if c.ExactW {
		knownW = c.W
	}
	if c.ExactH {
		knownH = c.H
	}
	cc, lim := n.childConstraint(ch, c, knownW, knownH)
	if !cc.ExactH && c.ExactH && n.alignOf(ch) == AlignStretch && s.Aspect == 0 && n.Style.Justify == JustifyStart {
		cc.H, cc.ExactH = clamp(c.H-s.Margin.Vertical(), lim.minH, lim.maxH), true
	}
	size := ch.measure(st, cc)
	return geom.Size{W: clamp(size.W, lim.minW, lim.maxW), H: clamp(size.H, lim.minH, lim.maxH)}
}

// put sets the place of a child and arranges it if necessary.
func (n *Node) put(st *scratch, ch *Node, r geom.Rect) {
	old := ch.Rect
	ch.Rect = r
	if !ch.clean || old.W != r.W || old.H != r.H {
		ch.arrange(st, r.W, r.H)
	}
}

// arrangeAbsolute places a child relative to the inner edge of the border.
func (n *Node) arrangeAbsolute(st *scratch, ch *Node, w, h float64) {
	s, b := &ch.Style, n.Style.Border
	w, h = max(0, w-2*b), max(0, h-2*b)
	top, hasTop := s.Top.resolve(h)
	right, hasRight := s.Right.resolve(w)
	bottom, hasBottom := s.Bottom.resolve(h)
	left, hasLeft := s.Left.resolve(w)
	minW, maxW := limits(s.MinWidth, s.MaxWidth, w)
	minH, maxH := limits(s.MinHeight, s.MaxHeight, h)

	cc := Constraint{W: clamp(w-left-right-s.Margin.Horizontal(), minW, maxW), H: inf}
	if v, ok := s.Width.resolve(w); ok {
		cc.W, cc.ExactW = clamp(v, minW, maxW), true
	} else if hasLeft && hasRight {
		cc.ExactW = true
	}
	if v, ok := s.Height.resolve(h); ok {
		cc.H, cc.ExactH = clamp(v, minH, maxH), true
	} else if hasTop && hasBottom {
		cc.H, cc.ExactH = clamp(h-top-bottom-s.Margin.Vertical(), minH, maxH), true
	}
	size := ch.measure(st, cc)
	size.W, size.H = clamp(size.W, minW, maxW), clamp(size.H, minH, maxH)

	r := geom.Rect{X: b + left + s.Margin.Left, Y: b + top + s.Margin.Top, W: size.W, H: size.H}
	if !hasLeft && hasRight {
		r.X = b + w - right - s.Margin.Right - size.W
	}
	if !hasTop && hasBottom {
		r.Y = b + h - bottom - s.Margin.Bottom - size.H
	}
	n.put(st, ch, r)
}
