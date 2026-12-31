package ui

import (
	"bytes"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"os"
	"path/filepath"
	"testing"

	"github.com/mcisback/go-react-gui/backend/headless"
)

func TestIcon(t *testing.T) {
	green := image.NewNRGBA(image.Rect(0, 0, 100, 100))
	draw.Draw(green, green.Rect, image.NewUniform(color.NRGBA{G: 255, A: 255}), image.Point{}, draw.Src)
	var file bytes.Buffer
	png.Encode(&file, green)

	// open returns the middle of the icon, and the identifier that the backend receives.
	open := func(o WindowOptions) (c color.NRGBA, id string) {
		t.Helper()
		o.Backend = headless.New(func(w *headless.Window) {
			id = w.Options.ID
			if w.Options.Icon != nil {
				icons := w.Options.Icon(16, 64)
				if len(icons) != 2 || icons[0].Rect.Dx() != 16 || icons[1].Rect.Dx() != 64 {
					t.Error("wrong sizes")
				}
				c = icons[1].NRGBAAt(32, 5)
				if c.A == 0 { // the margin on macOS
					c = icons[1].NRGBAAt(32, 12)
				}
			}
		})
		if err := Run(o, func(Context) Node { return Text("") }); err != nil {
			t.Fatal(err)
		}
		return c, id
	}
	if c, id := open(WindowOptions{}); c.A != 255 || c.G > 20 || id != "" {
		t.Errorf("the default is not the logo: %v %q", c, id)
	}
	if c, id := open(WindowOptions{Icon: file.Bytes(), ID: "com.example.a"}); c.G != 255 || id != "com.example.a" {
		t.Errorf("got %v %q", c, id)
	}

	packagedID = "com.example.packaged"
	defer func() { packagedID = "" }()
	if c, id := open(WindowOptions{}); c != (color.NRGBA{}) || id != packagedID {
		t.Errorf("the logo hides the icon of the package: %v %q", c, id)
	}
	if c, id := open(WindowOptions{Icon: file.Bytes(), ID: "com.example.a"}); c.G != 255 || id != "com.example.a" {
		t.Errorf("packaged: got %v %q", c, id)
	}

	for _, goos := range []string{"darwin", "windows", "linux"} {
		if !systemIcon(false, goos, "/tmp/notes") || systemIcon(true, goos, "/tmp/notes") {
			t.Errorf("%s: only an icon of its own may replace that of the package", goos)
		}
	}
	// On Linux, the icon lies next to the program.
	prefix := t.TempDir()
	if installedIcon(filepath.Join(prefix, "bin", "a")) != nil {
		t.Error("found an icon that does not exist")
	}
	folder := filepath.Join(prefix, "share", "icons", "hicolor", "512x512", "apps")
	os.MkdirAll(folder, 0o755)
	os.WriteFile(filepath.Join(folder, packagedID+".png"), file.Bytes(), 0o644)
	if !bytes.Equal(installedIcon(filepath.Join(prefix, "bin", "a")), file.Bytes()) {
		t.Error("did not find the icon of the package")
	}

	b := headless.New(func(*headless.Window) { t.Error("opened with an invalid icon") })
	if err := Run(WindowOptions{Backend: b, Icon: []byte("<svg/>")}, func(Context) Node { return nil }); err == nil {
		t.Error("no error for an invalid icon")
	}
	if !systemIcon(true, "darwin", "/Applications/Notes.app/Contents/MacOS/notes") || systemIcon(true, "darwin", "/tmp/notes") {
		t.Error("macOS: bundles have their own icon")
	}
}
