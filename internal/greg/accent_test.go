package greg

import (
	"fmt"
	"math"
	"testing"

	"github.com/mcisback/go-react-gui/internal/stylecompiler"
	"github.com/mcisback/go-react-gui/style"
)

// hue returns the hue in degrees and how colorful a color is, from 0 to 1.
func hue(c style.Color) (h, chroma float64) {
	r, g, b := float64(c.R)/255, float64(c.G)/255, float64(c.B)/255
	hi, lo := max(r, g, b), min(r, g, b)
	d := hi - lo
	switch {
	case d == 0:
		return 0, 0
	case hi == r:
		h = math.Mod((g-b)/d+6, 6)
	case hi == g:
		h = (b-r)/d + 2
	default:
		h = (r-g)/d + 4
	}
	return h * 60, d
}

// Whoever chooses another main color for a theme of their own gets it everywhere, in both modes.
func TestMainColorIsUsedEverywhere(t *testing.T) {
	const accent = "#c2185b"
	want, _ := hue(style.Color{R: 0xc2, G: 0x18, B: 0x5b})
	for _, b := range builtinThemes {
		if b.accent == "" {
			continue
		}
		src := fmt.Sprintf("@use \"goreactgui/themes/%s\" with (%s: %s);\n", b.name, b.accent, accent)
		sheet, err := stylecompiler.Compile("theme.scss", []byte(src), stylecompiler.Options{})
		if err != nil {
			t.Fatal(err)
		}
		for _, mode := range []style.Mode{style.Light, style.Dark} {
			theme := style.NewTheme(b.name, sheet).SetMode(mode)
			for _, name := range []string{"primary", "primary-hover", "primary-active", "link", "selected", "glow", "range", "chosen", "tint", "tint-hover", "button", "button-hover"} {
				c, _, ok := theme.Token(name)
				if !ok || b.name == "bulma" && name == "link" { // Bulma has a variable of its own for links
					continue
				}
				if h, chroma := hue(c); chroma > 0.12 && math.Abs(h-want) > 30 {
					t.Errorf("%s, mode %d: --%s is %v", b.name, mode, name, c)
				}
			}
			a, _, _ := theme.Token("primary")
			f, _, _ := theme.Token("primary-foreground")
			if d := math.Abs(brightness(a) - brightness(f)); d < 0.25 {
				t.Errorf("%s, mode %d: text of %v on %v", b.name, mode, f, a)
			}
		}
	}
}

func brightness(c style.Color) float64 {
	return (0.299*float64(c.R) + 0.587*float64(c.G) + 0.114*float64(c.B)) / 255
}
