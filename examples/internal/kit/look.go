package kit

import (
	"sync"

	"github.com/mcisback/go-react-gui/themes"
	"github.com/mcisback/go-react-gui/ui"
)

// Look is the appearance that the user chose. Empty fields are the defaults.
type Look struct {
	Theme   string `json:"theme"`
	Mode    string `json:"mode"`
	Density string `json:"density"`
	Accent  string `json:"accent"`
	Still   bool   `json:"reducedMotion"`
}

var lookContext = ui.NewContext("look", ui.State[Look]{})

func newTheme(l Look, app *ui.Stylesheet) *ui.Theme {
	t := themes.All()[findTheme(l.Theme)].New().Extend(KitStyles)
	if app != nil {
		t.Extend(app)
	}
	l.apply(t)
	return t
}

// apply changes what does not need another theme.
func (l Look) apply(t *ui.Theme) {
	t.SetMode(map[string]ui.ThemeMode{
		"light": ui.ThemeLight,
		"dark":  ui.ThemeDark,
	}[l.Mode])
	t.SetDensity(l.Density)
	t.SetReducedMotion(l.Still)
	if l.Accent == "" {
		for _, n := range []string{"primary", "primary-hover", "primary-active", "primary-foreground", "ring"} {
			t.ResetToken(n)
		}
		return
	}
	c := ui.Hex(l.Accent)
	t.SetColor("primary", c).SetColor("primary-hover", c.Darken(0.1)).SetColor("primary-active", c.Darken(0.2)).
		SetColor("primary-foreground", ui.Hex("#ffffff")).SetColor("ring", c)
}

var accents = []struct{ name, color string }{
	{"Theme", ""}, {"Blue", "#2563eb"}, {"Violet", "#7c3aed"}, {"Rose", "#e11d48"}, {"Orange", "#c2410c"}, {"Green", "#15803d"},
}

// previews holds one theme per card, made when the gallery is first shown.
var previews = sync.OnceValue(func() (out []*ui.Theme) {
	for _, t := range themes.All() {
		out = append(out, t.New().Extend(KitStyles))
	}
	return out
})

// Appearance lets the user choose the theme and everything that belongs to it. Each theme
// is presented in its own style, by a ThemeProvider around the card.
func Appearance(ctx ui.Context) ui.Node {
	look := ui.UseContext(ctx, lookContext)
	l := look.Get()
	change := func(fn func(*Look)) { look.Update(func(l Look) Look { fn(&l); return l }) }

	ui.UseEffect(ctx, "previews", func() func() {
		for _, t := range previews() {
			Look{Mode: l.Mode, Still: l.Still}.apply(t)
		}
		return nil
	}, ui.On(l.Mode, l.Still))

	current := findTheme(l.Theme)
	var cards []ui.Node
	for i, t := range themes.All() {
		cards = append(cards, ui.ThemeProvider(previews()[i], ui.BoxWithProps(ui.BoxProps{
			Name:      "themecard",
			State:     selected(i == current),
			Focusable: true,
			Cursor:    ui.CursorPointer,
			OnClick:   func(*ui.PointerEvent) { change(func(l *Look) { l.Theme = t.Name }) },
		},
			ui.RowWithProps(ui.StackProps{CSSClasses: Class("sample")},
				ui.BoxWithProps(ui.BoxProps{CSSClasses: Class("chip strong")},
					ui.Text("Aa"),
				),
				ui.BoxWithProps(ui.BoxProps{CSSClasses: Class("chip")}, ui.Text("Aa")),
				ui.BoxWithProps(ui.BoxProps{CSSClasses: Class("chip outlined")},
					ui.Text("Aa"),
				),
			),
			ui.Text(t.Name),
		)))
	}
	var rows []ui.Node
	const perRow = 3
	for i := 0; i < len(cards); i += perRow {
		row := cards[i:min(i+perRow, len(cards))]
		for len(row) < perRow {
			row = append(row[:len(row):len(row)], ui.BoxWithProps(ui.BoxProps{CSSClasses: Class("filler")}))
		}
		rows = append(rows, ui.RowWithProps(ui.StackProps{CSSClasses: Class("themes")}, row...))
	}

	var colors []ui.Node
	for _, a := range accents {
		dot := ui.BoxProps{CSSClasses: Class("dot")}
		if a.color != "" {
			dot.Style.Background = ui.Hex(a.color)
		}
		colors = append(colors, ui.ButtonWithProps(ui.ButtonProps{
			Variant: ui.Ghost,
			State:   selected(l.Accent == a.color),
			OnClick: func() { change(func(l *Look) { l.Accent = a.color }) },
		},
			ui.BoxWithProps(dot),
			ui.Text(a.name),
		))
	}
	choice := func(value string, set func(*Look, string), options ...Option) ui.Node {
		var out []ui.Node
		for _, o := range options {
			out = append(out, ui.Radio(ui.RadioProps{
				Label:    o.Label,
				Checked:  value == o.Value,
				OnSelect: func() { change(func(l *Look) { set(l, o.Value) }) },
			}))
		}
		return ui.RowWithProps(ui.StackProps{CSSClasses: Class("wrap")}, out...)
	}
	mode := l.Mode
	if mode == "system" {
		mode = ""
	}
	return ui.ScrollViewWithProps(ui.ScrollProps{CSSClasses: Class("screen"), Gap: 20},
		Label("title", "Appearance"),
		section("Theme", rows...),
		section("Accent color", ui.RowWithProps(ui.StackProps{
			CSSClasses: Class("wrap accents"),
		}, colors...)),
		section("Mode", choice(mode, func(l *Look, v string) { l.Mode = v }, Option{"", "Like the system"}, Option{"light", "Light"}, Option{"dark", "Dark"})),
		section("Density", choice(l.Density, func(l *Look, v string) { l.Density = v }, Option{"compact", "Compact"}, Option{"", "Comfortable"}, Option{"spacious", "Spacious"})),
		section("Motion", ui.Switch(ui.CheckProps{
			Label:    "Reduce motion",
			Checked:  l.Still,
			OnChange: func(v bool) { change(func(l *Look) { l.Still = v }) },
		})),
	)
}

func selected(on bool) ui.StyleState {
	if on {
		return ui.StateSelected
	}
	return 0
}

func section(title string, children ...ui.Node) ui.Node {
	return ui.ColumnWithProps(ui.StackProps{Gap: 10}, append([]ui.Node{Label("heading", title)}, children...)...)
}
