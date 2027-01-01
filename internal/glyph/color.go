package glyph

import (
	"bytes"
	"image"
	"image/color"
	"image/draw"
	_ "image/jpeg" // in fonts
	_ "image/png"
	"math"

	"github.com/go-text/typesetting/font"
	"github.com/go-text/typesetting/font/opentype"
	"github.com/go-text/typesetting/font/opentype/tables"
	xdraw "golang.org/x/image/draw"
	"golang.org/x/image/vector"
)

// Emoji are pictures in the font: bitmaps in those of macOS and Linux, and layers of colored shapes in those of Windows and
// newer ones of Linux, which are described at https://learn.microsoft.com/typography/opentype/spec/colr.

// picture draws a colored glyph. scale converts units of the font into pixels, and shift moves the glyph to the right. The
// bounds of the result are relative to the baseline position. It returns nil if the glyph has no colors.
func picture(face *font.Face, id font.GID, scale, shift float32, limit int) *image.RGBA {
	if p, ok := face.GlyphDataColor(id); ok {
		return paintColors(face, id, p.Paint, scale, shift, limit)
	}
	b, ok := face.GlyphDataBitmap(id)
	if !ok || b.Format != font.PNG && b.Format != font.JPG {
		return nil // black and white bitmaps are for old screens; the outline looks better
	}
	e, ok := face.GlyphExtents(id)
	if !ok {
		return nil
	}
	r := pixels(e.XBearing*scale+shift, -e.YBearing*scale, (e.XBearing+e.Width)*scale+shift, -(e.YBearing+e.Height)*scale, limit)
	if r.Empty() {
		return nil
	}
	if c, _, err := image.DecodeConfig(bytes.NewReader(b.Data)); err != nil || c.Width > 4096 || c.Height > 4096 {
		return nil
	}
	img, _, err := image.Decode(bytes.NewReader(b.Data))
	if err != nil {
		return nil
	}
	out := image.NewRGBA(r)
	xdraw.CatmullRom.Scale(out, r, img, img.Bounds(), draw.Src, nil)
	return out
}

// pixels returns the pixels that an area touches, or nothing if it is too large or not made of numbers.
func pixels(x0, y0, x1, y1 float32, limit int) image.Rectangle {
	if most := float32(limit - 2); !(x1-x0 < most && y1-y0 < most && max(-x0, x1, -y0, y1) < 1<<24 && x1 > x0 && y1 > y0) {
		return image.Rectangle{}
	}
	return image.Rect(floor(x0), floor(y0), int(math.Ceil(float64(x1))), int(math.Ceil(float64(y1))))
}

// affine converts a point: x' = xx*x + xy*y + dx, y' = yx*x + yy*y + dy.
type affine struct{ xx, yx, xy, yy, dx, dy float64 }

func (m affine) apply(x, y float64) (float64, float64) {
	return m.xx*x + m.xy*y + m.dx, m.yx*x + m.yy*y + m.dy
}

// then returns the conversion that applies n first, and m to the result.
func (m affine) then(n affine) affine {
	dx, dy := m.apply(n.dx, n.dy)
	return affine{m.xx*n.xx + m.xy*n.yx, m.yx*n.xx + m.yy*n.yx, m.xx*n.xy + m.xy*n.yy, m.yx*n.xy + m.yy*n.yy, dx, dy}
}

func (m affine) inverse() (affine, bool) {
	d := m.xx*m.yy - m.xy*m.yx
	if d == 0 || math.IsNaN(d) || math.IsInf(d, 0) {
		return m, false
	}
	n := affine{xx: m.yy / d, yx: -m.yx / d, xy: -m.xy / d, yy: m.xx / d}
	n.dx, n.dy = -(n.xx*m.dx + n.xy*m.dy), -(n.yx*m.dx + n.yy*m.dy)
	return n, true
}

// around applies a conversion with another center.
func around(m affine, x, y int16) affine {
	return affine{1, 0, 0, 1, float64(x), float64(y)}.then(m).then(affine{1, 0, 0, 1, -float64(x), -float64(y)})
}

func scaling(x, y tables.Fixed214) affine { return affine{xx: fraction(x), yy: fraction(y)} }

func rotation(angle tables.Fixed214) affine {
	s, c := math.Sincos(fraction(angle) * math.Pi)
	return affine{xx: c, yx: s, xy: -s, yy: c}
}

