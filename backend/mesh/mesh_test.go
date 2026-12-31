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
	m.Fill(geom.Rect{X: 10, Y: 10, W: 20, H: 8}, 0, backend.Color{A: 255}, nil)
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
	m.Fill(geom.Rect{W: 40, H: 40}, 12, backend.Color{A: 255}, nil)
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

func TestShadowAroundLeavesOutTheElement(t *testing.T) {
	var m, plain Mesh
	black := backend.Color{A: 255}
	element, shadow := geom.Rect{X: 50, Y: 50, W: 100, H: 100}, geom.Rect{X: 50, Y: 58, W: 100, H: 100}
	m.ShadowAround(shadow, 12, 20, black, element, 12)
	plain.Shadow(shadow, 12, 20, black)
	for _, p := range [][2]float64{{51.2, 100.3}, {100.3, 100.3}, {100.3, 148.4}, {70.2, 52.1}} {
		if a := alphaAt(&m, p[0], p[1]); a != 0 {
			t.Errorf("the shadow is visible inside, at %v: %v", p, a)
		}
	}
	// Outside, nothing changes.
	for _, p := range [][2]float64{{100.3, 152.2}, {100.3, 165.3}, {40.2, 100.3}, {31.4, 120.3}, {158.3, 160.2}, {45.3, 47.1}, {100.3, 42.2}, {48.2, 154.3}} {
		if a, b := alphaAt(&m, p[0], p[1]), alphaAt(&plain, p[0], p[1]); math.Abs(a-b) > 0.03 {
			t.Errorf("alpha at %v is %v instead of %v", p, a, b)
		}
	}
	// A sharp ring stays sharp, and a shadow that is completely covered draws nothing.
	m.Reset()
	m.ShadowAround(element.Inset(-3), 15, 0, black, element, 12)
	if a, b, c := alphaAt(&m, 48.3, 100.3), alphaAt(&m, 51.3, 100.3), alphaAt(&m, 46.2, 100.3); !near(a, 1) || a == b || b != 0 || c != 0 {
		t.Errorf("ring: %v %v %v", a, b, c)
	}
	// So does a hard shadow at one side.
	m.Reset()
	m.ShadowAround(geom.Rect{X: 50, Y: 54, W: 100, H: 100}, 12, 0, black, element, 12)
	for _, p := range []struct{ x, y, want float64 }{{100.3, 100.3, 0}, {100.3, 149.4, 0}, {100.3, 151.2, 1}, {100.3, 153.3, 1}, {100.3, 154.8, 0}, {49.2, 100.3, 0}} {
		if a := alphaAt(&m, p.x, p.y); math.Abs(a-p.want) > 0.05 {
			t.Errorf("hard shadow at %v, %v: %v, want %v", p.x, p.y, a, p.want)
		}
	}
	m.Reset()
	if m.ShadowAround(element.Inset(20), 0, 10, black, element, 12); len(m.Indices) != 0 {
		t.Error("a covered shadow was drawn")
	}
}

func TestLensBendsOnlyAtTheEdge(t *testing.T) {
	var m Mesh
	m.Lens(geom.Rect{W: 100, H: 60}, 20, 15, 255)
	middle := 0
	for _, v := range m.Vertices {
		x, y := v.X+v.U, v.Y+v.V
		if x < -1 || y < -1 || x > 101 || y > 61 {
			t.Fatalf("at %v, %v the picture comes from outside: %v, %v", v.X, v.Y, x, y)
		}
		edge := min(v.X, v.Y, 100-v.X, 60-v.Y)
		if edge > 15.1 && (v.U != 0 || v.V != 0) {
			t.Fatalf("bent by %v, %v at %v, %v", v.U, v.V, v.X, v.Y)
		}
		if edge < 0.1 && v.U == 0 && v.V == 0 {
			t.Fatalf("not bent at %v, %v", v.X, v.Y)
		}
		if v.U == 0 && v.V == 0 {
			middle++
		}
	}
	if a := alphaAt(&m, 50.2, 30.1); middle == 0 || !near(a, 1) {
		t.Errorf("the middle: %d vertices, alpha %v", middle, a)
	}
	m.Reset()
	m.Lens(geom.Rect{W: 100, H: 60}, 20, 0, 255)
	for _, v := range m.Vertices {
		if v.U != 0 || v.V != 0 {
			t.Fatal("plain glass bends light")
		}
	}
}

func TestStrokeWithGradient(t *testing.T) {
	var m Mesh
	clear, black := backend.Color{}, backend.Color{A: 255}
	m.StrokeGradient(geom.Rect{W: 200, H: 40}, 10, 4, black, &backend.Gradient{Angle: 90, Stops: []backend.GradientStop{{Color: black}, {Color: clear, At: 0.5}, {Color: black, At: 1}}})
	if a, b, c := alphaAt(&m, 14.2, 2.1), alphaAt(&m, 100.1, 2.1), alphaAt(&m, 100.1, 20.3); a < 0.7 || b > 0.12 || c != 0 {
		t.Errorf("%v at the left, %v in the middle, %v inside", a, b, c)
	}
}

func TestGradient(t *testing.T) {
	var m Mesh
	m.Fill(geom.Rect{W: 100, H: 10}, 0, backend.Color{A: 255}, &backend.Gradient{Angle: 90, Stops: []backend.GradientStop{{Color: backend.Color{A: 255}}, {Color: backend.Color{R: 255}, At: 1}}})
	for _, x := range []float64{10, 50, 90} {
		if a := alphaAt(&m, x, 5.2); !near(a, 1-x/100) {
			t.Errorf("alpha at %v is %v", x, a)
		}
	}
}

func TestDegenerateShapes(t *testing.T) {
	var m Mesh
	m.Fill(geom.Rect{W: 0, H: 10}, 5, backend.Color{A: 255}, nil)
	m.Stroke(geom.Rect{W: 10, H: 10}, 5, 0, backend.Color{A: 255})
	if len(m.Indices) != 0 {
		t.Error("empty shapes produced triangles")
	}
	m.Fill(geom.Rect{W: 1, H: 1}, 99, backend.Color{A: 255}, nil)
	m.Stroke(geom.Rect{W: 3, H: 3}, 1, 10, backend.Color{A: 255})
	m.Shadow(geom.Rect{W: 4, H: 4}, 9, 30, backend.Color{A: 255})
	m.ShadowAround(geom.Rect{W: 4, H: 4}, 9, 30, backend.Color{A: 255}, geom.Rect{W: 4, H: 4}, 9)
	m.Lens(geom.Rect{W: 4, H: 4}, 9, 30, 255)
	for _, v := range m.Vertices {
		if v.X != v.X || v.Y != v.Y {
			t.Fatal("NaN vertex")
		}
	}
}
