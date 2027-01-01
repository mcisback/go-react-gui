package scene

import (
	"math"
	"slices"

	"github.com/mcisback/go-react-gui/backend"
	"github.com/mcisback/go-react-gui/geom"
	"github.com/mcisback/go-react-gui/internal/layout"
	"github.com/mcisback/go-react-gui/style"
)

type inherited struct {
	clip    geom.Rect // in the window
	opacity float64
	color   backend.Color
	matrix  *backend.Matrix // nil for none
}

type painter struct {
	canvas *Canvas
	host   *Host
	flat   *style.Computed // whose shadow is left out
}

// Paint draws the scene with its top-left corner at x, y.
func (s *Scene) Paint(c *Canvas, x, y float64) {
	s.paintDirty = false
	p := painter{canvas: c, host: s.host}
	if s.anchor != nil && len(c.Commands) == 0 {
		// The popup fills a window of its own, outside of which nothing can be
		// drawn. A shadow would only be visible in the rounded corners.
		p.flat = s.Root.shown
	}
	bounds := geom.Rect{X: x, Y: y, W: s.w, H: s.h}
	if len(c.Commands) > 0 {
		// Another scene was painted before and may have left its clip.
		c.add(backend.Command{Kind: backend.KindClip, Rect: bounds})
	}
	p.scene(s, x, y, bounds)
}

// PaintAbove draws the scene above others that were painted before. Its shadow may reach beyond it, up
// to the edges of the window.
func (s *Scene) PaintAbove(c *Canvas, x, y float64, window geom.Rect) {
	s.paintDirty = false
	c.add(backend.Command{Kind: backend.KindClip, Rect: window})
	p := painter{canvas: c, host: s.host}
	p.scene(s, x, y, window)
}

func (p *painter) scene(s *Scene, x, y float64, clip geom.Rect) {
	in := inherited{clip: clip, opacity: 1}
	if s.Root.shown != nil {
		in.color = s.Root.shown.Text.Color
	}
	p.node(s.Root, x, y, in)
	p.composed(s, x, y, clip)
}

func visible(r geom.Rect, in *inherited) bool {
	if in.matrix != nil {
		r = in.matrix.Bounds(r)
	}
	return !r.Intersect(in.clip).Empty()
}

func contentRect(l *layout.Style, r geom.Rect) geom.Rect {
	r = r.Inset(l.Border)
	return geom.Rect{
		X: r.X + l.Padding.Left + l.Sides.Left, Y: r.Y + l.Padding.Top + l.Sides.Top,
		W: r.W - l.Padding.Horizontal() - l.Sides.Horizontal(), H: r.H - l.Padding.Vertical() - l.Sides.Vertical(),
	}
}

func white(opacity float64) backend.Color {
	return backend.Color{R: 255, G: 255, B: 255, A: 255}.Fade(opacity)
}

func (p *painter) node(n *Node, x, y float64, in inherited) {
	c := n.shown
	if c == nil || c.Hidden || c.Opacity == 0 {
		return
	}
	r := n.Layout.Rect
	r.X += x
	r.Y += y

	if c.Transform != (style.Transform{}) {
		outer := in.matrix
		m := matrixOf(c.Transform, r)
		if outer != nil {
			m = outer.Mul(m)
		}
		in.matrix = &m
		p.canvas.add(backend.Command{Kind: backend.KindTransform, Matrix: &m})
		defer func() { p.canvas.add(backend.Command{Kind: backend.KindTransform, Matrix: outer}) }()
	}

	// A layer of its own is needed only for blur, or if the parts of a translucent
	// group must not shine through each other.
	if p.canvas.layers && (c.Blur > 0 || c.Isolate && c.Opacity < 1) {
		area := p.extent(n, r)
		if in.matrix != nil {
			area = in.matrix.Bounds(area)
		}
		area = area.Inset(-3 * c.Blur).Intersect(in.clip)
		if area.Empty() {
			return
		}
		p.canvas.add(backend.Command{
			Kind: backend.KindLayer, Rect: area, Width: c.Blur, Color: white(in.opacity * c.Opacity),
		})
		defer func() { p.canvas.add(backend.Command{Kind: backend.KindLayerEnd}) }()
		in.opacity = 1
	} else {
		in.opacity *= c.Opacity
	}

	switch {
	case n.text != nil:
		p.text(n, r, &in)
		return
	case n.image != nil:
		p.box(c, r, &in)
		if !visible(r, &in) {
			return
		}
		if t, source := p.canvas.texture(n.image.Bitmap); t != 0 {
			p.canvas.add(backend.Command{
				Kind: backend.KindImage, Rect: contentRect(&n.Layout.Style, r), Texture: t, Source: source, Color: white(in.opacity),
			})
		}
		return
	}
	if c.ColorSet {
		in.color = c.Text.Color
	}
	p.box(c, r, &in)
	if n.box != nil && n.box.Draw != nil && visible(r, &in) {
		p.custom(n, r, &in)
	}
	outer := in.clip
	if c.Clip {
		area := r.Inset(c.Layout.Border)
		if in.matrix != nil {
			area = in.matrix.Bounds(area)
		}
		in.clip = in.clip.Intersect(area)
		if in.clip.Empty() {
			return
		}
		p.canvas.add(backend.Command{Kind: backend.KindClip, Rect: in.clip})
	}
	for _, child := range n.children {
		p.node(child, r.X, r.Y, in)
	}
	if c.Clip {
		p.canvas.add(backend.Command{Kind: backend.KindClip, Rect: outer})
	}
}

