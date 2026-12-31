// Fronttest opens a window for some seconds, so that front.sh can check whether it is in front of
// the windows of other applications.
package main

import (
	"flag"
	"log"
	"time"

	"github.com/mcisback/go-react-gui/backend/ebitengine"
	"github.com/mcisback/go-react-gui/ui"
)

func main() {
	name := flag.String("backend", "sdl", "sdl or ebitengine")
	title := flag.String("title", "Front test", "of the window")
	seconds := flag.Int("seconds", 8, "until the window closes")
	background := flag.Bool("background", false, "do not take the focus")
	flag.Parse()
	o := ui.WindowOptions{Title: *title, Width: 400, Height: 300, Background: *background}
	if *name == "ebitengine" {
		o.Backend = ebitengine.New()
	}
	err := ui.Run(o, func(ctx ui.Context) ui.Node {
		window := ui.UseWindow(ctx)
		ui.UseEffect(ctx, "end", func() func() {
			t := time.AfterFunc(time.Duration(*seconds)*time.Second, func() { ui.Dispatch(ctx, window.Close) })
			return func() { t.Stop() }
		}, ui.Once())
		return ui.Text("Is this window in front?")
	})
	if err != nil {
		log.Fatal(err)
	}
}
