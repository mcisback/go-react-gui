// Lifecycle shows effects with cleanup, updates from background goroutines,
// keyed lists, typed context, and how the failure of a component is contained.
package main

import (
	"fmt"
	"log"
	"time"

	"github.com/mcisback/go-react-gui/ui"
)

// Interval tells the clocks how often to tick, without passing it as a prop.
var Interval = ui.NewContext("interval", time.Second)

type ClockProps struct {
	ID       int
	OnRemove func()
}

// Clock runs a goroutine for as long as it is on screen.
func Clock(ctx ui.Context, p ClockProps) ui.Node {
	theme := ui.UseTheme(ctx)
	interval := ui.UseContext(ctx, Interval)
	ticks := ui.UseState(ctx, "ticks", 0)

	ui.UseEffect(ctx, "ticker", func() func() {
		log.Printf("clock %d: start, every %v", p.ID, interval)
		done := make(chan struct{})
		go func() {
			t := time.NewTicker(interval)
			defer t.Stop()
			for {
				select {
				case <-t.C:
					ticks.Update(func(n int) int { return n + 1 })
				case <-done:
					return
				}
			}
		}()
		return func() {
			log.Printf("clock %d: stop", p.ID)
			close(done)
		}
	}, ui.On(interval))

	return ui.RowWithProps(
		ui.StackProps{
			Gap:   12,
			Align: ui.AlignCenter,
			Style: ui.Style{
				Padding:      ui.InsetsXY(16, 10),
				Background:   theme.Colors.Surface,
				BorderRadius: theme.Radius,
			},
		},
		ui.Text(fmt.Sprintf("Clock %d", p.ID)),
		ui.Spacer(),
		ui.StyledText(ui.TextStyle{Family: ui.FamilyMonospace},
			fmt.Sprintf("%d ticks", ticks.Get()),
		),
		ui.ButtonWithProps(ui.ButtonProps{Variant: ui.Secondary, OnClick: p.OnRemove},
			ui.Text("Remove"),
		),
	)
}

// Fragile fails once its count reaches three. The rest of the window goes on.
func Fragile(ctx ui.Context) ui.Node {
	n := ui.UseState(ctx, "n", 0)
	if n.Get() == 3 {
		panic("three is too many")
	}
	return ui.ButtonWithProps(ui.ButtonProps{
		Variant: ui.Danger,
		OnClick: func() { n.Update(func(n int) int { return n + 1 }) },
	}, ui.Text(fmt.Sprintf("Fails after %d clicks", 3-n.Get())))
}

func App(ctx ui.Context) ui.Node {
	clocks := ui.UseState(ctx, "clocks", []int{1, 2, 3})
	fast := ui.UseState(ctx, "fast", false)

	interval, label := time.Second, "Tick faster"
	if fast.Get() {
		interval, label = 100*time.Millisecond, "Tick slower"
	}

	var rows []ui.Node
	for _, id := range clocks.Get() {
		rows = append(rows, ui.Keyed(id, ui.ComponentWithProps(Clock, ClockProps{
			ID: id,
			OnRemove: func() {
				clocks.Update(func(ids []int) []int {
					var rest []int
					for _, other := range ids {
						if other != id {
							rest = append(rest, other)
						}
					}
					return rest
				})
			},
		})))
	}
	if len(rows) == 0 {
		rows = append(rows, ui.Text("No clocks left."))
	}

	return ui.ColumnWithProps(ui.StackProps{Gap: 16, Padding: 24},
		ui.RowWithProps(ui.StackProps{Gap: 8},
			ui.Button("Reverse", func() {
				clocks.Update(func(ids []int) []int {
					reversed := make([]int, 0, len(ids))
					for i := len(ids) - 1; i >= 0; i-- {
						reversed = append(reversed, ids[i])
					}
					return reversed
				})
			}),
			ui.ButtonWithProps(ui.ButtonProps{
				Variant: ui.Secondary,
				OnClick: func() { fast.Update(func(f bool) bool { return !f }) },
			}, ui.Text(label)),
		),
		Interval.Provide(interval, ui.ColumnWithProps(ui.StackProps{Gap: 8}, rows...)),
		ui.Divider(),
		ui.Component(Fragile),
	)
}

func main() {
	if err := ui.Run(ui.WindowOptions{Title: "Lifecycle", Width: 480, Height: 420},
		App,
	); err != nil {
		log.Fatal(err)
	}
}
