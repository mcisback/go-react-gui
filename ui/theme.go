package ui

// Theme holds the design tokens used by the built-in components. It is a plain
// value: copy one and change it to make your own.
type Theme struct {
	Colors     Colors
	Typography Typography
	Radius     float64 // corners of controls
	Spacing    float64 // base unit; the built-in components use multiples of it
}

// Colors are the color tokens of a theme.
type Colors struct {
	Background Color // window
	Surface    Color // raised areas and secondary controls
	SurfaceHot Color // the same, hovered
	Border     Color
	Text       Color
	TextMuted  Color

	Accent       Color // primary controls
	AccentHot    Color // hovered
	AccentActive Color // pressed
	OnAccent     Color // text on Accent

	Danger   Color
	OnDanger Color
}

// Typography holds the text tokens of a theme.
type Typography struct {
	Family     string
	Size       float64
	LineHeight float64 // multiple of Size
}

func baseTheme(c Colors) Theme {
	return Theme{
		Colors:     c,
		Typography: Typography{Size: 14, LineHeight: 1.45},
		Radius:     8,
		Spacing:    4,
	}
}

// LightTheme returns the default theme.
func LightTheme() Theme {
	return baseTheme(Colors{
		Background: Hex("#FFFFFF"), Surface: Hex("#F4F4F5"), SurfaceHot: Hex("#E4E4E7"),
		Border: Hex("#D4D4D8"), Text: Hex("#18181B"), TextMuted: Hex("#5F5F69"),
		Accent: Hex("#2563EB"), AccentHot: Hex("#1D4ED8"), AccentActive: Hex("#1E40AF"), OnAccent: Hex("#FFFFFF"),
		Danger: Hex("#DC2626"), OnDanger: Hex("#FFFFFF"),
	})
}

// DarkTheme returns the built-in dark theme.
func DarkTheme() Theme {
	return baseTheme(Colors{
		Background: Hex("#09090B"), Surface: Hex("#18181B"), SurfaceHot: Hex("#27272A"),
		Border: Hex("#3F3F46"), Text: Hex("#FAFAFA"), TextMuted: Hex("#A1A1AA"),
		Accent: Hex("#2563EB"), AccentHot: Hex("#3B72F0"), AccentActive: Hex("#1D4ED8"), OnAccent: Hex("#FFFFFF"),
		Danger: Hex("#DC2626"), OnDanger: Hex("#FFFFFF"),
	})
}

var themeContext = NewContext("theme", LightTheme())

// UseTheme returns the theme that applies to the component.
func UseTheme(ctx Context) Theme { return UseContext(ctx, themeContext) }

// ThemeProvider applies a theme to its children. It draws nothing itself, so to
// switch the whole window between themes, also give the outermost box the
// Background of the theme.
func ThemeProvider(t Theme, children ...Node) Node { return themeContext.Provide(t, children...) }