func skewing(x, y tables.Fixed214) affine {
	return affine{xx: 1, yx: math.Tan(fraction(y) * math.Pi), xy: -math.Tan(fraction(x) * math.Pi), yy: 1}
}

func fraction(v tables.Fixed214) float64 { return float64(v) / (1 << 14) }

// colors paints one glyph.
type colors struct {
	face   *font.Face
	bounds image.Rectangle
	raster vector.Rasterizer
	steps  int // left, since a broken font could refer to itself
}

const (
	maxSteps = 5000
	maxDepth = 24
)

func paintColors(face *font.Face, id font.GID, p tables.PaintTable, scale, shift float32, limit int) *image.RGBA {
	// Without a box, the glyph is assumed to stay in the surroundings of its em square.
	em := float32(face.Upem())
	x0, y0, x1, y1 := -em/2, -em/2, 2*em, 1.5*em
	if box, ok := face.COLR.ClipList.Search(tables.GlyphID(id)); ok {
		switch b := box.(type) {
		case tables.ClipBoxFormat1:
			x0, y0, x1, y1 = float32(b.XMin), float32(b.YMin), float32(b.XMax), float32(b.YMax)
		case tables.ClipBoxFormat2:
			x0, y0, x1, y1 = float32(b.XMin), float32(b.YMin), float32(b.XMax), float32(b.YMax)
		}
	}
	r := pixels(x0*scale+shift, -y1*scale, x1*scale+shift, -y0*scale, limit)
	if r.Empty() {
		return nil
	}
	c := &colors{face: face, bounds: r, steps: maxSteps}
	out := image.NewRGBA(r)
	c.paint(out, p, affine{xx: float64(scale), yy: -float64(scale), dx: float64(shift)}, nil, 0)
	return cropped(out)
}

// cropped leaves out empty rows and columns at the edges.
func cropped(img *image.RGBA) *image.RGBA {
	b := img.Rect
	used := image.Rectangle{}
	for y := b.Min.Y; y < b.Max.Y; y++ {
		row := img.Pix[img.PixOffset(b.Min.X, y):][:4*b.Dx()]
		for x := range b.Dx() {
			if row[4*x+3] != 0 {
				used = used.Union(image.Rect(b.Min.X+x, y, b.Min.X+x+1, y+1))
			}
		}
	}
	if used.Empty() {
		return nil
	}
	return img.SubImage(used).(*image.RGBA)
}

