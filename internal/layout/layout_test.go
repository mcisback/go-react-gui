package layout

import (
	"math"
	"testing"

	"github.com/mcisback/go-react-gui/geom"
)

func box(s Style, children ...*Node) *Node {
	n := &Node{Style: s}
	n.SetChildren(children)
	return n
}

func fixed(w, h float64) *Node { return box(Style{Width: Px(w), Height: Px(h)}) }

// words behaves like text: count words of 10x10 that wrap.
func words(count int, s Style) *Node {
	return &Node{Style: s, Measure: func(c Constraint) geom.Size {
		perLine := count
		if !math.IsInf(c.W, 1) {
			perLine = max(1, min(count, int(c.W/10)))
		}
		lines := (count + perLine - 1) / perLine
		return geom.Size{W: float64(perLine * 10), H: float64(lines * 10)}
	}}
}

func check(t *testing.T, name string, n *Node, x, y, w, h float64) {
	t.Helper()
	want := geom.Rect{X: x, Y: y, W: w, H: h}
	r := n.Rect
	for _, d := range []float64{r.X - x, r.Y - y, r.W - w, r.H - h} {
		if math.Abs(d) > 1e-6 {
			t.Errorf("%s: got %v, want %v", name, r, want)
			return
		}
	}
}

func TestColumnStretchesAndStacks(t *testing.T) {
	a, b := box(Style{Height: Px(20)}), box(Style{Height: Px(30)})
	root := box(Style{Gap: 5, Padding: geom.Edges{Top: 1, Right: 2, Bottom: 3, Left: 4}, Border: 1}, a, b)
	Compute(root, 100, 200)
	check(t, "a", a, 5, 2, 92, 20)
	check(t, "b", b, 5, 27, 92, 30)
}

func TestAlign(t *testing.T) {
	for _, c := range []struct {
		align Align
		x, w  float64
	}{{AlignAuto, 0, 100}, {AlignStretch, 0, 100}, {AlignStart, 0, 10}, {AlignCenter, 45, 10}, {AlignEnd, 90, 10}} {
		byParent, bySelf := words(1, Style{}), words(1, Style{AlignSelf: c.align})
		Compute(box(Style{Align: c.align}, byParent), 100, 100)
		check(t, "parent", byParent, c.x, 0, c.w, 10)
		if c.align != AlignAuto {
			Compute(box(Style{Align: AlignEnd}, bySelf), 100, 100)
			check(t, "self", bySelf, c.x, 0, c.w, 10)
		}
	}
}

func TestJustify(t *testing.T) {
	for _, c := range []struct {
		j    Justify
		a, b float64
	}{
		{JustifyStart, 0, 10}, {JustifyCenter, 40, 50}, {JustifyEnd, 80, 90},
		{JustifySpaceBetween, 0, 90}, {JustifySpaceAround, 20, 70}, {JustifySpaceEvenly, 80.0 / 3, 10 + 160.0/3},
	} {
		a, b := fixed(10, 10), fixed(10, 10)
		Compute(box(Style{Direction: Row, Justify: c.j}, a, b), 100, 10)
		check(t, "a", a, c.a, 0, 10, 10)
		check(t, "b", b, c.b, 0, 10, 10)
	}
}

func TestGrow(t *testing.T) {
	a, b, c := box(Style{Grow: 1}), box(Style{Grow: 3}), fixed(20, 10)
	Compute(box(Style{Direction: Row}, a, b, c), 100, 10)
	check(t, "a", a, 0, 0, 20, 10)
	check(t, "b", b, 20, 0, 60, 10)
	check(t, "c", c, 80, 0, 20, 10)
}

func TestGrowRedistributesAfterMaximum(t *testing.T) {
	a, b := box(Style{Grow: 1, MaxWidth: Px(10)}), box(Style{Grow: 1})
	Compute(box(Style{Direction: Row}, a, b), 100, 10)
	check(t, "a", a, 0, 0, 10, 10)
	check(t, "b", b, 10, 0, 90, 10)
}

func TestFractionalGrowTakesOnlyItsShare(t *testing.T) {
	a := box(Style{Grow: 0.5})
	Compute(box(Style{Direction: Row}, a), 100, 10)
	check(t, "a", a, 0, 0, 50, 10)
}

func TestShrink(t *testing.T) {
	a := box(Style{Width: Px(100), Shrink: 1})
	b := box(Style{Width: Px(100), Shrink: 1, MinWidth: Px(90)})
	c := fixed(20, 10)
	Compute(box(Style{Direction: Row}, a, b, c), 150, 10)
	check(t, "a", a, 0, 0, 40, 10)
	check(t, "b", b, 40, 0, 90, 10)
	check(t, "c", c, 130, 0, 20, 10)
}

func TestNoShrinkByDefault(t *testing.T) {
	a, b := fixed(80, 10), fixed(80, 10)
	Compute(box(Style{Direction: Row, Justify: JustifySpaceBetween}, a, b), 100, 10)
	check(t, "a", a, 0, 0, 80, 10)
	check(t, "b", b, 80, 0, 80, 10)
}

func TestTextWraps(t *testing.T) {
	inColumn, after := words(10, Style{}), fixed(5, 5)
	Compute(box(Style{}, inColumn, after), 45, 100)
	check(t, "in column", inColumn, 0, 0, 45, 30)
	check(t, "after", after, 0, 30, 5, 5)

	// In a row, text gives way to fixed siblings and the row grows in height.
	inRow, icon := words(10, Style{Shrink: 1}), fixed(20, 10)
	row := box(Style{Direction: Row, Align: AlignStart}, inRow, icon)
	Compute(box(Style{}, row), 70, 200)
	check(t, "row", row, 0, 0, 70, 20)
	check(t, "in row", inRow, 0, 0, 50, 20)
	check(t, "icon", icon, 50, 0, 20, 10)
}

