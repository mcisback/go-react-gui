package ui

import (
	"fmt"
	"testing"

	"github.com/mcisback/go-react-gui/backend"
)

func field(p TextFieldProps, last *string) func(Context) Node {
	return func(ctx Context) Node {
		s := UseState(ctx, "text", p.Value)
		*last = s.Get()
		q := p
		q.Value = s.Get()
		q.OnChange = s.Set
		return column(TextField(q), Button("Other", nil))
	}
}

func TestTextFieldEditing(t *testing.T) {
	primary := ModControl
	if !primary.Primary() {
		primary = ModMeta
	}
	var got string
	w := open(t, field(TextFieldProps{Placeholder: "Name", AutoFocus: true, MaxLength: 20}, &got))
	step := func(name, want string, fn func()) {
		t.Helper()
		fn()
		w.Frame()
		if got != want {
			t.Fatalf("%s: %q, want %q", name, got, want)
		}
	}
	keys := func(m Modifiers, ks ...Key) func() {
		return func() {
			for _, k := range ks {
				w.Press(k, m)
			}
		}
	}
	w.expect("Name|Other")
	if !w.TextInput {
		t.Error("the field did not take the focus")
	}
	step("type", "héllo wörld", func() { w.Type("héllo "); w.Type("wörld") })
	step("backspace", "héllo wörl", keys(0, KeyBackspace))
	step("insert before", "héllo wörXl", func() { w.Press(KeyArrowLeft, 0); w.Type("X") })
	step("delete", "héllo wörX", keys(0, KeyDelete))
	step("delete a word", "héllo ", keys(ModControl, KeyBackspace))
	step("undo", "héllo wörX", keys(primary, KeyZ))
	step("redo", "héllo ", keys(primary|ModShift, KeyZ))
	step("replace a selection", "éllo ", func() { w.Press(KeyHome, 0); w.Press(KeyArrowRight, ModShift); w.Press(KeyDelete, 0) })
	step("copy and paste", "éllo éllo ", func() {
		keys(primary, KeyA, KeyC)()
		w.Press(KeyEnd, 0)
		w.Press(KeyV, primary)
	})
	step("cut", "", keys(primary, KeyA, KeyX))
	step("limit and line breaks", "a b34567890123456789", func() { w.Type("a\nb34567890123456789 too much") })
	step("undo all", "", func() {
		for range 20 {
			w.Press(KeyZ, primary)
		}
		w.Press(KeyA, primary)
		w.Press(KeyBackspace, 0)
	})
}

func TestTextFieldPointer(t *testing.T) {
	var got string
	w := open(t, field(TextFieldProps{Value: "one two three"}, &got))
	r := w.Find("one two three")
	y := r.Y + 2
	w.ClickAt(r.X+r.W+20, y)
	w.Type("!")
	w.ClickAt(r.X, y)
	w.Type("<")
	if w.Frame(); got != "<one two three!" {
		t.Errorf("clicks: %q", got)
	}
	// Select everything by dragging.
	w.Move(r.X-1, y)
	w.Button(true)
	w.Move(r.X+300, y)
	w.Button(false)
	w.Type("alpha beta")
	if w.Frame(); got != "alpha beta" {
		t.Errorf("drag: %q", got)
	}
	r = w.Find("alpha beta")
	w.ClickAt(r.X+r.W-6, y)
	w.ClickAt(r.X+r.W-6, y)
	w.Type("x")
	if w.Frame(); got != "alpha x" {
		t.Errorf("double click: %q", got)
	}
}

func TestTextFieldSubmitAndRejectedChange(t *testing.T) {
	submitted := 0
	w := open(t, func(ctx Context) Node {
		return BoxWithProps(BoxProps{OnClick: func(*PointerEvent) { t.Error("clicked") }, OnKeyDown: func(e *KeyEvent) {
			if e.Key == KeyEnter {
				t.Error("the key was passed on")
			}
		}}, TextField(TextFieldProps{Value: "fixed", AutoFocus: true, OnSubmit: func() { submitted++ }}))
	})
	w.Type("x")
	w.Press(KeyEnter, 0)
	w.expect("fixed")
	if submitted != 1 {
		t.Errorf("submitted %d times", submitted)
	}
}

func TestLongTextStaysVisible(t *testing.T) {
	var got string
	w := open(t, field(TextFieldProps{Value: fmt.Sprint(1e15, " ", "a long text that does not fit into the field at all, not even nearly so"), AutoFocus: true, Style: Style{Width: Px(150)}}, &got))
	w.Press(KeyEnd, 0)
	text := w.Commands(backend.KindText)[0].Rect
	if end := text.X + text.W; end > 150 || end < 100 {
		t.Errorf("the end of the text is at %v", end)
	}
	w.Press(KeyHome, 0)
	if x := w.Commands(backend.KindText)[0].Rect.X; x < 0 {
		t.Errorf("the start of the text is at %v", x)
	}
}

func TestPlaceholderStaysOnOneLine(t *testing.T) {
	const long = "A placeholder that is much longer than the field"
	w := open(t, func(ctx Context) Node {
		return column(TextField(TextFieldProps{Placeholder: long, Style: Style{Width: Px(130)}}))
	})
	w.expect(long)
}

