// Showcase presents all elements, themes and effects. It is also meant for comparing
// backends and for visual tests:
//
//	go run ./examples/showcase                         with SDL, the default
//	go run ./examples/showcase -backend ebitengine     with Ebitengine
//	... -theme bulma -mode dark -page effects   starts with these settings
package main

import (
	"flag"
	"fmt"
	"log"
	"slices"
	"strconv"
	"strings"

	"github.com/mcisback/go-react-gui/backend"
	"github.com/mcisback/go-react-gui/backend/ebitengine"
	"github.com/mcisback/go-react-gui/backend/sdl"
	"github.com/mcisback/go-react-gui/examples/showcase/components"
	"github.com/mcisback/go-react-gui/themes"
	"github.com/mcisback/go-react-gui/ui"
	"github.com/mcisback/go-react-gui/widgets"
)

//go:generate go run ../../greg styles build showcase.scss login-override.scss

// Settings are the parts of a theme that the user can choose.
type Settings struct {
	Theme    int
	Mode     string
	Density  string
	Accent   string
	Override bool
	Still    bool
}

var (
	modes     = []string{"system", "light", "dark"}
	densities = []string{"compact", "comfortable", "spacious"}
	accents   = []string{"", "#2563eb", "#7c3aed", "#e11d48", "#ea580c"}
	pages     = []string{"Elements", "Effects", "Animations", "Components"}
)

// newTheme makes a theme from the settings.
func newTheme(s Settings) *ui.Theme {
	t := themes.All()[s.Theme].New().Extend(ShowcaseStyles)
	apply(t, s)
	if s.Override {
		t.OverrideComponent("LoginButton", LoginOverrideStyles)
	}
	return t
}

// apply changes what can be changed without a new theme.
func apply(t *ui.Theme, s Settings) {
	t.SetMode(map[string]ui.ThemeMode{
		"light": ui.ThemeLight,
		"dark":  ui.ThemeDark,
	}[s.Mode])
	t.SetDensity(s.Density)
	t.SetReducedMotion(s.Still)
	if s.Accent == "" {
		for _, n := range []string{"primary", "primary-hover", "primary-active", "primary-foreground"} {
			t.ResetToken(n)
		}
		return
	}
	c := ui.Hex(s.Accent)
	t.SetColor("primary", c).SetColor("primary-hover", c.Darken(0.1)).SetColor("primary-active", c.Darken(0.2)).
		SetColor("primary-foreground", ui.Hex("#ffffff"))
}

func class(names ...string) []string { return names }

type ChoiceProps struct {
	Options []string
	Value   string
	OnPick  func(string)
}

// Choice is a row of small buttons, one of which is selected.
func Choice(ctx ui.Context, p ChoiceProps) ui.Node {
	var buttons []ui.Node
	for _, o := range p.Options {
		props := ui.ButtonProps{
			Variant: ui.Ghost,
			Text:    o,
			OnClick: func() { p.OnPick(o) },
		}
		if o == p.Value {
			props.State = ui.StateSelected
		}
		if strings.HasPrefix(o, "#") || o == "" {
			props.Text = ""
			fill := ui.Color{}
			if o != "" {
				fill = ui.Hex(o)
			}
			buttons = append(buttons, ui.ButtonWithProps(props, ui.BoxWithProps(ui.BoxProps{Style: ui.Style{
				Width:        ui.Px(14),
				Height:       ui.Px(14),
				BorderRadius: 7,
				BorderWidth:  1,
				BorderColor:  ui.Hex("#888"),
				Background:   fill,
			}})))
			continue
		}
		buttons = append(buttons, ui.ButtonWithProps(props))
	}
	return ui.RowWithProps(ui.StackProps{Gap: 2}, buttons...)
}

func card(title string, children ...ui.Node) ui.Node {
	return ui.ColumnWithProps(ui.StackProps{CSSClasses: class("card")},
		append([]ui.Node{
			ui.TextWithProps(ui.TextProps{CSSClasses: class("heading")}, title),
		}, children...)...)
}

