package backendtest

import (
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"math"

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

func fade(angle float64, from, to backend.Color) *backend.Gradient {
	return &backend.Gradient{Angle: angle, Stops: []backend.GradientStop{{Color: from}, {Color: to, At: 1}}}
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

	steps := []step{
		check("empty frame is transparent", 1, list(), pixel{0, 0, none}, pixel{63, 63, none}),
		check("mesh", 2, list(backend.Command{Kind: backend.KindMesh, Color: white, Mesh: &backend.Mesh{
			Vertices: []backend.MeshVertex{{X: 4, Y: 4, Color: red}, {X: 24, Y: 4, Color: red}, {X: 4, Y: 24, Color: red}, {X: 24, Y: 24, Color: red}},
			Indices:  []uint32{0, 1, 2, 1, 2, 3},
		}}), pixel{9, 9, red}, pixel{30, 30, red}, pixel{46, 46, red}, pixel{6, 20, none}, pixel{50, 20, none}),
		check("mesh colors fade", 1, list(backend.Command{Kind: backend.KindMesh, Color: backend.Color{A: 128}, Mesh: &backend.Mesh{
			Vertices: []backend.MeshVertex{{X: 0, Y: 0, Color: red}, {X: 64, Y: 0, Color: red}, {X: 0, Y: 64, Color: backend.Color{R: 255}}, {X: 64, Y: 64, Color: backend.Color{R: 255}}},
			Indices:  []uint32{0, 1, 2, 1, 2, 3},
		}}), pixel{32, 0, backend.Color{R: 127, A: 127}}, pixel{32, 32, backend.Color{R: 63, A: 63}}),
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
			Color: white, Gradient: fade(180, red, blue)}),
			pixel{5, 0, backend.Color{R: 253, B: 2, A: 255}}, pixel{50, 32, backend.Color{R: 126, B: 129, A: 255}}, pixel{5, 63, backend.Color{R: 2, B: 253, A: 255}}),
		check("horizontal gradient", 1, list(backend.Command{Kind: backend.KindFill, Rect: geom.Rect{W: 64, H: 64},
			Color: white, Gradient: fade(90, red, blue)}),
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
		check("diagonal gradient", 1, list(backend.Command{Kind: backend.KindFill, Rect: geom.Rect{W: 64, H: 64}, Color: white, Gradient: fade(135, red, blue)}),
			pixel{0, 0, backend.Color{R: 253, B: 2, A: 255}}, pixel{63, 63, backend.Color{R: 2, B: 253, A: 255}}, pixel{63, 0, backend.Color{R: 128, B: 128, A: 255}}, pixel{0, 63, backend.Color{R: 128, B: 128, A: 255}}),
		check("gradient with three colors", 1, list(backend.Command{Kind: backend.KindFill, Rect: geom.Rect{W: 64, H: 64}, Color: white.WithAlpha(0.5),
			Gradient: &backend.Gradient{Angle: 90, Stops: []backend.GradientStop{{Color: red}, {Color: green, At: 0.25}, {Color: blue, At: 1}}}}),
			pixel{0, 9, backend.Color{R: 125, G: 4, A: 128}}, pixel{16, 9, backend.Color{G: 127, B: 1, A: 128}}, pixel{63, 9, backend.Color{G: 1, B: 127, A: 128}}, pixel{40, 60, backend.Color{G: 63, B: 65, A: 128}}),
		check("transform", 2, list(
			backend.Command{Kind: backend.KindTransform, Matrix: &backend.Matrix{A: 2, D: 2, X: 4, Y: 0}}, fill(1, 1, 4, 4, red),
			backend.Command{Kind: backend.KindTransform}, fill(0, 20, 4, 4, green)),
			pixel{12, 4, red}, pixel{27, 19, red}, pixel{10, 6, none}, pixel{29, 12, none}, pixel{1, 41, green}, pixel{9, 41, none}),
		check("clip is not transformed", 1, list(
			backend.Command{Kind: backend.KindClip, Rect: geom.Rect{W: 10, H: 64}},
			backend.Command{Kind: backend.KindTransform, Matrix: &backend.Matrix{A: 1, D: 1, X: 5}}, fill(0, 0, 40, 40, red)),
			pixel{4, 9, none}, pixel{6, 9, red}, pixel{11, 9, none}),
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
	if !p.caps.Layers {
		return steps
	}
	layer := func(r geom.Rect, opacity, blur float64) backend.Command {
		return backend.Command{Kind: backend.KindLayer, Rect: r, Color: white.WithAlpha(opacity), Width: blur}
	}
	end := backend.Command{Kind: backend.KindLayerEnd}
	all := geom.Rect{W: 64, H: 64}
	return append(steps,
		check("layer hides what is covered inside", 1, list(fill(0, 0, 64, 64, white),
			layer(geom.Rect{X: 8, Y: 8, W: 40, H: 40}, 0.5, 0), fill(8, 8, 40, 40, red), fill(20, 20, 10, 10, blue), end, fill(60, 60, 4, 4, green)),
			pixel{10, 10, backend.Color{R: 255, G: 127, B: 127, A: 255}}, pixel{25, 25, backend.Color{R: 127, G: 127, B: 255, A: 255}},
			pixel{50, 50, white}, pixel{62, 62, green}),
		check("nested layers", 1, list(
			layer(all, 0.5, 0), fill(0, 0, 32, 64, red), layer(geom.Rect{X: 16, W: 32, H: 32}, 0.5, 0), fill(16, 0, 32, 32, blue), end, end),
			pixel{5, 5, backend.Color{R: 128, A: 128}}, pixel{40, 5, backend.Color{B: 64, A: 64}}, pixel{40, 40, none},
			pixel{20, 5, backend.Color{R: 64, B: 64, A: 128}}),
		check("layers respect the clip", 1, list(backend.Command{Kind: backend.KindClip, Rect: geom.Rect{W: 20, H: 64}},
			layer(all, 1, 0), fill(0, 0, 64, 64, red), end), pixel{19, 5, red}, pixel{21, 5, none}),
		p.blurStep("small blur", 1, 3),
		p.blurStep("large blur", 1, 9),
		check("blur keeps plain areas", 1, list(layer(all, 1, 2), fill(0, 0, 64, 64, backend.Color{R: 200, G: 100, B: 50, A: 255}), end),
			pixel{32, 32, backend.Color{R: 200, G: 100, B: 50, A: 255}}, pixel{12, 50, backend.Color{R: 200, G: 100, B: 50, A: 255}}),
		step{"pixels: backdrop", func() (bool, error) {
			// Stripes disappear behind the shape and stay sharp next to it.
			var c []backend.Command
			for x := 0.0; x < 64; x += 4 {
				c = append(c, fill(x, 0, 2, 64, white), fill(x+2, 0, 2, 64, backend.Color{A: 255}))
			}
			c = append(c, backend.Command{Kind: backend.KindBackdrop, Rect: geom.Rect{X: 16, Y: 16, W: 32, H: 32}, Radius: 10, Width: 5, Color: white})
			img, err := p.capture(1, c...)
			if err != nil {
				return true, err
			}
			gray := backend.Color{R: 128, G: 128, B: 128, A: 255}
			for x := 28; x < 36; x++ {
				for _, d := range [...]int{int(img.RGBAAt(x, 32).R) - 128, int(img.RGBAAt(x, 32).A) - 255} {
					if d < -8 || d > 8 {
						return true, fmt.Errorf("behind the shape, pixel (%d, 32) is %v, want about %v", x, img.RGBAAt(x, 32), gray)
					}
				}
			}
			return true, compare(img, []pixel{{8, 32, white}, {10, 32, backend.Color{A: 255}}, {17, 17, white}, {52, 32, white}})
		}},
		// The edge of the glass shows what lies further inside: the red and blue parts instead of the white one.
		check("bent light", 1, list(fill(0, 0, 64, 64, white), fill(20, 0, 22, 64, red), fill(42, 0, 22, 64, blue),
			backend.Command{Kind: backend.KindBackdrop, Rect: geom.Rect{X: 8, Y: 8, W: 48, H: 48}, Radius: 4, Bend: 16, Color: white}),
			pixel{4, 32, white}, pixel{8, 32, red}, pixel{12, 32, red}, pixel{26, 32, red}, pixel{38, 32, red}, pixel{48, 32, blue}, pixel{60, 32, blue}),
		check("border with a gradient", 1, list(backend.Command{Kind: backend.KindStroke, Rect: geom.Rect{X: 8, Y: 8, W: 48, H: 48}, Width: 4, Color: white,
			Gradient: &backend.Gradient{Angle: 90, Stops: []backend.GradientStop{{Color: red}, {Color: blue, At: 1}}}}),
			pixel{9, 32, backend.Color{R: 247, B: 8, A: 255}}, pixel{54, 32, backend.Color{R: 8, B: 247, A: 255}},
			pixel{32, 9, backend.Color{R: 125, B: 130, A: 255}}, pixel{32, 32, none}),
		check("translucent backdrop", 1, list(fill(0, 0, 64, 64, white), fill(20, 0, 22, 64, red),
			backend.Command{Kind: backend.KindBackdrop, Rect: geom.Rect{X: 8, Y: 8, W: 48, H: 48}, Bend: 16, Color: backend.Color{R: 255, G: 255, B: 255, A: 128}}),
			pixel{8, 32, backend.Color{R: 255, G: 127, B: 127, A: 255}}, pixel{30, 32, red}, pixel{60, 32, white}),
		check("no shadow inside of the element", 1, list(fill(0, 0, 64, 64, white),
			backend.Command{Kind: backend.KindHole, Rect: geom.Rect{X: 16, Y: 16, W: 32, H: 32}, Radius: 4},
			backend.Command{Kind: backend.KindShadow, Rect: geom.Rect{X: 16, Y: 20, W: 32, H: 32}, Radius: 4, Width: 6, Color: backend.Color{A: 255}}),
			pixel{32, 32, white}, pixel{32, 46, white}, pixel{17, 32, white}, pixel{32, 49, backend.Color{R: 53, G: 53, B: 53, A: 255}}, pixel{62, 32, white}),
	)
}

// blurStep checks the edge of a blurred half plane against the exact result.
func (p *probe) blurStep(name string, scale, sigma float64) step {
	return step{"pixels: " + name, func() (bool, error) {
		img, err := p.capture(scale,
			backend.Command{Kind: backend.KindLayer, Rect: geom.Rect{W: 64, H: 64}, Color: white, Width: sigma}, fill(0, 0, 32, 64, red),
			backend.Command{Kind: backend.KindLayerEnd})
		if err != nil {
			return true, err
		}
		for x := 12; x < 60; x++ {
			want := 255 * 0.5 * math.Erfc((float64(x)+0.5-32)/(sigma*math.Sqrt2))
			// The left side of the window counts as transparent.
			want -= 255 * 0.5 * math.Erfc((float64(x)+0.5)/(sigma*math.Sqrt2))
			got := float64(img.RGBAAt(x, 32).A)
			if math.Abs(got-want) > 14 {
				return true, fmt.Errorf("at x=%d the edge has alpha %v, want %.0f", x, got, want)
			}
		}
		return true, nil
	}}
}
