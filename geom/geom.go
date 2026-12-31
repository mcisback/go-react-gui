// Package geom holds the geometric value types used throughout the framework.
// Unless stated otherwise all values are in logical units.
package geom

// Size is a width and a height.
type Size struct{ W, H float64 }

// Rect is an axis-aligned rectangle given by its top-left corner and size.
type Rect struct{ X, Y, W, H float64 }

// Contains reports whether the point lies inside r. The right and bottom edges
// are exclusive, so adjacent rectangles never both contain a point.
func (r Rect) Contains(x, y float64) bool {
	return x >= r.X && y >= r.Y && x < r.X+r.W && y < r.Y+r.H
}

// Empty reports whether r has no area.
func (r Rect) Empty() bool { return r.W <= 0 || r.H <= 0 }

// Inset returns r shrunk by d on every side; a negative d grows it.
func (r Rect) Inset(d float64) Rect {
	return Rect{r.X + d, r.Y + d, r.W - 2*d, r.H - 2*d}
}

// Intersect returns the overlap of r and s, or the zero Rect if there is none.
func (r Rect) Intersect(s Rect) Rect {
	x0, y0 := max(r.X, s.X), max(r.Y, s.Y)
	x1, y1 := min(r.X+r.W, s.X+s.W), min(r.Y+r.H, s.Y+s.H)
	if x1 <= x0 || y1 <= y0 {
		return Rect{}
	}
	return Rect{x0, y0, x1 - x0, y1 - y0}
}

// Edges holds one value per side of a rectangle.
type Edges struct{ Top, Right, Bottom, Left float64 }

// Horizontal returns the sum of the left and right values.
func (e Edges) Horizontal() float64 { return e.Left + e.Right }

// Vertical returns the sum of the top and bottom values.
func (e Edges) Vertical() float64 { return e.Top + e.Bottom }

// Point is a position.
type Point struct{ X, Y float64 }
