//go:build goreactgui_inspector

package inspector

import (
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/mcisback/go-react-gui/backend"
	"github.com/mcisback/go-react-gui/backend/headless"
	"github.com/mcisback/go-react-gui/internal/stylecompiler"
	"github.com/mcisback/go-react-gui/style"
	"github.com/mcisback/go-react-gui/themes"
	"github.com/mcisback/go-react-gui/ui"
)

type cardProps struct {
	Title string
	Size  int
	Wide  bool
	Color ui.Color
	Token string
}

func editCard(ctx ui.Context, p *cardProps) ui.Node {
	count := ui.UseState(ctx, "count", 3)
	more := ui.UseState(ctx, "more", false)
	var extra ui.Node
	if more.Get() {
		extra = ui.Text("There is more")
	}
	return ui.ColumnWithProps(ui.StackProps{CSSClasses: []string{"tile"}, Style: ui.Style{Padding: ui.Insets(20), Background: p.Color}},
		ui.Text(p.Title), ui.Text(fmt.Sprintf("size %d, wide %v, count %d", p.Size, p.Wide, count.Get())), extra)
}

var cards = []*cardProps{{Title: "First", Size: 2, Token: "xyzzy"}, {Title: "Second", Size: 5, Wide: true}}

func editApp(ctx ui.Context) ui.Node {
	again := ui.UseState(ctx, "again", 0)
	return ui.Column(
		ui.ComponentWithProps(editCard, cards[0]), ui.ComponentWithProps(editCard, cards[1]),
		ui.Button("Again", func() { again.Set(again.Get() + 1) }),
	)
}

type editor struct {
	*testing.T
	w, in *headless.Window
	theme *ui.Theme
	sheet *style.Sheet
}

