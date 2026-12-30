package ui

import (
	"strings"
	"testing"

	"github.com/mcisback/go-react-gui/backend"
	"github.com/mcisback/go-react-gui/backend/headless"
	"github.com/mcisback/go-react-gui/internal/engine"
	"github.com/mcisback/go-react-gui/internal/fonts"
	"github.com/mcisback/go-react-gui/internal/text"
)

// window drives the complete framework through the headless backend.
type window struct {
	*headless.Window
	t    testing.TB
	errs []string
	view *engine.View
}

func open(t testing.TB, app func(Context) Node) *window {
	return openWith(t, headless.New(nil).Capabilities(), app)
}

func openWith(t testing.TB, c backend.Capabilities, app func(Context) Node) *window {
	return openThemed(t, c, nil, app)
}

func openThemed(t testing.TB, c backend.Capabilities, theme *Theme, app func(Context) Node) *window {
	t.Helper()
	w := &window{t: t}
	loaded, err := text.LoadFonts(fonts.Builtin())
	if err != nil {
		t.Fatal(err)
	}
	e := newApplication(WindowOptions{Theme: theme, OnError: func(err error) { w.errs = append(w.errs, err.Error()) }}, app, c, loaded)
	w.view = e.(*engine.View)
	w.Window = headless.Open(backend.WindowOptions{Width: 400, Height: 300}, e)
	t.Cleanup(func() {
		w.Close()
		for _, e := range w.errs {
			t.Errorf("unexpected error: %s", e)
		}
		if len(w.Textures) > 0 {
			t.Errorf("%d textures were not destroyed", len(w.Textures))
		}
	})
	return w
}

func (w *window) expect(want string) {
	w.t.Helper()
	w.Frame()
	if got := w.Text(); got != want {
		w.t.Fatalf("on screen: %q, want %q", got, want)
	}
}

func (w *window) moveTo(s string) {
	r := w.Find(s)
	w.Move(r.X+1, r.Y+1)
}

// expectError consumes the errors and checks that one contains all parts.
func (w *window) expectError(parts ...string) {
	w.t.Helper()
	errs := w.errs
	w.errs = nil
search:
	for _, e := range errs {
		for _, p := range parts {
			if !strings.Contains(e, p) {
				continue search
			}
		}
		return
	}
	w.t.Fatalf("no error with %q in %q", parts, errs)
}