// paint draws a part of a glyph above what is there, as far as the mask lets it. A nil mask hides nothing.
func (c *colors) paint(out *image.RGBA, p tables.PaintTable, m affine, mask *image.Alpha, depth int) {
	if c.steps--; c.steps < 0 || depth > maxDepth || p == nil {
		return
	}
	// under paints what a conversion applies to.
	under := func(p tables.PaintTable, n affine) { c.paint(out, p, m.then(n), mask, depth+1) }
	move := func(x, y int16) affine { return affine{1, 0, 0, 1, float64(x), float64(y)} }
	switch p := p.(type) {
	case tables.PaintColrLayersResolved: // version 0
		for _, l := range p {
			if c.steps--; c.steps < 0 {
				return
			}
			c.fill(out, c.glyph(font.GID(l.GlyphID), m, mask), c.color(l.PaletteIndex, 1))
		}
	case tables.PaintColrLayers:
		layers, err := c.face.COLR.LayerList.Resolve(p)
		if err != nil {
			return
		}
		for _, l := range layers {
			c.paint(out, l, m, mask, depth+1)
		}
	case tables.PaintGlyph:
		c.paint(out, p.Paint, m, c.glyph(font.GID(p.GlyphID), m, mask), depth+1)
	case tables.PaintColrGlyph:
		if g, ok := c.face.COLR.Search(tables.GlyphID(p.GlyphID)); ok {
			c.paint(out, g, m, mask, depth+1)
		}
	case tables.PaintComposite:
		back, front := image.NewRGBA(c.bounds), image.NewRGBA(c.bounds)
		c.paint(back, p.BackdropPaint, m, mask, depth+1)
		c.paint(front, p.SourcePaint, m, mask, depth+1)
		compose(back, front, p.CompositeMode)
		draw.Draw(out, c.bounds, back, c.bounds.Min, draw.Over)

	case tables.PaintSolid:
		c.fill(out, mask, c.color(p.PaletteIndex, fraction(p.Alpha)))
	case tables.PaintVarSolid:
		c.fill(out, mask, c.color(p.PaletteIndex, fraction(p.Alpha)))
	case tables.PaintLinearGradient:
		c.gradient(out, mask, m, c.line(p.ColorLine.Extend, p.ColorLine.ColorStops), linear(p.X0, p.Y0, p.X1, p.Y1, p.X2, p.Y2))
	case tables.PaintVarLinearGradient:
		c.gradient(out, mask, m, c.line(p.ColorLine.Extend, fixed(p.ColorLine.ColorStops)), linear(p.X0, p.Y0, p.X1, p.Y1, p.X2, p.Y2))
	case tables.PaintRadialGradient:
		c.gradient(out, mask, m, c.line(p.ColorLine.Extend, p.ColorLine.ColorStops), radial(p.X0, p.Y0, p.Radius0, p.X1, p.Y1, p.Radius1, p.ColorLine.Extend))
	case tables.PaintVarRadialGradient:
		c.gradient(out, mask, m, c.line(p.ColorLine.Extend, fixed(p.ColorLine.ColorStops)), radial(p.X0, p.Y0, p.Radius0, p.X1, p.Y1, p.Radius1, p.ColorLine.Extend))
	case tables.PaintSweepGradient:
		c.gradient(out, mask, m, c.line(p.ColorLine.Extend, p.ColorLine.ColorStops), sweep(p.CenterX, p.CenterY, p.StartAngle, p.EndAngle))
	case tables.PaintVarSweepGradient:
		c.gradient(out, mask, m, c.line(p.ColorLine.Extend, fixed(p.ColorLine.ColorStops)), sweep(p.CenterX, p.CenterY, p.StartAngle, p.EndAngle))

	case tables.PaintTransform:
		t := p.Transform
		under(p.Paint, affine{float64(t.Xx), float64(t.Yx), float64(t.Xy), float64(t.Yy), float64(t.Dx), float64(t.Dy)})
	case tables.PaintVarTransform:
		t := p.Transform
		under(p.Paint, affine{float64(t.Xx), float64(t.Yx), float64(t.Xy), float64(t.Yy), float64(t.Dx), float64(t.Dy)})
	case tables.PaintTranslate:
		under(p.Paint, move(p.Dx, p.Dy))
	case tables.PaintVarTranslate:
		under(p.Paint, move(p.Dx, p.Dy))
	case tables.PaintScale:
		under(p.Paint, scaling(p.ScaleX, p.ScaleY))
	case tables.PaintVarScale:
		under(p.Paint, scaling(p.ScaleX, p.ScaleY))
	case tables.PaintScaleAroundCenter:
		under(p.Paint, around(scaling(p.ScaleX, p.ScaleY), p.CenterX, p.CenterY))
	case tables.PaintVarScaleAroundCenter:
		under(p.Paint, around(scaling(p.ScaleX, p.ScaleY), p.CenterX, p.CenterY))
	case tables.PaintScaleUniform:
		under(p.Paint, scaling(p.Scale, p.Scale))
	case tables.PaintVarScaleUniform:
		under(p.Paint, scaling(p.Scale, p.Scale))
	case tables.PaintScaleUniformAroundCenter:
		under(p.Paint, around(scaling(p.Scale, p.Scale), p.CenterX, p.CenterY))
	case tables.PaintVarScaleUniformAroundCenter:
		under(p.Paint, around(scaling(p.Scale, p.Scale), p.CenterX, p.CenterY))
	case tables.PaintRotate:
		under(p.Paint, rotation(p.Angle))
	case tables.PaintVarRotate:
		under(p.Paint, rotation(p.Angle))
	case tables.PaintRotateAroundCenter:
		under(p.Paint, around(rotation(p.Angle), p.CenterX, p.CenterY))
	case tables.PaintVarRotateAroundCenter:
		under(p.Paint, around(rotation(p.Angle), p.CenterX, p.CenterY))
	case tables.PaintSkew:
		under(p.Paint, skewing(p.XSkewAngle, p.YSkewAngle))
	case tables.PaintVarSkew:
		under(p.Paint, skewing(p.XSkewAngle, p.YSkewAngle))
	case tables.PaintSkewAroundCenter:
		under(p.Paint, around(skewing(p.XSkewAngle, p.YSkewAngle), p.CenterX, p.CenterY))
	case tables.PaintVarSkewAroundCenter:
		under(p.Paint, around(skewing(p.XSkewAngle, p.YSkewAngle), p.CenterX, p.CenterY))
	}
}

