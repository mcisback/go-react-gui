//go:build goreactgui_inspector

package inspector

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/mcisback/go-react-gui/backend"
	"github.com/mcisback/go-react-gui/backend/headless"
	"github.com/mcisback/go-react-gui/ui"
	"github.com/mcisback/go-react-gui/widgets"
)

// The list follows at once, so that no test depends on how fast the computer is. TestFollowingLater checks the delay.
func init() { interval = 0 }

type counterProps struct {
	Title    string
	Password string
	OnSave   func()
}

var saves int

func save() { saves++ }

func counter(ctx ui.Context, p counterProps) ui.Node {
	count := ui.UseState(ctx, "count", 3)
	menu := ui.UseState(ctx, "menu", false)
	token := ui.UseState(ctx, "apiToken", "xyzzy")
	_ = token
	var popup ui.Node
	if menu.Get() {
		popup = ui.Popup(ui.PopupProps{OnDismiss: func() { menu.Set(false) }}, ui.Text("In the menu"))
	}
	return ui.ColumnWithProps(ui.StackProps{ID: "counter", CSSClasses: []string{"card", "wide"}, Style: ui.Style{Padding: ui.Insets(20), Margin: ui.InsetsXY(7, 9)}},
		ui.Text(p.Title),
		ui.ButtonWithProps(ui.ButtonProps{ID: "more", Text: "More", OnClick: func() { count.Set(count.Get() + 1) }}),
		ui.ButtonWithProps(ui.ButtonProps{ID: "save", Text: "Save", OnClick: p.OnSave}),
		ui.ButtonWithProps(ui.ButtonProps{Text: "Menu", OnClick: func() { menu.Set(true) }}),
		widgets.Input(widgets.InputProps{Label: "Password", Password: true, Default: "hunter2"}),
		popup,
	)
}

func app(ctx ui.Context) ui.Node {
	gone := ui.UseState(ctx, "gone", false)
	if gone.Get() {
		return ui.Text("Nothing left")
	}
	return ui.Column(ui.Button("Remove", func() { gone.Set(true) }), ui.ComponentWithProps(counter, counterProps{Title: "A title", Password: "swordfish", OnSave: save}))
}

// run starts the application and passes both windows to a test.
func run(t *testing.T, test func(w, in *headless.Window)) {
	t.Helper()
	err := ui.Run(ui.WindowOptions{Width: 600, Height: 500, Backend: headless.New(func(w *headless.Window) {
		w.Frame()
		if len(w.Windows) != 1 || w.Windows[0].Title != "Inspector" {
			t.Fatalf("%d other windows", len(w.Windows))
		}
		settle(w)
		test(w, w.Windows[0])
	}), OnError: func(err error) { t.Error(err) }}, app)
	if err != nil {
		t.Fatal(err)
	}
}

// settle shows some frames, until the list has followed the application.
func settle(w *headless.Window) {
	for range 3 {
		w.Advance(300 * time.Millisecond)
		for _, o := range w.Windows {
			o.Advance(300 * time.Millisecond)
		}
	}
}

// highlighted returns how much of each color of the highlight is drawn.
func highlighted(w *headless.Window) (content, padding, margin int) {
	for _, c := range w.Commands(backend.KindFill) {
		switch {
		case c.Color == (backend.Color{R: 86, G: 156, B: 255, A: 110}):
			content++
		case c.Color == (backend.Color{R: 120, G: 200, B: 110, A: 120}):
			padding++
		case c.Color == (backend.Color{R: 250, G: 160, B: 70, A: 120}):
			margin++
		}
	}
	return
}

// content returns all texts of a window, also those that have to be scrolled to, without quotes.
func content(w *headless.Window) string {
	return strings.Join(strings.Fields(strings.NewReplacer("\\\"", "", "\"", "").Replace(w.Outline())), " ")
}

func center(w *headless.Window, text string) (x, y float64) {
	r := w.Find(text)
	return r.X + r.W/2, r.Y + r.H/2
}

