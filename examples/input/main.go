// Input shows keyboard, wheel and window functions, and selects its backend
// explicitly. It is also handy to try a backend on a new system.
package main

import (
	"flag"
	"fmt"
	"log"

	"github.com/mcisback/go-react-gui/backend"
	"github.com/mcisback/go-react-gui/backend/ebitengine"
	"github.com/mcisback/go-react-gui/backend/sdl"
	"github.com/mcisback/go-react-gui/ui"
)

func App(ctx ui.Context) ui.Node {
	theme := ui.UseTheme(ctx)
	window := ui.UseWindow(ctx)
	text := ui.UseState(ctx, "text", "")
	key := ui.UseState(ctx, "key", "none")
	scroll := ui.UseState(ctx, "scroll", 0.0)
	status := ui.UseState(ctx, "status", "Click the box and type. Tab moves the focus.")

	pad := ui.BoxWithProps(ui.BoxProps{
		Style: ui.Style{
			Padding:      ui.Insets(16),
			Gap:          8,
			Background:   theme.Colors.Surface,
			BorderRadius: theme.Radius,
			BorderWidth:  1,
			BorderColor:  theme.Colors.Border,
		},
		Focus: ui.StateStyle{Outline: ui.Outline{
			Color: theme.Colors.Accent,
			Width: 2,
		}},
		Focusable: true,
		Cursor:    ui.CursorText,
		OnText:    func(e *ui.TextEvent) { text.Update(func(s string) string { return s + e.Text }) },
		OnKeyDown: func(e *ui.KeyEvent) {
			key.Set(fmt.Sprintf("%d (shift: %v, repeat: %v)", e.Key, e.Mods.Has(ui.ModShift), e.Repeat))
			if e.Key == ui.KeyBackspace {
				text.Update(func(s string) string {
					r := []rune(s)
					return string(r[:max(0, len(r)-1)])
				})
			}
		},
		OnScroll: func(e *ui.ScrollEvent) { scroll.Update(func(y float64) float64 { return y + e.DY }) },
	},
		ui.Text("Text: "+text.Get()),
		ui.Text("Key: "+key.Get()),
		ui.Text(fmt.Sprintf("Scrolled: %.0f", scroll.Get())),
	)

	action := func(label string, fn func()) ui.Node {
		return ui.ButtonWithProps(ui.ButtonProps{Variant: ui.Secondary, OnClick: fn},
			ui.Text(label),
		)
	}
	return ui.ColumnWithProps(ui.StackProps{Gap: 16, Padding: 24},
		pad,
		ui.RowWithProps(ui.StackProps{Gap: 8},
			action("Title", func() { window.SetTitle("Input: " + text.Get()) }),
			action("Fullscreen", func() { window.SetFullscreen(!window.Fullscreen()) }),
			action("Resize", func() { window.SetSize(700, 400) }),
			action("Display", func() { status.Set(fmt.Sprintf("%+v", window.Display())) }),
			action("Copy", func() {
				status.Set("Copied.")
				if err := window.WriteClipboard(text.Get()); err != nil {
					status.Set("Copy: " + err.Error())
				}
			}),
			action("Paste", func() {
				s, err := window.ReadClipboard()
				if err != nil {
					status.Set("Paste: " + err.Error())
					return
				}
				status.Set("Pasted.")
				text.Update(func(t string) string { return t + s })
			}),
			ui.Button("Quit", window.Close),
		),
		ui.StyledText(ui.TextStyle{Color: theme.Colors.TextMuted}, status.Get()),
	)
}

func main() {
	name := flag.String("backend", "sdl", "sdl or ebitengine")
	flag.Parse()
	var b backend.Backend = sdl.New()
	if *name == "ebitengine" {
		b = ebitengine.New()
	}
	err := ui.Run(ui.WindowOptions{Title: "Input", Width: 620, Height: 300, Backend: b},
		App,
	)
	if err != nil {
		log.Fatal(err)
	}
}