func Elements(ctx ui.Context) ui.Node {
	check := ui.UseState(ctx, "check", true)
	on := ui.UseState(ctx, "on", true)
	choice := ui.UseState(ctx, "choice", 0)
	button := func(v ui.Variant, label string) ui.Node {
		return ui.ButtonWithProps(ui.ButtonProps{Variant: v, Text: label})
	}
	var radios []ui.Node
	for i, l := range []string{"Small", "Medium", "Large"} {
		radios = append(radios, ui.Radio(ui.RadioProps{
			Label:    l,
			Checked:  choice.Get() == i,
			OnSelect: func() { choice.Set(i) },
		}))
	}
	return ui.Fragment(
		card("Buttons",
			ui.RowWithProps(ui.StackProps{CSSClasses: class("wrap")},
				button(ui.Primary, "Primary"),
				button(ui.Secondary, "Secondary"),
				button(ui.Outlined, "Outline"),
				button(ui.Ghost, "Ghost"),
				button(ui.Link, "Link"),
			),
			ui.RowWithProps(ui.StackProps{CSSClasses: class("wrap")},
				button(ui.Success, "Success"),
				button(ui.Warning, "Warning"),
				button(ui.Danger, "Danger"),
				ui.ButtonWithProps(ui.ButtonProps{
					Text:     "Disabled",
					Disabled: true,
				}),
			)),
		ui.RowWithProps(ui.StackProps{CSSClasses: class("columns")},
			card("Controls",
				ui.Checkbox(ui.CheckProps{
					Label:    "Checked",
					Checked:  check.Get(),
					OnChange: check.Set,
				}),
				ui.Checkbox(ui.CheckProps{Label: "Some of them", Indeterminate: true}),
				ui.Checkbox(ui.CheckProps{Label: "Disabled", Disabled: true}),
				ui.Switch(ui.CheckProps{
					Label:    "Switch",
					Checked:  on.Get(),
					OnChange: on.Set,
				})),
			card("Choice", radios...),
			card("Text",
				ui.TextWithProps(ui.TextProps{CSSClasses: class("title")}, "Title"),
				ui.Text("Normal text that wraps when there is not enough room for it."),
				ui.TextWithProps(ui.TextProps{CSSClasses: class("muted", "small")}, "Muted and small"),
				ui.TextWithProps(ui.TextProps{CSSClasses: class("code")}, "monospace")),
		),
		ui.RowWithProps(ui.StackProps{CSSClasses: class("columns")},
			ui.ColumnWithProps(ui.StackProps{CSSClasses: class("alert", "info"), Grow: 1},
				ui.Text("An information."),
			),
			ui.ColumnWithProps(ui.StackProps{
				CSSClasses: class("alert", "danger"),
				Grow:       1,
			},
				ui.Text("Something went wrong."),
			),
		),
		ui.RowWithProps(ui.StackProps{CSSClasses: class("wrap")},
			badge("Neutral"),
			badge("Primary", "primary"),
			badge("Success", "success"),
			badge("Warning", "warning"),
			badge("Danger", "danger"),
		),
	)
}

func badge(label string, classes ...string) ui.Node {
	return ui.RowWithProps(ui.StackProps{CSSClasses: append(class("badge"), classes...)},
		ui.Text(label),
	)
}

func Effects(ctx ui.Context) ui.Node {
	var stripes []ui.Node
	for range 60 {
		stripes = append(stripes, ui.Box())
	}
	dot := func(c ...string) ui.Node { return ui.BoxWithProps(ui.BoxProps{CSSClasses: c}) }
	return ui.Fragment(
		card("Gradient, transparency and blur",
			ui.BoxWithProps(ui.BoxProps{CSSClasses: class("stage")},
				ui.BoxWithProps(ui.BoxProps{CSSClasses: class("glass")},
					ui.Text("backdrop-filter"),
				),
				ui.TextWithProps(ui.TextProps{CSSClasses: class("blurred")}, "filter: blur"),
				ui.RowWithProps(ui.StackProps{CSSClasses: class("group")},
					dot(),
					dot("front"),
				),
			)),
		card("Glass above stripes",
			ui.BoxWithProps(ui.BoxProps{CSSClasses: class("stage")},
				ui.RowWithProps(ui.StackProps{CSSClasses: class("stripes")}, stripes...),
				ui.BoxWithProps(ui.BoxProps{
					CSSClasses: class("glass"),
					Style:      ui.Style{Margin: ui.Edges{Left: -520}},
				},
					ui.Text("Glass"),
				),
				ui.BoxWithProps(ui.BoxProps{CSSClasses: class("glass", "lens")},
					ui.Text("Lens"),
				),
			)),
		card("Shadows",
			ui.RowWithProps(ui.StackProps{
				Gap:   24,
				Style: ui.Style{Padding: ui.Insets(8)},
			},
				shadow("0 1 3", ui.Shadow{
					Color:   ui.RGBA(0, 0, 0, 60),
					OffsetY: 1,
					Blur:    3,
				}),
				shadow("0 6 16", ui.Shadow{
					Color:   ui.RGBA(0, 0, 0, 70),
					OffsetY: 6,
					Blur:    16,
				}),
				shadow("0 0 20", ui.Shadow{Color: ui.RGBA(124, 58, 237, 160), Blur: 20}),
			)),
	)
}