// fixed leaves out how the stops of a variable font can change.
func fixed(stops []tables.VarColorStop) []tables.ColorStop {
	out := make([]tables.ColorStop, len(stops))
	for i, s := range stops {
		out[i] = tables.ColorStop{StopOffset: s.StopOffset, PaletteIndex: s.PaletteIndex, Alpha: s.Alpha}
	}
	return out
}

// glyph returns the shape of an outline, as far as the mask lets it through.
func (c *colors) glyph(id font.GID, m affine, mask *image.Alpha) *image.Alpha {
	out := image.NewAlpha(c.bounds)
	o, ok := c.face.GlyphDataOutline(id)
	if !ok || len(o.Segments) == 0 {
		return out
	}
	w, h := c.bounds.Dx(), c.bounds.Dy()
	c.raster.Reset(w, h)
	pt := func(p opentype.SegmentPoint) (float32, float32) {
		x, y := m.apply(float64(p.X), float64(p.Y))
		// What is far away looks the same from here.
		far := func(v, size float64) float32 { return float32(max(-4*size, min(v, 5*size))) }
		return far(x-float64(c.bounds.Min.X), float64(w)), far(y-float64(c.bounds.Min.Y), float64(h))
	}
	trace(&c.raster, o.Segments, pt)
	c.raster.Draw(out, c.bounds, image.Opaque, image.Point{})
	if mask != nil {
		for i, v := range mask.Pix {
			out.Pix[i] = uint8(uint32(out.Pix[i]) * uint32(v) / 255)
		}
	}
	return out
}

// trace adds an outline to a rasterizer.
func trace(r *vector.Rasterizer, segments []opentype.Segment, pt func(opentype.SegmentPoint) (float32, float32)) {
	for i := range segments {
		s := &segments[i]
		ax, ay := pt(s.Args[0])
		switch s.Op {
		case opentype.SegmentOpMoveTo:
			if i > 0 {
				r.ClosePath()
			}
			r.MoveTo(ax, ay)
		case opentype.SegmentOpLineTo:
			r.LineTo(ax, ay)
		case opentype.SegmentOpQuadTo:
			bx, by := pt(s.Args[1])
			r.QuadTo(ax, ay, bx, by)
		case opentype.SegmentOpCubeTo:
			bx, by := pt(s.Args[1])
			cx, cy := pt(s.Args[2])
			r.CubeTo(ax, ay, bx, by, cx, cy)
		}
	}
	r.ClosePath()
}

// shade is a color with premultiplied alpha, from 0 to 1.
type shade [4]float64

// color returns an entry of the first palette.
func (c *colors) color(index uint16, alpha float64) shade {
	alpha = max(0, min(alpha, 1))
	if index == 0xffff || len(c.face.CPAL) == 0 || int(index) >= len(c.face.CPAL[0]) {
		return shade{0, 0, 0, alpha} // the color of the text, which is not known here
	}
	r := c.face.CPAL[0][index]
	alpha *= float64(r.Alpha) / 255
	return shade{float64(r.Red) / 255 * alpha, float64(r.Green) / 255 * alpha, float64(r.Blue) / 255 * alpha, alpha}
}

func (s shade) rgba(mask uint8) color.RGBA {
	v := func(i int) uint8 { return uint8(s[i]*float64(mask) + 0.5) }
	return color.RGBA{R: v(0), G: v(1), B: v(2), A: v(3)}
}

func (c *colors) fill(out *image.RGBA, mask *image.Alpha, s shade) {
	if mask == nil {
		draw.Draw(out, c.bounds, image.NewUniform(s.rgba(255)), image.Point{}, draw.Over)
		return
	}
	draw.DrawMask(out, c.bounds, image.NewUniform(s.rgba(255)), image.Point{}, mask, c.bounds.Min, draw.Over)
}

// colorLine are the colors of a gradient.
type colorLine struct {
	extend tables.Extend
	at     []float64 // in order
	shades []shade
}