func TestPointAndClick(t *testing.T) {
	saves = 0
	run(t, func(w, in *headless.Window) {
		if c, _, _ := highlighted(w); c != 0 {
			t.Error("something is highlighted at the beginning")
		}
		// Pointing at an element shows its box and how it is called.
		x, y := center(w, "Save")
		w.Move(x, y)
		if c, p, _ := highlighted(w); c != 1 || p == 0 {
			t.Errorf("content %d, padding %d", c, p)
		}
		for _, want := range []string{"button", "#save", ".primary", "counter", "margin 0", "padding 0 14"} {
			if !strings.Contains(w.Text(), want) {
				t.Errorf("the label does not contain %q: %s", want, w.Text())
			}
		}
		// A click selects it. The application does not notice.
		w.ClickAt(x, y)
		settle(w)
		if saves != 0 {
			t.Error("the click reached the application")
		}
		s := content(in)
		for _, want := range []string{"#save", "Box", "margin", "border", "padding", "Title", "A title", "state count box 3", "OnClick", "inspector.save", "inspector_test.go:", "button.primary", "background-color", "var(--primary)"} {
			if !strings.Contains(s, want) {
				t.Errorf("the details do not contain %q:\n%s", want, s)
			}
		}
		for _, secret := range []string{"swordfish", "xyzzy", "hunter2"} {
			if strings.Contains(s, secret) {
				t.Errorf("%q is visible", secret)
			}
		}
		// A field is one thing, not several.
		label := w.Find("Password")
		w.ClickAt(label.X+20, label.Y+label.H+16)
		settle(w)
		if s := content(in); !strings.Contains(s, "ui.textField") || !strings.Contains(s, "Password checkbox true") || strings.Contains(s, "::part(viewport)") {
			t.Errorf("a click on a field: %s", s)
		}
		// Margins of a container.
		r := w.Find("A title")
		w.Move(r.X-10, r.Y+r.H/2)
		if _, p, m := highlighted(w); p != 4 || m != 4 {
			t.Errorf("padding %d, margin %d", p, m)
		}
		w.Move(-5, -5)
		if c, _, _ := highlighted(w); c != 0 {
			t.Error("the highlight stays when the pointer has left the window")
		}
	})
}

func TestUsingTheApplication(t *testing.T) {
	saves = 0
	run(t, func(w, in *headless.Window) {
		for _, end := range []func(){
			func() { w.Press(backend.KeyEscape, 0) },
			func() { in.Click("Pick") },
			func() { w.Press(backend.KeyC, backend.ModShift|backend.ModControl|backend.ModMeta) },
		} {
			saves = 0
			end()
			w.Click("Save")
			if saves != 1 {
				t.Fatal("the application does not react after picking has ended")
			}
			if c, _, _ := highlighted(w); c != 0 {
				t.Error("there is still a highlight")
			}
			in.Click("Pick")
			if w.Click("Save"); saves != 1 {
				t.Fatal("picking did not begin again")
			}
		}
		// States follow.
		w.Press(backend.KeyEscape, 0)
		in.Click("inspector.counter")
		settle(w)
		w.Click("More")
		settle(w)
		if s := content(in); !strings.Contains(s, "state count box 4") || !strings.Contains(s, "evaluated 2 ×") {
			t.Errorf("the state did not change: %s", s)
		}
	})
}

// An application that changes all the time does not draw the inspector each time, but the last change is never lost.
func TestFollowingLater(t *testing.T) {
	before := interval
	defer func() { interval = before }()
	run(t, func(w, in *headless.Window) {
		w.Press(backend.KeyEscape, 0)
		in.Click("inspector.counter")
		settle(w)
		interval = time.Hour
		w.Click("More") // the inspector was just drawn, so it waits
		settle(w)
		if s := content(in); !strings.Contains(s, "state count box 3") {
			t.Errorf("it did not wait: %s", s)
		}
	})
	interval = 50 * time.Millisecond
	run(t, func(w, in *headless.Window) {
		w.Press(backend.KeyEscape, 0)
		in.Click("inspector.counter")
		w.Click("More")
		w.Click("More")
		for end := time.Now().Add(10 * time.Second); !strings.Contains(content(in), "state count box 5"); time.Sleep(5 * time.Millisecond) {
			if time.Now().After(end) {
				t.Fatalf("the last change is missing: %s", content(in))
			}
			w.Frame()
		}
	})
}