func shadow(label string, s ui.Shadow) ui.Node {
	return ui.BoxWithProps(ui.BoxProps{
		CSSClasses: class("lift"),
		Style:      ui.Style{Shadow: s},
	},
		ui.Text(label),
	)
}

func Animations(ctx ui.Context) ui.Node {
	shown := ui.UseState(ctx, "shown", 1)
	var items []ui.Node
	for i := range shown.Get() {
		items = append(items, ui.Keyed(i, ui.RowWithProps(ui.StackProps{
			CSSClasses: class("badge", "primary", "appear"),
		},
			ui.Text(fmt.Sprint("Item ", i+1)),
		)))
	}
	return ui.Fragment(
		card("Transitions", ui.RowWithProps(ui.StackProps{
			Gap:   16,
			Style: ui.Style{Padding: ui.Insets(8)},
		},
			ui.BoxWithProps(ui.BoxProps{CSSClasses: class("lift")}, ui.Text("Hover me")),
			ui.BoxWithProps(ui.BoxProps{CSSClasses: class("lift")}, ui.Text("And me")),
		)),
		card("Keyframes", ui.RowWithProps(ui.StackProps{
			Gap:   24,
			Align: ui.AlignCenter,
			Style: ui.Style{Padding: ui.Insets(8)},
		},
			ui.BoxWithProps(ui.BoxProps{CSSClasses: class("spin")}),
			ui.BoxWithProps(ui.BoxProps{CSSClasses: class("pulse")}),
		)),
		card("Appearing elements",
			ui.Button("Add", func() { shown.Update(func(n int) int { return n%6 + 1 }) }),
			ui.RowWithProps(ui.StackProps{CSSClasses: class("wrap")}, items...)),
	)
}

func Components(ctx ui.Context) ui.Node {
	clicks := ui.UseState(ctx, "clicks", 0)
	return card("A component with its own stylesheet",
		ui.Text("LoginButton brings its own look. The switch \"Override\" on the left replaces parts of it with styles of this application."),
		ui.RowWithProps(ui.StackProps{CSSClasses: class("wrap")},
			ui.ComponentWithProps(components.LoginButton, components.LoginButtonProps{
				Label:   "Login",
				OnClick: func() { clicks.Set(clicks.Get() + 1) },
			}),
			ui.Button("Ordinary button"),
		),
		ui.TextWithProps(ui.TextProps{CSSClasses: class("muted")}, fmt.Sprintf("Clicked %d times", clicks.Get())))
}

type ShellProps struct {
	Settings ui.State[Settings]
	Page     ui.State[string]
	Backend  string
}

