package mesh

import (
	"math"
	"testing"

	"github.com/mcisback/go-react-gui/backend"
	"github.com/mcisback/go-react-gui/geom"
)

// alphaAt rasterizes the mesh at a point with source-over blending.
func alphaAt(m *Mesh, x, y float64) float64 {
	out := 0.0
	for i := 0; i < len(m.Indices); i += 3 {
		a, b, c := m.Vertices[m.Indices[i]], m.Vertices[m.Indices[i+1]], m.Vertices[m.Indices[i+2]]
		cross := func(p, q Vertex, x, y float64) float64 {
			return (float64(q.X)-float64(p.X))*(y-float64(p.Y)) - (float64(q.Y)-float64(p.Y))*(x-float64(p.X))
		}
		area := cross(a, b, float64(c.X), float64(c.Y))
		if math.Abs(area) < 1e-9 {
			continue
		}
		wa, wb, wc := cross(b, c, x, y)/area, cross(c, a, x, y)/area, cross(a, b, x, y)/area
		if wa < 0 || wb < 0 || wc < 0 {
			continue
		}
		v := wa*float64(a.A) + wb*float64(b.A) + wc*float64(c.A)
		out = v + out*(1-v)
	}
	return out
}

func near(a, b float64) bool { return math.Abs(a-b) < 0.02 }

func TestFillIsSharpOnThePixelGrid(t *testing.T) {
	var m Mesh
	m.Fill(geom.Rect{X: 10, Y: 10, W: 20, H: 8}, 0, backend.Color{A: 255}, backend.Color{}, backend.GradientNone)
	// Sampled slightly off the pixel centers to avoid shared triangle edges.
	const e = 0.501
	for _, c := range []struct{ x, y, want float64 }{
		{10 + e, 10 + e, 1}, {29 + e - .002, 17 + e - .002, 1}, {20.3, 14.2, 1},
		{9 + e - .002, 14.2, 0}, {30 + e, 14.2, 0}, {20.3, 9 + e - .002, 0}, {20.3, 18 + e, 0},
	} {
		if got := alphaAt(&m, c.x, c.y); !near(got, c.want) {
			t.Errorf("alpha at (%v, %v) = %v, want %v", c.x, c.y, got, c.want)
		}
	}
}

func TestRoundedCornerIsCutOff(t *testing.T) {
	var m Mesh
	m.Fill(geom.Rect{W: 40, H: 40}, 12, backend.Color{A: 255}, backend.Color{}, backend.GradientNone)
	if a := alphaAt(&m, 1.5, 1.4); !near(a, 0) {
		t.Errorf("corner is covered: %v", a)
	}
	if a := alphaAt(&m, 6.1, 6); !near(a, 1) {
		t.Errorf("inside of the corner is not covered: %v", a)
	}
}

func TestStrokeIsHollow(t *testing.T) {
	var m Mesh
	m.Stroke(geom.Rect{W: 40, H: 40}, 8, 2, backend.Color{A: 128})
	for _, c := range []struct{ x, want float64 }{{0.51, 0.5}, {1.49, 0.5}, {2.51, 0}, {20.1, 0}} {
		if a := alphaAt(&m, c.x, 20.3); !near(a, c.want) {
			t.Errorf("alpha at x=%v is %v, want %v", c.x, a, c.want)
		}
	}
}

func TestShadowFadesOutwards(t *testing.T) {
	var m Mesh
	m.Shadow(geom.Rect{X: 50, Y: 50, W: 100, H: 100}, 8, 20, backend.Color{A: 255})
	prev := -1.0
	for x := 28.0; x <= 100; x += 4 {
		a := alphaAt(&m, x+.1, 100.3)
		if a < prev-1e-6 {
			t.Fatalf("alpha falls from %v to %v at x=%v", prev, a, x)
		}
		prev = a
	}
	if !near(prev, 1) || !near(alphaAt(&m, 50.01, 100.3), 0.5) || alphaAt(&m, 29, 100) != 0 {
		t.Error("unexpected falloff")
	}
}

func TestGradient(t *testing.T) {
	var m Mesh
	m.Fill(geom.Rect{W: 100, H: 10}, 0, backend.Color{A: 255}, backend.Color{R: 255}, backend.GradientHorizontal)
	for _, x := range []float64{10, 50, 90} {
		if a := alphaAt(&m, x, 5.2); !near(a, 1-x/100) {
			t.Errorf("alpha at %v is %v", x, a)
		}
	}
}

func TestDegenerateShapes(t *testing.T) {
	var m Mesh
	m.Fill(geom.Rect{W: 0, H: 10}, 5, backend.Color{A: 255}, backend.Color{}, backend.GradientNone)
	m.Stroke(geom.Rect{W: 10, H: 10}, 5, 0, backend.Color{A: 255})
	if len(m.Indices) != 0 {
		t.Error("empty shapes produced triangles")
	}
	m.Fill(geom.Rect{W: 1, H: 1}, 99, backend.Color{A: 255}, backend.Color{}, backend.GradientNone)
	m.Stroke(geom.Rect{W: 3, H: 3}, 1, 10, backend.Color{A: 255})
	m.Shadow(geom.Rect{W: 4, H: 4}, 9, 30, backend.Color{A: 255})
	for _, v := range m.Vertices {
		if v.X != v.X || v.Y != v.Y {
			t.Fatal("NaN vertex")
		}
	}
}
