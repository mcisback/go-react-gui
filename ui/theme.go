package ui

import (
	"strings"
	"sync"

	"github.com/mcisback/go-react-gui/internal/runtime"
	"github.com/mcisback/go-react-gui/internal/scene"
	"github.com/mcisback/go-react-gui/style"
	"github.com/mcisback/go-react-gui/themes"
)

// Theme is the appearance of an application. Package themes contains ready-made ones,
// and NewTheme creates one from a compiled stylesheet. Its methods, such as SetMode and
// SetColor, can be called at any time; the interface changes without losing any state.
type Theme = style.Theme

// Stylesheet is a compiled SCSS or CSS file. See docs/styling.md.
type Stylesheet = style.Sheet

// ThemeMode selects between light and dark.
type ThemeMode = style.Mode

// Modes of a theme.
const (
	ThemeSystem = style.System // like the operating system
	ThemeLight  = style.Light
	ThemeDark   = style.Dark
)

// NewTheme creates a theme from compiled stylesheets, the first of which has the lowest
// priority.
func NewTheme(name string, sheets ...*Stylesheet) *Theme { return style.NewTheme(name, sheets...) }

// LightTheme returns the default theme in light mode.
func LightTheme() *Theme { return themes.Default().SetMode(ThemeLight) }

// DarkTheme returns the default theme in dark mode.
func DarkTheme() *Theme { return themes.Default().SetMode(ThemeDark) }

// Tokens are the most important tokens of a theme, for use in Go code. Stylesheets can
// use all of them, by the names given here.
type Tokens struct {
	Colors     Colors
	Typography Typography
	Radius     float64 // --radius: corners of controls
	Spacing    float64 // --spacing: base unit of distances
	Dark       bool
}

// Colors are the color tokens of a theme.
type Colors struct {
	Background Color // --background: window
	Surface    Color // --surface: raised areas and secondary controls
	SurfaceHot Color // --surface-hover
	Border     Color // --border
	Text       Color // --foreground
	TextMuted  Color // --muted-foreground

	Accent       Color // --primary: primary controls
	AccentHot    Color // --primary-hover
	AccentActive Color // --primary-active
	OnAccent     Color // --primary-foreground

	Danger   Color // --danger
	OnDanger Color // --danger-foreground
}

// Typography holds the text settings of a theme.
type Typography struct {
	Family     string
	Size       float64
	LineHeight float64 // multiple of Size
}

func tokensOf(t *Theme) Tokens {
	color := func(name string) Color { c, _, _ := t.Token(name); return c }
	length := func(name string) float64 { _, l, _ := t.Token(name); return l }
	root := t.Root(style.Window{}).Text
	return Tokens{
		Colors: Colors{
			Background: color("background"), Surface: color("surface"), SurfaceHot: color("surface-hover"),
			Border: color("border"), Text: color("foreground"), TextMuted: color("muted-foreground"),
			Accent: color("primary"), AccentHot: color("primary-hover"), AccentActive: color("primary-active"),
			OnAccent: color("primary-foreground"), Danger: color("danger"), OnDanger: color("danger-foreground"),
		},
		Typography: Typography{root.Family, root.Size, root.LineHeight},
		Radius:     length("radius"),
		Spacing:    length("spacing"),
		Dark:       t.IsDark(),
	}
}

// themeValue is what components learn about the theme. A new one is made for every
// version.
type themeValue struct {
	theme  *Theme
	tokens Tokens
}

var themeContext = NewContext[*themeValue]("theme", nil)

// UseTheme returns the tokens of the theme that applies to the component, which is
// evaluated again when they change.
func UseTheme(ctx Context) Tokens {
	if v := UseContext(ctx, themeContext); v != nil {
		return v.tokens
	}
	return Tokens{}
}

// ThemeColor returns a color token of the theme that applies to the component, by its name in
// stylesheets without the dashes, such as "primary". ok is false if there is none.
func ThemeColor(ctx Context, name string) (c Color, ok bool) {
	if v := UseContext(ctx, themeContext); v != nil {
		c, _, ok = v.theme.Token(name)
	}
	return c, ok
}

type themeProviderProps struct {
	theme    *Theme
	children []Node
}

// ThemeProvider applies a theme to its children. It draws nothing itself.
func ThemeProvider(t *Theme, children ...Node) Node {
	return ComponentWithProps(themeProvider, themeProviderProps{t, children})
}

func themeProvider(ctx Context, p themeProviderProps) Node {
	version := UseState(ctx, "version", uint64(0))
	UseEffect(ctx, "subscribe", func() func() {
		update := func() { version.Set(p.theme.Version()) }
		stop := p.theme.Subscribe(update)
		update()
		return stop
	}, On(p.theme))
	value := UseMemo(ctx, "value", func() *themeValue { return &themeValue{p.theme, tokensOf(p.theme)} }, On(p.theme, p.theme.Version()))
	return runtime.HostContext(p.theme, func(outer any) any {
		c := *outer.(*scene.Context)
		c.Theme = p.theme
		return &c
	}, []Node{themeContext.Provide(value, p.children...)})
}

// ScopeProps configures Scoped.
type ScopeProps struct {
	// Name is the name of the component in stylesheets, such as "LoginButton".
	Name string
	// Styles is the stylesheet of the component. It applies only inside of it.
	Styles *Stylesheet
	// ID and CSSClasses let the surroundings select this instance.
	ID         string
	CSSClasses []string
	// Override is a further stylesheet for this instance alone. For all instances,
	// use Theme.OverrideComponent.
	Override *Stylesheet
}

var (
	scopeMu   sync.Mutex
	scopeDefs = map[style.ScopeDef]*style.ScopeDef{}
)

// Scoped gives a component a stylesheet of its own. The selector :host stands for the
// outermost elements among the children; all other selectors reach only elements that
// the component itself renders, not those of components inside it that use Scoped, too.
//
//	func LoginButton(ctx ui.Context) ui.Node {
//		return ui.Scoped(ui.ScopeProps{Name: "LoginButton", Styles: LoginButtonStyles},
//			ui.Button("Login", nil))
//	}
func Scoped(p ScopeProps, children ...Node) Node {
	key := style.ScopeDef{Name: p.Name, Sheet: p.Styles}
	scopeMu.Lock()
	def := scopeDefs[key]
	if def == nil {
		def = &key
		scopeDefs[key] = def
	}
	scopeMu.Unlock()
	type token struct {
		def         *style.ScopeDef
		id, classes string
		override    *Stylesheet
	}
	return runtime.HostContext(token{def, p.ID, strings.Join(p.CSSClasses, " "), p.Override}, func(outer any) any {
		c := *outer.(*scene.Context)
		c.Scope = &style.Scope{Def: def, ID: p.ID, Classes: p.CSSClasses, Override: p.Override, Parent: c.Scope}
		return &c
	}, children)
}

// StyleState is a condition that stylesheets can select, in addition to those that the
// framework knows by itself, such as :hover.
type StyleState = style.State

// Conditions for BoxProps.State.
const (
	StateChecked       = style.Checked       // :checked
	StateSelected      = style.Selected      // :selected
	StateIndeterminate = style.Indeterminate // :indeterminate
	StateInvalid       = style.Invalid       // :invalid
	StateReadOnly      = style.ReadOnly      // :read-only
)
