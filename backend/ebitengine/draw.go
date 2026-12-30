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
	compositor *mesh.Compositor
	targets    map[mesh.Target]*ebiten.Image
	nextTarget mesh.Target
	window     *ebiten.Image // while drawing

	vertices []ebiten.Vertex
	indices  []uint32
	textures map[backend.Texture]*ebiten.Image
	next     backend.Texture
	white    *ebiten.Image // for commands without a texture
}

func newDrawer() *drawer {
	d := &drawer{textures: map[backend.Texture]*ebiten.Image{}, targets: map[mesh.Target]*ebiten.Image{}}
	d.compositor = mesh.NewCompositor(d)
	return d
}

func (d *drawer) close() {
	d.compositor.Close()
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
	d.compositor.TextureChanged()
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
	if err := d.draw(off, commands, scale); err != nil {
		return nil, err
	}
	out := image.NewRGBA(image.Rect(0, 0, w, h))
	off.ReadPixels(out.Pix)
	return out, nil
}

func (d *drawer) draw(screen *ebiten.Image, commands []backend.Command, scale float64) error {
	size := screen.Bounds().Size()
	d.window = screen
	defer func() { d.window = nil }()
	return d.compositor.Render(0, commands, scale, size.X, size.Y)
}

// NewTarget implements mesh.Device.
func (d *drawer) NewTarget(w, h int) (mesh.Target, error) {
	if max(w, h) > maxTextureSize {
		return 0, fmt.Errorf("a layer of %d by %d pixels is too large", w, h)
	}
	d.nextTarget++
	d.targets[d.nextTarget] = ebiten.NewImage(w, h)
	return d.nextTarget, nil
}

// FreeTarget implements mesh.Device.
func (d *drawer) FreeTarget(t mesh.Target) {
	if img := d.targets[t]; img != nil {
		img.Deallocate()
		delete(d.targets, t)
	}
}

// Clear implements mesh.Device.
func (d *drawer) Clear(t mesh.Target) { d.target(t).Clear() }

func (d *drawer) target(t mesh.Target) *ebiten.Image {
	if t == 0 {
		return d.window
	}
	return d.targets[t]
}

// Draw implements mesh.Device.
func (d *drawer) Draw(c mesh.Draw) {
	target := d.target(c.To)
	if c.Clip != target.Bounds() {
		target = target.SubImage(c.Clip).(*ebiten.Image)
	}
	source := d.targets[c.From]
	if source == nil {
		source = d.texture(c.Texture)
	}
	dx, dy := float32(c.Offset.X), float32(c.Offset.Y)
	d.vertices = d.vertices[:0]
	for i := range c.Vertices {
		v := &c.Vertices[i]
		d.vertices = append(d.vertices, ebiten.Vertex{
			DstX: v.X + dx, DstY: v.Y + dy, SrcX: v.U, SrcY: v.V,
			ColorR: v.R, ColorG: v.G, ColorB: v.B, ColorA: v.A,
		})
	}
	indices := c.Indices
	if c.Base != 0 {
		d.indices = d.indices[:0]
		for _, i := range c.Indices {
			d.indices = append(d.indices, i-c.Base)
		}
		indices = d.indices
	}
	op := &ebiten.DrawTrianglesOptions{ColorScaleMode: ebiten.ColorScaleModePremultipliedAlpha, DisableMipmaps: c.From != 0}
	if c.Filter {
		op.Filter = ebiten.FilterLinear
	}
	if c.Add {
		op.Blend = ebiten.BlendLighter
	}
	target.DrawTriangles32(d.vertices, indices, source, op)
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
