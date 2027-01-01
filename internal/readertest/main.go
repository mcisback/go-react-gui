// Command readertest opens a window that check.sh reads and uses in the way of a screen reader.
package main

import (
	"fmt"
	"log"

	"github.com/mcisback/go-react-gui/ui"
	"github.com/mcisback/go-react-gui/widgets"
)

func main() {
	if err := ui.Run(ui.WindowOptions{Title: "Reader test", Width: 520, Height: 640}, app); err != nil {
		log.Fatal(err)
	}
}

func say(what string, v any) { fmt.Printf("%s: %v\n", what, v) }

func app(ctx ui.Context) ui.Node {
	clicks, agree := ui.UseState(ctx, "clicks", 0), ui.UseState(ctx, "agree", false)
	focus := ui.UseFocus(ctx, "name")
	ui.UseEffect(ctx, "start", func() func() { focus.Focus(); return nil }, ui.Once())
	fruit := []string{"Apple", "Banana", "Cherry"}
	var options []widgets.Option[string]
	for _, f := range fruit {
		options = append(options, widgets.Option[string]{Value: f, Label: f})
	}
	return ui.StackWithProps(ui.StackProps{Gap: 8, Padding: 12},
		widgets.Heading(1, "Settings"),
		ui.Text(fmt.Sprintf("Clicked %d times", clicks.Get())),
		ui.Button("Save", func() { clicks.Set(clicks.Get() + 1); say("clicked", clicks.Get()) }),
		widgets.Input(widgets.InputProps{Label: "Name", Default: "Ada Lovelace", Handle: focus, OnChange: func(s string) { say("name", s) }}),
		widgets.Input(widgets.InputProps{Label: "Password", Password: true, Default: "secret"}),
		ui.Checkbox(ui.CheckProps{Label: "Agree", Checked: agree.Get(), OnChange: func(on bool) { agree.Set(on); say("agree", on) }}),
		widgets.Field(widgets.FieldProps{Label: "Volume"}, widgets.Slider(widgets.SliderProps{Default: 30, OnChange: func(v float64) { say("volume", v) }})),
		widgets.Field(widgets.FieldProps{Label: "Fruit"}, widgets.Select(widgets.SelectProps[string]{Options: options, Default: "Apple", OnChange: func(s string) { say("fruit", s) }})),
		widgets.List(widgets.ListProps[string, string]{
			Items: []string{"One", "Two", "Three"}, Key: func(s string) string { return s }, Row: func(s string) ui.Node { return ui.Text(s) },
			Mode: widgets.SelectOne, Style: ui.Style{Height: ui.Px(120)}, OnSelect: func(s widgets.Selection[string]) { say("row", s.Keys()) },
		}),
	)
}
