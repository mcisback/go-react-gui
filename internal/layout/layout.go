// Package layout is a flexbox-inspired layout engine. It knows nothing about
// components, windows or painting, and can be tested on its own.
//
// Layout happens in two steps. Measuring asks a node how large it wants to be
// under a constraint and has no visible effect. Arranging hands a node its
// final size, from which it derives the position and size of its children.
// Both steps are cached per node; MarkDirty drops the caches that a change
// affects.
package layout

import (
	"math"
	"slices"

	"github.com/mcisback/go-react-gui/geom"
)

// Direction is the main axis of a container.
type Direction uint8

const (
	Column Direction = iota
	Row
	Stack // on top of each other, the last child in front
)

// Align positions children on the cross axis.
type Align uint8

const (
	// AlignAuto defers to the parent's alignment; on a container it means
	// AlignStretch.
	AlignAuto Align = iota
	AlignStretch
	AlignStart
	AlignCenter
	AlignEnd
)

// Justify distributes free space on the main axis.
type Justify uint8

const (
	JustifyStart Justify = iota
	JustifyCenter
	JustifyEnd
	JustifySpaceBetween
	JustifySpaceAround
	JustifySpaceEvenly
)

type unit uint8

const (
	unitAuto unit = iota
	unitPx
	unitPercent
)

// Dimension is a length: automatic (the zero value), fixed, or relative to the
// parent's content box.
type Dimension struct {
	value float64
	unit  unit
}

// Px returns a fixed length in logical units.
func Px(v float64) Dimension { return Dimension{v, unitPx} }

// Percent returns a length relative to the parent's content box. If the
// parent's own length is not known, the dimension behaves as automatic.
func Percent(v float64) Dimension { return Dimension{v, unitPercent} }

// MixDimensions returns the dimension between a and b if they have the same unit.
func MixDimensions(a, b Dimension, t float64) (Dimension, bool) {
	if a.unit != b.unit || a.unit == unitAuto {
		return Dimension{}, false
	}
	return Dimension{a.value + (b.value-a.value)*t, a.unit}, true
}

// resolve returns the length in logical units. parent is infinite if unknown.
func (d Dimension) resolve(parent float64) (float64, bool) {
	switch d.unit {
	case unitPx:
		return d.value, true
	case unitPercent:
		if !math.IsInf(parent, 1) {
			return parent * d.value / 100, true
		}
	}
	return 0, false
}

// Style is the layout input of a node. Sizes include padding and border but
// not margin.
type Style struct {
	Direction Direction
	Justify   Justify
	Align     Align // cross-axis alignment of the children
	AlignSelf Align // overrides the parent's Align
	Gap       float64
	Padding   geom.Edges
	Margin    geom.Edges
	Border    float64
	// Fit keeps the width of the content in a Column that stretches its children. In a Row, it
	// changes nothing.
	Fit   bool
	Sides geom.Edges // borders of single sides, in addition

	Width, Height       Dimension
	MinWidth, MinHeight Dimension
	MaxWidth, MaxHeight Dimension

	Basis  Dimension // main-axis size before growing and shrinking
	Grow   float64
	Shrink float64
	// Set tells which of the values above were given for this element itself. Its Width or Height
	// has priority over a Basis and Grow that come from a stylesheet for all elements of the kind.
	Set struct{ Width, Height, Basis, Grow bool }

	// Wrap starts another line when a Row is full. Columns arranges the children in a
	// grid with columns of equal width instead, and MinColumn in as many of them as fit
	// with at least that width. A child can cover several columns with Span.
	Wrap      bool
	Columns   int
	MinColumn float64
	Span      int

	Aspect float64 // width divided by height, used if only the width is known

	// Absolute children take up no room. They are placed relative to the inner edge
	// of the border of their parent.
	Absolute                 bool
	Top, Right, Bottom, Left Dimension

	// ScrollX offers the children unlimited width.
	ScrollX bool
}