// matrixOf returns the transformation around the center of r.
func matrixOf(t style.Transform, r geom.Rect) backend.Matrix {
	cx, cy := r.X+r.W/2, r.Y+r.H/2
	sin, cos := math.Sincos(float64(t.Rotate) * math.Pi / 180)
	sx, sy := float64(1+t.ScaleX), float64(1+t.ScaleY)
	m := backend.Matrix{A: cos * sx, B: sin * sx, C: -sin * sy, D: cos * sy}
	m.X = cx + float64(t.X) - m.A*cx - m.C*cy
	m.Y = cy + float64(t.Y) - m.B*cx - m.D*cy
	return m
}

// extent returns the area that a node and everything inside may paint.
func (p *painter) extent(n *Node, r geom.Rect) geom.Rect {
	c := n.shown
	out := r
	for _, s := range c.Shadows {
		out = union(out, geom.Rect{X: r.X + s.X, Y: r.Y + s.Y, W: r.W, H: r.H}.Inset(-s.Spread-s.Blur))
	}
	if c.OutlineWidth > 0 {
		out = union(out, r.Inset(-c.OutlineWidth-max(0, c.OutlineOffset)))
	}
	if n.text != nil {
		return out.Inset(-c.Text.Size / 2)
	}
	if c.Clip {
		return out
	}
	for _, child := range n.children {
		if child.shown == nil || child.shown.Hidden {
			continue
		}
		cr := child.Layout.Rect
		cr.X += r.X
		cr.Y += r.Y
		e := p.extent(child, cr)
		if child.shown.Transform != (style.Transform{}) {
			e = matrixOf(child.shown.Transform, cr).Bounds(e)
		}
		out = union(out, e)
	}
	return out
}

func union(a, b geom.Rect) geom.Rect {
	x0, y0 := min(a.X, b.X), min(a.Y, b.Y)
	return geom.Rect{X: x0, Y: y0, W: max(a.X+a.W, b.X+b.W) - x0, H: max(a.Y+a.H, b.Y+b.H) - y0}
}

// grown returns the radius of a corner moved outwards by d. Sharp corners stay sharp.
func grown(radius, d float64) float64 {
	if radius <= 0 {
		return 0
	}
	return max(0, radius+d)
}

// opaque reports whether nothing of what is behind an element is visible.
func opaque(c *style.Computed) bool {
	if c.Background.A == 255 {
		return true
	}
	return c.Gradient != nil && !slices.ContainsFunc(c.Gradient.Stops, func(s backend.GradientStop) bool { return s.Color.A < 255 })
}

