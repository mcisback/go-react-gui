package appicon

import (
	"bytes"
	"encoding/binary"
	"image"
	"image/color"
	"image/png"
	"testing"
)

func plain(w, h int, c color.Color) image.Image {
	img := image.NewNRGBA(image.Rect(0, 0, w, h))
	for y := range h {
		for x := range w {
			img.Set(x, y, c)
		}
	}
	return img
}

func TestDecode(t *testing.T) {
	red := color.NRGBA{R: 255, A: 255}
	img, err := Decode(PNG(plain(40, 20, red)))
	if err != nil {
		t.Fatal(err)
	}
	if img.Bounds().Size() != image.Pt(40, 40) {
		t.Errorf("not square: %v", img.Bounds())
	}
	if _, _, _, a := img.At(20, 5).RGBA(); a != 0 {
		t.Error("the added part is not transparent")
	}
	if r, _, _, a := img.At(20, 20).RGBA(); r != 0xffff || a != 0xffff {
		t.Error("the image is not in the middle")
	}
	whole := PNG(plain(40, 40, red))
	for name, data := range map[string][]byte{"nothing": nil, "text": []byte("<svg/>"), "a part": whole[:len(whole)-30], "a header": whole[:20], "too much": PNG(plain(largest+1, 1, red))} {
		if _, err := Decode(data); err == nil {
			t.Errorf("%s was accepted", name)
		}
	}
}

func TestShapes(t *testing.T) {
	logo, err := Decode(Default)
	if err != nil {
		t.Fatal(err)
	}
	if logo.Bounds().Size() != image.Pt(1024, 1024) || !Fills(logo) {
		t.Fatalf("unexpected logo: %v", logo.Bounds())
	}
	photo := plain(300, 300, color.NRGBA{G: 200, A: 255})
	alpha := func(img *image.NRGBA, x, y int) uint8 { return img.NRGBAAt(x, y).A }

	mac := Sizes(photo, false, "darwin", 1024)[0]
	if alpha(mac, 99, 512) != 0 || alpha(mac, 101, 512) != 255 || alpha(mac, 105, 105) != 0 {
		t.Error("macOS: wrong margin or corners")
	}
	if c := mac.NRGBAAt(512, 512); c != (color.NRGBA{G: 200, A: 255}) {
		t.Errorf("macOS: wrong color %v", c)
	}
	if other := Sizes(photo, false, "windows", 64)[0]; alpha(other, 0, 0) != 255 {
		t.Error("the image of an application was changed")
	}
	if own := Sizes(logo, true, "windows", 64)[0]; alpha(own, 0, 0) != 0 || alpha(own, 32, 0) != 255 {
		t.Error("the default icon has no round corners")
	}
	// An image with a shape of its own stays as it is, also at half transparent edges.
	shaped := image.NewNRGBA(image.Rect(0, 0, 64, 64))
	shaped.Set(32, 32, color.NRGBA{R: 200, G: 100, B: 50, A: 128})
	if got := Sizes(shaped, false, "darwin", 64)[0].NRGBAAt(32, 32); got.A != 128 || got.R < 198 || got.R > 202 {
		t.Errorf("changed to %v", got)
	}
}

func TestICNS(t *testing.T) {
	logo, _ := Decode(Default)
	data := ICNS(Sizes(logo, true, "darwin", IcnsSizes...))
	if string(data[:4]) != "icns" || int(binary.BigEndian.Uint32(data[4:])) != len(data) {
		t.Fatal("wrong header")
	}
	want := map[string]int{"ic11": 32, "ic12": 64, "ic07": 128, "ic08": 256, "ic13": 256, "ic09": 512, "ic14": 512, "ic10": 1024}
	for rest := data[8:]; len(rest) > 0; {
		kind, n := string(rest[:4]), binary.BigEndian.Uint32(rest[4:])
		img, err := png.Decode(bytes.NewReader(rest[8:n]))
		if err != nil || img.Bounds().Dx() != want[kind] {
			t.Errorf("%s: %v", kind, err)
		}
		delete(want, kind)
		rest = rest[n:]
	}
	if len(want) != 0 {
		t.Errorf("missing: %v", want)
	}
}

func TestResource(t *testing.T) {
	img := image.NewNRGBA(image.Rect(0, 0, 20, 20))
	img.Set(3, 19, color.NRGBA{R: 1, G: 2, B: 3, A: 255})
	data := Resource(img)
	if len(data) != 40+20*20*4+20*4 {
		t.Fatalf("%d bytes", len(data))
	}
	// The last line comes first.
	if got := data[40+3*4 : 40+4*4]; !bytes.Equal(got, []byte{3, 2, 1, 255}) {
		t.Errorf("pixel: %v", got)
	}
	if mask := data[40+20*20*4]; mask != 0b1110_1111 {
		t.Errorf("mask: %b", mask)
	}
	if !bytes.HasPrefix(Resource(image.NewNRGBA(image.Rect(0, 0, 256, 256))), []byte("\x89PNG")) {
		t.Error("the big size should be compressed")
	}
}
