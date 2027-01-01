// Package glyph draws glyphs into a texture from which backends copy them.
package glyph

import (
	"image"
	"image/draw"
	"math"

	"github.com/go-text/typesetting/font"
	"github.com/go-text/typesetting/font/opentype"
	"golang.org/x/image/vector"

	"github.com/mcisback/go-react-gui/backend"
	"github.com/mcisback/go-react-gui/internal/text"
)

const (
	initialSize = 512
	maximalSize = 4096
	// Glyphs are drawn at this many horizontal positions within a pixel, which
	// keeps the spacing of small text even.
	subPositions = 4
)

type key struct {
	id   font.GID
	face uint16
	sub  uint8
	size float32 // physical pixels
}

type entry struct {
	source backend.Region // empty if there is nothing to draw
	dx, dy int32          // from the baseline position to the top-left corner
	color  bool           // a picture with colors of its own
}

// Atlas is a texture with glyphs of all fonts and sizes in use. Its top-left corner
// is white, as backend.Command.Texture asks for.
type Atlas struct {
	textures backend.Textures
	fonts    *text.Fonts
	limit    int

	texture backend.Texture
	created int // size of the texture
	img     *image.Alpha
	entries map[key]entry
	dirty   image.Rectangle // not uploaded yet
	colors  *image.RGBA     // of the same size, for glyphs with colors; nil if there are none

	// Glyphs are placed from left to right in rows.
	x, y, row int
	full      bool

	raster vector.Rasterizer
}

// NewAtlas returns an empty atlas. limit is the maximal texture size, or 0.
func NewAtlas(t backend.Textures, f *text.Fonts, limit int) *Atlas {
	if limit <= 0 {
		limit = maximalSize
	}
	size := min(initialSize, limit)
	a := &Atlas{textures: t, fonts: f, limit: min(limit, maximalSize), img: image.NewAlpha(image.Rect(0, 0, size, size))}
	a.Reset()
	return a
}

// Reset forgets all glyphs.
func (a *Atlas) Reset() {
	clear(a.img.Pix)
	a.entries, a.colors = map[key]entry{}, nil
	a.x, a.y, a.row, a.full = 4, 0, 4, false
	for y := range 3 {
		for x := range 3 {
			a.img.Pix[y*a.img.Stride+x] = 0xff
		}
	}
	a.dirty = a.img.Rect
}

// Full reports whether glyphs were left out since the last Reset for want of room.
func (a *Atlas) Full() bool { return a.full }

// Append adds the glyphs of a line whose baseline starts at x, y in physical pixels. Those with colors of their own are returned
// separately, because they must not be drawn in the color of the text.
func (a *Atlas) Append(out []backend.Glyph, glyphs []text.Glyph, size, scale, x, y float64) (all, colored []backend.Glyph) {
	px := float32(size * scale)
	y = math.Floor(y + 0.5) // whole-pixel baselines keep horizontal stems sharp
	for i := range glyphs {
		g := &glyphs[i]
		pos := math.Floor((x+float64(g.X)*scale)*subPositions + 0.5)
		whole := math.Floor(pos / subPositions)
		k := key{g.ID, g.Face, uint8(pos - whole*subPositions), px}
		e, ok := a.entries[k]
		if !ok {
			e = a.draw(k)
			a.entries[k] = e
		}
		if e.source.W > 0 {
			c := backend.Glyph{X: int32(whole) + e.dx, Y: int32(y+math.Floor(float64(g.Y)*scale+0.5)) + e.dy, Source: e.source}
			if e.color {
				colored = append(colored, c)
			} else {
				out = append(out, c)
			}
		}
	}
	return out, colored
}

func (a *Atlas) draw(k key) entry {
	face := a.fonts.Faces[k.face]
	scale := k.size / float32(face.Upem())
	shift := float32(k.sub) / subPositions
	if img := picture(face, k.id, scale, shift, a.limit); img != nil {
		return a.addPicture(img)
	}
	outline, ok := face.GlyphDataOutline(k.id)
	if !ok || len(outline.Segments) == 0 {
		return entry{}
	}
	minX, minY, maxX, maxY := float32(math.MaxFloat32), float32(math.MaxFloat32), float32(-math.MaxFloat32), float32(-math.MaxFloat32)
	for i := range outline.Segments {
		for _, p := range outline.Segments[i].ArgsSlice() {
			x, y := p.X*scale+shift, -p.Y*scale
			minX, minY, maxX, maxY = min(minX, x), min(minY, y), max(maxX, x), max(maxY, y)
		}
	}
	// A glyph that cannot fit into any texture is not drawn. Checked before the conversion to integers, which extreme sizes
	// overflow. The comparisons are false for NaN.
	if most := float32(a.limit - 2); !(maxX-minX < most && maxY-minY < most && max(-minX, maxX, -minY, maxY) < 1<<24) {
		return entry{}
	}
	x0, y0 := floor(minX), floor(minY)
	w, h := floor(maxX)+1-x0, floor(maxY)+1-y0
	at, ok := a.place(w, h)
	if !ok {
		a.full = true
		return entry{}
	}

	a.raster.Reset(w, h)
	trace(&a.raster, outline.Segments, func(p opentype.SegmentPoint) (float32, float32) {
		return p.X*scale + shift - float32(x0), -p.Y*scale - float32(y0)
	})
	r := image.Rect(at.X, at.Y, at.X+w, at.Y+h)
	a.raster.Draw(a.img, r, image.Opaque, image.Point{})
	a.dirty = a.dirty.Union(r)
	return entry{
		source: backend.Region{X: uint16(at.X), Y: uint16(at.Y), W: uint16(w), H: uint16(h)},
		dx:     int32(x0), dy: int32(y0),
	}
}

