//go:build goreactgui_inspector

package main

import (
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/mcisback/go-react-gui/backend"
	"github.com/mcisback/go-react-gui/backend/headless"
	"github.com/mcisback/go-react-gui/examples/internal/kit"
	"github.com/mcisback/go-react-gui/inspector"
)

// TestInspectorWithEverything picks each kind of element on all pages, and changes values of every fifth one. Nothing may
// fail, and after "Undo all", the application has to look exactly as before.
func TestInspectorWithEverything(t *testing.T) {
	// The application goes on after a panic in an event handler, and only writes it into the log.
	var log_ strings.Builder
	log.SetOutput(&log_)
	defer log.SetOutput(os.Stderr)
	added := 0 // how often something was typed after "+ add"
	typing := []string{
		"a", `"Ar`, "'", "1e99px", "-50px", "jus", `font-family: "Arial", 'x`, "var(--", "rgb(1, 2", "color: tom", "font-size: 1e30px", "width: 99999999px", "gap: -1e38px",
		"font-size: 0", "padding: -20px", "0px", "box-shadow: 0 0 99999px red", "filter: blur(1e9px)", "transform: scale(0)", "transform: scale(1e30) rotate(1e30deg)", "border: 1e9px solid red",
		"flex-grow: 1e38", "line-height: 0", "line-height: 1e38", "height: 0px; width: 0px", "/* x", "}", "opacity: 1e9", "border-radius: 1e38px", "backdrop-filter: blur(9px) refract(1e30px)",
		"background: linear-gradient(1e30deg, red, blue 1e30%)", "animation: spin 0s infinite", "transition: all 1e30s", "aspect-ratio: 0", "max-width: -1px", "display: none", "position: absolute; left: 1e38px", "--primary: \"",
	}
	for _, theme := range []string{"Default", "Liquid Glass"} {
		file := filepath.Join(t.TempDir(), "state.json")
		if err := os.WriteFile(file, []byte(`{"Known":true,"Picking":true,"Width":1400,"Height":9000}`), 0o600); err != nil {
			t.Fatal(err)
		}
		t.Setenv(inspector.Variable, file)
		picked, changed, typed := 0, 0, ""
		o := options
		o.Dir, o.Look, o.Height = t.TempDir(), kit.Look{Theme: theme, Still: true}, 1400
		o.Backend = headless.New(func(w *headless.Window) {
			w.Advance(time.Second)
			in := w.Windows[0]
			pick := func(on bool) {
				if strings.Contains(in.Text(), "Point at something") != on {
					in.Click("Pick")
				}
			}
			// looks returns everything that is drawn, without a highlight.
			looks := func() (out []string) {
				w.Move(-5, -5)
				w.Advance(time.Second)
				w.Advance(time.Second)
				for _, c := range w.Output.Commands {
					out = append(out, fmt.Sprint(c.Kind, c.Rect, c.Radius, c.Width, c.Color, c.Text))
				}
				return out
			}
			// enter types something at a place in the inspector, goes through the suggestions, and takes one.
			enter := func(c backend.Command, text string) {
				in.ClickAt(c.Rect.X+3, c.Rect.Y+c.Rect.H/2)
				if focused(in) == "" {
					return // this is only shown
				}
				typed = text
				changed++
				for _, r := range typed {
					in.Type(string(r))
					w.Frame()
				}
				if field := focused(in); !strings.HasPrefix(field, fmt.Sprintf("%q (focused)", text)) {
					t.Errorf("%s: the field contains %s after typing %q", theme, field, text)
				}
				for _, k := range []backend.Key{backend.KeyArrowDown, backend.KeyArrowDown, backend.KeyEnter, backend.KeyArrowUp, backend.KeyEnter} {
					in.Press(k, 0)
					w.Frame()
				}
			}
			// change adds a declaration to the element, and changes one of the values that the inspector shows.
			change := func() {
				for _, c := range in.Commands(backend.KindText) {
					if c.Text == "+ add" {
						enter(c, typing[added%len(typing)])
						added++
						break
					}
				}
				var values []backend.Command
				for _, c := range in.Commands(backend.KindText) {
					if c.Rect.X >= 480 && (strings.HasSuffix(c.Text, "px") || c.Text == "center" || strings.HasPrefix(c.Text, "var(")) {
						values = append(values, c)
					}
				}
				if len(values) > 0 {
					enter(values[picked%len(values)], typing[changed%len(typing)])
				}
				if strings.Contains(in.Text(), "Undo all") {
					in.Click("Undo all")
				}
			}
			pages := map[string]bool{}
			for _, d := range demos {
				if pages[d.Category] {
					continue
				}
				pages[d.Category] = true
				pick(false)
				w.Click(d.Category)
				w.Advance(time.Second)
				seen := map[string]bool{}
				for y := 20.0; y < 1390; y += 37 {
					for x := 230.0; x < 1060; x += 83 {
						pick(true)
						w.Move(x, y)
						label := ""
						for _, c := range w.Commands(backend.KindText) {
							if strings.Contains(c.Text, " × ") || strings.HasPrefix(c.Text, "margin") {
								label += c.Text
							}
						}
						if seen[label] {
							continue
						}
						seen[label] = true
						picked++
						w.ClickAt(x, y)
						in.Advance(time.Second)
						if s := in.Text(); strings.Contains(s, "panic") {
							t.Fatalf("%s, %s at %v, %v: %s", theme, d.Category, x, y, s[strings.Index(s, "panic"):])
						}
						if picked%5 != 0 {
							continue
						}
						before := looks()
						change()
						if s := log_.String(); strings.Contains(s, "panic") {
							t.Fatalf("%s, %s at %v, %v, after typing %q: %.1500s", theme, d.Category, x, y, typed, s)
						}
						if after := looks(); strings.Join(before, "\n") != strings.Join(after, "\n") {
							t.Errorf("%s, %s at %v, %v: after \"Undo all\", it does not look as before", theme, d.Category, x, y)
						}
					}
				}
			}
		})
		if err := kit.Run(o, App); err != nil {
			t.Error(err)
		}
		if picked < 200 || changed < 100 {
			t.Errorf("%s: only %d elements and %d changes", theme, picked, changed)
		}
	}
	if added < len(typing) {
		t.Errorf("only %d texts were added, and there are %d", added, len(typing))
	}
}

// focused returns what the field with the keyboard contains, in quotes, or nothing.
func focused(w *headless.Window) string {
	for _, line := range strings.Split(w.Outline(), "\n") {
		if _, v, ok := strings.Cut(line, " = "); ok && strings.Contains(line, "focused") {
			return v
		}
	}
	return ""
}
