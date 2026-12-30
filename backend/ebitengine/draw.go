package ebitengine

import (
	"errors"
	"fmt"
	"image"

	"github.com/hajimehoshi/ebiten/v2"

	"github.com/mcisback/go-react-gui/backend"
	"github.com/mcisback/go-react-gui/backend/mesh"
)

// drawer owns the textures and translates commands into Ebitengine draw calls.
type drawer struct {
	builder  mesh.Builder
	vertices []ebiten.Vertex
	textures map[backend.Texture]*ebiten.Image
	next     backend.Texture
	white    *ebiten.Image // for commands without a texture
}

func newDrawer() *drawer { return &drawer{textures: map[backend.Texture]*ebiten.Image{}} }

func (d *drawer) close() {
	for _, t := range d.textures {
		t.Deallocate()
	}
	clear(d.textures)
}

// CreateTexture implements backend.Textures.
func (d *drawer) CreateTexture(img *image.RGBA) (backend.Texture, error) {
	if img == nil || img.Rect.Empty() {
		return 0, errors.New("empty image")
	}
	if s := img.Rect.Size(); max(s.X, s.Y) > maxTextureSize {
		return 0, errors.New("image too large") // Ebitengine would panic later on
	}
	d.next++
	d.textures[d.next] = ebiten.NewImageFromImage(img)
	return d.next, nil
}

// UpdateTexture implements backend.Textures.
func (d *drawer) UpdateTexture(t backend.Texture, x, y int, img *image.RGBA) error {
	r := image.Rectangle{Min: image.Pt(x, y), Max: image.Pt(x, y).Add(img.Rect.Size())}
	dst := d.textures[t]
	if dst == nil || !r.In(dst.Bounds()) || img.Stride != 4*img.Rect.Dx() {
		return fmt.Errorf("no texture %d with the area %v", t, r)
	}
	dst.SubImage(r).(*ebiten.Image).WritePixels(img.Pix)
	return nil
}

// DestroyTexture implements backend.Textures.
func (d *drawer) DestroyTexture(t backend.Texture) {
	if img := d.textures[t]; img != nil {
		img.Deallocate()
		delete(d.textures, t)
	}
}

// Capture implements backend.Capturer.
func (d *drawer) Capture(commands []backend.Command, w, h int, scale float64) (*image.RGBA, error) {
	if w <= 0 || h <= 0 || max(w, h) > maxTextureSize {
		return nil, errors.New("invalid size")
	}
	off := ebiten.NewImage(w, h)
	defer off.Deallocate()
	d.draw(off, commands, scale)
	out := image.NewRGBA(image.Rect(0, 0, w, h))
	off.ReadPixels(out.Pix)
	return out, nil
}

func (d *drawer) draw(screen *ebiten.Image, commands []backend.Command, scale float64) {
	size := screen.Bounds().Size()
	d.builder.Build(commands, scale, size.X, size.Y)
	d.vertices = d.vertices[:0]
	for _, v := range d.builder.Vertices {
		d.vertices = append(d.vertices, ebiten.Vertex{
			DstX: v.X, DstY: v.Y, SrcX: v.U, SrcY: v.V,
			ColorR: v.R, ColorG: v.G, ColorB: v.B, ColorA: v.A,
		})
	}
	for _, b := range d.builder.Batches {
		target := screen
		if b.Clip != screen.Bounds() {
			target = screen.SubImage(b.Clip).(*ebiten.Image)
		}
		op := &ebiten.DrawTrianglesOptions{ColorScaleMode: ebiten.ColorScaleModePremultipliedAlpha}
		if b.Scaled {
			op.Filter = ebiten.FilterLinear
		}
		target.DrawTriangles32(d.vertices, d.builder.Indices[b.First:b.Last], d.texture(b.Texture), op)
	}
}

func (d *drawer) texture(t backend.Texture) *ebiten.Image {
	if img := d.textures[t]; img != nil {
		return img
	}
	if d.white == nil {
		d.white = ebiten.NewImage(3, 3)
		pix := make([]byte, 4*3*3)
		for i := range pix {
			pix[i] = 0xff
		}
		d.white.WritePixels(pix)
	}
	return d.white
}