// Constraint is the space offered to a node. A length is either exact, an upper
// bound, or unbounded (infinite).
type Constraint struct {
	W, H           float64
	ExactW, ExactH bool
}

// MeasureFunc returns the content size of a leaf node, such as text, for the
// given content-box constraint.
type MeasureFunc func(Constraint) geom.Size

type measurement struct {
	in  Constraint
	out geom.Size
}

// Node is one retained node of the layout tree.
type Node struct {
	Style    Style
	Measure  MeasureFunc // leaves only
	Children []*Node

	// Rect is the result: the border box relative to the parent's border box.
	Rect geom.Rect

	parent *Node
	clean  bool

	cache    [4]measurement
	cacheLen int
	cacheAt  int
}

// SetChildren replaces the children and invalidates the node.
func (n *Node) SetChildren(children []*Node) {
	for _, c := range n.Children {
		if c.parent == n {
			c.parent = nil
		}
	}
	n.Children = children
	for _, c := range children {
		c.parent = n
	}
	n.MarkDirty()
}

// MarkDirty invalidates the node and all of its ancestors.
func (n *Node) MarkDirty() {
	n.clean, n.cacheLen, n.cacheAt = false, 0, 0
	// A dirty node's ancestors are dirty already, except when a dirty subtree
	// was just attached, which SetChildren handles by marking the new parent.
	for p := n.parent; p != nil && p.clean; p = p.parent {
		p.clean, p.cacheLen, p.cacheAt = false, 0, 0
	}
}

// Dirty reports whether the node needs to be laid out again.
func (n *Node) Dirty() bool { return !n.clean }

// Compute lays out the tree rooted at n in an area of the given size.
func Compute(n *Node, w, h float64) {
	n.Rect = geom.Rect{W: w, H: h}
	n.arrange(&scratch{}, w, h)
}

// scratch is a stack of working memory for the containers being flexed.
type scratch struct{ items []item }

// push returns n zeroed items. They stay valid even if the stack is moved by a
// nested push, because only the returned slice refers to them.
func (s *scratch) push(n int) []item {
	base := len(s.items)
	s.items = slices.Grow(s.items, n)[:base+n]
	items := s.items[base : base+n : base+n]
	clear(items)
	return items
}

func (s *scratch) pop(n int) { s.items = s.items[:len(s.items)-n] }

// Natural returns the size that n takes if its content may use up to maxW.
func Natural(n *Node, maxW float64) geom.Size {
	return n.measure(&scratch{}, Constraint{W: maxW, H: inf})
}

var inf = math.Inf(1)

// inset is the space taken by padding and border on both sides of each axis.
func (n *Node) inset() geom.Size {
	b := 2 * n.Style.Border
	s := &n.Style
	return geom.Size{W: s.Padding.Horizontal() + s.Sides.Horizontal() + b, H: s.Padding.Vertical() + s.Sides.Vertical() + b}
}

func (n *Node) measure(st *scratch, c Constraint) geom.Size {
	if c.ExactW && c.ExactH {
		return geom.Size{W: c.W, H: c.H}
	}
	for i := range n.cacheLen {
		if n.cache[i].in == c {
			return n.cache[i].out
		}
	}
	in := n.inset()
	inner := c
	inner.W, inner.H = max(0, c.W-in.W), max(0, c.H-in.H)
	if n.Style.Aspect > 0 && c.ExactW && !c.ExactH {
		return geom.Size{W: c.W, H: c.W / n.Style.Aspect}
	}

	var s geom.Size
	switch {
	case n.Measure != nil:
		s = n.Measure(inner)
	case len(n.Children) > 0:
		s = n.contentSize(st, inner)
	}
	s.W = max(0, s.W+in.W) // padding can be negative
	s.H = max(0, s.H+in.H)
	if c.ExactW {
		s.W = c.W
	} else {
		s.W = min(s.W, max(c.W, in.W))
	}
	if c.ExactH {
		s.H = c.H
	}

	n.cache[n.cacheAt] = measurement{c, s}
	n.cacheAt = (n.cacheAt + 1) % len(n.cache)
	n.cacheLen = min(n.cacheLen+1, len(n.cache))
	return s
}

