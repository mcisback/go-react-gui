# 10. Your own look

The same application, but with your colors, your corners and your spaces. This tutorial begins with one color, and ends with a theme of your own that the user can switch between light and dark.

<img src="../images/tutorials/look-dark.png" width="620" alt="A form in a dark violet theme">

- [Step 1: something to look at](#step-1-something-to-look-at)
- [Step 2: another built-in theme](#step-2-another-built-in-theme)
- [Step 3: one color, a few corners](#step-3-one-color-a-few-corners)
- [Step 4: light and dark](#step-4-light-and-dark)
- [Step 5: a theme of your own](#step-5-a-theme-of-your-own)
- [Step 6: single elements](#step-6-single-elements)
- [Step 7: let the user choose](#step-7-let-the-user-choose)

## Step 1: something to look at

<!-- run -->
```sh
greg new Look -template blank
cd Look
```

```sh
greg dev
```

A page with different elements, so that you see what your changes do:

<!-- file: app.go -->
```go
package main

import (
	"github.com/mcisback/go-react-gui/icons"
	"github.com/mcisback/go-react-gui/ui"
	"github.com/mcisback/go-react-gui/widgets"
)

// App is the whole content of the window.
func App(ctx ui.Context) ui.Node {
	news := ui.UseState(ctx, "news", true)

	cancelButton := ui.ButtonWithProps(ui.ButtonProps{
		Text:    "Cancel",
		Variant: ui.Ghost,
	})
	saveButton := ui.Button("Save")
	nameField := widgets.Input(widgets.InputProps{Label: "Name", Default: "Ada Lovelace"})
	languageField := widgets.Field(widgets.FieldProps{Label: "Language"},
		widgets.Select(widgets.SelectProps[string]{
			Options: widgets.Options("English", "Italian"),
			Default: "English",
		}),
	)
	newsSwitch := ui.Switch(ui.CheckProps{
		Label:    "Send me news",
		Checked:  news.Get(),
		OnChange: news.Set,
	})
	volumeField := widgets.Field(widgets.FieldProps{Label: "Volume"},
		widgets.Slider(widgets.SliderProps{Default: 60}),
	)

	return ui.ColumnWithProps(ui.StackProps{CSSClasses: []string{"app"}, Grow: 1},
		widgets.CardWithProps(widgets.CardProps{
			Title:       "Your account",
			Description: "Everything about you",
			Icon:        icons.User,
			Footer:      []ui.Node{cancelButton, saveButton},
		},
			nameField,
			languageField,
			newsSwitch,
			volumeField,
		),
	)
}
```

<!-- file: styles/app.scss -->
```scss
.app { justify-content: center; padding: 32px; background-color: var(--surface); }
```

<!-- check: code -->
<!-- shot: look-default 620x430 -->
<img src="../images/tutorials/look-default.png" width="620" alt="The same form in the usual blue">

## Step 2: another built-in theme

```sh
greg themes
```

lists what there is: Shadcn, Material 3, GNOME, KDE, macOS, Windows 11, Carbon, Ant Design and others. [Here](../themes.md) is a picture of each one. The theme is chosen in `styles/theme.go`. Try `themes.Windows11()` or `themes.MacOS()` instead of `themes.Default()`:

<!-- file: styles/theme.go -->
```go
// Package styles contains the look of the application.
package styles

import "github.com/mcisback/go-react-gui/themes"

// Theme is a built-in theme with the rules of app.scss, which is compiled to AppStyles.
var Theme = themes.Windows11().Extend(AppStyles)
```

<!-- check: code -->

A theme looks the same on every system. `themes.MacOS()` does not need a Mac.

**How is this element called?** To style something, you need its name. `greg dev -inspector` opens a second window: point at anything in your application, and it says which element that is, and which rules give it its look. Click a value there to try another one, before you write it into your stylesheet. More: [the inspector](../inspector.md).

## Step 3: one color, a few corners

Often, a theme only needs small changes. Every theme has **tokens**: named values such as `primary`, the main color, or `radius`, the round corners. In Go, they can be changed like this:

<!-- file: styles/theme.go -->
```go
// Package styles contains the look of the application.
package styles

import (
	"github.com/mcisback/go-react-gui/themes"
	"github.com/mcisback/go-react-gui/ui"
)

// Theme is a built-in theme with other values, and the rules of app.scss.
var Theme = themes.Default().
	SetColor("primary", ui.Hex("#7c3aed")).
	SetColor("ring", ui.Hex("#7c3aed")).
	SetLength("radius", 14).
	Extend(AppStyles)
```

<!-- check: code -->

Buttons, switches, sliders and everything else that uses the main color are violet now. [The list of tokens](../styling.md#tokens) is in the guide to styling. `SetDensity("compact")` makes all controls smaller.

## Step 4: light and dark

If you do nothing, the theme follows the setting of the system, and changes with it. To see both without changing your system, write one of these in `styles/theme.go`:

<!-- given: var Theme *ui.Theme -->

```go
Theme.SetMode(ui.ThemeDark)   // always dark
Theme.SetMode(ui.ThemeLight)  // always light
Theme.SetMode(ui.ThemeSystem) // like the system, which is the default
```

`SetMode` can be called at any time, also while the application is running. You will use that in step 7.

In your own stylesheets, use tokens instead of fixed colors, and both modes work by themselves. If you need a different color in dark mode, ask for it:

```scss
.note { background-color: #fef9c3; }

@media (prefers-color-scheme: dark) {
  .note { background-color: #422006; }
}
```

## Step 5: a theme of your own

For more than a few values, make a theme. It begins with a built-in one, and changes its variables:

<!-- run -->
```sh
greg make:theme Violet -base shadcn
```

This is `styles/violet.scss`. Replace it:

<!-- file: styles/violet.scss -->
```scss
// The theme Violet, based on "shadcn". Everything after @use is added to it.

@use "goreactgui/themes/shadcn" with (
  $primary: #7c3aed,
  $primary-foreground: #ffffff,
  $surface: #f5f3ff,
  $border: #ddd6fe,
  $radius: 12px,

  $dark-background: #17102a,
  $dark-surface: #221a3a,
  $dark-border: #3b2f63,
  $dark-primary: #a78bfa,
  $dark-primary-foreground: #17102a
);

:root { --ring: #8b5cf6; }

@media (prefers-color-scheme: dark) {
  :root { --card: #1d1533; }
}

button { font-weight: 600; }

.card { box-shadow: 0 12px 32px rgba(76, 29, 149, 0.18); }
```

And use it in `styles/theme.go`. `VioletStyles` is the name that greg gives to what it makes from `violet.scss`:

<!-- file: styles/theme.go -->
```go
// Package styles contains the look of the application.
package styles

import "github.com/mcisback/go-react-gui/ui"

// Theme is the theme of violet.scss with the rules of app.scss.
var Theme = ui.NewTheme("violet", VioletStyles).Extend(AppStyles)
```

<!-- check: code -->
<!-- shot: look-violet 620x430 -->
<img src="../images/tutorials/look-violet.png" width="620" alt="The form in violet, with round corners">

- Variables with `$` configure the theme. Those that begin with `$dark-` are for dark mode. All variables of a theme are at the beginning of [its file](../../themes/scss/shadcn/_index.scss).
- Rules like `button { … }` hold for all buttons of the application.

So that changes of `violet.scss` appear at once, too, add it to `dev.go`:

<!-- given: var styles struct { Theme *ui.Theme; AppStyles, VioletStyles *ui.Stylesheet } -->

```go
devstyles.Watch(styles.Theme, map[string]*ui.Stylesheet{
	"styles/app.scss":    styles.AppStyles,
	"styles/violet.scss": styles.VioletStyles,
}, func(error) {})
```

## Step 6: single elements

Every element can get classes in Go, and rules in the stylesheet:

```go
ui.ButtonWithProps(ui.ButtonProps{Text: "Buy now", CSSClasses: []string{"buy"}})
```

```scss
.buy {
  padding: 14px 28px;
  background-image: linear-gradient(90deg, #7c3aed, #db2777);
  transition: transform 150ms ease;

  &:hover { transform: scale(1.04); }
}
```

Without a stylesheet, it works with `Style`, for something that is needed only once:

```go
ui.StyledText(ui.TextStyle{Size: 32, Weight: ui.WeightBold, Color: ui.Hex("#db2777")},
	"Sale!",
)
```

Colors in Go do not change with the mode, so prefer stylesheets.

## Step 7: let the user choose

Three choices for the mode, and some for the main color. Both are methods of the theme. Replace `app.go`:

<!-- file: app.go -->
```go
package main

import (
	"github.com/mcisback/go-react-gui/icons"
	"github.com/mcisback/go-react-gui/ui"
	"github.com/mcisback/go-react-gui/widgets"

	"look/styles"
)

var accents = []ui.Color{
	ui.Hex("#7c3aed"),
	ui.Hex("#2563eb"),
	ui.Hex("#16a34a"),
	ui.Hex("#ea580c"),
}

// App is the whole content of the window.
func App(ctx ui.Context) ui.Node {
	mode := ui.UseState(ctx, "mode", styles.Theme.Mode())
	accent := ui.UseState(ctx, "accent", accents[0])

	setMode := func(m ui.ThemeMode) {
		mode.Set(m)
		styles.Theme.SetMode(m)
	}
	setAccent := func(c ui.Color) {
		accent.Set(c)
		styles.Theme.SetColor("primary", c).SetColor("ring", c)
	}

	cancelButton := ui.ButtonWithProps(ui.ButtonProps{
		Text:    "Cancel",
		Variant: ui.Outlined,
	})
	saveButton := ui.Button("Save")
	modeField := widgets.Field(widgets.FieldProps{Label: "Mode"}, widgets.Segmented(widgets.GroupProps[ui.ThemeMode]{
		Options: []widgets.Option[ui.ThemeMode]{
			{
				Value: ui.ThemeSystem,
				Label: "Automatic",
			},
			{Value: ui.ThemeLight, Label: "Light"},
			{Value: ui.ThemeDark, Label: "Dark"},
		},
		Value: ui.Bind(mode.Get(), setMode),
	}))
	colorField := widgets.Field(widgets.FieldProps{Label: "Color"},
		widgets.ColorSwatches(widgets.SwatchesProps{
			Colors: accents,
			Value:  ui.Bind(accent.Get(), setAccent),
		}),
	)
	nameField := widgets.Input(widgets.InputProps{
		Label:   "Something to look at",
		Default: "Ada Lovelace",
	})
	volume := widgets.Slider(widgets.SliderProps{Default: 60})

	return ui.ColumnWithProps(ui.StackProps{CSSClasses: []string{"app"}, Grow: 1},
		widgets.CardWithProps(widgets.CardProps{
			Title: "Appearance",
			Icon:  icons.Settings,
		},
			modeField,
			colorField,
			nameField,
			volume,
			ui.RowWithProps(ui.StackProps{Gap: 8}, saveButton, cancelButton),
		),
	)
}
```

<!-- check: code -->
<!-- shot: look-dark 620x430 click=230,137 -->

`ui.Bind(value, function)` is the longer form of `state.Bind()`: it shows a value, and calls your function when the user wants another one. Here, the function changes two things at once, the state and the theme.

To remember the choice, save it in a file, as in [the to-do list](03-todo-list.md#step-7-save).

<!-- file: app_test.go -->
```go
package main

import (
	"testing"

	"github.com/mcisback/go-react-gui/backend/headless"
	"github.com/mcisback/go-react-gui/ui"

	"look/styles"
)

func TestDarkMode(t *testing.T) {
	b := headless.New(func(w *headless.Window) {
		w.Click("Dark")
		if !styles.Theme.IsDark() {
			t.Error("the theme is still light")
		}
	})
	if err := ui.Run(ui.WindowOptions{Backend: b, Theme: styles.Theme}, App); err != nil {
		t.Fatal(err)
	}
}
```

<!-- check -->

## What you have learned

From little to much: **another theme**, **tokens** in Go, a **theme of your own** in SCSS, and **rules** for single elements. Everything that stylesheets can do is in [Styling](../styling.md), from animations to blur.

Next: [A file manager](11-file-manager.md).
