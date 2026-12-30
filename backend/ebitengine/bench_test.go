package ebitengine

import (
	"image"
	"testing"

	"github.com/hajimehoshi/ebiten/v2"

	"github.com/mcisback/go-react-gui/backend"
	"github.com/mcisback/go-react-gui/geom"
)

// BenchmarkDraw measures how long it takes to translate a frame with 1000 cards
// (3000 commands) and to submit it, and how long including the work of the GPU.
func BenchmarkDraw(b *testing.B) {
	if mode != "loop" {
		b.Skip("needs GOREACTGUI_GUI=loop and a display")
	}
	d := newDrawer()
	atlas := image.NewRGBA(image.Rect(0, 0, 512, 512))
	for i := range atlas.Pix {
		atlas.Pix[i] = 0xff
	}
	t, err := d.CreateTexture(atlas)
	if err != nil {
		b.Fatal(err)
	}
	var glyphs []backend.Glyph
	var commands []backend.Command
	for i := range 1000 {
		r := geom.Rect{X: float64(i%25) * 50, Y: float64(i/25) * 20, W: 46, H: 18}
		first := len(glyphs)
		for g := range 5 {
			glyphs = append(glyphs, backend.Glyph{X: int32(r.X) + int32(4+7*g), Y: int32(r.Y) + 4, Source: backend.Region{X: uint16(10 * g), Y: 10, W: 6, H: 9}})
		}
		commands = append(commands,
			backend.Command{Kind: backend.KindFill, Rect: r, Radius: 4, Texture: t, Color: backend.Color{R: 200, A: 255}},
			backend.Command{Kind: backend.KindStroke, Rect: r, Radius: 4, Width: 1, Texture: t, Color: backend.Color{A: 255}},
			backend.Command{Kind: backend.KindText, Texture: t, Glyphs: glyphs[first:], Color: backend.Color{A: 255}})
	}
	screen := ebiten.NewImageWithOptions(image.Rect(0, 0, 1280, 800), &ebiten.NewImageOptions{Unmanaged: true})
	defer screen.Deallocate()
	pixel := make([]byte, 4)
	for _, wait := range []bool{false, true} {
		b.Run(map[bool]string{false: "submit", true: "submit+render"}[wait], func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				screen.Clear()
				d.draw(screen, commands, 1)
				// Ebitengine queues commands until the end of a frame. Reading
				// a pixel executes them.
				if !wait {
					b.StopTimer()
				}
				screen.SubImage(image.Rect(0, 0, 1, 1)).(*ebiten.Image).ReadPixels(pixel)
				b.StartTimer()
			}
		})
	}
}
