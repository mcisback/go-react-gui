package mesh

import (
	"image"
	"math"

	"github.com/mcisback/go-react-gui/backend"
	"github.com/mcisback/go-react-gui/geom"
)

// Batch is a part of the indices of a Builder that can be drawn at once.
type Batch struct {
	// Texture is multiplied with the colors of the vertices, or 0 if there is
	// none.
	Texture backend.Texture
	// Clip limits drawing, in physical pixels.
	Clip image.Rectangle
	// Scaled tells that the texture is not copied pixel by pixel, so it should
	// be filtered.
	Scaled      bool
	First, Last int // range of Indices
}

// Builder translates a complete list of commands into as few batches as possible.
// A backend that can draw textured triangles with premultiplied alpha needs nothing
// else. The memory is reused.
type Builder struct {
	Mesh
	Batches []Batch
}

// Build replaces the content. The size of the window is given in physical pixels.
func (b *Builder) Build(commands []backend.Command, scale float64, width, height int) {
	b.Reset()
	b.Batches = b.Batches[:0]
	window := image.Rect(0, 0, width, height)
	clip := window
	for i := range commands {
		c := &commands[i]
		first := len(b.Indices)
		switch c.Kind {
		case backend.KindFill:
			b.Fill(Snap(c.Rect, scale), c.Radius*scale, c.Color, c.ColorTo, c.Gradient)
		case backend.KindStroke:
			b.Stroke(Snap(c.Rect, scale), c.Radius*scale, max(1, math.Floor(c.Width*scale+0.5)), c.Color)
		case backend.KindShadow:
			b.Shadow(Snap(c.Rect, scale), c.Radius*scale, c.Width*scale, c.Color)
		case backend.KindText:
			r, g, bl, a := premultiplied(c.Color)
			for _, gl := range c.Glyphs {
				b.quad(float32(gl.X), float32(gl.Y), float32(gl.X)+float32(gl.Source.W), float32(gl.Y)+float32(gl.Source.H), gl.Source, r, g, bl, a)
			}
		case backend.KindImage:
			d := Snap(c.Rect, scale)
			a := float32(c.Color.A) / 255
			b.quad(float32(d.X), float32(d.Y), float32(d.X+d.W), float32(d.Y+d.H), c.Source, a, a, a, a)
		case backend.KindClip:
			r := Snap(c.Rect, scale)
			clip = image.Rect(int(r.X), int(r.Y), int(r.X+r.W), int(r.Y+r.H)).Intersect(window)
		}
		if len(b.Indices) == first {
			continue
		}
		if clip.Empty() {
			b.Indices = b.Indices[:first]
			continue
		}
		scaled := c.Kind == backend.KindImage
		if n := len(b.Batches); n > 0 {
			if last := &b.Batches[n-1]; last.Texture == c.Texture && last.Clip == clip && last.Scaled == scaled {
				last.Last = len(b.Indices)
				continue
			}
		}
		b.Batches = append(b.Batches, Batch{c.Texture, clip, scaled, first, len(b.Indices)})
	}
}

func premultiplied(c backend.Color) (r, g, b, a float32) {
	a = float32(c.A) / 255
	k := a / 255
	return float32(c.R) * k, float32(c.G) * k, float32(c.B) * k, a
}

func (m *Mesh) quad(x0, y0, x1, y1 float32, src backend.Region, r, g, b, a float32) {
	n := uint32(len(m.Vertices))
	u0, v0 := float32(src.X), float32(src.Y)
	u1, v1 := u0+float32(src.W), v0+float32(src.H)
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
