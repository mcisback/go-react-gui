# Built-in themes

All of them work with every component, in light and dark mode, and on every system: `themes.Windows11()` does not need Windows. A test checks that each one is complete, and that text has enough contrast.

[Default](#default) · [Shadcn](#shadcn) · [Material 3](#material-3) · [Material 3 Expressive](#material-3-expressive) · [Adwaita](#adwaita) · [Breeze](#breeze) · [macOS](#macos) · [macOS Tahoe](#macos-tahoe) · [Liquid Glass](#liquid-glass) · [Windows 11](#windows-11) · [Carbon](#carbon) · [Ant Design](#ant-design) · [Mantine](#mantine) · [Primer](#primer) · [Bootstrap 4 Blue](#bootstrap-4-blue) · [Bulma](#bulma) · [Blank](#blank)

## Using one

<!-- given: func App(ctx ui.Context) ui.Node { return nil } -->

```go
var theme = themes.Material3()

func main() {
	ui.Run(ui.WindowOptions{Title: "My application", Theme: theme}, App)
}
```

- **In a project made with greg,** the theme is in `styles/theme.go`. For a new one, `greg new` asks which theme you want, or you say it: `greg new Notes -theme adwaita`. `greg themes` lists all names.
- **Let the user choose:** `themes.All()` returns the names and functions of all of them, and `theme.SetMode(ui.ThemeDark)` switches to dark mode at any time.
- **Another color:** `theme.SetColor("primary", ui.Hex("#7c3aed"))`, or a stylesheet that extends the theme, as in [Writing a theme](styling.md#writing-a-theme). `greg make:theme Mine -base material3` creates one. Below, *Sass* is what to put
  after `goreactgui/themes/`, with the variable for the main color. Everything that belongs to the main color follows it, in dark mode, too. `$radius` changes the corners; in Bootstrap, it is `$border-radius`.
- **To try other colors and sizes while your application runs,** use [the inspector](inspector.md#change-things-live): `greg dev -inspector`.
- **To try all of them,** start the gallery: `go run ./examples/gallery -theme "Material 3" -mode dark`.

## Default

Shadcn with a blue accent. You get it if you choose nothing.

<img src="images/themes/default.png" width="900" alt="An application with the theme Default, in light and dark mode">

`themes.Default()` · Sass: use `shadcn` with `$primary: #2563eb`

## Shadcn

Minimal, black on white. `themes.ShadcnPalette` gives it other grays: `Neutral`, `Slate`, `Stone`.

<img src="images/themes/shadcn.png" width="900" alt="An application with the theme Shadcn, in light and dark mode">

`themes.Shadcn()` · Sass: `shadcn` with `$primary`

## Material 3

Tonal surfaces, buttons as pills, fields with a full outline, large switches whose knob grows.

<img src="images/themes/material-3.png" width="900" alt="An application with the theme Material 3, in light and dark mode">

`themes.Material3()` · Sass: `material3` with `$primary`

## Material 3 Expressive

Larger, rounder, livelier. Buttons change their shape while they are pressed, connected buttons for choices, a thick slider with a thin handle, and movements that overshoot a little.

<img src="images/themes/material-3-expressive.png" width="900" alt="An application with the theme Material 3 Expressive, in light and dark mode">

`themes.Material3Expressive()` · Sass: `material3-expressive` with `$primary`

## Adwaita

GNOME with GTK 4 and libadwaita: flat gray buttons with bold text, white cards, tabs with a background instead of a line, round messages.

<img src="images/themes/adwaita.png" width="900" alt="An application with the theme Adwaita, in light and dark mode">

`themes.Adwaita()` · Sass: `adwaita` with `$accent`

## Breeze

KDE Plasma: gray windows and white views, fine lines that become blue under the pointer, a line above the chosen tab.

<img src="images/themes/breeze.png" width="900" alt="An application with the theme Breeze, in light and dark mode">

`themes.Breeze()` · Sass: `breeze` with `$accent`

## macOS

Compact, with soft shadows and translucent side bars.

<img src="images/themes/macos.png" width="900" alt="An application with the theme macOS, in light and dark mode">

`themes.MacOS()` · Sass: `macos` with `$accent`

## macOS Tahoe

macOS since version 26: capsules, large round corners, groups without lines, switches and sliders with a wide knob, buttons in a tool bar like pieces of glass.

<img src="images/themes/macos-tahoe.png" width="900" alt="An application with the theme macOS Tahoe, in light and dark mode">

`themes.MacOSTahoe()` · Sass: `macos-tahoe` with `$accent` and, for dark mode, `$dark-accent`

- **The side bar** reaches the edges of the window, as in macOS 27. If you prefer the floating one of macOS 26, give it two classes: `CSSClasses: []string{"sidebar", "floating"}`.
- **In compact density,** controls are rounded rectangles instead of capsules, as small controls are in macOS.
- **The blue is the one of the system.** White text on it has less contrast than in most other themes. `theme.SetHighContrast(true)` makes it darker.
- **With Apple's font:** add `Fonts: ui.SystemFonts()` to the `ui.WindowOptions` in `main.go`. On a Mac, text is then drawn with San Francisco. It is read from the system, because Apple does not allow to give it to others; elsewhere, the built-in font stays.

  <img src="images/themes/macos-tahoe-on-a-mac.png" width="640" alt="The same application on a Mac, with the font San Francisco">
- **What a theme cannot do:** the desktop does not shine through, and the title bar above is the normal one of the system.

## Liquid Glass

Panes of thick glass above a colorful background. They bend the light at their edges, shine in the corners, and blur what is behind them. Buttons are drops that grow a little while they are pressed.

<img src="images/themes/liquid-glass.png" width="900" alt="An application with the theme Liquid Glass, in light and dark mode">

`themes.LiquidGlass()` · Sass: `liquid-glass` with `$accent` and, for dark mode, `$dark-accent`

- **Another background:** set `$wallpaper` and `$dark-wallpaper` to a gradient, or put a picture behind your content. The glass is most visible above something with details, for example a tool bar above a list that scrolls.
- **The glass itself:** `$blur` is how milky it is, `$refraction` how wide the rim is that bends light.
- **Your own panes:** `backdrop-filter: blur(14px) refract(18px)` works in every theme, see [effects](styling.md#effects).
- **For better legibility,** `theme.SetHighContrast(true)` makes the panes opaque.
- **Do not cover the background.** An element with `background-color: var(--background)` hides it. If you need one in a `ThemeProvider`, use the class `window-background`.
- **What it costs:** each pane is one more step for the graphics card. It is repeated only if something behind the pane changes. For very long lists of cards, a plainer theme is the better choice.

## Windows 11

Quiet surfaces in layers, controls with a fine edge.

<img src="images/themes/windows-11.png" width="900" alt="An application with the theme Windows 11, in light and dark mode">

`themes.Windows11()` · Sass: `windows11` with `$accent`

## Carbon

IBM's design system: a strict grid without round corners, fields with a line below, wide buttons with the text at the left, black marks, a green switch.

<img src="images/themes/carbon.png" width="900" alt="An application with the theme Carbon, in light and dark mode">

`themes.Carbon()` · Sass: `carbon` with `$interactive`

## Ant Design

White areas on a light gray page, compact controls, a clear blue. Hovered buttons become lighter.

<img src="images/themes/ant-design.png" width="900" alt="An application with the theme Ant Design, in light and dark mode">

`themes.AntDesign()` · Sass: `ant-design` with `$primary`

## Mantine

A friendly blue, bold text on buttons, tinted backgrounds for what is chosen.

<img src="images/themes/mantine.png" width="900" alt="An application with the theme Mantine, in light and dark mode">

`themes.Mantine()` · Sass: `mantine` with `$primary`

## Primer

GitHub's design system: quiet gray buttons, green for the one that creates something, blue for what is chosen, an orange line below the tab. Dangerous buttons become red only under the pointer.

<img src="images/themes/primer.png" width="900" alt="An application with the theme Primer, in light and dark mode">

`themes.Primer()` · Sass: `primer` with `$accent`. With another one, the green button follows it; `$button` sets it on its own

## Bootstrap 4 Blue

In the spirit of Bootstrap 4.

<img src="images/themes/bootstrap-4-blue.png" width="900" alt="An application with the theme Bootstrap 4 Blue, in light and dark mode">

`themes.Bootstrap4Blue()` · Sass: `bootstrap4-blue` with `$primary`

## Bulma

In the spirit of Bulma, with turquoise.

<img src="images/themes/bulma.png" width="900" alt="An application with the theme Bulma, in light and dark mode">

`themes.Bulma()` · Sass: `bulma` with `$primary`

## Blank

Working elements without a design, as a beginning for your own.

<img src="images/themes/blank.png" width="900" alt="An application with the theme Blank, in light and dark mode">

`themes.Blank()` · Sass: `blank`

## Where they come from

These are original stylesheets. They follow the published colors and measures of the design systems, but they contain no logos, icons or fonts of these products, and do not copy the code. Two differences are on purpose: where the original has text with too little contrast, it is
darker or lighter here, and controls are as large as is usual in desktop applications.

Material Design, GNOME, KDE, Breeze, IBM, Carbon, Ant Design, Mantine, GitHub, Primer, Bootstrap, Bulma, macOS and Windows are names of their owners, who have nothing to do with GoReactGUI.
