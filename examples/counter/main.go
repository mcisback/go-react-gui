// Counter shows local state, reusable components and theme switching.
package main

import (
	"fmt"
	"log"

	"github.com/mcisback/go-react-gui/ui"
)

type CounterProps struct {
	Label string
	Step  int
}

// Counter owns its count: every instance on screen is independent.
func Counter(ctx ui.Context, p CounterProps) ui.Node {
	theme := ui.UseTheme(ctx)
	count := ui.UseState(ctx, "count", 0)

	return ui.Box(
		ui.BoxProps{Style: ui.Style{
			Width: ui.Px(260), Padding: ui.Insets(20), Gap: 16,
			Background: theme.Colors.Surface, BorderRadius: 12,
			BorderColor: theme.Colors.Border, BorderWidth: 1,
			Shadow: ui.Shadow{Color: ui.RGBA(0, 0, 0, 40), OffsetY: 4, Blur: 14},
		}},
		ui.StyledText(ui.TextStyle{Color: theme.Colors.TextMuted}, p.Label),
		ui.StyledText(ui.TextStyle{Size: 36, Weight: ui.WeightBold}, fmt.Sprintf("Count: %d", count.Get())),
		ui.Row(ui.StackProps{Gap: 8},
			ui.Button("Increment", func() {
				count.Update(func(n int) int { return n + p.Step })
			}),
			ui.ButtonWith(ui.ButtonProps{
				Variant:  ui.Secondary,
				Disabled: count.Get() == 0,
				OnClick:  func() { count.Set(0) },
			}, ui.Text("Reset")),
		),
	)
}

func App(ctx ui.Context) ui.Node {
	dark := ui.UseState(ctx, "dark", false)
	theme, other := ui.LightTheme(), "Dark theme"
	if dark.Get() {
		theme, other = ui.DarkTheme(), "Light theme"
	}

	return ui.ThemeProvider(theme,
		ui.Column(
			ui.StackProps{
				Grow: 1, Gap: 24, Padding: 24, Align: ui.AlignCenter, Justify: ui.JustifyCenter,
				Style: ui.Style{Background: theme.Colors.Background},
			},
			ui.Row(ui.StackProps{Gap: 16},
				ui.ComponentWith(Counter, CounterProps{Label: "By one", Step: 1}),
				ui.ComponentWith(Counter, CounterProps{Label: "By ten", Step: 10}),
			),
			ui.ButtonWith(ui.ButtonProps{
				Variant: ui.Ghost,
				OnClick: func() { dark.Update(func(d bool) bool { return !d }) },
			}, ui.Text(other)),
		),
	)
}

func main() {
	if err := ui.Run(ui.WindowOptions{Title: "Counter", Width: 800, Height: 600}, App); err != nil {
		log.Fatal(err)
	}
}
