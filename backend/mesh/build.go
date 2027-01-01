package mesh

import (
	"image"
	"math"

	"github.com/mcisback/go-react-gui/backend"
	"github.com/mcisback/go-react-gui/geom"
)

// largest limits blur and refraction, in physical pixels. With more, nothing can be recognized anyway, and the sizes of the
// layers would not fit into integers.
const largest = 8192

// Batch is a part of the indices of a Builder that can be drawn at once, or a step that
// concerns layers. See Compositor, which carries them out.
type Batch struct {
	Step Step
	// Texture is multiplied with the colors of the vertices, or 0 if there is
	// none.
	Texture backend.Texture
	// Clip limits drawing, in physical pixels.
	Clip image.Rectangle
	// Scaled tells that the texture is not copied pixel by pixel, so it should
	// be filtered.
	Scaled      bool
	First, Last int // range of Indices
	// The indices refer to the vertices in this range.
	FirstVertex, LastVertex int

	Blur    float64 // standard deviation in physical pixels
	Bend    float64 // how far away the picture behind may be taken from
	Opacity float64
}

// Step is what a Batch does.
type Step uint8

const (
	StepDraw     Step = iota
	StepLayer         // continue in a new layer that covers Clip
	StepLayerEnd      // draw the layer
	StepBackdrop      // blur what is there and draw it with the vertices as mask
)

// Builder translates a complete list of commands into as few batches as possible. The
// memory is reused.
type Builder struct {
	Mesh
	Batches []Batch
	// Layered reports whether there are steps other than StepDraw.
	Layered bool
	// Backdrop reports whether there is a StepBackdrop.
	Backdrop bool
}

