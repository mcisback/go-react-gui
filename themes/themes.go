// Package themes contains the built-in themes. Each function returns a new theme, which
// the application can adapt:
//
//	theme := themes.Shadcn().SetMode(ui.ThemeDark).SetColor("primary", ui.Hex("#7c3aed"))
//
// Create a theme once and keep it; making a new one in every evaluation of a component
// would throw away all computed styles.
//
// The sources in the folder scss can be extended with Sass; see docs/styling.md.
package themes

import "github.com/mcisback/go-react-gui/style"

//go:generate go run ../cmd/goreactgui styles build .

func theme(name string, sheet *style.Sheet) *style.Theme { return style.NewTheme(name, sheet) }

// Default returns the theme that is used unless an application selects another one: Shadcn
// with a blue accent.
func Default() *style.Theme { return theme("default", DefaultStyles) }

// Bootstrap4Blue returns a desktop theme in the spirit of Bootstrap 4.
func Bootstrap4Blue() *style.Theme { return theme("bootstrap4-blue", Bootstrap4BlueStyles) }

// Bulma returns a desktop theme in the spirit of Bulma.
func Bulma() *style.Theme { return theme("bulma", BulmaStyles) }

// MacOS returns a theme in the style of macOS. On other systems it looks the same.
func MacOS() *style.Theme { return theme("macos", MacosStyles) }

// Windows11 returns a theme in the style of Windows 11. On other systems it looks the same.
func Windows11() *style.Theme { return theme("windows11", Windows11Styles) }

// Blank returns a theme without any design, as a starting point for new ones.
func Blank() *style.Theme { return theme("blank", BlankStyles) }

// Shadcn returns a modern, minimal theme inspired by shadcn/ui. Its accent is black, or
// white in dark mode.
func Shadcn() *style.Theme { return ShadcnPalette(Zinc) }

// Palette selects the gray tones of ShadcnPalette.
type Palette uint8

const (
	Zinc    Palette = iota // cool
	Neutral                // without any hue
	Slate                  // bluish
	Stone                  // warm
)

// ShadcnPalette returns the theme of Shadcn with other gray tones.
func ShadcnPalette(p Palette) *style.Theme {
	switch p {
	case Neutral:
		return theme("shadcn-neutral", ShadcnNeutralStyles)
	case Slate:
		return theme("shadcn-slate", ShadcnSlateStyles)
	case Stone:
		return theme("shadcn-stone", ShadcnStoneStyles)
	}
	return theme("shadcn", ShadcnStyles)
}

// All lists the built-in themes by name, for example for a selection in the settings.
func All() []struct {
	Name string
	New  func() *style.Theme
} {
	return []struct {
		Name string
		New  func() *style.Theme
	}{
		{"Default", Default},
		{"Bootstrap 4 Blue", Bootstrap4Blue},
		{"Shadcn", Shadcn},
		{"Shadcn Neutral", func() *style.Theme { return ShadcnPalette(Neutral) }},
		{"Shadcn Slate", func() *style.Theme { return ShadcnPalette(Slate) }},
		{"Shadcn Stone", func() *style.Theme { return ShadcnPalette(Stone) }},
		{"macOS", MacOS},
		{"Windows 11", Windows11},
		{"Bulma", Bulma},
		{"Blank", Blank},
	}
}