func (c *colors) line(extend tables.Extend, stops []tables.ColorStop) (l colorLine) {
	l.extend = extend
	for _, s := range stops {
		at, sh := fraction(s.StopOffset), c.color(s.PaletteIndex, fraction(s.Alpha))
		i := len(l.at)
		for i > 0 && l.at[i-1] > at {
			i--
		}
		l.at = append(l.at[:i], append([]float64{at}, l.at[i:]...)...)
		l.shades = append(l.shades[:i], append([]shade{sh}, l.shades[i:]...)...)
	}
	return l
}

func (l *colorLine) color(t float64) shade {
	first, last := l.at[0], l.at[len(l.at)-1]
	if size := last - first; size > 0 && (t < first || t > last) {
		switch l.extend {
		case tables.ExtendRepeat:
			t = first + math.Mod(math.Mod(t-first, size)+size, size)
		case tables.ExtendReflect:
			if t = math.Mod(math.Mod(t-first, 2*size)+2*size, 2*size); t > size {
				t = 2*size - t
			}
			t += first
		}
	}
	if t <= first {
		return l.shades[0]
	}
	for i := 1; i < len(l.at); i++ {
		if t <= l.at[i] {
			a, b := l.shades[i-1], l.shades[i]
			f := (t - l.at[i-1]) / (l.at[i] - l.at[i-1])
			for k := range a {
				a[k] += (b[k] - a[k]) * f
			}
			return a
		}
	}
	return l.shades[len(l.shades)-1]
}

// position returns where on the color line a point of the glyph is, or false if nothing is painted there.
type position func(x, y float64) (t float64, ok bool)

func (c *colors) gradient(out *image.RGBA, mask *image.Alpha, m affine, l colorLine, at position) {
	back, ok := m.inverse()
	if !ok || len(l.at) == 0 || at == nil {
		return
	}
	for y := c.bounds.Min.Y; y < c.bounds.Max.Y; y++ {
		for x := c.bounds.Min.X; x < c.bounds.Max.X; x++ {
			through := uint8(255)
			if mask != nil {
				if through = mask.Pix[mask.PixOffset(x, y)]; through == 0 {
					continue
				}
			}
			t, ok := at(back.apply(float64(x)+0.5, float64(y)+0.5))
			if !ok || math.IsNaN(t) || math.IsInf(t, 0) {
				continue
			}
			s := l.color(t).rgba(through)
			p := out.Pix[out.PixOffset(x, y):][:4:4]
			rest := 255 - uint32(s.A)
			for i, v := range [4]uint8{s.R, s.G, s.B, s.A} {
				p[i] = uint8(min(255, uint32(v)+(uint32(p[i])*rest+127)/255))
			}
		}
	}
}

// linear goes from the first point to the second. The line to the third one tells in which direction the color stays the same.
func linear(x0, y0, x1, y1, x2, y2 int16) position {
	ax, ay := float64(x1)-float64(x0), float64(y1)-float64(y0)
	bx, by := float64(x2)-float64(x0), float64(y2)-float64(y0)
	// Across the line to the third point.
	nx, ny := by, -bx
	d := ax*nx + ay*ny
	if d == 0 {
		return nil
	}
	return func(x, y float64) (float64, bool) { return ((x-float64(x0))*nx + (y-float64(y0))*ny) / d, true }
}

// radial goes from one circle to another. Of all circles between and beyond them, the last one through a point counts.
func radial(x0, y0 int16, r0 uint16, x1, y1 int16, r1 uint16, _ tables.Extend) position {
	dx, dy, dr := float64(x1)-float64(x0), float64(y1)-float64(y0), float64(r1)-float64(r0)
	a := dx*dx + dy*dy - dr*dr
	if dx == 0 && dy == 0 && dr == 0 {
		return nil
	}
	return func(x, y float64) (float64, bool) {
		px, py, r := x-float64(x0), y-float64(y0), float64(r0)
		b, c := px*dx+py*dy+r*dr, px*px+py*py-r*r
		if math.Abs(a) < 1e-9 {
			if b == 0 {
				return 0, false
			}
			t := c / (2 * b)
			return t, r+t*dr >= 0
		}
		root := b*b - a*c
		if root < 0 {
			return 0, false
		}
		root = math.Sqrt(root)
		t0, t1 := (b+root)/a, (b-root)/a
		if t0 < t1 {
			t0, t1 = t1, t0
		}
		if r+t0*dr >= 0 {
			return t0, true
		}
		return t1, r+t1*dr >= 0
	}
}