func (n *Node) contentSize(st *scratch, c Constraint) geom.Size {
	if n.Style.Direction == Stack {
		return n.stacked(st, c)
	}
	if n.inLines() {
		_, size := n.lines(st, c)
		return size
	}
	items := n.flex(st, c)
	defer st.pop(len(items))
	row := n.Style.Direction == Row
	main, cross := n.gaps(len(items)), 0.0
	for i := range items {
		main += items[i].main + items[i].marginMain
		cross = max(cross, items[i].cross+items[i].marginCross)
	}
	return axes(row, main, cross)
}

// sized reports whether the element itself has a size along the direction of its parent.
func (s *Style) sized(row bool) bool { return row && s.Set.Width || !row && s.Set.Height }

func (s *Style) basis(row bool) Dimension {
	if s.sized(row) && !s.Set.Basis {
		return Dimension{}
	}
	return s.Basis
}

func (s *Style) grow(row bool) float64 {
	if s.sized(row) && !s.Set.Grow {
		return 0
	}
	return s.Grow
}

func (n *Node) gaps(count int) float64 { return n.Style.Gap * float64(max(0, count-1)) }

// axes builds a Size from main- and cross-axis lengths.
func axes(row bool, main, cross float64) geom.Size {
	if row {
		return geom.Size{W: main, H: cross}
	}
	return geom.Size{W: cross, H: main}
}

// split returns the main- and cross-axis lengths of a Size.
func split(row bool, s geom.Size) (main, cross float64) {
	if row {
		return s.W, s.H
	}
	return s.H, s.W
}

// item is the working state of one child while its container is flexed.
type item struct {
	main, cross             float64
	basis                   float64
	minMain, maxMain        float64
	marginMain, marginCross float64
	frozen                  bool
}

func limits(lo, hi Dimension, parent float64) (float64, float64) {
	l, _ := lo.resolve(parent)
	h, ok := hi.resolve(parent)
	if !ok {
		h = inf
	}
	l = max(0, l)
	return l, max(l, h) // as in CSS, the minimum wins
}

func clamp(v, lo, hi float64) float64 { return max(lo, min(v, hi)) }

// flex computes the size of every child in a content box described by c. The
// caller has to pop the result off the stack.
func (n *Node) flex(st *scratch, c Constraint) []item {
	kids := n.flow()
	items := st.push(len(kids))
	row := n.Style.Direction == Row
	// Percentages resolve only against known lengths.
	knownW, knownH := inf, inf
	if c.ExactW {
		knownW = c.W
	}
	if c.ExactH {
		knownH = c.H
	}
	total := n.gaps(len(kids))

	for i, ch := range kids {
		it := &items[i]
		cc, lim := n.childConstraint(ch, c, knownW, knownH)
		if row {
			it.marginMain, it.marginCross = ch.Style.Margin.Horizontal(), ch.Style.Margin.Vertical()
			it.minMain, it.maxMain = lim.minW, lim.maxW
		} else {
			it.marginMain, it.marginCross = ch.Style.Margin.Vertical(), ch.Style.Margin.Horizontal()
			it.minMain, it.maxMain = lim.minH, lim.maxH
		}
		knownMain, _ := split(row, geom.Size{W: knownW, H: knownH})
		if b, ok := ch.Style.basis(row).resolve(knownMain); ok {
			it.basis = max(0, b)
		} else {
			it.basis, _ = split(row, ch.measure(st, cc))
		}
		if !row && ch.Measure != nil && ch.Style.MinHeight == (Dimension{}) {
			// Shrinking narrows text, which then wraps, but never cuts lines off.
			it.minMain = min(it.basis, it.maxMain)
		}
		it.main = clamp(it.basis, it.minMain, it.maxMain)
		total += it.main + it.marginMain
	}

	avail, exact := c.H, c.ExactH
	if row {
		avail, exact = c.W, c.ExactW
	}
	if (exact && total < avail) || total > avail {
		n.distribute(kids, items, avail)
	}

	// With the main size settled, find the cross size.
	for i, ch := range kids {
		it := &items[i]
		cc, lim := n.childConstraint(ch, c, knownW, knownH)
		if row {
			cc.W, cc.ExactW = it.main, true
			it.cross = clamp(ch.measure(st, cc).H, lim.minH, lim.maxH)
		} else {
			cc.H, cc.ExactH = it.main, true
			it.cross = clamp(ch.measure(st, cc).W, lim.minW, lim.maxW)
		}
	}
	return items
}

