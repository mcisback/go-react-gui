package appicon

import (
	"bytes"
	"encoding/binary"
	"image"
	"image/png"
)

// IcoSizes are the sizes that Windows uses, for scales from 100% to 200%.
var IcoSizes = []int{16, 20, 24, 32, 40, 48, 64, 256}

// IcnsSizes are the sizes for ICNS.
var IcnsSizes = []int{32, 64, 128, 256, 512, 1024}

// MenuSizes are the sizes in the folders of Linux.
var MenuSizes = []int{16, 24, 32, 48, 64, 128, 256, 512}

// PNG encodes an image.
func PNG(img image.Image) []byte {
	var b bytes.Buffer
	if err := (&png.Encoder{CompressionLevel: png.BestCompression}).Encode(&b, img); err != nil {
		panic(err) // the buffer accepts everything, and the images have valid sizes
	}
	return b.Bytes()
}

// Resource encodes an image as Windows keeps it in programs. CreateIconFromResourceEx reads it.
func Resource(img *image.NRGBA) []byte {
	w, h := img.Rect.Dx(), img.Rect.Dy()
	if w >= 256 {
		return PNG(img)
	}
	var b bytes.Buffer
	// BITMAPINFOHEADER; the height includes the mask.
	binary.Write(&b, binary.LittleEndian, []uint32{40, uint32(w), uint32(2 * h), 1 | 32<<16, 0, uint32(w * h * 4), 0, 0, 0, 0})
	for y := h - 1; y >= 0; y-- {
		for x := range w {
			c := img.NRGBAAt(x, y)
			b.Write([]byte{c.B, c.G, c.R, c.A})
		}
	}
	// The mask is for displays without transparency.
	row := make([]byte, (w+31)/32*4)
	for y := h - 1; y >= 0; y-- {
		clear(row)
		for x := range w {
			if img.NRGBAAt(x, y).A < 128 {
				row[x/8] |= 0x80 >> (x % 8)
			}
		}
		b.Write(row)
	}
	return b.Bytes()
}

// ICNS encodes the icon of an application for macOS. Images with other sizes than IcnsSizes
// are left out.
func ICNS(images []*image.NRGBA) []byte {
	// The same size can serve for two purposes, such as 256 points and 128 points on a display
	// with double resolution.
	types := map[int][]string{32: {"ic11"}, 64: {"ic12"}, 128: {"ic07"}, 256: {"ic08", "ic13"}, 512: {"ic09", "ic14"}, 1024: {"ic10"}}
	var body bytes.Buffer
	for _, img := range images {
		data := PNG(img)
		for _, t := range types[img.Rect.Dx()] {
			body.WriteString(t)
			binary.Write(&body, binary.BigEndian, uint32(len(data)+8))
			body.Write(data)
		}
	}
	out := append([]byte("icns"), binary.BigEndian.AppendUint32(nil, uint32(body.Len()+8))...)
	return append(out, body.Bytes()...)
}
