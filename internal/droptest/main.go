// Droptest opens a window in which something can be dragged, and which accepts files. It reports what
// happened. check.sh moves the real mouse and compares that.
package main

import (
	"flag"
	"fmt"
	"log"
	"path/filepath"
	"strings"
	"time"

	"github.com/mcisback/go-react-gui/backend"
	"github.com/mcisback/go-react-gui/backend/ebitengine"
	"github.com/mcisback/go-react-gui/backend/sdl"
	"github.com/mcisback/go-react-gui/ui"
)

func main() {
	name := flag.String("backend", "sdl", "sdl or ebitengine")
	seconds := flag.Int("seconds", 60, "how long the window stays open")
	flag.Parse()
	b := backend.Backend(sdl.New())
	if *name == "ebitengine" {
		b = ebitengine.New()
	}
	time.AfterFunc(time.Duration(*seconds)*time.Second, func() { log.Fatal("nothing ended the test") })
	if err := ui.Run(ui.WindowOptions{Title: "Drop test", Width: 400, Height: 200, Backend: b}, app); err != nil {
		log.Fatal(err)
	}
}

// app has a source at the left, a target for it at the right, and one for files below.
func app(ctx ui.Context) ui.Node {
	window := ui.UseWindow(ctx)
	ui.UseEffect(ctx, "place", func() func() {
		t := time.AfterFunc(2*time.Second, func() {
			ui.Dispatch(ctx, func() {
				x, y := window.Position()
				fmt.Printf("window: %d %d\n", x, y)
			})
		})
		return func() { t.Stop() }
	}, ui.Once())
	over := ui.UseRef(ctx, "over", false)
	area := func(color string, drag *ui.DragSource, drop *ui.DropTarget, text string) ui.Node {
		return ui.BoxWithProps(ui.BoxProps{Style: ui.Style{Grow: 1, Background: ui.Hex(color)}, Drag: drag, Drop: drop}, ui.Text(text))
	}
	files := ui.DropFiles(func(paths []string, e *ui.DropEvent) {
		var names []string
		for _, p := range paths {
			names = append(names, filepath.Base(p))
		}
		fmt.Printf("files: %s at %.0f, %.0f\n", strings.Join(names, "|"), e.WindowX, e.WindowY)
	})
	files.OnOver = func(e *ui.DropEvent) {
		if !over.Current {
			over.Current = true
			fmt.Println("over")
		}
	}
	return ui.ColumnWithProps(ui.StackProps{Grow: 1},
		ui.RowWithProps(ui.StackProps{Grow: 1},
			area("#bfdbfe", ui.Drag("card"), nil, "Source"),
			area("#bbf7d0", nil, ui.Drop(func(s string, e *ui.DropEvent) { fmt.Printf("moved: %s\n", s) }), "Target")),
		area("#fde68a", nil, files, "Files"))
}
