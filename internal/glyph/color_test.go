package glyph

import (
	"bytes"
	"image"
	"image/color"
	"math"
	"os"
	"testing"

	"github.com/go-text/typesetting/font"
	"github.com/go-text/typesetting/font/opentype/tables"
	"golang.org/x/image/font/gofont/goregular"

	"github.com/mcisback/go-react-gui/backend"
	"github.com/mcisback/go-react-gui/internal/text"
)

const one = tables.Fixed214(1 << 14)

// palette has red, green and translucent blue.
func palette(t *testing.T) *colors {
	t.Helper()
	face, err := font.ParseTTF(bytes.NewReader(goregular.TTF))
	if err != nil {
		t.Fatal(err)
	}
	face.CPAL = font.CPAL{{{Red: 255, Alpha: 255}, {Green: 255, Alpha: 255}, {Blue: 255, Alpha: 128}}}
	face.COLR = &tables.COLR1{}
	return &colors{face: face, bounds: image.Rect(0, 0, 20, 20), steps: maxSteps}
}

// draw paints something with a unit for each pixel, and y upwards from the lower edge.
func (c *colors) draw(p tables.PaintTable) *image.RGBA {
	out := image.NewRGBA(c.bounds)
	c.paint(out, p, affine{xx: 1, yy: -1, dy: 20}, nil, 0)
	return out
}

func check(t *testing.T, name string, img *image.RGBA, x, y int, want color.RGBA) {
	t.Helper()
	got := img.RGBAAt(x, y)
	near := func(a, b uint8) bool { return max(a, b)-min(a, b) <= 8 }
	if !near(got.R, want.R) || !near(got.G, want.G) || !near(got.B, want.B) || !near(got.A, want.A) {
		t.Errorf("%s: %v at %d, %d, want %v", name, got, x, y, want)
	}
}

var (
	red   = color.RGBA{R: 255, A: 255}
	green = color.RGBA{G: 255, A: 255}
	half  = color.RGBA{R: 128, G: 128, A: 255}
	none  = color.RGBA{}
)

func TestColorsOfShapes(t *testing.T) {
	c := palette(t)
	solid := func(i uint16) tables.PaintTable { return tables.PaintSolid{PaletteIndex: i, Alpha: one} }
	check(t, "solid", c.draw(solid(0)), 10, 10, red)
	check(t, "half transparent", c.draw(tables.PaintSolid{PaletteIndex: 0, Alpha: one / 2}), 10, 10, color.RGBA{R: 128, A: 128})
	check(t, "translucent color", c.draw(solid(2)), 10, 10, color.RGBA{B: 128, A: 128})
	check(t, "unknown color", c.draw(solid(99)), 10, 10, color.RGBA{A: 255})

	line := tables.ColorLine{ColorStops: []tables.ColorStop{{StopOffset: one, PaletteIndex: 1, Alpha: one}, {StopOffset: 0, PaletteIndex: 0, Alpha: one}}}
	g := c.draw(tables.PaintLinearGradient{ColorLine: line, X0: 5, X1: 15, X2: 5, Y2: 10})
	check(t, "before the gradient", g, 1, 10, red)
	check(t, "in the gradient", g, 10, 3, color.RGBA{R: 115, G: 140, A: 255})
	check(t, "behind the gradient", g, 18, 10, green)
	line.Extend = tables.ExtendReflect
	check(t, "reflected", c.draw(tables.PaintLinearGradient{ColorLine: line, X0: 0, X1: 5, X2: 0, Y2: 5}), 9, 10, color.RGBA{R: 230, G: 25, A: 255})
	line.Extend = tables.ExtendRepeat
	check(t, "repeated", c.draw(tables.PaintLinearGradient{ColorLine: line, X0: 0, X1: 5, X2: 0, Y2: 5}), 9, 10, color.RGBA{R: 25, G: 230, A: 255})
	line.Extend = tables.ExtendPad
	r := c.draw(tables.PaintRadialGradient{ColorLine: line, X0: 10, Y0: 10, X1: 10, Y1: 10, Radius1: 8})
	check(t, "center of the circle", r, 10, 10, color.RGBA{R: 232, G: 23, A: 255})
	check(t, "outside of the circle", r, 1, 1, green)
	// From the right, against the clock: the angles are saved as half turns minus one.
	w := c.draw(tables.PaintSweepGradient{ColorLine: line, CenterX: 10, CenterY: 10, StartAngle: -one, EndAngle: one})
	check(t, "sweep: right, above", w, 19, 9, color.RGBA{R: 252, G: 3, A: 255})
	check(t, "sweep: left", w, 1, 9, half)
	check(t, "sweep: right, below", w, 19, 10, color.RGBA{R: 3, G: 252, A: 255})
	for name, p := range map[string]tables.PaintTable{
		"no line":   tables.PaintLinearGradient{ColorLine: line, X0: 5, X1: 5},
		"no circle": tables.PaintRadialGradient{ColorLine: line}, "no stops": tables.PaintLinearGradient{X1: 5, Y2: 5},
		"flat": tables.PaintTransform{Paint: tables.PaintLinearGradient{ColorLine: line, X1: 5, Y2: 5}},
	} {
		check(t, name, c.draw(p), 10, 10, none)
	}
}

