package main

import (
	"fmt"
	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"
)

func main() {
	w := app.New().NewWindow("Counter")
	n := 0
	label := widget.NewLabel("Count: 0")
	button := widget.NewButton("Increment", func() { n++; label.SetText(fmt.Sprint("Count: ", n)) })
	w.SetContent(container.NewStack(canvas.NewRectangle(color.NRGBA{255, 0, 255, 255}), container.NewCenter(container.NewVBox(label, button))))
	w.Resize(fyne.NewSize(800, 600))
	w.ShowAndRun()
}
