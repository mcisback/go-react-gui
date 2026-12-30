package backendtest

import (
	"fmt"
	"image"
	"image/color"
	"image/draw"

	"github.com/mcisback/go-react-gui/backend"
	"github.com/mcisback/go-react-gui/geom"
)

var (
	white = backend.Color{R: 255, G: 255, B: 255, A: 255}
	red   = backend.Color{R: 255, A: 255}
	green = backend.Color{G: 255, A: 255}
	blue  = backend.Color{B: 255, A: 255}
	none  = backend.Color{}
)

// pixel is an expected color with premultiplied alpha.
type pixel struct {
	x, y int
	want backend.Color
}

// tolerance allows for the rounding of different GPUs.
const tolerance = 3

func fill(x, y, w, h float64, c backend.Color) backend.Command {
	return backend.Command{Kind: backend.KindFill, Rect: geom.Rect{X: x, Y: y, W: w, H: h}, Color: c}
}

func (p *probe) capture(scale float64, commands ...backend.Command) (*image.RGBA, error) {
	return p.host.(backend.Capturer).Capture(commands, 64, 64, scale)
}

func compare(img *image.RGBA, pixels []pixel) error {
	for _, px := range pixels {
		c := img.RGBAAt(px.x, px.y)
		for _, d := range [...]int{int(c.R) - int(px.want.R), int(c.G) - int(px.want.G), int(c.B) - int(px.want.B), int(c.A) - int(px.want.A)} {
			if d < -tolerance || d > tolerance {
				return fmt.Errorf("pixel (%d, %d) is %v, want %v", px.x, px.y, c, px.want)
			}
		}
	}
	return nil
}