func (p *painter) box(c *style.Computed, r geom.Rect, in *inherited) {
	translucent := !(in.opacity >= 1 && opaque(c))
	if (c.Backdrop > 0 || c.Refract > 0) && p.canvas.layers && translucent && visible(r, in) {
		// Before the shadows, which do not belong to what is behind the element.
		p.canvas.add(backend.Command{Kind: backend.KindBackdrop, Rect: r, Radius: c.Radius, Width: c.Backdrop, Bend: float32(c.Refract), Color: white(in.opacity)})
	}
	// The first shadow is on top.
	for i := len(c.Shadows) - 1; i >= 0; i-- {
		s := &c.Shadows[i]
		sr := geom.Rect{X: r.X + s.X, Y: r.Y + s.Y, W: r.W, H: r.H}.Inset(-s.Spread)
		if s.Color.A > 0 && c != p.flat && !sr.Empty() && visible(sr.Inset(-s.Blur), in) {
			if translucent {
				p.canvas.add(backend.Command{Kind: backend.KindHole, Rect: r, Radius: c.Radius})
			}
			p.canvas.add(backend.Command{
				Kind: backend.KindShadow, Rect: sr, Radius: grown(c.Radius, s.Spread), Width: s.Blur, Color: s.Color.Fade(in.opacity),
			})
		}
	}
	if visible(r, in) {
		if c.Background.A > 0 {
			p.canvas.add(backend.Command{Kind: backend.KindFill, Rect: r, Radius: c.Radius, Color: c.Background.Fade(in.opacity)})
		}
		if c.Gradient != nil {
			p.canvas.add(backend.Command{Kind: backend.KindFill, Rect: r, Radius: c.Radius, Gradient: c.Gradient, Color: white(in.opacity)})
		}
		if w := c.Layout.Border; w > 0 && c.BorderImage != nil {
			p.canvas.add(backend.Command{Kind: backend.KindStroke, Rect: r, Radius: c.Radius, Width: w, Gradient: c.BorderImage, Color: white(in.opacity)})
		} else if w > 0 && c.BorderColor.A > 0 {
			p.canvas.add(backend.Command{Kind: backend.KindStroke, Rect: r, Radius: c.Radius, Width: w, Color: c.BorderColor.Fade(in.opacity)})
		}
	}
	if c.Layout.Sides != (geom.Edges{}) && visible(r, in) {
		s := &c.Layout.Sides
		for i, side := range [...]geom.Rect{
			{X: r.X, Y: r.Y, W: r.W, H: s.Top}, {X: r.X + r.W - s.Right, Y: r.Y, W: s.Right, H: r.H},
			{X: r.X, Y: r.Y + r.H - s.Bottom, W: r.W, H: s.Bottom}, {X: r.X, Y: r.Y, W: s.Left, H: r.H},
		} {
			if color := c.SideColors[i]; !side.Empty() && color.A > 0 {
				p.canvas.add(backend.Command{Kind: backend.KindFill, Rect: side, Color: color.Fade(in.opacity)})
			}
		}
	}
	if c.OutlineWidth > 0 && c.OutlineColor.A > 0 {
		grow := c.OutlineOffset + c.OutlineWidth
		if or := r.Inset(-grow); visible(or, in) {
			p.canvas.add(backend.Command{
				Kind: backend.KindStroke, Rect: or, Radius: grown(c.Radius, grow), Width: c.OutlineWidth, Color: c.OutlineColor.Fade(in.opacity),
			})
		}
	}
}

func (p *painter) text(n *Node, r geom.Rect, in *inherited) {
	c := n.shown
	p.box(c, r, in)
	color := in.color
	if c.ColorSet {
		color = c.Text.Color
	}
	color = color.Fade(in.opacity)
	if color.A == 0 {
		return
	}
	content := contentRect(&n.Layout.Style, r)
	l := n.layoutText(p.host.text, content.W)
	if n.text.Edit.Editor != nil {
		var caret geom.Rect
		content, caret = p.edit(n, l, content, in)
		p.underline(n, l, content, color)
		if caret.W > 0 {
			defer p.canvas.add(backend.Command{Kind: backend.KindFill, Rect: caret, Color: color})
		}
	}
	for i, line := range l.Lines {
		lr := geom.Rect{X: content.X, Y: content.Y + float64(i)*l.LineHeight, W: line.Width, H: l.LineHeight}
		switch c.Text.Align {
		case layout.AlignCenter:
			lr.X += (content.W - line.Width) / 2
		case layout.AlignEnd:
			lr.X += content.W - line.Width
		}
		// Glyphs may reach a little beyond their line.
		if line.Text == "" || !visible(lr.Inset(-math.Ceil(c.Text.Size/2)), in) {
			continue
		}
		baseline := lr.Y + l.Baseline
		lr.Y, lr.H = baseline-l.Ascent, l.Ascent+l.Descent
		p.canvas.text(lr, baseline, line, c.Text.Size, color)
	}
}
