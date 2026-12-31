// Hello-world is the smallest useful application.
package main

import (
	"log"

	"github.com/mcisback/go-react-gui/ui"
)

type GreetingProps struct{ Name string }

func Greeting(ctx ui.Context, p GreetingProps) ui.Node {
	return ui.StyledText(ui.TextStyle{Size: 28, Weight: ui.WeightBold},
		"Hello, "+p.Name+"!",
	)
}

func App(ctx ui.Context) ui.Node {
	return ui.ColumnWithProps(
		ui.StackProps{Grow: 1, Gap: 8, Align: ui.AlignCenter, Justify: ui.JustifyCenter},
		ui.ComponentWithProps(Greeting, GreetingProps{Name: "world"}),
		ui.Text("Rendered on the GPU, written in Go."),
	)
}

func main() {
	if err := ui.Run(ui.WindowOptions{Title: "Hello World", Width: 800, Height: 600},
		App,
	); err != nil {
		log.Fatal(err)
	}
}
