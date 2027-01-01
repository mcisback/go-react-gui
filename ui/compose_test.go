package ui

import (
	"strings"
	"testing"

	"github.com/mcisback/go-react-gui/backend"
	"github.com/mcisback/go-react-gui/geom"
)

// underlines returns the lines below what is being composed.
func (w *window) underlines() (out []geom.Rect) {
	for _, c := range w.Commands(backend.KindFill) {
		if c.Rect.H == 1 && c.Rect.W > 1 {
			out = append(out, c.Rect)
		}
	}
	return out
}

func TestComposingInATextField(t *testing.T) {
	got, submitted := "", 0
	w := open(t, field(TextFieldProps{Value: "ab", Placeholder: "Name", AutoFocus: true, OnSubmit: func() { submitted++ }}, &got))
	w.Press(KeyArrowRight, 0)
	w.Press(KeyArrowLeft, 0) // a|b
	before := w.TextArea
	w.Compose("か")
	w.Compose("かん")
	if w.expect("aかんb|Other"); got != "ab" {
		t.Errorf("the value is %q before anything was entered", got)
	}
	if u := w.underlines(); len(u) != 1 {
		t.Errorf("underlined: %v", u)
	}
	if w.TextArea.X <= before.X || w.TextArea.W > 5 || w.TextArea.H < 5 {
		t.Errorf("the suggestions appear at %v, before at %v", w.TextArea, before)
	}
	// The keys belong to the input method.
	for _, k := range []Key{KeyEnter, KeyArrowLeft, KeyBackspace, KeyTab, KeyEscape} {
		w.Press(k, 0)
	}
	if w.expect("aかんb|Other"); submitted != 0 || got != "ab" {
		t.Errorf("a key had an effect: %q, submitted %d", got, submitted)
	}
	w.Type("漢")
	if w.expect("a漢b|Other"); got != "a漢b" || len(w.underlines()) != 0 {
		t.Errorf("entered: %q, underlined %v", got, w.underlines())
	}
	w.Press(KeyEnter, 0)
	if submitted != 1 {
		t.Error("Enter does not work afterwards")
	}
	// Canceled.
	w.Compose("x")
	w.Compose("")
	if w.expect("a漢b|Other"); got != "a漢b" {
		t.Errorf("canceled: %q", got)
	}
	// In place of a selection, which comes back if it is canceled.
	primary := ModControl
	if !primary.Primary() {
		primary = ModMeta
	}
	w.Press(KeyA, primary)
	w.Compose("文")
	w.expect("文|Other")
	w.Compose("")
	w.expect("a漢b|Other")
	w.Press(KeyBackspace, 0)
	w.expect("Name|Other")
	w.Compose("文") // instead of the placeholder
	w.expect("文|Other")
}

// Who goes on in the middle of a composition does not lose what is visible.
func TestInterruptedComposition(t *testing.T) {
	primary := ModControl
	if !primary.Primary() {
		primary = ModMeta
	}
	for name, goOn := range map[string]func(w *window){
		"click elsewhere": func(w *window) { w.Click("Other") },
		"shortcut":        func(w *window) { w.Press(KeyS, primary) },
		"another window":  func(w *window) { w.Frame(backend.Event{Kind: backend.EventFocusLost}) },
	} {
		got := ""
		w := open(t, field(TextFieldProps{Value: "안", AutoFocus: true}, &got))
		w.Press(KeyEnd, 0)
		w.Compose("녕")
		goOn(w)
		w.Frame()
		if got != "안녕" {
			t.Errorf("%s: %q", name, got)
		}
		if name == "another window" {
			w.Type("녕") // some input methods send it, too
			if w.Frame(); got != "안녕" {
				t.Errorf("%s: twice: %q", name, got)
			}
			w.Type("녕")
			if w.Frame(); got != "안녕녕" {
				t.Errorf("%s: typed again: %q", name, got)
			}
		}
	}
}

func TestComposingInATextArea(t *testing.T) {
	got := ""
	w := open(t, func(ctx Context) Node {
		s := UseState(ctx, "text", "one\ntwo")
		got = s.Get()
		return TextArea(TextAreaProps{TextFieldProps: TextFieldProps{Value: s.Get(), OnChange: s.Set, AutoFocus: true}})
	})
	w.Press(KeyArrowDown, 0)
	w.Press(KeyEnd, 0)
	first := w.TextArea.Y
	w.Compose("かな")
	if w.expect("one|twoかな"); len(w.underlines()) != 1 || got != "one\ntwo" {
		t.Errorf("underlined %v, value %q", w.underlines(), got)
	}
	if w.TextArea.Y != first || first < w.Find("one").Y+5 {
		t.Errorf("the suggestions appear at %v", w.TextArea)
	}
	w.Type("仮名")
	w.Frame()
	if got != "one\ntwo仮名" {
		t.Errorf("%q", got)
	}
}

func TestComposingWithPasswordAndReadOnly(t *testing.T) {
	got := ""
	w := open(t, field(TextFieldProps{Value: "ab", Password: true, AutoFocus: true}, &got))
	w.Press(KeyEnd, 0)
	w.Compose("c")
	w.expect("•••|Other")
	r := open(t, field(TextFieldProps{Value: "ab", ReadOnly: true, AutoFocus: true}, &got))
	r.Compose("c")
	r.expect("ab|Other")
}

// A control of an application that knows nothing about compositions shows them nevertheless, and gets only what is entered.
func TestComposingInABox(t *testing.T) {
	var texts []string
	var handle *FocusHandle
	w := open(t, func(ctx Context) Node {
		handle = UseFocus(ctx, "box")
		return column(BoxWithProps(BoxProps{Focusable: true, Handle: handle, OnText: func(e *TextEvent) { texts = append(texts, e.Text) }}, Text("box")))
	})
	handle.Focus()
	w.Frame()
	w.Compose("かん")
	w.expect("box|かん")
	w.Type("漢")
	w.expect("box")
	if strings.Join(texts, "|") != "漢" {
		t.Errorf("%q", texts)
	}
}

func TestBoxWithOnCompose(t *testing.T) {
	var events []ComposeEvent
	var handle *FocusHandle
	w := open(t, func(ctx Context) Node {
		handle = UseFocus(ctx, "box")
		return column(BoxWithProps(BoxProps{Focusable: true, Handle: handle, OnText: func(*TextEvent) {}, OnCompose: func(e *ComposeEvent) { events = append(events, *e) }}, Text("box")))
	})
	handle.Focus()
	w.Frame()
	w.Frame(backend.Event{Kind: backend.EventCompose, Text: "かんじ", From: 1, To: 99})
	w.expect("box")
	w.Type("漢字")
	if len(events) != 2 || events[0].Text != "かんじ" || events[0].From != 1 || events[0].To != 3 || events[1].Text != "" {
		t.Errorf("%+v", events)
	}
}

// The keyboard must not stay with an input method whose field is gone.
func TestFieldDisappearsWhileComposing(t *testing.T) {
	var gone State[bool]
	pressed := 0
	w := open(t, func(ctx Context) Node {
		gone = UseState(ctx, "gone", false)
		var f Node
		if !gone.Get() {
			f = TextField(TextFieldProps{AutoFocus: true})
		}
		return BoxWithProps(BoxProps{OnShortcut: func(e *KeyEvent) { pressed++ }}, f, Text("rest"))
	})
	w.Compose("か")
	gone.Set(true)
	w.Frame()
	if w.Press(KeyEscape, 0); pressed == 0 {
		t.Error("the keyboard is dead")
	}
	w.expect("rest")
}
