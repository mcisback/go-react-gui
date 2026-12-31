// Package appicon brings the icon of an application into the sizes, shapes and file formats that
// the systems want.
package appicon

import (
	"bytes"
	_ "embed"
	"errors"
	"fmt"
	"image"
	"image/color"
	_ "image/jpeg" // for Decode
	_ "image/png"  // for Decode
	"math"

	"golang.org/x/image/draw"
)

// Default is the logo of GoReactGUI, on a square that fills the image. It is made from
// assets/logo-small.png.
//
//go:embed default.png
var Default []byte

// largest is the size up to which images are accepted, in pixels per side.
const largest = 8192

// Check reports whether data is an image that Decode reads, without reading all of it.
func Check(data []byte) error {
	c, _, err := image.DecodeConfig(bytes.NewReader(data))
	switch {
	case errors.Is(err, image.ErrFormat):
		return errors.New("the icon is neither a PNG nor a JPEG image")
	case err != nil:
		return fmt.Errorf("the icon cannot be read: %w", err)
	case c.Width < 1 || c.Height < 1 || c.Width > largest || c.Height > largest:
		return fmt.Errorf("the icon has %d × %d pixels; 1024 × 1024 are best", c.Width, c.Height)
	}
	return nil
}

// Decode reads a PNG or JPEG image. An image that is not square is centered on a transparent
// square.
func Decode(data []byte) (image.Image, error) {
	if err := Check(data); err != nil {
		return nil, err
	}
	img, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		return nil, fmt.Errorf("the icon cannot be read: %w", err)
	}
	b := img.Bounds()
	if b.Dx() == b.Dy() {
		return img, nil
	}
	n := max(b.Dx(), b.Dy())
	square := image.NewRGBA(image.Rect(0, 0, n, n))
	at := image.Pt((n-b.Dx())/2, (n-b.Dy())/2)
	draw.Draw(square, image.Rectangle{Min: at, Max: at.Add(b.Size())}, img, b.Min, draw.Src)
	return square, nil
}

// Scale returns a copy with the given number of pixels per side.
func Scale(img image.Image, size int) *image.NRGBA {
	scaled := image.NewRGBA(image.Rect(0, 0, size, size))
	draw.CatmullRom.Scale(scaled, scaled.Rect, img, img.Bounds(), draw.Src, nil)
	return straight(scaled)
}

// straight undoes the multiplication with alpha, as icon formats want it.
func straight(img *image.RGBA) *image.NRGBA {
	out := image.NewNRGBA(img.Rect)
	for i := 0; i < len(img.Pix); i += 4 {
		p, q := img.Pix[i:i+4:i+4], out.Pix[i:i+4:i+4]
		a := uint32(p[3])
		if a == 0 {
			continue
		}
		for c := range 3 {
			q[c] = uint8(min((uint32(p[c])*255+a/2)/a, 255))
		}
		q[3] = p[3]
	}
	return out
}

// Shape is a square with round corners.
type Shape struct {
	Margin float64 // on every side, as a part of the size
	Radius float64 // of the corners, as a part of the size
}

var (
	// Mac is the shape of icons on macOS: 824 of 1024 pixels, with round corners.
	Mac = Shape{Margin: 100.0 / 1024, Radius: 185.4 / 1024}
	// Plain is the shape of the default icon on other systems.
	Plain = Shape{Radius: 0.2}
)

// Fills reports whether the image is opaque up to its corners. Then it has no shape of its own.
func Fills(img image.Image) bool {
	b := img.Bounds()
	for _, p := range []image.Point{{b.Min.X, b.Min.Y}, {b.Max.X - 1, b.Min.Y}, {b.Min.X, b.Max.Y - 1}, {b.Max.X - 1, b.Max.Y - 1}} {
		if _, _, _, a := img.At(p.X, p.Y).RGBA(); a < 0xf000 {
			return false
		}
	}
	return true
}

// Cut returns the image in the given shape and size.
func (s Shape) Cut(img image.Image, size int) *image.NRGBA {
	n := float64(size)
	margin := int(math.Round(s.Margin * n))
	inner := image.Rect(margin, margin, size-margin, size-margin)
	out := image.NewRGBA(image.Rect(0, 0, size, size))
	draw.CatmullRom.Scale(out, inner, img, img.Bounds(), draw.Src, nil)
	half, radius := float64(inner.Dx())/2, s.Radius*n
	for y := inner.Min.Y; y < inner.Max.Y; y++ {
		for x := inner.Min.X; x < inner.Max.X; x++ {
			// The distance to the edge of the shape, which is negative inside.
			dx := math.Abs(float64(x)+0.5-n/2) - (half - radius)
			dy := math.Abs(float64(y)+0.5-n/2) - (half - radius)
			if dx <= 0 || dy <= 0 {
				continue
			}
			cover := min(max(0.5-(math.Hypot(dx, dy)-radius), 0), 1)
			if cover < 1 {
				c := out.RGBAAt(x, y)
				f := func(v uint8) uint8 { return uint8(math.Round(float64(v) * cover)) }
				out.SetRGBA(x, y, color.RGBA{R: f(c.R), G: f(c.G), B: f(c.B), A: f(c.A)})
			}
		}
	}
	return straight(out)
}

// Sizes returns the image in several sizes, in the way in which icons look on the system goos.
// An image without a shape of its own gets the usual one on macOS. The default icon has one
// everywhere.
func Sizes(img image.Image, isDefault bool, goos string, sizes ...int) []*image.NRGBA {
	scale := Scale
	switch {
	case !Fills(img):
	case goos == "darwin":
		scale = Mac.Cut
	case isDefault:
		scale = Plain.Cut
	}
	out := make([]*image.NRGBA, len(sizes))
	for i, n := range sizes {
		out[i] = scale(img, n)
	}
	return out
}