type childLimits struct{ minW, maxW, minH, maxH float64 }

// childConstraint derives what a container with content constraint c offers to
// one child. Width is offered as an upper bound so that text wraps; height is
// left unbounded so that content is never squeezed implicitly.
func (n *Node) childConstraint(ch *Node, c Constraint, knownW, knownH float64) (Constraint, childLimits) {
	s := &ch.Style
	var l childLimits
	l.minW, l.maxW = limits(s.MinWidth, s.MaxWidth, knownW)
	l.minH, l.maxH = limits(s.MinHeight, s.MaxHeight, knownH)
	row := n.Style.Direction == Row
	stretch := n.alignOf(ch) == AlignStretch

	cc := Constraint{W: clamp(c.W-s.Margin.Horizontal(), l.minW, l.maxW), H: inf}
	if n.Style.ScrollX {
		cc.W, stretch = l.maxW, false
	}
	if w, ok := s.Width.resolve(knownW); ok {
		cc.W, cc.ExactW = clamp(w, l.minW, l.maxW), true
	} else if !row && stretch && c.ExactW {
		cc.ExactW = true
	}
	if h, ok := s.Height.resolve(knownH); ok {
		cc.H, cc.ExactH = clamp(h, l.minH, l.maxH), true
	} else if row && stretch && c.ExactH && s.Aspect == 0 {
		cc.H, cc.ExactH = clamp(c.H-s.Margin.Vertical(), l.minH, l.maxH), true
	}
	return cc, l
}

// distribute grows or shrinks items to fill avail, honoring minimum and maximum
// sizes. Items that hit a limit are frozen and the rest is redistributed.
func (n *Node) distribute(kids []*Node, items []item, avail float64) {
	row := n.Style.Direction == Row
	used := n.gaps(len(items))
	for i := range items {
		used += items[i].main + items[i].marginMain
	}
	grow := used < avail
	weight := func(i int) float64 {
		if grow {
			return kids[i].Style.grow(row)
		}
		return kids[i].Style.Shrink * items[i].basis
	}
	for i := range items {
		it := &items[i]
		// An item whose limit already pushed it the opposite way is done.
		it.frozen = weight(i) <= 0 || (grow && it.basis > it.main) || (!grow && it.basis < it.main)
	}

	for range items {
		free, weights, factors := avail-n.gaps(len(items)), 0.0, 0.0
		for i := range items {
			it := &items[i]
			free -= it.marginMain
			if it.frozen {
				free -= it.main
				continue
			}
			free -= it.basis
			weights += weight(i)
			if grow {
				factors += kids[i].Style.grow(row)
			} else {
				factors += kids[i].Style.Shrink
			}
		}
		if weights == 0 {
			return
		}
		// Factors that sum to less than one take only that share of the space.
		free *= min(1, factors)

		violation := 0.0
		for i := range items {
			it := &items[i]
			if it.frozen {
				continue
			}
			want := it.basis + free*weight(i)/weights
			it.main = clamp(want, max(0, it.minMain), it.maxMain)
			violation += it.main - want
		}
		// Freeze the items on the violated side, or all if limits balance out.
		again := false
		for i := range items {
			it := &items[i]
			if it.frozen {
				continue
			}
			want := it.basis + free*weight(i)/weights
			switch {
			case math.Abs(violation) < 1e-9,
				violation > 0 && it.main > want,
				violation < 0 && it.main < want:
				it.frozen = true
			default:
				again = true
			}
		}
		if !again {
			return
		}
	}
}

