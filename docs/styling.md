# Styling

The appearance of an application comes from stylesheets in SCSS or CSS. They are compiled
to Go code during development, so finished applications neither contain a Sass compiler nor
read files. It is the CSS of native applications, not of a browser: this page lists
everything that is supported.

- [Using a theme](#using-a-theme)
- [Writing a theme](#writing-a-theme)
- [Styling elements](#styling-elements)
- [Components with their own stylesheet](#components-with-their-own-stylesheet)
- [Priorities](#priorities)
- [Selectors](#selectors), [properties](#properties), [media queries](#media-queries)
- [Animations](#animations), [effects](#effects)
- [Compiling stylesheets](#compiling-stylesheets)
- [How it works](#how-it-works)

## Using a theme

<!-- given: func App(ctx ui.Context) ui.Node { return nil } -->
<!-- given: var ThemeStyles, LoginButtonStyles, LoginOverrideStyles *ui.Stylesheet -->

```go
var theme = themes.Bootstrap4Blue()

func main() {
	ui.Run(ui.WindowOptions{Title: "My application", Theme: theme}, App)
}
```

| Function | Style |
| --- | --- |
| `themes.Default()` | Shadcn with a blue accent; used if no theme is given |
| `themes.Shadcn()`, `themes.ShadcnPalette(themes.Slate)` | minimal; palettes `Zinc`, `Neutral`, `Slate`, `Stone` |
| `themes.Bootstrap4Blue()` | in the spirit of Bootstrap 4 |
| `themes.Bulma()` | in the spirit of Bulma |
| `themes.Material3()`, `themes.Material3Expressive()` | in the style of Material Design 3 |
| `themes.LiquidGlass()` | panes of glass that bend light, above a colorful background |
| `themes.MacOS()`, `themes.MacOSTahoe()`, `themes.Windows11()`, `themes.Adwaita()`, `themes.Breeze()` | original designs in the style of macOS (before and since version 26), Windows 11, GNOME and KDE Plasma |
| `themes.Carbon()`, `themes.AntDesign()`, `themes.Mantine()`, `themes.Primer()` | in the style of these design systems, by IBM, Ant Group, Mantine and GitHub |
| `themes.Blank()` | working elements without a design |

[Built-in themes](themes.md) shows a picture of each one.

A theme can be changed at any time and from any goroutine. All windows follow, without
losing state, focus or position:

```go
theme.SetMode(ui.ThemeDark)                  // or ThemeLight, or ThemeSystem, the default
theme.SetColor("primary", ui.Hex("#7c3aed")) // changes a token, and the shades when hovered and pressed
theme.SetLength("radius", 2)
theme.SetDensity("compact")  // or "comfortable", "spacious"
theme.SetReducedMotion(true) // no transitions
theme.SetHighContrast(true)
```

Keep the theme in a variable. Calling `themes.Default()` in every evaluation of a component
would compute all styles again each time.

`ThemeSystem` follows the system, on Linux, Windows and macOS. Reduced motion and high
contrast are not read from the system yet. Components read the most important tokens with
`ui.UseTheme(ctx)`, and `ui.ThemeProvider` applies another theme to a part of the interface.

## Writing a theme

A theme usually extends one of the built-in ones. Their Sass variables are configured with
`with`, and everything after that is added:

```scss
// theme.scss
@use "goreactgui/themes/bootstrap4-blue" with (
  $primary: #7c3aed,
  $border-radius: 8px
);

button { font-weight: 600; }
```

```sh
greg styles build
```

This writes `theme_styles.go` next to it, with the variable `ThemeStyles`:

```go
theme := ui.NewTheme("mine", ThemeStyles)
```

Commit the generated file. To add rules to a theme without extending it in Sass, use
`themes.Shadcn().Extend(ThemeStyles)`. If you change only the main
color, as above, everything that belongs to it follows, also in dark mode. For a design from scratch, start from
`goreactgui/themes/blank`. The variables of each theme are at the beginning of its file in
[`themes/scss`](../themes/scss).

**To find out what a rule does,** or which one gives an element its look, start your application with `greg dev -inspector`. There you can also try values before you write them down. See [The inspector](inspector.md).

### Tokens

Sass variables are fixed when the stylesheet is compiled. Tokens are custom properties of
`:root`, which can change while the application runs, for example with the color scheme:

```scss
:root { --highlight: #fef08a; }

@media (prefers-color-scheme: dark) {
  :root { --highlight: #713f12; }
}

.note { background-color: var(--highlight); }
```

All built-in themes define `--background`, `--foreground`, `--surface`, `--card`, `--border`,
`--muted-foreground`, `--ring`, `--selected`, `--shadow-color`, `--radius`, `--spacing`,
`--font-size`, `--control-height`, `--control-padding` and `--card-padding`. The colors
`primary`, `secondary`, `danger`, `success`, `warning` and `info` have variants with
`-foreground`, `-hover` and `-active`; `-text` is the color for text on a normal background, and `--link` that of links. (The blank theme has only those that `ui.UseTheme` needs.)
Tokens can also be set for other selectors and then apply to everything inside.

### Classes of the built-in themes

`card`, `alert` and `badge` (with `primary`, `danger`, `success`, `warning`, `info`), `toolbar`,
`sidebar`, `title`, `heading`, `muted`, `small`, `code`, `search` for the field of a `SearchInput` (style its input with `.search input`), `window-background` to cover the
window in a [ThemeProvider](recipes.md), and for popups `menu` and `tooltip`.

## Styling elements

Elements have a name, and can have an ID and classes:

```go
ui.ButtonWithProps(ui.ButtonProps{
	ID:         "login-submit",
	CSSClasses: []string{"large"},
	Text:       "Login",
})
```

```scss
button { border-radius: 6px; }
.large { padding: 16px 32px; font-size: 18px; }
#login-submit { width: 100%; }
```

| Element | Name | Parts |
| --- | --- | --- |
| `Box`, `Row`, `Column` | `box`, `row`, `column`, or `BoxProps.Name` | `BoxProps.Part` |
| `Text` | `text` | |
| `Button` | `button` with a class for the variant: `primary`, `secondary`, `ghost`, `danger`, `success`, `warning`, `outline`, `link` | |
| `Checkbox` | `checkbox` | `indicator`, `check-short`, `check-long`, `dash`, `label` |
| `Radio` | `radio` | `indicator`, `dot`, `label` |
| `Switch` | `switch` | `indicator`, `thumb`, `label` |
| `TextField`, `TextArea` | `input`, `textarea` | `viewport`, `value`, `placeholder` |
| `ScrollView` | `scroll` | `content`, `thumb` |
| `Stack`, `Wrap`, `Grid`, `Canvas`, `Icon` | `stack`, `wrap`, `grid`, `canvas`, `icon` | |
| `Divider`, `Spacer`, `Image` | `divider` (and class `vertical`), `spacer`, `image` | |
| windows and popups | `window`, `popup` | |

## Components with their own stylesheet

A component can bring its stylesheet along, as a self-contained Go package:

```scss
// login-button.scss
:host {
  background-color: #16a34a;
  &:hover { background-color: #15803d; }
}

.icon { width: 8px; height: 8px; }
```

```go
func LoginButton(ctx ui.Context) ui.Node {
	return ui.Scoped(ui.ScopeProps{Name: "LoginButton", Styles: LoginButtonStyles},
		ui.ButtonWithProps(ui.ButtonProps{Text: "Login"},
			ui.BoxWithProps(ui.BoxProps{CSSClasses: []string{"icon"}, Part: "icon"}),
		),
	)
}
```

- `:host` is the outermost element that the component renders.
- All other selectors reach only elements that the component itself renders. Nothing outside
  is affected, and neither are other components inside it that use `Scoped`.
- From outside, a component is selected by its name, by the `ID` and `CSSClasses` in
  `ScopeProps`, and by its parts: `LoginButton { … }`, `LoginButton::part(icon) { … }`.
- Themes reach everywhere, also into components, but with a lower priority.
- Inherited properties and tokens cross all boundaries.
- All instances share the compiled styles.

Applications can change components without touching them:

```go
theme.OverrideComponent("LoginButton", LoginOverrideStyles) // adds to its stylesheet
theme.ReplaceComponent("LoginButton", LoginOverrideStyles)  // instead of its stylesheet
```

For a single instance there is `ScopeProps.Override`. In all these stylesheets, `:host` and local
classes work as in the component's own.

## Priorities

From low to high:

1. what elements need in order to work
2. the built-in theme
3. the application's rules: `theme.scss`, `Theme.Extend`
4. the stylesheet of the component; if components are nested, the outer one wins
5. overrides of the component's stylesheet
6. styles given in Go, such as `BoxProps.Style`

A higher layer always wins, however specific the selectors in a lower one are. For example,
`button { background-color: … }` in `theme.scss` also replaces the color that the theme defines for
`button.primary:hover`; add `&:hover` for another one. Within a layer, specificity decides
and then the order, as in CSS. Each property is decided on its own. `!important` does not exist.

`padding: 0` in a stylesheet is a value like any other. In Go, zero means "not set".

## Selectors

| Selector | |
| --- | --- |
| `button`, `.class`, `#id`, `*`, `a, b` | |
| `a b`, `a > b` | inside, directly inside |
| `:hover`, `:active`, `:focus`, `:focus-visible`, `:focus-within`, `:disabled`, `:enabled` | set by the framework |
| `:checked`, `:selected`, `:indeterminate`, `:invalid`, `:read-only` | set by `BoxProps.State` and the controls |
| `:dragging`, `:drop-ready`, `:drop-over` | [drag and drop](drag-and-drop.md#what-the-user-sees): is being dragged; would accept what is dragged; and has it above |
| `:not(…)` | with one simple selector |
| `::part(name)`, `::part(name).class`, `::part(name):hover` | a part of a control or component |
| `:host`, `:host(…)`, `:root` | |

There are no sibling, attribute or positional selectors.

## Properties

| Property | Values |
| --- | --- |
| `display` | `flex` (the default), `none` |
| `flex-direction` | `row`, `column` (the default) |
| `justify-content`, `align-items`, `align-self` | as in CSS, without `baseline` |
| `flex-wrap` | `nowrap`, `wrap` |
| `position`; `top`, `right`, `bottom`, `left`, `inset` | `relative` (the default), `absolute`: relative to the parent |
| `aspect-ratio` | a number |
| `flex`, `flex-grow`, `flex-shrink`, `flex-basis`, `gap` | |
| `width`, `height`, `min-*`, `max-*` | length, `%`, `auto`; for `width` also `fit-content` |
| `padding`, `margin` and their sides | length; no `auto` |
| `overflow` | `visible`, `hidden`; clips to a rectangle even with rounded corners |
| `background-color`, `background`, `background-image` | color, `linear-gradient()` with any angle and number of colors |
| `border`, `border-width`, `border-color`, `border-radius` | one solid line and one radius for all sides |
| `border-image` | `linear-gradient()` as the color of `border`, also around corners; `none` |
| `border-top`, `border-right`, `border-bottom`, `border-left` | a solid line at one side, in addition to `border` |
| `line-clamp` | number of lines after which text is cut off with an ellipsis |
| `outline`, `outline-width`, `outline-color`, `outline-offset` | |
| `box-shadow` | several; no `inset` |
| `opacity`, `isolation` | see [effects](#effects) |
| `filter` | `blur()` |
| `backdrop-filter` | `blur()`, `refract()`; see [effects](#effects) |
| `transform` | `translate`, `translateX`, `translateY`, `scale`, `scaleX`, `scaleY`, `rotate`, always around the center and in the order scale, rotate, translate |
| `cursor` | `auto`, `default`, `pointer`, `text`, `crosshair`, `not-allowed`, `ew-resize`, `ns-resize`, `col-resize`, `row-resize` |
| `accent-color` | the indicator of controls |
| `color`, `font-family`, `font-size`, `font-weight`, `font-style`, `line-height`, `text-align` | inherited |
| `transition`, `animation` | |

Lengths are `px` (logical units, independent of the display), `pt`, `em`, `rem` (16 px) and, where
it makes sense, `%`. Colors are hexadecimal, `rgb()`, `hsl()`, names, `transparent` and
`currentColor`. `font-family` uses its first name; `system-ui` and `sans-serif` mean the built-in
font, or the one of the system with `Fonts: ui.SystemFonts()` in the `ui.WindowOptions`. `calc()` is not supported; calculate with Sass.

Everything else is an error that names the place in the source:

```text
theme.scss:24:9

error: Unsupported property "display:grid"
The current layout engine does not support CSS grid layout.
```

## Media queries

`min-width`, `max-width`, `min-height`, `max-height` (of the window, in logical units),
`orientation`, `prefers-color-scheme`, `prefers-reduced-motion` and `prefers-contrast`, combined
with `and` and commas. While a window is resized, styles are computed again only when one of
the queries changes its result.

## Animations

```scss
.card {
  transition: transform 180ms ease-out, box-shadow 180ms;
  &:hover { transform: translateY(-4px); }
}

.new { animation: fade-in 200ms ease-out; }

@keyframes fade-in {
  from { opacity: 0; }
}
```

`linear`, `ease`, `ease-in`, `ease-out`, `ease-in-out` and `cubic-bezier()` are supported, as are
delay, iterations, direction and fill mode. Interrupted transitions continue from where they
are. Colors, opacity, transformations, shadows and blur only need repainting. Lengths such as
`width` and `padding` can be animated, too, but move other elements in every frame.
Components are never evaluated for an animation, and frames are requested only while
something moves.

## Effects

- **Transparency** of colors costs nothing extra. `opacity` multiplies the colors of an element
  and everything inside, so parts that overlap shine through each other. Add
  `isolation: isolate` to draw the group as one picture first.
- **`filter: blur()`** blurs an element and everything inside.
- **`backdrop-filter: blur()`** blurs what the application has drawn behind the element. The
  result is kept as long as that does not change. In a native popup, nothing is behind.
- **`backdrop-filter: refract()`** makes an element look like thick glass with a round edge: in a
  rim of the given width, what is behind is bent as by a lens. This is not part of CSS. It works
  alone or together with blur: `backdrop-filter: blur(4px) refract(18px)`. With
  `border-image: linear-gradient(135deg, white, transparent 40%, transparent 60%, white)`, the edge
  shines in two corners. The theme [Liquid Glass](themes.md#liquid-glass) consists of this.
- **`box-shadow`** is drawn only outside of an element, so it does not shine through translucent ones.
- **Transparent windows:** set `WindowOptions.Transparent` and give `window` a translucent
  background. Blurring the desktop behind it is not possible.

Blur runs on the GPU with both backends, in cost nearly independent of the radius. On a
backend without layers, elements are drawn without blur, so give them a background that is
legible either way.

Not supported yet: radial gradients, text shadows, clipping to rounded corners.

## Compiling stylesheets

The tool [greg](greg.md) compiles stylesheets. `greg dev`, `run`, `test`, `build` and `package` do it by themselves.
Otherwise:

```sh
greg styles build [paths]
```

| Command | |
| --- | --- |
| `styles build` | compiles all `.scss` and `.css` files in a folder; files starting with `_` can only be imported |
| `styles build -check` | fails if a generated file is out of date, for CI |
| `styles validate` | only reports problems |
| `styles watch` | builds after every change |

`login-button.scss` becomes `LoginButtonStyles` in `login_button_styles.go`. A line like
`//go:generate go tool greg styles build` makes `go generate` do it, if the module
[notes the version of greg](greg.md#in-a-project-without-greg).

The tool contains [go-sass](https://github.com/shyim/go-sass), a Sass compiler written in Go. It
is a young project, so the results for the built-in themes have been compared with Dart Sass
2.3.0; they are identical. To use Dart Sass itself, add `-sass /path/to/sass`.

### Seeing changes immediately

Projects made with `greg new` do this with `greg dev`. Package [`devstyles`](../devstyles) reloads stylesheets in a running application, which keeps its
state. It contains the Sass compiler, so keep it out of releases with a build tag. In a file of its
own, for example `dev.go`:

```go
//go:build dev

package main

import (
	"github.com/mcisback/go-react-gui/devstyles"
	"github.com/mcisback/go-react-gui/ui"
)

func init() {
	devstyles.Watch(theme, map[string]*ui.Stylesheet{"theme.scss": ThemeStyles}, nil)
}
```

Start the application with `greg dev`, or with `go run -tags dev .` in the folder of the stylesheet. Mistakes are
logged, and the last working version stays in use. Without greg, the generated Go file is not updated, so run
`greg styles build` in the end.

## How it works

```text
SCSS ──Sass──▶ CSS ──parser──▶ typed rules ──▶ Go file                  while developing
                                                  │
elements ──▶ matching rules ──▶ computed style ──▶ layout and painting    while running
```

Styles are computed by the scene, not by components. Each sheet has an index by ID, class,
name and part, so an element is compared only with rules that can apply to it. Equal elements
share one immutable computed style, and the caches are bounded.

A style is computed again only if something changed that it depends on. The scene knows for
every element which states matter for itself and which for elements inside, so hovering
a button without a `:hover` rule does nothing at all. Changes of colors repaint; only
changes of lengths and fonts lead to a new layout. A theme change visits all elements, but
keeps them.
