// Counter shows local state, reusable components and theme switching.
package main

import (
	"fmt"
	"log"

	"github.com/mcisback/go-react-gui/themes"
	"github.com/mcisback/go-react-gui/ui"
)

type CounterProps struct {
	Label string
	Step  int
}

// Counter owns its count: every instance on screen is independent.
func Counter(ctx ui.Context, p CounterProps) ui.Node {
	count := ui.UseState(ctx, "count", 0)

	label := ui.TextWithProps(ui.TextProps{CSSClasses: []string{"muted"}}, p.Label)
	number := ui.StyledText(ui.TextStyle{Size: 36, Weight: ui.WeightBold},
		fmt.Sprintf("Count: %d", count.Get()),
	)
	addButton := ui.Button("Increment", func() {
		count.Update(func(n int) int { return n + p.Step })
	})
	resetButton := ui.ButtonWithProps(ui.ButtonProps{
		Variant:  ui.Secondary,
		Disabled: count.Get() == 0,
		OnClick:  func() { count.Set(0) },
		Text:     "Reset",
	})

	return ui.ColumnWithProps(
		ui.StackProps{CSSClasses: []string{"card"}, Style: ui.Style{Width: ui.Px(260)}},
		label,
		number,
		ui.RowWithProps(ui.StackProps{Gap: 8}, addButton, resetButton),
	)
}

func App(ctx ui.Context) ui.Node {
	other, mode := "Dark theme", ui.ThemeDark
	if ui.UseTheme(ctx).Dark {
		other, mode = "Light theme", ui.ThemeLight
	}

	ones := ui.ComponentWithProps(Counter, CounterProps{Label: "By one", Step: 1})
	tens := ui.ComponentWithProps(Counter, CounterProps{Label: "By ten", Step: 10})
	themeButton := ui.ButtonWithProps(ui.ButtonProps{
		Variant: ui.Ghost,
		Text:    other,
		OnClick: func() { theme.SetMode(mode) },
	})

	return ui.ColumnWithProps(
		ui.StackProps{
			Grow:    1,
			Gap:     24,
			Padding: 24,
			Align:   ui.AlignCenter,
			Justify: ui.JustifyCenter,
		},
		ui.RowWithProps(ui.StackProps{Gap: 16}, ones, tens),
		themeButton,
	)
}

// theme is shared by all windows of the application and can be changed at any time.
var theme = themes.Default()

func main() {
	if err := ui.Run(ui.WindowOptions{
		Title:  "Counter",
		Width:  800,
		Height: 600,
		Theme:  theme,
	},
		App,
	); err != nil {
		log.Fatal(err)
	}
}
