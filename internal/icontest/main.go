// Icontest opens a window with a striking icon, so that check.sh can look for it on the screen.
package main

import (
	"flag"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"log"
	"os"
	"time"

	"github.com/mcisback/go-react-gui/backend/ebitengine"
	"github.com/mcisback/go-react-gui/ui"
)

func main() {
	name := flag.String("backend", "sdl", "sdl or ebitengine")
	icon := flag.String("icon", "", "the icon of the window")
	seconds := flag.Int("seconds", 12, "until the window closes")
	write := flag.String("make", "", "write the icon to this file, without opening a window")
	look := flag.String("look", "", "look for the icon at the bottom of this screenshot")
	whole := flag.Bool("whole", false, "with -look: anywhere in the picture")
	flag.Parse()
	switch {
	case *write != "":
		img := image.NewNRGBA(image.Rect(0, 0, 1024, 1024))
		draw.Draw(img, img.Rect, image.NewUniform(color.NRGBA{R: 255, B: 255, A: 255}), image.Point{}, draw.Src)
		f, err := os.Create(*write)
		if err != nil {
			log.Fatal(err)
		}
		if err := png.Encode(f, img); err != nil {
			log.Fatal(err)
		}
		if err := f.Close(); err != nil {
			log.Fatal(err)
		}
		return
	case *look != "":
		search(*look, *whole)
		return
	}
	begin := time.Now()
	o := ui.WindowOptions{Title: "Icon test", Width: 400, Height: 200}
	if *name == "ebitengine" {
		o.Backend = ebitengine.New()
	}
	if *icon != "" {
		var err error
		if o.Icon, err = os.ReadFile(*icon); err != nil {
			log.Fatal(err)
		}
	}
	if err := ui.Run(o, func(ctx ui.Context) ui.Node {
		window := ui.UseWindow(ctx)
		ui.UseEffect(ctx, "end", func() func() {
			fmt.Printf("%s: the application runs after %d ms\n", *name, time.Since(begin).Milliseconds())
			t := time.AfterFunc(time.Duration(*seconds)*time.Second, func() { ui.Dispatch(ctx, window.Close) })
			return func() { t.Stop() }
		}, ui.Once())
		return ui.Text("The icon is magenta")
	}); err != nil {
		log.Fatal(err)
	}
}

// search reports how much magenta a picture contains, and fails if there is too little for an icon.
func search(file string, whole bool) {
	f, err := os.Open(file)
	if err != nil {
		log.Fatal(err)
	}
	defer f.Close()
	img, err := png.Decode(f)
	if err != nil {
		log.Fatal(err)
	}
	b := img.Bounds()
	area := b
	if !whole {
		area.Min.Y = b.Max.Y - b.Dy()/7 // the Dock or the task bar
	}
	count, box := 0, image.Rectangle{}
	for y := area.Min.Y; y < area.Max.Y; y++ {
		for x := area.Min.X; x < area.Max.X; x++ {
			// Screenshots have the color profile of the display.
			if r, g, b, _ := img.At(x, y).RGBA(); r > 0xc000 && g < 0x6000 && b > 0xc000 {
				count++
				box = box.Union(image.Rect(x, y, x+1, y+1))
			}
		}
	}
	fmt.Printf("%s: %d magenta pixels in %v of %v\n", file, count, box, b)
	if count < 100 {
		fmt.Println("FAIL: the icon is not visible")
		os.Exit(1)
	}
	fmt.Println("PASS: the icon is visible")
}