// edit starts the application with an inspector that is so high that nothing has to be scrolled.
func edit(t *testing.T, test func(e editor)) {
	t.Helper()
	file := filepath.Join(t.TempDir(), "state.json")
	if err := os.WriteFile(file, []byte(`{"Known":true,"Picking":true,"Width":1500,"Height":5000}`), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv(Variable, file)
	sheet, err := stylecompiler.Compile("app.scss", []byte(".tile { gap: 7px; margin: 3px; border-radius: 4px; background-color: var(--surface); }"), stylecompiler.Options{})
	if err != nil {
		t.Fatal(err)
	}
	theme := themes.Default().SetMode(ui.ThemeLight).Extend(sheet)
	before := fmt.Sprintf("%#v %#v", themes.DefaultStyles.Rules, sheet.Rules)
	props := []cardProps{*cards[0], *cards[1]}
	err = ui.Run(ui.WindowOptions{Width: 600, Height: 500, Theme: theme, Backend: headless.New(func(w *headless.Window) {
		w.Frame()
		if len(w.Windows) != 1 {
			t.Fatal("there is no inspector")
		}
		settle(w)
		test(editor{t, w, w.Windows[0], theme, sheet})
	}), OnError: func(err error) { t.Error(err) }}, editApp)
	if err != nil {
		t.Fatal(err)
	}
	if fmt.Sprintf("%#v %#v", themes.DefaultStyles.Rules, sheet.Rules) != before {
		t.Error("the stylesheets were changed")
	}
	if !reflect.DeepEqual(props, []cardProps{*cards[0], *cards[1]}) {
		t.Errorf("the properties of the application were changed: %+v", *cards[0])
	}
}

// pick selects the element at the left edge of a text.
func (e editor) pick(text string, dx, dy float64) {
	e.Helper()
	r := e.w.Find(text)
	e.w.ClickAt(r.X+dx, r.Y+dy)
	settle(e.w)
}

// row returns the line with a name, the nth one from the top.
func (e editor) row(name string, nth int) (x, y float64) {
	e.Helper()
	for _, c := range e.in.Commands(backend.KindText) {
		if c.Text == name && c.Rect.X > 370 {
			if nth == 0 {
				return c.Rect.X + c.Rect.W, c.Rect.Y + c.Rect.H/2
			}
			nth--
		}
	}
	e.Fatalf("%q is not there: %s", name, content(e.in))
	return 0, 0
}

// set enters a value in the field behind a name.
func (e editor) set(name string, nth int, value string, keys ...backend.Key) {
	e.Helper()
	x, y := e.row(name, nth)
	// The value begins after the name, or after the color.
	for dx := 10.0; dx < 200; dx += 6 {
		e.in.ClickAt(x+dx, y)
		if e.in.TextInput {
			break
		}
	}
	if !e.in.TextInput {
		e.Fatalf("%s has no field", name)
	}
	e.in.Type(value)
	for _, k := range keys {
		e.in.Press(k, 0)
	}
	settle(e.w)
}

// tile returns the position and the color of the nth card.
func (e editor) tile(nth int) backend.Command {
	e.Helper()
	for _, c := range e.w.Commands(backend.KindFill) {
		if c.Rect.H > 50 && c.Rect.W > 400 && c.Rect.W < 600 {
			if nth == 0 {
				return c
			}
			nth--
		}
	}
	e.Fatal("there is no such tile")
	return backend.Command{}
}

func (e editor) gap() float64 { return e.w.Find("size 2, wide false, count 3").Y - e.w.Find("First").Y }

func TestEditingARule(t *testing.T) {
	edit(t, func(e editor) {
		start := e.gap()
		e.pick("First", -10, 5)
		if s := content(e.in); !strings.Contains(s, "app.scss, application") || strings.Contains(s, "changes, only") {
			t.Fatalf("the rule is missing: %s", s)
		}
		// It applies while typing, to everything that the rule is for.
		e.set("gap", 0, "30px")
		if d := e.gap() - start; d != 23 {
			t.Errorf("the gap has grown by %v", d)
		}
		if d := e.w.Find("size 5, wide true, count 3").Y - e.w.Find("Second").Y; d != e.gap() {
			t.Error("the other element with this rule did not change")
		}
		e.in.Press(backend.KeyArrowUp, 0)
		e.in.Press(backend.KeyArrowUp, backend.ModShift)
		if d := e.gap() - start; d != 34 {
			t.Errorf("after the arrow keys the gap has grown by %v", d)
		}
		// What means nothing changes nothing, and says why.
		e.in.Press(backend.KeyA, backend.ModControl|backend.ModMeta)
		e.in.Type("wide")
		settle(e.w)
		if s := content(e.in); e.gap()-start != 34 || !strings.Contains(s, "needs a length") {
			t.Errorf("a mistake: %v, %s", e.gap()-start, s)
		}
		e.in.Press(backend.KeyEnter, 0)
		settle(e.w)
		if s := content(e.in); !strings.Contains(s, "1 change, only in the running application") || !strings.Contains(s, "41px") {
			t.Errorf("after Enter: %s", s)
		}
		// Escape goes back to what was there before the field opened.
		e.set("gap", 0, "90px", backend.KeyEscape)
		if d := e.gap() - start; d != 34 {
			t.Errorf("after Escape: %v", d)
		}
		e.in.Click("Undo all")
		settle(e.w)
		if s := content(e.in); e.gap() != start || strings.Contains(s, "only in the running") {
			t.Errorf("after Undo all: %v, %s", e.gap()-start, s)
		}
	})
}

func TestSwitchingOffAndAdding(t *testing.T) {
	edit(t, func(e editor) {
		start := e.gap()
		e.pick("First", -10, 5)
		x, y := e.row("gap", 0)
		box := x - 30 // the switch is in front of the name
		for box > x-90 && e.gap() == start {
			e.in.ClickAt(box, y)
			settle(e.w)
			box -= 6
		}
		if d := start - e.gap(); d != 7 {
			t.Fatalf("switched off, the gap is %v smaller", d)
		}
		e.in.ClickAt(box+6, y)
		settle(e.w)
		if e.gap() != start || strings.Contains(content(e.in), "only in the running") {
			t.Error("switched on, it is not like before")
		}
		// Something new for this element only.
		width := e.tile(1).Rect.H
		e.in.Click("+ add")
		e.in.Type("height: 222px; gap: 1px")
		if e.tile(0).Rect.H == 222 {
			t.Error("it was applied before Enter")
		}
		e.in.Press(backend.KeyEnter, 0)
		settle(e.w)
		if a, b := e.tile(0).Rect.H, e.tile(1).Rect.H; a != 222 || b != width {
			t.Errorf("heights %v and %v", a, b)
		}
		if s := content(e.in); !strings.Contains(s, "2 changes") {
			t.Errorf("changes: %s", s)
		}
		// A mistake stays in the field.
		e.in.Click("+ add")
		e.in.Type("heigth: 1px")
		e.in.Press(backend.KeyEnter, 0)
		settle(e.w)
		if s := content(e.in); !strings.Contains(s, "Unsupported property") || !e.in.TextInput {
			t.Errorf("mistake: %s", s)
		}
		e.in.Press(backend.KeyEscape, 0)
		e.in.Click("Undo all")
		settle(e.w)
		if e.tile(0).Rect.H != width || e.gap() != start {
			t.Error("not like before")
		}
	})
}

func TestEditingWhatTheCodeSays(t *testing.T) {
	edit(t, func(e editor) {
		x := e.w.Find("First").X
		e.pick("First", -10, 5)
		e.set("padding-left", 0, "50px", backend.KeyEnter)
		if d := e.w.Find("First").X - x; d != 30 {
			t.Errorf("the text has moved by %v", d)
		}
		if d := e.w.Find("Second").X - x; d != 0 {
			t.Error("the other element has changed, too")
		}
		// The application is evaluated again, and the change stays.
		e.w.Press(backend.KeyEscape, 0)
		e.w.Click("Again")
		settle(e.w)
		if d := e.w.Find("First").X - x; d != 30 {
			t.Errorf("after another evaluation: %v", d)
		}
		e.in.Click("Undo all")
		settle(e.w)
		if e.w.Find("First").X != x {
			t.Error("not like before")
		}
	})
}

func TestEditingVariables(t *testing.T) {
	edit(t, func(e editor) {
		button := func() backend.Color {
			at := e.w.Find("Again")
			for _, c := range e.w.Commands(backend.KindFill) {
				if c.Rect.H < 50 && c.Rect.Y < at.Y && c.Rect.Y+c.Rect.H > at.Y+at.H {
					return c.Color
				}
			}
			return backend.Color{}
		}
		was := button()
		e.pick("Again", 2, 5)
		e.w.Press(backend.KeyEscape, 0)
		e.set("--primary", 0, "#c00000", backend.KeyEnter)
		e.w.Move(1, 499)
		settle(e.w)
		if c := button(); c != (backend.Color{R: 0xc0, A: 255}) {
			t.Errorf("the button is %v", c)
		}
		e.w.Move(center(e.w, "Again"))
		settle(e.w)
		settle(e.w)
		if c := button(); c.R >= 0xc0 || c.R < 0x80 || c.G != 0 {
			t.Errorf("the hovered button is %v", c)
		}
		e.w.Move(1, 499)
		e.in.Click("Undo all")
		settle(e.w)
		settle(e.w)
		if c := button(); c != was {
			t.Errorf("after Undo all it is %v, not %v", c, was)
		}
	})
}

func TestEditingPropertiesAndStates(t *testing.T) {
	edit(t, func(e editor) {
		e.pick("First", -10, 5)
		e.set("Title", 0, "Changed", backend.KeyEnter)
		e.set("Size", 0, "70", backend.KeyArrowUp, backend.KeyEnter)
		e.set("state count", 0, "12", backend.KeyEnter)
		e.w.Find("Changed")
		e.w.Find("size 71, wide false, count 12")
		e.w.Find("size 5, wide true, count 3")
		// A switch.
		x, y := e.row("Wide", 0)
		for dx := 10.0; dx < 200 && !strings.Contains(e.w.Text(), "size 71, wide true"); dx += 6 {
			e.in.ClickAt(x+dx, y)
			settle(e.w)
		}
		e.w.Find("size 71, wide true, count 12")
		x, y = e.row("state more", 0)
		for dx := 10.0; dx < 200 && !strings.Contains(e.w.Text(), "There is more"); dx += 6 {
			e.in.ClickAt(x+dx, y)
			settle(e.w)
		}
		e.w.Find("There is more")
		e.set("Size", 0, "many")
		if s := content(e.in); !strings.Contains(s, "whole number") {
			t.Errorf("mistake: %s", s)
		}
		e.in.Press(backend.KeyEscape, 0)
		e.set("Color", 0, "#00ff00", backend.KeyEnter)
		if c := e.tile(0).Color; c != (backend.Color{G: 255, A: 255}) {
			t.Errorf("the tile is %v", c)
		}
		if s := content(e.in); strings.Contains(s, "xyzzy") {
			t.Error("a secret is visible")
		}
		// The application passes its properties again.
		e.w.Press(backend.KeyEscape, 0)
		e.w.Click("Again")
		settle(e.w)
		e.w.Find("Changed")
		e.in.Click("Undo all")
		settle(e.w)
		e.w.Find("First")
		e.w.Find("size 2, wide false, count 12") // a state belongs to the application again
	})
}

func TestCopying(t *testing.T) {
	edit(t, func(e editor) {
		e.pick("First", -10, 5)
		e.set("gap", 0, "30px", backend.KeyEnter)
		e.in.Click("+ add")
		e.in.Type("opacity: 0.5")
		e.in.Press(backend.KeyEnter, 0)
		settle(e.w)
		e.set("--surface", 0, "#eeeeff", backend.KeyEnter)
		e.set("Title", 0, "Changed", backend.KeyEnter)
		e.in.Click("Copy as CSS")
		text, _ := e.in.ReadClipboard()
		for _, want := range []string{
			"/* app.scss, line", ".tile {\n  gap: 30px; /* was 7px */\n}", ":root {\n  --surface: #eeeeff; /* was #f4f4f5 */\n}", "column.tile {\n  opacity: 0.5;\n}", "Title: Changed", "4 changes",
		} {
			if want == "4 changes" {
				if !strings.Contains(content(e.in), want) {
					t.Errorf("changes: %s", content(e.in))
				}
			} else if !strings.Contains(text, strings.Replace(want, ", line", " */", 1)) {
				t.Errorf("%q is missing in:\n%s", want, text)
			}
		}
		// The stylesheet is loaded again, for example because the change was written into it.
		next, err := stylecompiler.Compile("app.scss", []byte(".tile { gap: 9px; }"), stylecompiler.Options{})
		if err != nil {
			t.Fatal(err)
		}
		e.theme.ReplaceSheet(e.sheet, next)
		settle(e.w)
		settle(e.w)
		if s := content(e.in); !strings.Contains(s, "3 changes") || !strings.Contains(s, "gap box 9px") {
			t.Errorf("after loading the stylesheet again: %s", s)
		}
	})
}

func TestColors(t *testing.T) {
	for _, c := range []ui.Color{{R: 255, A: 255}, {R: 0x7c, G: 0x3a, B: 0xed, A: 255}, {G: 128, B: 128, A: 255}, {R: 255, G: 255, B: 255, A: 255}, {A: 255}, {R: 200, G: 190, B: 20, A: 255}} {
		h, s, l := toHSL(c)
		got := fromHSL(h, s, l)
		near := func(a, b uint8) bool { return max(a, b)-min(a, b) <= 3 }
		if !near(got.R, c.R) || !near(got.G, c.G) || !near(got.B, c.B) {
			t.Errorf("%v became %v (%v, %v, %v)", c, got, h, s, l)
		}
	}
	for in, want := range map[string]string{"10px": "11px", "-3px": "-2px", "0.5": "1.5", "4px 8px": "5px 8px", "#102030": "#102030", "auto": "auto", "rgba(10, 0, 0, 1)": "rgba(11, 0, 0, 1)"} {
		if got := stepped(in, 1); got != want {
			t.Errorf("%s became %s, want %s", in, got, want)
		}
	}
}
