package scene

import (
	"fmt"
	"image"
	"image/draw"

	"github.com/mcisback/go-react-gui/backend"
	"github.com/mcisback/go-react-gui/geom"
	"github.com/mcisback/go-react-gui/internal/glyph"
	"github.com/mcisback/go-react-gui/internal/text"
)

// images counts how many nodes show each bitmap.
type images struct {
	users map[*Bitmap]int
	freed int // changes when a bitmap lost its last user
}

func (i *images) retain(b *Bitmap) {
	if b != nil && b.Img != nil {
		i.users[b]++
	}
}

func (i *images) release(b *Bitmap) {
	if n, ok := i.users[b]; ok {
		if n == 1 {
			delete(i.users, b)
			i.freed++
		} else {
			i.users[b] = n - 1
		}
	}
}

type texture struct {
	handle backend.Texture
	source backend.Region
	failed bool // reported once, not tried again
}

// Canvas holds the drawing commands and textures of one native window. Several
// scenes can be painted on it, one above the other.
type Canvas struct {
	Commands []backend.Command

	images   *images
	textures backend.Textures
	limit    int
	report   func(error)
	scale    float64
	glyphs   []backend.Glyph // of all text commands
	atlas    *glyph.Atlas
	bitmaps  map[*Bitmap]*texture
	freed    int
}

// NewCanvas returns a canvas whose textures are no larger than limit, if that is
// not 0.
func (h *Host) NewCanvas(t backend.Textures, limit int, report func(error)) *Canvas {
	return &Canvas{
		images: &h.images, textures: t, limit: limit, report: report, scale: 1,
		atlas:   glyph.NewAtlas(t, h.text.Fonts, limit),
		bitmaps: map[*Bitmap]*texture{},
	}
}

// Paint replaces the commands. draw calls Scene.Paint for each scene. It may be
// called twice.
func (c *Canvas) Paint(scale float64, draw func()) {
	if scale != c.scale {
		c.scale = scale
		c.atlas.Reset()
	}
	for range 2 {
		clear(c.Commands)
		c.Commands, c.glyphs = c.Commands[:0], c.glyphs[:0]
		draw()
		if !c.atlas.Full() {
			break
		}
		// Start over without the glyphs that are not in use anymore.
		c.atlas.Reset()
	}
	atlas, err := c.atlas.Upload()
	if err != nil {
		c.report(fmt.Errorf("text cannot be shown: %w", err))
	}
	for i := range c.Commands {
		if c.Commands[i].Kind != backend.KindImage {
			c.Commands[i].Texture = atlas
		}
	}
	if c.freed != c.images.freed {
		c.freed = c.images.freed
		for b, t := range c.bitmaps {
			if c.images.users[b] == 0 {
				if t.handle != 0 {
					c.textures.DestroyTexture(t.handle)
				}
				delete(c.bitmaps, b)
			}
		}
	}
}

// Lost notes that all textures do not exist anymore.
func (c *Canvas) Lost() {
	c.atlas.Lost()
	for _, t := range c.bitmaps {
		t.handle = 0
	}
}

// Close destroys all textures.
func (c *Canvas) Close() {
	c.atlas.Close()
	for _, t := range c.bitmaps {
		if t.handle != 0 {
			c.textures.DestroyTexture(t.handle)
		}
	}
	clear(c.bitmaps)
}

func (c *Canvas) add(cmd backend.Command) { c.Commands = append(c.Commands, cmd) }

func (c *Canvas) text(r geom.Rect, baseline float64, line text.Line, size float64, color backend.Color) {
	first := len(c.glyphs)
	c.glyphs = c.atlas.Append(c.glyphs, line.Glyphs, size, c.scale, r.X*c.scale, baseline*c.scale)
	c.add(backend.Command{
		Kind: backend.KindText, Rect: r, Text: line.Text, Color: color,
		Glyphs: c.glyphs[first:len(c.glyphs):len(c.glyphs)],
	})
}

// texture returns the texture of a bitmap, or 0 if it cannot be shown.
func (c *Canvas) texture(b *Bitmap) (backend.Texture, backend.Region) {
	if b == nil || b.Img == nil || b.Img.Bounds().Empty() {
		return 0, backend.Region{}
	}
	t := c.bitmaps[b]
	if t == nil {
		t = &texture{}
		c.bitmaps[b] = t
	}
	if t.failed || t.handle != 0 {
		return t.handle, t.source
	}
	size := b.Img.Bounds().Size()
	var err error
	if largest := max(size.X, size.Y) + 2; c.limit > 0 && largest > c.limit {
		err = fmt.Errorf("the backend supports at most %d pixels per side", c.limit-2)
	} else {
		t.handle, err = c.textures.CreateTexture(padded(b.Img))
		t.source = backend.Region{X: 1, Y: 1, W: uint16(size.X), H: uint16(size.Y)}
	}
	if err != nil {
		t.failed, t.handle = true, 0
		c.report(fmt.Errorf("image of %d by %d pixels cannot be shown: %w", size.X, size.Y, err))
	}
	return t.handle, t.source
}

// padded returns a copy of an image whose edge pixels are repeated once on each
// side, so that filtering does not mix the edges with anything else.
func padded(img image.Image) *image.RGBA {
	b := img.Bounds()
	w, h := b.Dx(), b.Dy()
	out := image.NewRGBA(image.Rect(0, 0, w+2, h+2))
	draw.Draw(out, image.Rect(1, 1, w+1, h+1), img, b.Min, draw.Src)
	for y := 1; y <= h; y++ {
		row := out.Pix[y*out.Stride:]
		copy(row[:4], row[4:8])
		copy(row[4*(w+1):4*(w+2)], row[4*w:4*(w+1)])
	}
	copy(out.Pix[:out.Stride], out.Pix[out.Stride:])
	copy(out.Pix[(h+1)*out.Stride:], out.Pix[h*out.Stride:(h+1)*out.Stride])
	return out
}

// Paint draws the scene with its top-left corner at x, y.
func (s *Scene) Paint(c *Canvas, x, y float64) {
	s.paintDirty = false
	p := painter{scene: s, canvas: c}
	if len(c.Commands) > 0 {
		// Another scene was painted before and may have left its clip.
		c.add(backend.Command{Kind: backend.KindClip, Rect: geom.Rect{X: x, Y: y, W: s.w, H: s.h}})
	}
	p.node(s.Root, x, y, inherited{clip: geom.Rect{X: x, Y: y, W: s.w, H: s.h}, opacity: 1})
}
