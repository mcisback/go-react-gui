package ui

import (
	"os"
	"path/filepath"
	"runtime"

	"github.com/mcisback/go-react-gui/internal/fonts"
)

// SystemFonts returns the fonts of the operating system for WindowOptions.Fonts, so that text looks like in other
// applications: San Francisco on macOS and Segoe UI on Windows. On Linux, where every system has another one, and if the
// files are not there, it returns nothing, and the built-in font is used.
//
//	ui.Run(ui.WindowOptions{Theme: themes.MacOSTahoe(), Fonts: ui.SystemFonts()}, App)
//
// The fonts are read from the system and are not part of the application. Text then needs a little more or less room on
// each system, so try your application on all of them.
func SystemFonts() []FontFile { return systemFonts(runtime.GOOS, os.ReadFile) }

func systemFonts(goos string, read func(string) ([]byte, error)) (out []FontFile) {
	// add adds the weights of a variable font, or a single file.
	add := func(path, family string, italic bool, weights []int, axes map[string]float64) bool {
		data, err := read(path)
		if err != nil || len(data) == 0 {
			return false
		}
		for _, w := range weights {
			f := FontFile{Family: family, Weight: w, Italic: italic, Data: data}
			if axes != nil {
				f.Axes = map[string]float64{"wght": float64(w)}
				for name, v := range axes {
					f.Axes[name] = v
				}
			}
			out = append(out, f)
		}
		return true
	}
	switch goos {
	case "darwin":
		const folder = "/System/Library/Fonts/"
		all := []int{400, 500, 600, 700, 800}
		// Between 17 and 28, the letters get narrower for headings. Most text of an interface is small.
		if add(folder+"SFNS.ttf", "", false, all, map[string]float64{"opsz": 17}) {
			add(folder+"SFNSItalic.ttf", "", true, all, map[string]float64{"opsz": 17})
		}
		if add(folder+"SFNSMono.ttf", fonts.Monospace, false, []int{400, 700}, map[string]float64{}) {
			add(folder+"SFNSMonoItalic.ttf", fonts.Monospace, true, []int{400, 700}, map[string]float64{})
		}
	case "windows":
		folder := filepath.Join(os.Getenv("SystemRoot"), "Fonts")
		if add(filepath.Join(folder, "segoeui.ttf"), "", false, []int{400}, nil) {
			add(filepath.Join(folder, "seguisb.ttf"), "", false, []int{600}, nil)
			add(filepath.Join(folder, "segoeuib.ttf"), "", false, []int{700}, nil)
			add(filepath.Join(folder, "segoeuii.ttf"), "", true, []int{400}, nil)
			add(filepath.Join(folder, "segoeuiz.ttf"), "", true, []int{700}, nil)
		}
		if add(filepath.Join(folder, "consola.ttf"), fonts.Monospace, false, []int{400}, nil) {
			add(filepath.Join(folder, "consolab.ttf"), fonts.Monospace, false, []int{700}, nil)
			add(filepath.Join(folder, "consolai.ttf"), fonts.Monospace, true, []int{400}, nil)
			add(filepath.Join(folder, "consolaz.ttf"), fonts.Monospace, true, []int{700}, nil)
		}
	}
	return out
}