func TestTheListOfElements(t *testing.T) {
	run(t, func(w, in *headless.Window) {
		if s := content(in); strings.Contains(s, "widgets.input") || !strings.Contains(s, "counter") || strings.Contains(s, "inspector.window") {
			t.Errorf("list: %s", s)
		}
		// Pointing at a line highlights the element in the application.
		x, y := center(in, `"Save"`)
		in.Move(x, y)
		w.Frame()
		if c, _, _ := highlighted(w); c != 1 {
			t.Error("nothing is highlighted")
		}
		in.Move(700, 400)
		w.Frame()
		if c, _, _ := highlighted(w); c != 0 {
			t.Error("the highlight stays")
		}
		in.Click("Inside of widgets")
		if !strings.Contains(content(in), "widgets.input") {
			t.Error("the components of the framework are missing")
		}
		in.Click("Inside of widgets")
		in.Click("Name, #id, .class or text")
		in.Type("#save")
		if s := content(in); !strings.Contains(s, "#save") || strings.Contains(s, "#more") {
			t.Errorf("search: %s", s)
		}
		// Something else is picked: the search would hide it.
		x, y = center(w, "More")
		w.ClickAt(x, y)
		settle(w)
		if s := content(in); !strings.Contains(s, "#more") {
			t.Errorf("after picking: %s", s)
		}
	})
}

func TestPopupsAndWhatDisappears(t *testing.T) {
	run(t, func(w, in *headless.Window) {
		w.Press(backend.KeyEscape, 0)
		w.Click("Menu")
		settle(w)
		w.Press(backend.KeyC, backend.ModShift|backend.ModControl|backend.ModMeta)
		popup := w
		if i := slices.IndexFunc(w.Windows, func(o *headless.Window) bool { return o.Options.Popup }); i >= 0 {
			popup = w.Windows[i]
		}
		x, y := center(popup, "In the menu")
		popup.Move(x, y)
		if c, _, _ := highlighted(popup); c != 1 {
			t.Error("the element in the popup is not highlighted")
		}
		popup.ClickAt(x, y)
		settle(w)
		if s := content(in); !strings.Contains(s, "popup") || !strings.Contains(s, "In the menu") {
			t.Errorf("the popup is not in the list: %s", s)
		}
		// The selected and highlighted element disappears.
		x, y = center(w, "A title")
		w.Move(x, y)
		w.ClickAt(x, y)
		w.Press(backend.KeyEscape, 0)
		w.Press(backend.KeyEscape, 0) // closes the popup
		w.Click("Remove")
		settle(w)
		if s := content(in); !strings.Contains(s, "Nothing left") || !strings.Contains(s, "Click an element") {
			t.Errorf("after removing: %s", s)
		}
	})
}

func TestClosingTheInspector(t *testing.T) {
	saves = 0
	run(t, func(w, in *headless.Window) {
		x, y := center(w, "Save")
		w.Move(x, y)
		in.Frame(backend.Event{Kind: backend.EventCloseRequest})
		w.Frame()
		if len(w.Windows) != 0 {
			t.Fatal("the window is still open")
		}
		if c, _, _ := highlighted(w); c != 0 {
			t.Error("the highlight stays")
		}
		if w.Click("Save"); saves != 1 {
			t.Error("the application does not react")
		}
	})
}

// After a change of the code, the application starts again and the inspector continues.
func TestRemembering(t *testing.T) {
	file := filepath.Join(t.TempDir(), "state.json")
	t.Setenv(Variable, file)
	run(t, func(w, in *headless.Window) {
		w.ClickAt(center(w, "More"))
		w.Press(backend.KeyEscape, 0)
		in.SetPosition(40, 50)
		in.Frame()
		in.Click("Inside of widgets")
		settle(w)
	})
	run(t, func(w, in *headless.Window) {
		if x, y := in.Position(); x != 40 || y != 50 {
			t.Errorf("position %d, %d", x, y)
		}
		s := content(in)
		if !strings.Contains(s, "#more") || !strings.Contains(s, "state count") || !strings.Contains(s, "widgets.input") || strings.Contains(s, "Point at something") {
			t.Errorf("not as before: %s", s)
		}
	})
	if err := os.WriteFile(file, []byte("{broken"), 0o600); err != nil {
		t.Fatal(err)
	}
	run(t, func(w, in *headless.Window) {})
}

func TestBackendWithOneWindow(t *testing.T) {
	saves = 0
	b := headless.New(func(w *headless.Window) {
		w.Frame()
		if len(w.Windows) != 0 {
			t.Error("there is a second window")
		}
		if w.Click("Save"); saves != 1 {
			t.Error("the application does not react")
		}
	})
	b.Limit = &backend.Capabilities{}
	if err := ui.Run(ui.WindowOptions{Backend: b}, app); err != nil {
		t.Fatal(err)
	}
}
