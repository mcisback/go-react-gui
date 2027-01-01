package layout

import (
	"math"
	"testing"

	"github.com/mcisback/go-react-gui/geom"
)

// FuzzCompute arranges trees of arbitrary boxes. The result has to be made of numbers, and the same if only a part of the
// tree is arranged again.
func FuzzCompute(f *testing.F) {
	f.Add([]byte{})
	f.Add([]byte("a column with some boxes in it, and others in those"))
	f.Add([]byte{3, 1, 0, 255, 2, 9, 40, 7, 0, 0, 1, 128, 64, 32, 16, 8, 4, 2, 1, 200, 100, 50, 25, 12, 6, 3})
	// Negative sizes, limits and padding.
	for _, s := range []string{"0000002200100000000$000%", "000020070000010000227%000%"} {
		f.Add([]byte(s))
	}
	f.Fuzz(func(t *testing.T, data []byte) {
		at := 0
		next := func() int {
			if at >= len(data) {
				return 0
			}
			at++
			return int(data[at-1])
		}
		number := func() float64 { return []float64{0, 1, 7.5, 40, 333, -5, 1e6, 0.25}[next()%8] }
		length := func() Dimension {
			switch next() % 4 {
			case 0:
				return Px(number())
			case 1:
				return Percent(number())
			}
			return Dimension{}
		}
		var all []*Node
		var build func(depth int) *Node
		build = func(depth int) *Node {
			n := &Node{}
			all = append(all, n)
			s := &n.Style
			s.Direction, s.Justify, s.Align, s.AlignSelf = Direction(next()%3), Justify(next()%6), Align(next()%5), Align(next()%5)
			s.Width, s.Height = length(), length()
			switch next() % 8 {
			case 0:
				s.Wrap, s.Gap = true, number()
			case 1:
				s.Columns, s.Gap = next()%5, number()
			case 2:
				s.MinColumn, s.Gap = number(), number()
			case 3:
				s.Absolute, s.Top, s.Left, s.Right, s.Bottom = true, length(), length(), length(), length()
			case 4:
				s.Grow, s.Shrink, s.Basis = number(), number(), length()
			case 5:
				s.MinWidth, s.MaxWidth, s.MinHeight, s.MaxHeight = length(), length(), length(), length()
			case 6:
				s.Aspect, s.ScrollX, s.Fit, s.Span = number(), next()%2 == 0, next()%2 == 0, next()%4
			case 7:
				s.Padding, s.Margin, s.Border = geom.Edges{Top: number(), Left: number()}, geom.Edges{Right: number(), Bottom: number()}, number()
			}
			var children []*Node
			if depth < 5 {
				for range next() % 4 {
					children = append(children, build(depth+1))
				}
			}
			if len(children) == 0 {
				w := number()
				n.Measure = func(c Constraint) geom.Size { return geom.Size{W: max(0, min(w, c.W)), H: 10} }
			}
			n.SetChildren(children)
			return n
		}
		root := build(0)
		Compute(root, 400, 300)
		before := make([]geom.Rect, len(all))
		for i, n := range all {
			before[i] = n.Rect
			for _, v := range []float64{n.Rect.X, n.Rect.Y, n.Rect.W, n.Rect.H} {
				if math.IsNaN(v) || math.IsInf(v, 0) {
					t.Fatalf("box %d is at %v: %+v", i, n.Rect, n.Style)
				}
			}
			if n.Rect.W < 0 || n.Rect.H < 0 {
				t.Fatalf("box %d has a negative size, %v: %+v", i, n.Rect, n.Style)
			}
		}
		all[next()%len(all)].MarkDirty()
		Compute(root, 400, 300)
		for i, n := range all {
			if n.Rect != before[i] {
				t.Fatalf("box %d moved from %v to %v, although nothing changed: %+v", i, before[i], n.Rect, n.Style)
			}
		}
	})
}
