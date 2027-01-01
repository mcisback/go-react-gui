package main

import (
	"slices"
	"testing"
	"time"

	"github.com/mcisback/go-react-gui/backend"
	"github.com/mcisback/go-react-gui/backend/headless"
	"github.com/mcisback/go-react-gui/examples/internal/kit"
)

// TestEverythingHasAName looks at all controls of the gallery as somebody who cannot see them.
func TestEverythingHasAName(t *testing.T) {
	run(t, kit.Look{}, func(w *headless.Window) {
		roles := map[string]int{}
		for _, d := range demos {
			w.Click(d.Category)
			w.Advance(time.Second)
			var problems []string
			var visit func(list []backend.Element, in string)
			visit = func(list []backend.Element, in string) {
				for _, e := range list {
					roles[e.Role]++
					here := in + " > " + e.Role
					switch e.Role {
					case "button", "checkbox", "switch", "radio button", "text field", "select", "tab", "menu", "menu item", "option", "link", "splitter", "control":
						if e.Name == "" && !slices.Contains(problems, here) {
							problems = append(problems, here)
						}
					case "slider": // those of the gallery have no label, which is up to the application
						if e.Value == "" {
							problems = append(problems, here+" has no value")
						}
					}
					visit(e.Inside, here)
				}
			}
			visit(w.Elements(), "")
			for _, p := range problems {
				t.Errorf("%s: somebody who cannot see it does not know what this is:%s", d.Category, p)
			}
		}
		if roles["button"] < 100 || roles["text field"] < 30 || roles["slider"] == 0 || roles["control"] > 0 {
			t.Errorf("roles: %v", roles)
		}
	})
}