func TestTextHeightIsNeverSqueezed(t *testing.T) {
	a, b := words(4, Style{Shrink: 1}), words(4, Style{Shrink: 1})
	Compute(box(Style{}, a, b), 10, 50)
	check(t, "a", a, 0, 0, 10, 40)
	check(t, "b", b, 0, 40, 10, 40)
}

func TestPercentAndLimits(t *testing.T) {
	a := box(Style{Width: Percent(50), Height: Percent(25)})
	b := box(Style{Width: Percent(100), MaxWidth: Px(30), MinHeight: Px(12), AlignSelf: AlignEnd})
	c := box(Style{MinWidth: Px(50), MaxWidth: Px(20), Height: Px(1), AlignSelf: AlignStart})
	Compute(box(Style{Padding: geom.Edges{Left: 20}}, a, b, c), 120, 80)
	check(t, "a", a, 20, 0, 50, 20)
	check(t, "b", b, 90, 20, 30, 12)
	check(t, "minimum beats maximum", c, 20, 32, 50, 1)
}

func TestMargin(t *testing.T) {
	a := box(Style{Height: Px(10), Margin: geom.Edges{Top: 1, Right: 2, Bottom: 3, Left: 4}})
	b := fixed(10, 10)
	Compute(box(Style{}, a, b), 100, 100)
	check(t, "a", a, 4, 1, 94, 10)
	check(t, "b", b, 0, 14, 10, 10)
}

func TestBasis(t *testing.T) {
	a := box(Style{Width: Px(50), Basis: Px(10), Grow: 1})
	b := box(Style{Width: Px(50), Basis: Px(10), Grow: 1})
	Compute(box(Style{Direction: Row}, a, b), 60, 10)
	check(t, "a", a, 0, 0, 30, 10)
	check(t, "b", b, 30, 0, 30, 10)
}

func TestNestedContentSize(t *testing.T) {
	inner := box(Style{Direction: Row, Gap: 2, Padding: geom.Edges{Top: 3, Bottom: 3}}, fixed(10, 10), fixed(10, 20))
	Compute(box(Style{Align: AlignCenter, Justify: JustifyCenter}, inner), 100, 100)
	check(t, "inner", inner, 39, 37, 22, 26)
}

// An incremental layout must give the same result as one from scratch.
func TestIncrementalLayout(t *testing.T) {
	build := func(count int) (*Node, *Node, []*Node) {
		text := words(count, Style{Shrink: 1})
		side := box(Style{Width: Px(20)})
		row := box(Style{Direction: Row}, text, side)
		below := box(Style{Grow: 1})
		root := box(Style{}, box(Style{Padding: geom.Edges{Left: 5}}, row), below)
		return root, text, []*Node{root, row, text, side, below}
	}
	root, text, nodes := build(3)
	Compute(root, 100, 100)
	_, bigger, _ := build(30)
	text.Measure = bigger.Measure
	text.MarkDirty()
	if !root.Dirty() {
		t.Fatal("change did not reach the root")
	}
	Compute(root, 100, 100)

	fresh, _, want := build(30)
	Compute(fresh, 100, 100)
	for i := range nodes {
		if nodes[i].Rect != want[i].Rect {
			t.Errorf("node %d: incremental %v, fresh %v", i, nodes[i].Rect, want[i].Rect)
		}
		if nodes[i].Dirty() {
			t.Errorf("node %d is still dirty", i)
		}
	}
}

func TestCleanSubtreesAreSkipped(t *testing.T) {
	calls := 0
	leaf := &Node{Measure: func(Constraint) geom.Size { calls++; return geom.Size{W: 10, H: 10} }}
	other := fixed(10, 10)
	root := box(Style{Direction: Row}, box(Style{}, leaf), other)
	Compute(root, 100, 100)
	calls = 0
	other.Style.Width = Px(20)
	other.MarkDirty()
	Compute(root, 100, 100)
	if calls != 0 {
		t.Errorf("unchanged leaf was measured %d times", calls)
	}
}

func TestDeepNestingIsNotExponential(t *testing.T) {
	calls := 0
	n := &Node{Measure: func(Constraint) geom.Size { calls++; return geom.Size{W: 10, H: 10} }}
	for i := range 40 {
		n = box(Style{Direction: Direction(i % 2), Align: AlignStart}, n)
	}
	Compute(n, 500, 500)
	if calls > 200 {
		t.Errorf("leaf was measured %d times", calls)
	}
}

func benchTree(rows int) (*Node, *Node) {
	var children []*Node
	var leaf *Node
	for range rows {
		leaf = words(8, Style{Shrink: 1})
		children = append(children, box(Style{Direction: Row, Gap: 8, Padding: geom.Edges{Left: 4, Right: 4}},
			fixed(16, 16), box(Style{Grow: 1}, leaf, words(3, Style{Shrink: 1})), fixed(60, 20)))
	}
	return box(Style{}, children...), leaf
}

func markAll(n *Node) {
	n.MarkDirty()
	for _, c := range n.Children {
		markAll(c)
	}
}

func BenchmarkLayoutFull1000Rows(b *testing.B) {
	root, _ := benchTree(1000)
	b.ReportAllocs()
	for b.Loop() {
		markAll(root)
		Compute(root, 800, 600)
	}
}

func BenchmarkLayoutOneChange1000Rows(b *testing.B) {
	root, leaf := benchTree(1000)
	b.ReportAllocs()
	for b.Loop() {
		leaf.MarkDirty()
		Compute(root, 800, 600)
	}
}