func Shell(ctx ui.Context, p ShellProps) ui.Node {
	s := p.Settings.Get()
	change := func(fn func(*Settings)) {
		p.Settings.Update(func(s Settings) Settings { fn(&s); return s })
	}
	small := func(t string) ui.Node {
		return ui.TextWithProps(ui.TextProps{CSSClasses: class("muted", "small")}, t)
	}

	names := []widgets.NavItem{}
	for i, t := range themes.All() {
		names = append(names, widgets.NavItem{ID: strconv.Itoa(i), Label: t.Name})
	}
	nav := widgets.NavList(widgets.NavListProps{
		Items: names,
		Value: ui.Bind(strconv.Itoa(s.Theme), func(id string) {
			change(func(s *Settings) { s.Theme, _ = strconv.Atoi(id) })
		}),
	})
	options := []ui.Node{
		ui.Checkbox(ui.CheckProps{
			Label:    "Override",
			Checked:  s.Override,
			OnChange: func(v bool) { change(func(s *Settings) { s.Override = v }) },
		}),
		ui.Checkbox(ui.CheckProps{
			Label:    "Reduced motion",
			Checked:  s.Still,
			OnChange: func(v bool) { change(func(s *Settings) { s.Still = v }) },
		}),
		small("Backend: " + p.Backend),
	}

	page := map[string]func(ui.Context) ui.Node{
		"Elements":   Elements,
		"Effects":    Effects,
		"Animations": Animations,
		"Components": Components,
	}[p.Page.Get()]
	return ui.BoxWithProps(ui.BoxProps{CSSClasses: class("page", "window-background")},
		ui.ColumnWithProps(ui.StackProps{CSSClasses: class("sidebar")},
			ui.ScrollView(nav),
			ui.Fragment(options...),
		),
		ui.ColumnWithProps(ui.StackProps{CSSClasses: class("content")},
			ui.RowWithProps(ui.StackProps{CSSClasses: class("toolbar")},
				ui.ComponentWithProps(Choice, ChoiceProps{pages, p.Page.Get(), p.Page.Set}),
				ui.Spacer(),
				ui.ComponentWithProps(Choice, ChoiceProps{accents, s.Accent, func(v string) { change(func(s *Settings) { s.Accent = v }) }}),
			),
			ui.RowWithProps(ui.StackProps{CSSClasses: class("wrap")},
				ui.ComponentWithProps(Choice, ChoiceProps{modes, s.Mode, func(v string) { change(func(s *Settings) { s.Mode = v }) }}),
				ui.Spacer(),
				ui.ComponentWithProps(Choice, ChoiceProps{densities, s.Density, func(v string) { change(func(s *Settings) { s.Density = v }) }}),
			),
			ui.Keyed(p.Page.Get(), ui.Component(page)),
		),
	)
}

func main() {
	name := flag.String("backend", "sdl", "sdl or ebitengine")
	themeName := flag.String("theme", "Default", "name of the theme")
	mode := flag.String("mode", "system", "system, light or dark")
	density := flag.String("density", "comfortable", "compact, comfortable or spacious")
	page := flag.String("page", "Elements", strings.Join(pages, ", "))
	override := flag.Bool("override", false, "override the style of LoginButton")
	width := flag.Int("width", 980, "width of the window")
	flag.Parse()

	start := Settings{Mode: *mode, Density: *density, Override: *override}
	for i, t := range themes.All() {
		if strings.EqualFold(t.Name, *themeName) {
			start.Theme = i
		}
	}
	if i := slices.IndexFunc(pages, func(p string) bool { return strings.EqualFold(p, *page) }); i >= 0 {
		*page = pages[i]
	} else {
		log.Fatalf("there is no page %q, only %s", *page, strings.Join(pages, ", "))
	}
	var b backend.Backend = sdl.New()
	if *name == "ebitengine" {
		b = ebitengine.New()
	}

	first := newTheme(start)
	app := func(ctx ui.Context) ui.Node {
		settings := ui.UseState(ctx, "settings", start)
		current := ui.UseState(ctx, "page", *page)
		s := settings.Get()
		// Another theme needs a new object; all other settings change the existing one.
		t := ui.UseMemo(ctx, "theme", func() *ui.Theme {
			if s == start {
				return first
			}
			return newTheme(s)
		}, ui.On(s.Theme, s.Override))
		ui.UseEffect(ctx, "apply", func() func() { apply(t, s); return nil }, ui.On(s))
		return ui.ThemeProvider(
			t,
			ui.ComponentWithProps(Shell, ShellProps{settings, current, b.Name()}),
		)
	}
	err := ui.Run(ui.WindowOptions{
		Title:   "Showcase",
		Width:   *width,
		Height:  800,
		Theme:   first,
		Backend: b,
	},
		app,
	)
	if err != nil {
		log.Fatal(err)
	}
}
