package ui

import (
	"errors"
	"runtime"
	"testing"

	"github.com/mcisback/go-react-gui/backend"
	"github.com/mcisback/go-react-gui/backend/headless"
)

// On the systems that have one, text is drawn with the font of the system.
func TestSystemFonts(t *testing.T) {
	files := SystemFonts()
	if len(files) == 0 {
		if runtime.GOOS != "linux" {
			t.Errorf("no fonts on %s", runtime.GOOS)
		}
		files = []FontFile{} // works, too
	}
	widths := map[string]float64{}
	measure := func(name string, fonts []FontFile) {
		b := headless.New(func(w *headless.Window) {
			for _, text := range []string{"Regular text", "Fixed width"} {
				for _, c := range w.Commands(backend.KindText) {
					if c.Text == text {
						widths[name+text[:4]] = c.Rect.W
					}
				}
			}
		})
		err := Run(WindowOptions{Backend: b, Fonts: fonts, OnError: func(err error) { t.Error(err) }}, func(Context) Node {
			style := func(s TextStyle) TextProps { return TextProps{Style: s} }
			return Column(
				Text("Regular text"), TextWithProps(style(TextStyle{Weight: 500}), "Medium"), TextWithProps(style(TextStyle{Weight: 800}), "Heavy"),
				TextWithProps(style(TextStyle{Family: FamilyMonospace}), "Fixed width"), TextWithProps(style(TextStyle{Italic: true, Weight: 600}), "Slanted"),
			)
		})
		if err != nil {
			t.Fatal(err)
		}
	}
	measure("built-in ", nil)
	measure("system ", files)
	if runtime.GOOS != "linux" && (widths["system Regu"] == widths["built-in Regu"] || widths["system Fixe"] == widths["built-in Fixe"]) {
		t.Errorf("the font of the system is not used: %v", widths)
	}
}

func TestSystemFontsThatAreMissing(t *testing.T) {
	none := func(string) ([]byte, error) { return nil, errors.New("there is no such file") }
	for _, system := range []string{"darwin", "windows", "linux"} {
		if f := systemFonts(system, none); len(f) != 0 {
			t.Errorf("%s: %d fonts", system, len(f))
		}
	}
	read := func(string) ([]byte, error) { return []byte("x"), nil }
	weights := map[int]bool{}
	for _, f := range systemFonts("darwin", read) {
		if f.Family == "" && !f.Italic {
			weights[f.Weight] = f.Axes["wght"] == float64(f.Weight) && f.Axes["opsz"] == 17
		}
	}
	if len(weights) != 5 || !weights[400] || !weights[600] {
		t.Errorf("weights: %v", weights)
	}
}

// Each weight of the system's font has widths of its own, also if all of them come from one file.
func TestWeightsOfTheSystemFont(t *testing.T) {
	files := SystemFonts()
	if len(files) == 0 {
		t.Skip("this system has no font of its own")
	}
	widths := map[int]float64{}
	for _, weight := range []int{400, 700} {
		b := headless.New(func(w *headless.Window) {
			for _, c := range w.Commands(backend.KindText) {
				widths[weight] = c.Rect.W
			}
		})
		if err := Run(WindowOptions{Backend: b, Fonts: files}, func(Context) Node {
			return TextWithProps(TextProps{Style: TextStyle{Weight: weight}}, "Hamburg fonts and minimum widths")
		}); err != nil {
			t.Fatal(err)
		}
	}
	if widths[700] < widths[400]*1.01 {
		t.Errorf("bold text is %v wide, regular text %v", widths[700], widths[400])
	}
}