func TestScrollView(t *testing.T) {
	evaluations := 0
	w := open(t, func(ctx Context) Node {
		evaluations++
		var rows []Node
		for i := range 50 {
			rows = append(rows, ButtonWithProps(ButtonProps{Text: fmt.Sprint("Row ", i), Style: Style{Height: Px(40)}}))
		}
		return ColumnWithProps(StackProps{Grow: 1, Style: Style{Height: Px(300)}}, Text("Header"), ScrollView(rows...))
	})
	top := w.Find("Row 0").Y
	w.Move(50, 150)
	wheel := func(dy float64) { w.Frame(backend.Event{Kind: backend.EventScroll, DY: dy}) }
	wheel(35)
	if y := w.Find("Row 0").Y; y != top-35 {
		t.Errorf("moved to %v from %v", y, top)
	}
	wheel(1e6)
	if r := w.Find("Row 49"); r.Y+r.H > 300 || r.Y < 260 {
		t.Errorf("the last row is at %v", r)
	}
	wheel(-1e6)
	if y := w.Find("Row 0").Y; y != top {
		t.Errorf("returned to %v", y)
	}
	// The focus takes the content along.
	w.ClickAt(50, top+2)
	for range 20 {
		w.Press(KeyTab, 0)
	}
	if r := w.Find("Row 20"); r.Y < 30 || r.Y+r.H > 300 {
		t.Errorf("the focused row is at %v", r)
	}
	w.Press(KeyHome, 0)
	// The thumb.
	w.Move(394, 40)
	w.Button(true)
	w.Move(394, 1000)
	w.Button(false)
	w.Find("Row 49")
	if evaluations != 1 {
		t.Errorf("%d evaluations", evaluations)
	}
}

func TestShortcutsAndFocusHandle(t *testing.T) {
	var log []string
	w := open(t, func(ctx Context) Node {
		f := UseFocus(ctx, "field")
		return BoxWithProps(BoxProps{OnShortcut: func(e *KeyEvent) {
			log = append(log, fmt.Sprint(e.Key == KeyF))
			f.Focus()
		}}, TextField(TextFieldProps{Handle: f, OnFocus: func() { log = append(log, "focus") }}))
	})
	w.Press(KeyF, ModControl)
	w.Press(KeyHome, 0) // handled by the field
	w.Press(KeyG, ModControl)
	if got := fmt.Sprint(log); got != "[true focus false]" || !w.TextInput {
		t.Errorf("%v, typing %v", got, w.TextInput)
	}
}

func TestReplacedTextHasNoHistory(t *testing.T) {
	value, passed := "", 0
	w := open(t, func(ctx Context) Node {
		s := UseState(ctx, "text", "")
		value = s.Get()
		return BoxWithProps(BoxProps{OnShortcut: func(e *KeyEvent) { passed++ }},
			TextField(TextFieldProps{Value: s.Get(), OnChange: s.Set, OnSubmit: func() { s.Set("") }, AutoFocus: true}))
	})
	w.Type("sent")
	w.Press(KeyEnter, 0)
	primary := ModControl
	if !primary.Primary() {
		primary = ModMeta
	}
	w.Press(KeyZ, primary)
	if value != "" || passed != 1 {
		t.Errorf("text %q, shortcut %d times", value, passed)
	}
}

// A field whose text the application formats or completes can be typed in further.
func TestCaretStaysAtTheEndOfReplacedText(t *testing.T) {
	got := ""
	w := open(t, func(ctx Context) Node {
		s := UseState(ctx, "text", "")
		got = s.Get()
		return Column(TextField(TextFieldProps{Value: s.Get(), AutoFocus: true, OnChange: func(v string) {
			if v == "jus" {
				v = "justify: "
			}
			s.Set(v)
		}}))
	})
	w.Frame()
	for _, c := range "jus" {
		w.Type(string(c))
	}
	w.Type("cen")
	w.Type("ter")
	if w.Frame(); got != "justify: center" {
		t.Errorf("the text is %q", got)
	}
	// Elsewhere, the caret stays where it is.
	w.Press(KeyHome, 0)
	w.Type("x")
	w.Type("y")
	if w.Frame(); got != "xyjustify: center" {
		t.Errorf("the text is %q", got)
	}
}

func TestSelectAll(t *testing.T) {
	got := ""
	w := open(t, func(ctx Context) Node {
		s := UseState(ctx, "text", "before")
		got = s.Get()
		return Column(TextField(TextFieldProps{Value: s.Get(), AutoFocus: true, SelectAll: true, OnChange: s.Set}))
	})
	w.Frame()
	w.Type("after")
	if w.Frame(); got != "after" {
		t.Errorf("the text is %q", got)
	}
}

// What looks like one character is one for the caret, too.
func TestTextFieldWithEmoji(t *testing.T) {
	got := ""
	w := open(t, field(TextFieldProps{Value: "a👨‍👩‍👧🇮🇹e\u0301", AutoFocus: true}, &got))
	w.Press(KeyEnd, 0)
	for i, want := range []string{"a👨‍👩‍👧🇮🇹", "a👨‍👩‍👧", "a"} {
		w.Press(KeyBackspace, 0)
		if w.Frame(); got != want {
			t.Errorf("Backspace %d: %q, want %q", i+1, got, want)
		}
	}
	w.Type("🇮🇹👍🏽")
	w.Press(KeyArrowLeft, 0)
	w.Press(KeyArrowLeft, 0)
	w.Press(KeyDelete, 0)
	if w.Frame(); got != "a👍🏽" {
		t.Errorf("Delete: %q", got)
	}
	w.Press(KeyArrowRight, ModShift)
	w.Type("b")
	if w.Frame(); got != "ab" {
		t.Errorf("selected with Shift: %q", got)
	}
}
