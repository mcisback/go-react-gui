package main

import (
	"fmt"
	"log"

	"github.com/mcisback/go-react-gui/ui"
)

func Counter(ctx ui.Context) ui.Node {
	count := ui.UseState(ctx, "count", 0)
	add := func() { count.Set(count.Get() + 1) }

	label := ui.Text(fmt.Sprint("Count: ", count.Get()))
	addButton := ui.Button("Increment", add)

	return ui.ColumnWithProps(ui.StackProps{Grow: 1, Gap: 12, Align: ui.AlignCenter, Justify: ui.JustifyCenter, Style: ui.Style{Background: ui.Hex("#ff00ff")}},
		label,
		addButton,
	)
}

func main() {
	if err := ui.Run(ui.WindowOptions{Title: "Counter", Width: 800, Height: 600}, Counter); err != nil {
		log.Fatal(err)
	}
}
