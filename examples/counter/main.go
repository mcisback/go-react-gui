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

	return ui.Column(
		ui.StackProps{CSSClasses: []string{"card"}, Style: ui.Style{Width: ui.Px(260)}},
		ui.TextWith(ui.TextProps{CSSClasses: []string{"muted"}}, p.Label),
		ui.StyledText(ui.TextStyle{Size: 36, Weight: ui.WeightBold},
			fmt.Sprintf("Count: %d", count.Get()),
		),
		ui.Row(ui.StackProps{Gap: 8},
			ui.Button("Increment", func() {
				count.Update(func(n int) int { return n + p.Step })
			}),
			ui.ButtonWith(ui.ButtonProps{
				Variant:  ui.Secondary,
				Disabled: count.Get() == 0,
				OnClick:  func() { count.Set(0) },
				Text:     "Reset",
			}),
		),
	)
}

func App(ctx ui.Context) ui.Node {
	other, mode := "Dark theme", ui.ThemeDark
	if ui.UseTheme(ctx).Dark {
		other, mode = "Light theme", ui.ThemeLight
	}

	return ui.Column(
		ui.StackProps{
			Grow:    1,
			Gap:     24,
			Padding: 24,
			Align:   ui.AlignCenter,
			Justify: ui.JustifyCenter,
		},
		ui.Row(ui.StackProps{Gap: 16},
			ui.ComponentWith(Counter, CounterProps{Label: "By one", Step: 1}),
			ui.ComponentWith(Counter, CounterProps{Label: "By ten", Step: 10}),
		),
		ui.ButtonWith(ui.ButtonProps{
			Variant: ui.Ghost,
			Text:    other,
			OnClick: func() { theme.SetMode(mode) },
		}),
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