func TestComposingColors(t *testing.T) {
	c := palette(t)
	layers := func(mode tables.CompositeMode) tables.PaintTable {
		return tables.PaintComposite{SourcePaint: tables.PaintSolid{PaletteIndex: 0, Alpha: one}, BackdropPaint: tables.PaintSolid{PaletteIndex: 1, Alpha: one}, CompositeMode: mode}
	}
	for mode, want := range map[tables.CompositeMode]color.RGBA{
		tables.CompositeClear: none, tables.CompositeSrc: red, tables.CompositeDest: green, tables.CompositeSrcOver: red, tables.CompositeDestOver: green,
		tables.CompositeSrcIn: red, tables.CompositeSrcOut: none, tables.CompositeXor: none, tables.CompositePlus: {R: 255, G: 255, A: 255},
		tables.CompositeScreen: {R: 255, G: 255, A: 255}, tables.CompositeMultiply: {A: 255}, tables.CompositeDifference: {R: 255, G: 255, A: 255}, tables.CompositeHslHue: red,
	} {
		check(t, "mode "+string(rune('0'+mode)), c.draw(layers(mode)), 10, 10, want)
	}
}

func TestShapesMove(t *testing.T) {
	c := palette(t)
	id, _ := c.face.NominalGlyph('I')
	shape := tables.PaintGlyph{GlyphID: uint16(id), Paint: tables.PaintSolid{PaletteIndex: 0, Alpha: one}}
	// The letter is much larger than the picture, so make it small first.
	small := tables.PaintTransform{Paint: shape, Transform: tables.Affine2x3{Xx: 0.01, Yy: 0.01}}
	bounds := func(p tables.PaintTable) image.Rectangle {
		if img := cropped(c.draw(p)); img != nil {
			return img.Rect
		}
		return image.Rectangle{}
	}
	at := bounds(small)
	if at.Empty() || at.Dy() <= at.Dx() {
		t.Fatalf("the letter is at %v", at)
	}
	if got := bounds(tables.PaintTranslate{Paint: small, Dx: 5, Dy: 3}); got != at.Add(image.Pt(5, -3)) {
		t.Errorf("moved from %v to %v", at, got)
	}
	turned := bounds(tables.PaintRotateAroundCenter{Paint: small, Angle: one / 2, CenterX: 8, CenterY: 8})
	if turned.Dx() <= turned.Dy() {
		t.Errorf("turned: %v", turned)
	}
	if got := bounds(tables.PaintScaleUniformAroundCenter{Paint: small, Scale: one / 2}); got.Dy() > at.Dy()/2+1 {
		t.Errorf("half as large: %v, before %v", got, at)
	}
}

// Broken fonts can refer to themselves.
func TestEndlessShapes(t *testing.T) {
	c := palette(t)
	var p tables.PaintTable = tables.PaintSolid{Alpha: one}
	for range 20 {
		p = tables.PaintComposite{SourcePaint: p, BackdropPaint: p, CompositeMode: tables.CompositeSrcOver}
	}
	c.steps = 200
	c.draw(p)
	if c.steps >= 0 {
		t.Error("it was not stopped")
	}
}

func TestPixels(t *testing.T) {
	nan := float32(math.NaN())
	for _, r := range [][4]float32{{0, 0, 5000, 5}, {5, 5, 5, 9}, {nan, 0, 1, 1}, {0, 0, 1, float32(math.Inf(1))}, {1e30, 0, 1e30, 1}} {
		if got := pixels(r[0], r[1], r[2], r[3], 4096); !got.Empty() {
			t.Errorf("%v: %v", r, got)
		}
	}
	if got := pixels(-0.5, 1.2, 2.1, 3, 4096); got != image.Rect(-1, 1, 3, 3) {
		t.Errorf("%v", got)
	}
}

// uploads keeps what the atlas gives to the backend.
type uploads struct{ img *image.RGBA }

func (u *uploads) CreateTexture(img *image.RGBA) (backend.Texture, error)         { u.img = img; return 1, nil }
func (u *uploads) UpdateTexture(_ backend.Texture, _, _ int, _ *image.RGBA) error { return nil }
func (u *uploads) DestroyTexture(backend.Texture)                                 {}

func TestPicturesInTheAtlas(t *testing.T) {
	f, err := text.LoadFonts([]text.FontFile{{Data: goregular.TTF}})
	if err != nil {
		t.Fatal(err)
	}
	u := &uploads{}
	a := NewAtlas(u, f, 0)
	img := image.NewRGBA(image.Rect(-2, -30, 28, 0))
	for i := range img.Pix {
		img.Pix[i] = []uint8{200, 100, 50, 255}[i%4]
	}
	e := a.addPicture(img)
	if !e.color || e.dx != -2 || e.dy != -30 || e.source.W != 30 || e.source.H != 30 {
		t.Errorf("%+v", e)
	}
	a.place(400, 400) // makes it larger
	a.place(400, 400)
	if _, err := a.Upload(); err != nil {
		t.Fatal(err)
	}
	check(t, "picture", u.img, int(e.source.X)+5, int(e.source.Y)+5, color.RGBA{R: 200, G: 100, B: 50, A: 255})
	check(t, "white corner", u.img, 1, 1, color.RGBA{R: 255, G: 255, B: 255, A: 255})
	a.Reset()
	if a.colors != nil {
		t.Error("the pictures stay after Reset")
	}
}

// Only where the font is installed.
func TestBitmapFont(t *testing.T) {
	data, err := os.ReadFile("/usr/share/fonts/truetype/noto/NotoColorEmoji.ttf")
	if err != nil {
		t.Skip("there is no such font")
	}
	face, err := font.ParseTTF(bytes.NewReader(data))
	if err != nil {
		t.Fatal(err)
	}
	id, _ := face.NominalGlyph('😀')
	img := picture(face, id, 20/float32(face.Upem()), 0, 4096)
	if img == nil || img.Rect.Dx() < 15 || img.Rect.Dx() > 32 {
		t.Fatalf("%v", img)
	}
	if c := img.RGBAAt((img.Rect.Min.X+img.Rect.Max.X)/2, img.Rect.Min.Y+4); c.R < 180 || c.G < 120 || c.B > 150 {
		t.Errorf("a face should be yellow, not %v", c)
	}
}