func (a *Atlas) addPicture(img *image.RGBA) entry {
	w, h := img.Rect.Dx(), img.Rect.Dy()
	at, ok := a.place(w, h)
	if !ok {
		a.full = true
		return entry{}
	}
	if a.colors == nil {
		a.colors = image.NewRGBA(a.img.Rect)
	}
	r := image.Rect(at.X, at.Y, at.X+w, at.Y+h)
	draw.Draw(a.colors, r, img, img.Rect.Min, draw.Src)
	a.dirty = a.dirty.Union(r)
	return entry{
		source: backend.Region{X: uint16(at.X), Y: uint16(at.Y), W: uint16(w), H: uint16(h)},
		dx:     int32(img.Rect.Min.X), dy: int32(img.Rect.Min.Y), color: true,
	}
}

func floor(v float32) int { return int(math.Floor(float64(v))) }

// place finds room for a glyph with a gap of one pixel, enlarging the atlas if
// necessary. Existing glyphs keep their places.
func (a *Atlas) place(w, h int) (image.Point, bool) {
	for {
		size := a.img.Rect.Dx()
		if a.x+w+1 > size && a.x > 0 {
			a.x, a.y, a.row = 0, a.y+a.row, 0
		}
		if w+1 <= size && a.y+h+1 <= size {
			at := image.Pt(a.x, a.y)
			a.x += w + 1
			a.row = max(a.row, h+1)
			return at, true
		}
		if 2*size > a.limit {
			return image.Point{}, false
		}
		larger := image.NewAlpha(image.Rect(0, 0, 2*size, 2*size))
		for y := range size {
			copy(larger.Pix[y*larger.Stride:], a.img.Pix[y*a.img.Stride:][:size])
		}
		if a.colors != nil {
			colors := image.NewRGBA(larger.Rect)
			draw.Draw(colors, a.colors.Rect, a.colors, image.Point{}, draw.Src)
			a.colors = colors
		}
		a.img, a.dirty = larger, larger.Rect
	}
}

// Upload brings the texture up to date and returns it. It may differ from the one
// returned before.
func (a *Atlas) Upload() (backend.Texture, error) {
	size := a.img.Rect.Dx()
	if a.texture != 0 && a.created != size {
		a.textures.DestroyTexture(a.texture)
		a.texture = 0
	}
	var err error
	if a.texture == 0 {
		a.texture, err = a.textures.CreateTexture(a.pixels(a.img.Rect))
		a.created = size
	} else if !a.dirty.Empty() {
		err = a.textures.UpdateTexture(a.texture, a.dirty.Min.X, a.dirty.Min.Y, a.pixels(a.dirty))
	}
	a.dirty = image.Rectangle{}
	return a.texture, err
}

// pixels returns a part of the atlas in white with premultiplied alpha.
func (a *Atlas) pixels(r image.Rectangle) *image.RGBA {
	out := image.NewRGBA(image.Rect(0, 0, r.Dx(), r.Dy()))
	i := 0
	for y := r.Min.Y; y < r.Max.Y; y++ {
		for _, v := range a.img.Pix[a.img.PixOffset(r.Min.X, y):][:r.Dx()] {
			out.Pix[i], out.Pix[i+1], out.Pix[i+2], out.Pix[i+3] = v, v, v, v
			i += 4
		}
	}
	if a.colors != nil { // at places of their own, where there is nothing else
		draw.Draw(out, out.Rect, a.colors, r.Min, draw.Over)
	}
	return out
}

// Lost notes that the texture does not exist anymore.
func (a *Atlas) Lost() { a.texture = 0 }

// Close destroys the texture.
func (a *Atlas) Close() {
	if a.texture != 0 {
		a.textures.DestroyTexture(a.texture)
		a.texture = 0
	}
}
