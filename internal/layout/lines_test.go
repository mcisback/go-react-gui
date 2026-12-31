package layout

import (
	"testing"

	"github.com/mcisback/go-react-gui/geom"
)

func sized(w, h float64, change ...func(*Style)) *Node {
	n := &Node{Measure: func(Constraint) geom.Size { return geom.Size{W: w, H: h} }}
	for _, f := range change {
		f(&n.Style)
	}
	return n
}

func checkAll(t *testing.T, name string, s Style, w, h float64, kids []*Node, want ...geom.Rect) {
	t.Helper()
	n := &Node{Style: s}
	n.SetChildren(kids)
	Compute(n, w, h)
	for i, k := range kids {
		if k.Rect != want[i] {
			t.Errorf("%s: child %d is at %v, want %v", name, i, k.Rect, want[i])
		}
	}
}

func TestLines(t *testing.T) {
	grow := func(s *Style) { s.Grow = 1 }
	start := func(s *Style) { s.AlignSelf = AlignStart }
	checkAll(t, "wrap", Style{Direction: Row, Wrap: true, Gap: 10, Padding: geom.Edges{Left: 5, Top: 5}}, 105, 200,
		[]*Node{sized(40, 10), sized(50, 20, start), sized(60, 10)},
		geom.Rect{X: 5, Y: 5, W: 40, H: 20}, geom.Rect{X: 55, Y: 5, W: 50, H: 20}, geom.Rect{X: 5, Y: 35, W: 60, H: 10})
	checkAll(t, "grow in lines", Style{Direction: Row, Wrap: true}, 100, 200,
		[]*Node{sized(40, 10), sized(40, 10, grow), sized(30, 10, grow)},
		geom.Rect{W: 40, H: 10}, geom.Rect{X: 40, W: 60, H: 10}, geom.Rect{Y: 10, W: 100, H: 10})
	checkAll(t, "wider than the line", Style{Direction: Row, Wrap: true}, 50, 200,
		[]*Node{sized(20, 10), sized(500, 10), sized(20, 10)},
		geom.Rect{W: 20, H: 10}, geom.Rect{Y: 10, W: 50, H: 10}, geom.Rect{Y: 20, W: 20, H: 10})
	checkAll(t, "grid", Style{Columns: 3, Gap: 10}, 110, 200,
		[]*Node{sized(1, 10), sized(1, 20, func(s *Style) { s.Span = 2 }), sized(1, 5)},
		geom.Rect{W: 30, H: 20}, geom.Rect{X: 40, W: 70, H: 20}, geom.Rect{Y: 30, W: 30, H: 5})
	checkAll(t, "responsive grid", Style{MinColumn: 40, Gap: 10}, 100, 200,
		[]*Node{sized(1, 10), sized(1, 10), sized(1, 10)},
		geom.Rect{W: 45, H: 10}, geom.Rect{X: 55, W: 45, H: 10}, geom.Rect{Y: 20, W: 45, H: 10})
}

func TestStackAndAbsolute(t *testing.T) {
	checkAll(t, "stack fills", Style{Direction: Stack}, 100, 50, []*Node{sized(10, 10), sized(20, 5, func(s *Style) { s.AlignSelf = AlignStart })},
		geom.Rect{W: 100, H: 50}, geom.Rect{W: 20, H: 5})
	checkAll(t, "stack centers", Style{Direction: Stack, Align: AlignCenter, Justify: JustifyCenter}, 100, 50, []*Node{sized(20, 10)},
		geom.Rect{X: 40, Y: 20, W: 20, H: 10})
	at := func(top, right, bottom, left Dimension) func(*Style) {
		return func(s *Style) { s.Absolute, s.Top, s.Right, s.Bottom, s.Left = true, top, right, bottom, left }
	}
	auto := Dimension{}
	checkAll(t, "absolute", Style{Border: 1, Gap: 100}, 102, 52,
		[]*Node{
			sized(20, 10, at(Px(5), auto, auto, Px(7))), sized(20, 10, at(auto, Px(5), Px(5), auto)),
			sized(20, 10, at(Px(0), Px(0), Px(0), Px(0))), sized(30, 10), sized(20, 10, at(Percent(50), auto, auto, Percent(50))),
		},
		geom.Rect{X: 8, Y: 6, W: 20, H: 10}, geom.Rect{X: 76, Y: 36, W: 20, H: 10}, geom.Rect{X: 1, Y: 1, W: 100, H: 50},
		geom.Rect{X: 1, Y: 1, W: 100, H: 10}, geom.Rect{X: 51, Y: 26, W: 20, H: 10})

	stack := &Node{Style: Style{Direction: Stack, Padding: geom.Edges{Left: 3}}}
	stack.SetChildren([]*Node{sized(10, 40), sized(30, 10), sized(500, 500, at(Px(0), auto, auto, auto))})
	if s := Natural(stack, 1000); s != (geom.Size{W: 33, H: 40}) {
		t.Errorf("natural size of a stack: %v", s)
	}
}

func TestAspectAndScrollX(t *testing.T) {
	checkAll(t, "aspect", Style{}, 160, 500, []*Node{sized(1, 1, func(s *Style) { s.Aspect = 16.0 / 9 })}, geom.Rect{W: 160, H: 90})
	checkAll(t, "scroll x", Style{ScrollX: true}, 100, 100, []*Node{sized(300, 10)}, geom.Rect{W: 300, H: 10})
}

func TestFit(t *testing.T) {
	fit := func(s *Style) { s.Fit = true }
	checkAll(t, "column", Style{}, 100, 50, []*Node{sized(20, 10, fit)}, geom.Rect{W: 20, H: 10})
	checkAll(t, "row", Style{Direction: Row, Align: AlignCenter}, 100, 50, []*Node{sized(20, 10, fit)}, geom.Rect{Y: 20, W: 20, H: 10})
}