// Build replaces the content. The size of the window is given in physical pixels.
func (b *Builder) Build(commands []backend.Command, scale float64, width, height int) {
	b.Reset()
	b.Batches = b.Batches[:0]
	b.Layered, b.Backdrop, b.Zoom = false, false, 0
	window := image.Rect(0, 0, width, height)
	clip := window
	var matrix *backend.Matrix
	area := func(r geom.Rect) image.Rectangle {
		r = Snap(r, scale)
		return image.Rect(int(r.X), int(r.Y), int(r.X+r.W), int(r.Y+r.H)).Intersect(window)
	}
	for i := range commands {
		c := &commands[i]
		first, firstVertex := len(b.Indices), len(b.Vertices)
		step := StepDraw
		switch c.Kind {
		case backend.KindFill:
			b.Fill(Snap(c.Rect, scale), c.Radius*scale, c.Color, c.Gradient)
		case backend.KindStroke:
			b.StrokeGradient(Snap(c.Rect, scale), c.Radius*scale, max(1, math.Floor(c.Width*scale+0.5)), c.Color, c.Gradient)
		case backend.KindShadow:
			if i > 0 && commands[i-1].Kind == backend.KindHole {
				hole := &commands[i-1]
				b.ShadowAround(Snap(c.Rect, scale), c.Radius*scale, c.Width*scale, c.Color, Snap(hole.Rect, scale), hole.Radius*scale)
			} else {
				b.Shadow(Snap(c.Rect, scale), c.Radius*scale, c.Width*scale, c.Color)
			}
		case backend.KindText:
			r, g, bl, a := premultiplied(c.Color)
			for _, gl := range c.Glyphs {
				b.quad(float32(gl.X), float32(gl.Y), float32(gl.X)+float32(gl.Source.W), float32(gl.Y)+float32(gl.Source.H), gl.Source, r, g, bl, a)
			}
		case backend.KindImage:
			d := Snap(c.Rect, scale)
			a := float32(c.Color.A) / 255
			b.quad(float32(d.X), float32(d.Y), float32(d.X+d.W), float32(d.Y+d.H), c.Source, a, a, a, a)
		case backend.KindMesh:
			if c.Mesh == nil {
				continue
			}
			base, fade := uint32(len(b.Vertices)), float32(c.Color.A)/255
			for _, v := range c.Mesh.Vertices {
				r, g, bl, a := premultiplied(v.Color)
				b.Vertices = append(b.Vertices, Vertex{
					X: v.X * float32(scale), Y: v.Y * float32(scale), R: r * fade, G: g * fade, B: bl * fade, A: a * fade, U: white, V: white,
				})
			}
			for _, j := range c.Mesh.Indices {
				b.Indices = append(b.Indices, base+j)
			}
		case backend.KindClip:
			clip = area(c.Rect)
			continue
		case backend.KindTransform:
			matrix = c.Matrix
			b.Zoom = 0
			if matrix != nil {
				b.Zoom = max(0.1, math.Sqrt(math.Abs(matrix.A*matrix.D-matrix.B*matrix.C)))
			}
			continue
		case backend.KindLayer:
			b.Layered = true
			b.Batches = append(b.Batches, Batch{Step: StepLayer, Clip: area(c.Rect), Blur: min(c.Width*scale, largest), Opacity: float64(c.Color.A) / 255})
			continue
		case backend.KindLayerEnd:
			b.Batches = append(b.Batches, Batch{Step: StepLayerEnd, Clip: clip})
			continue
		case backend.KindBackdrop:
			b.Layered, b.Backdrop = true, true
			step = StepBackdrop
			b.Lens(Snap(c.Rect, scale), c.Radius*scale, float64(c.Bend)*scale, c.Color.A)
		}
		if len(b.Indices) == first {
			continue
		}
		if clip.Empty() {
			b.Indices, b.Vertices = b.Indices[:first], b.Vertices[:firstVertex]
			continue
		}
		scaled := c.Kind == backend.KindImage
		if matrix != nil {
			x, y := matrix.X*scale, matrix.Y*scale
			// Moving by whole pixels keeps text sharp.
			if matrix.A == 1 && matrix.D == 1 && matrix.B == 0 && matrix.C == 0 && c.Kind == backend.KindText && isWhole(x) && isWhole(y) {
				x, y = math.Round(x), math.Round(y)
			} else {
				scaled = scaled || c.Kind == backend.KindText
			}
			for j := firstVertex; j < len(b.Vertices); j++ {
				v := &b.Vertices[j]
				vx, vy := float64(v.X), float64(v.Y)
				v.X, v.Y = float32(matrix.A*vx+matrix.C*vy+x), float32(matrix.B*vx+matrix.D*vy+y)
				if step == StepBackdrop {
					u, w := float64(v.U), float64(v.V)
					v.U, v.V = float32(matrix.A*u+matrix.C*w), float32(matrix.B*u+matrix.D*w)
				}
			}
		}
		if n := len(b.Batches); n > 0 && step == StepDraw {
			if last := &b.Batches[n-1]; last.Step == StepDraw && last.Texture == c.Texture && last.Clip == clip && last.Scaled == scaled {
				last.Last, last.LastVertex = len(b.Indices), len(b.Vertices)
				continue
			}
		}
		b.Batches = append(b.Batches, Batch{
			Step: step, Texture: c.Texture, Clip: clip, Scaled: scaled, First: first, Last: len(b.Indices),
			FirstVertex: firstVertex, LastVertex: len(b.Vertices), Blur: min(c.Width*scale, largest), Bend: min(float64(c.Bend)*scale, largest),
		})
	}
}

func isWhole(v float64) bool { return math.Abs(v-math.Round(v)) < 1e-3 }

func premultiplied(c backend.Color) (r, g, b, a float32) {
	a = float32(c.A) / 255
	k := a / 255
	return float32(c.R) * k, float32(c.G) * k, float32(c.B) * k, a
}

func (m *Mesh) quad(x0, y0, x1, y1 float32, src backend.Region, r, g, b, a float32) {
	u0, v0 := float32(src.X), float32(src.Y)
	m.quadUV(x0, y0, x1, y1, u0, v0, u0+float32(src.W), v0+float32(src.H), r, g, b, a)
}

func (m *Mesh) quadUV(x0, y0, x1, y1, u0, v0, u1, v1, r, g, b, a float32) {
	n := uint32(len(m.Vertices))
	m.Vertices = append(m.Vertices,
		Vertex{x0, y0, r, g, b, a, u0, v0}, Vertex{x1, y0, r, g, b, a, u1, v0},
		Vertex{x0, y1, r, g, b, a, u0, v1}, Vertex{x1, y1, r, g, b, a, u1, v1})
	m.Indices = append(m.Indices, n, n+1, n+2, n+1, n+2, n+3)
}

// Snap converts to physical pixels and aligns the edges to the pixel grid.
func Snap(r geom.Rect, scale float64) geom.Rect {
	round := func(v float64) float64 { return math.Floor(v*scale + 0.5) }
	x, y := round(r.X), round(r.Y)
	return geom.Rect{X: x, Y: y, W: round(r.X+r.W) - x, H: round(r.Y+r.H) - y}
}