// sweep goes around a point, against the clock from the right.
func sweep(cx, cy int16, start, end tables.Fixed214) position {
	// The angles are saved as half turns minus one.
	from, to := (fraction(start)+1)*math.Pi, (fraction(end)+1)*math.Pi
	if from == to {
		return nil
	}
	return func(x, y float64) (float64, bool) {
		a := math.Atan2(y-float64(cy), x-float64(cx))
		if a < 0 {
			a += 2 * math.Pi
		}
		return (a - from) / (to - from), true
	}
}

// compose combines two pictures, and leaves the result in back.
func compose(back, front *image.RGBA, mode tables.CompositeMode) {
	for i := 0; i+3 < len(back.Pix); i += 4 {
		b, f := back.Pix[i:i+4:i+4], front.Pix[i:i+4:i+4]
		ba, fa := float64(b[3])/255, float64(f[3])/255
		for k := range 4 {
			bv, fv := float64(b[k])/255, float64(f[k])/255 // premultiplied
			b[k] = uint8(max(0, min(combine(mode, bv, fv, ba, fa, k == 3), 1))*255 + 0.5)
		}
	}
}

func combine(mode tables.CompositeMode, b, f, ba, fa float64, alpha bool) float64 {
	switch mode {
	case tables.CompositeClear:
		return 0
	case tables.CompositeSrc:
		return f
	case tables.CompositeDest:
		return b
	case tables.CompositeDestOver:
		return b + f*(1-ba)
	case tables.CompositeSrcIn:
		return f * ba
	case tables.CompositeDestIn:
		return b * fa
	case tables.CompositeSrcOut:
		return f * (1 - ba)
	case tables.CompositeDestOut:
		return b * (1 - fa)
	case tables.CompositeSrcAtop:
		return f*ba + b*(1-fa)
	case tables.CompositeDestAtop:
		return b*fa + f*(1-ba)
	case tables.CompositeXor:
		return f*(1-ba) + b*(1-fa)
	case tables.CompositePlus:
		return f + b
	}
	if blend := blends[mode]; blend != nil && !alpha && ba > 0 && fa > 0 {
		return f*(1-ba) + b*(1-fa) + ba*fa*blend(b/ba, f/fa)
	}
	return f + b*(1-fa) // also for the modes that treat hue and lightness separately, which fonts hardly use
}

func overlay(b, f float64) float64 {
	if b <= 0.5 {
		return 2 * b * f
	}
	return 1 - 2*(1-b)*(1-f)
}

// blends mix a color of the backdrop with one in front.
var blends = map[tables.CompositeMode]func(b, f float64) float64{
	tables.CompositeScreen:   func(b, f float64) float64 { return b + f - b*f },
	tables.CompositeOverlay:  overlay,
	tables.CompositeDarken:   func(b, f float64) float64 { return min(b, f) },
	tables.CompositeLighten:  func(b, f float64) float64 { return max(b, f) },
	tables.CompositeMultiply: func(b, f float64) float64 { return b * f },
	tables.CompositeColorDodge: func(b, f float64) float64 {
		if b == 0 {
			return 0
		} else if f >= 1 {
			return 1
		}
		return min(1, b/(1-f))
	},
	tables.CompositeColorBurn: func(b, f float64) float64 {
		if b >= 1 {
			return 1
		} else if f <= 0 {
			return 0
		}
		return 1 - min(1, (1-b)/f)
	},
	tables.CompositeHardLight: func(b, f float64) float64 { return overlay(f, b) },
	tables.CompositeSoftLight: func(b, f float64) float64 {
		if f <= 0.5 {
			return b - (1-2*f)*b*(1-b)
		}
		d := math.Sqrt(b)
		if b <= 0.25 {
			d = ((16*b-12)*b + 4) * b
		}
		return b + (2*f-1)*(d-b)
	},
	tables.CompositeDifference: func(b, f float64) float64 { return math.Abs(b - f) },
	tables.CompositeExclusion:  func(b, f float64) float64 { return b + f - 2*b*f },
}