func (p *probe) pixelSteps() []step {
	check := func(name string, scale float64, commands func() ([]backend.Command, error), pixels ...pixel) step {
		return step{"pixels: " + name, func() (bool, error) {
			c, err := commands()
			if err != nil {
				return true, err
			}
			img, err := p.capture(scale, c...)
			if err != nil {
				return true, err
			}
			return true, compare(img, pixels)
		}}
	}
	list := func(c ...backend.Command) func() ([]backend.Command, error) {
		return func() ([]backend.Command, error) { return c, nil }
	}
	r := geom.Rect{X: 8, Y: 8, W: 40, H: 40}

	return []step{
		check("empty frame is transparent", 1, list(), pixel{0, 0, none}, pixel{63, 63, none}),
		check("fill has sharp edges", 1, list(fill(8, 8, 10, 10, red)),
			pixel{8, 8, red}, pixel{17, 17, red}, pixel{7, 12, none}, pixel{18, 12, none}, pixel{12, 7, none}, pixel{12, 18, none}),
		check("scale", 2, list(fill(4, 4, 5, 5, red)),
			pixel{8, 8, red}, pixel{17, 17, red}, pixel{7, 12, none}, pixel{18, 12, none}),
		check("adjacent boxes touch at fractional scales", 1.5, list(fill(0, 0, 9, 40, red), fill(9, 0, 9, 40, red)),
			pixel{12, 20, red}, pixel{13, 20, red}, pixel{14, 20, red}, pixel{26, 20, red}, pixel{27, 20, none}),
		check("order and blending", 1, list(fill(0, 0, 64, 64, blue), fill(0, 0, 32, 64, red), fill(0, 0, 64, 32, white.WithAlpha(0.5))),
			pixel{40, 50, blue}, pixel{10, 50, red}, pixel{10, 10, backend.Color{R: 255, G: 128, B: 128, A: 255}}),
		check("translucent colors are not premultiplied", 1, list(fill(0, 0, 64, 64, red.WithAlpha(0.5))),
			pixel{30, 30, backend.Color{R: 128, A: 128}}),
		check("rounded corners", 1, list(backend.Command{Kind: backend.KindFill, Rect: r, Radius: 14, Color: red}),
			pixel{9, 9, none}, pixel{46, 46, none}, pixel{14, 14, red}, pixel{28, 8, red}, pixel{8, 28, red}),
		check("stroke", 1, list(backend.Command{Kind: backend.KindStroke, Rect: r, Radius: 8, Width: 2, Color: red}),
			pixel{28, 7, none}, pixel{28, 8, red}, pixel{28, 9, red}, pixel{28, 10, none}, pixel{28, 28, none}, pixel{8, 8, none}),
		check("thin strokes stay visible", 1, list(backend.Command{Kind: backend.KindStroke, Rect: r, Width: 0.1, Color: red}),
			pixel{28, 8, red}, pixel{28, 9, none}),
		check("vertical gradient", 1, list(backend.Command{Kind: backend.KindFill, Rect: geom.Rect{W: 64, H: 64},
			Gradient: backend.GradientVertical, Color: red, ColorTo: blue}),
			pixel{5, 0, backend.Color{R: 253, B: 2, A: 255}}, pixel{50, 32, backend.Color{R: 126, B: 129, A: 255}}, pixel{5, 63, backend.Color{R: 2, B: 253, A: 255}}),
		check("horizontal gradient", 1, list(backend.Command{Kind: backend.KindFill, Rect: geom.Rect{W: 64, H: 64},
			Gradient: backend.GradientHorizontal, Color: red, ColorTo: blue}),
			pixel{0, 5, backend.Color{R: 253, B: 2, A: 255}}, pixel{63, 5, backend.Color{R: 2, B: 253, A: 255}}),
		check("clip is replaced, not combined", 1, list(
			backend.Command{Kind: backend.KindClip, Rect: geom.Rect{W: 20, H: 64}}, fill(0, 0, 64, 32, red),
			backend.Command{Kind: backend.KindClip, Rect: geom.Rect{X: 30, W: 34, H: 64}}, fill(0, 32, 64, 32, green)),
			pixel{19, 10, red}, pixel{20, 10, none}, pixel{40, 10, none}, pixel{40, 40, green}, pixel{29, 40, none}, pixel{10, 40, none}),
		check("clip does not leak into the next frame", 1, list(fill(0, 0, 64, 64, red)), pixel{0, 63, red}, pixel{63, 0, red}),
		check("image", 1, func() ([]backend.Command, error) {
			// Green, surrounded by its own padding, next to something else.
			img := solid(8, 4, color.RGBA{255, 0, 0, 255})
			draw.Draw(img, image.Rect(0, 0, 4, 4), image.NewUniform(color.RGBA{0, 255, 0, 255}), image.Point{}, draw.Src)
			t, err := p.host.CreateTexture(img)
			src := backend.Region{X: 1, Y: 1, W: 2, H: 2}
			return []backend.Command{
				{Kind: backend.KindImage, Rect: geom.Rect{X: 4, Y: 4, W: 20, H: 10}, Texture: t, Source: src, Color: white},
				{Kind: backend.KindImage, Rect: geom.Rect{X: 34, Y: 4, W: 20, H: 10}, Texture: t, Source: src, Color: white.WithAlpha(0.5)},
			}, err
		}, pixel{4, 4, green}, pixel{23, 13, green}, pixel{25, 8, none}, pixel{14, 15, none}, pixel{44, 9, backend.Color{G: 128, A: 128}}),
		check("glyphs are copied exactly", 2, func() ([]backend.Command, error) {
			img := solid(8, 8, opaque)
			img.SetRGBA(5, 5, color.RGBA{})
			img.SetRGBA(6, 5, color.RGBA{128, 128, 128, 128})
			t, err := p.host.CreateTexture(img)
			return []backend.Command{
				// Shapes may use the white corner of the same texture.
				{Kind: backend.KindFill, Rect: geom.Rect{X: 20, Y: 20, W: 5, H: 5}, Texture: t, Color: blue},
				{Kind: backend.KindText, Texture: t, Color: red, Glyphs: []backend.Glyph{
					{X: 10, Y: 11, Source: backend.Region{X: 4, Y: 4, W: 3, H: 3}},
					{X: 30, Y: 11, Source: backend.Region{X: 4, Y: 4, W: 1, H: 1}},
				}},
			}, err
		}, pixel{10, 11, red}, pixel{11, 12, none}, pixel{12, 12, backend.Color{R: 128, A: 128}}, pixel{12, 13, red}, pixel{13, 13, none},
			pixel{9, 11, none}, pixel{30, 11, red}, pixel{31, 11, none}, pixel{30, 12, none}, pixel{45, 45, blue}),
		check("updated texture", 1, func() ([]backend.Command, error) {
			t, err := p.host.CreateTexture(solid(6, 6, opaque))
			if err == nil {
				err = p.host.UpdateTexture(t, 3, 2, solid(1, 2, color.RGBA{}))
			}
			return []backend.Command{{Kind: backend.KindText, Texture: t, Color: red, Glyphs: []backend.Glyph{{Source: backend.Region{W: 6, H: 6}}}}}, err
		}, pixel{2, 2, red}, pixel{3, 2, none}, pixel{3, 3, none}, pixel{3, 4, red}, pixel{4, 2, red}),
		{"pixels: shadow", func() (bool, error) {
			img, err := p.capture(1, backend.Command{Kind: backend.KindShadow, Rect: geom.Rect{X: 20, Y: 20, W: 24, H: 24}, Width: 10, Color: red})
			if err != nil {
				return true, err
			}
			prev := uint8(0)
			for x := 5; x <= 31; x++ {
				a := img.RGBAAt(x, 32).A
				if a < prev {
					return true, fmt.Errorf("the shadow gets weaker towards the center at x=%d", x)
				}
				prev = a
			}
			if e := img.RGBAAt(20, 32).A; img.RGBAAt(6, 32).A != 0 || e < 90 || e > 170 || prev < 240 {
				return true, fmt.Errorf("the shadow has alpha %d at the edge and %d in the center", e, prev)
			}
			return true, nil
		}},
	}
}
