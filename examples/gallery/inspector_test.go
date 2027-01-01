//go:build goreactgui_inspector

package main

import (
	"fmt"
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

// TestInspectorWithEverything picks each kind of element on all pages, and changes values of every third one. Nothing may
// fail, and after "Undo all", the application has to look exactly as before.
func TestInspectorWithEverything(t *testing.T) {
	for _, theme := range []string{"Default", "Liquid Glass", "Carbon"} {
		file := filepath.Join(t.TempDir(), "state.json")
		if err := os.WriteFile(file, []byte(`{"Known":true,"Picking":true,"Width":1400,"Height":9000}`), 0o600); err != nil {
			t.Fatal(err)
		}
		t.Setenv(inspector.Variable, file)
		picked, changed := 0, 0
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
			// change goes through the values that the inspector shows, and types something with suggestions.
			change := func() {
				n := 0
				for _, c := range in.Commands(backend.KindText) {
					value := strings.HasSuffix(c.Text, "px") || c.Text == "center" || c.Text == "+ add" || strings.HasPrefix(c.Text, "var(")
					if !value || c.Rect.X < 480 || n == 4 {
						continue
					}
					n, changed = n+1, changed+1
					in.ClickAt(c.Rect.X+3, c.Rect.Y+c.Rect.H/2)
					in.Type("a")
					for _, k := range []backend.Key{backend.KeyArrowDown, backend.KeyArrowDown, backend.KeyEnter, backend.KeyArrowUp, backend.KeyEnter} {
						in.Press(k, 0)
						w.Frame()
					}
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
						if picked%3 != 0 {
							continue
						}
						before := looks()
						change()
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
}