func (n *Node) alignOf(ch *Node) Align {
	a := ch.Style.AlignSelf
	if a == AlignAuto {
		a = n.Style.Align
	}
	if a == AlignAuto {
		a = AlignStretch
	}
	if a == AlignStretch && ch.Style.Fit && n.Style.Direction != Row {
		a = AlignStart
	}
	return a
}

// arrange positions the children for the final border-box size of n.
func (n *Node) arrange(st *scratch, w, h float64) {
	n.clean = true
	if len(n.Children) == 0 {
		return
	}
	in := n.inset()
	inner := Constraint{W: max(0, w-in.W), H: max(0, h-in.H), ExactW: true, ExactH: true}
	for _, ch := range n.Children {
		if ch.Style.Absolute {
			n.arrangeAbsolute(st, ch, w, h)
		}
	}
	originX := n.Style.Padding.Left + n.Style.Border + n.Style.Sides.Left
	originY := n.Style.Padding.Top + n.Style.Border + n.Style.Sides.Top
	if n.Style.Direction == Stack {
		for _, ch := range n.flow() {
			m := ch.Style.Margin
			size := n.within(st, ch, inner)
			r := geom.Rect{X: m.Left, Y: m.Top, W: size.W, H: size.H}
			freeW, freeH := inner.W-m.Horizontal()-size.W, inner.H-m.Vertical()-size.H
			switch n.alignOf(ch) {
			case AlignCenter:
				r.X += freeW / 2
			case AlignEnd:
				r.X += freeW
			}
			switch n.Style.Justify {
			case JustifyCenter:
				r.Y += freeH / 2
			case JustifyEnd:
				r.Y += freeH
			}
			r.X, r.Y = r.X+originX, r.Y+originY
			n.put(st, ch, r)
		}
		return
	}
	if n.inLines() {
		rects, _ := n.lines(st, inner)
		for i, ch := range n.flow() {
			rects[i].X, rects[i].Y = rects[i].X+originX, rects[i].Y+originY
			n.put(st, ch, rects[i])
		}
		return
	}
	items := n.flex(st, inner)
	defer st.pop(len(items))

	row := n.Style.Direction == Row
	availMain, availCross := split(row, geom.Size{W: inner.W, H: inner.H})
	free := availMain - n.gaps(len(items))
	for i := range items {
		free -= items[i].main + items[i].marginMain
	}
	pos, between := n.justify(free, len(items))

	for i, ch := range n.flow() {
		it := &items[i]
		off := 0.0
		switch n.alignOf(ch) {
		case AlignCenter:
			off = (availCross - it.cross - it.marginCross) / 2
		case AlignEnd:
			off = availCross - it.cross - it.marginCross
		}
		size := axes(row, it.main, it.cross)
		at := axes(row, pos, off)
		n.put(st, ch, geom.Rect{
			X: originX + at.W + ch.Style.Margin.Left,
			Y: originY + at.H + ch.Style.Margin.Top,
			W: size.W, H: size.H,
		})
		pos += it.main + it.marginMain + n.Style.Gap + between
	}
}

// justify returns the main-axis offset of the first item and the extra space
// between items. Overflowing content is never pushed apart.
func (n *Node) justify(free float64, count int) (start, between float64) {
	c := float64(count)
	switch n.Style.Justify {
	case JustifyCenter:
		return free / 2, 0
	case JustifyEnd:
		return free, 0
	}
	if free <= 0 {
		return 0, 0
	}
	switch n.Style.Justify {
	case JustifySpaceBetween:
		if count > 1 {
			return 0, free / (c - 1)
		}
	case JustifySpaceAround:
		return free / c / 2, free / c
	case JustifySpaceEvenly:
		return free / (c + 1), free / (c + 1)
	}
	return 0, 0
}
