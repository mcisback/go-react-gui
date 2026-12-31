package ui

import (
	"errors"
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/mcisback/go-react-gui/backend"
	"github.com/mcisback/go-react-gui/backend/headless"
)

var overlaysOnly = backend.Capabilities{MultiWindow: true}

func TestSubWindow(t *testing.T) {
	var log []string
	var title State[string]
	var secondOpen State[bool]
	counter := func(ctx Context) Node {
		n := UseState(ctx, "n", 0)
		win := UseWindow(ctx)
		UseEffect(ctx, "life", func() func() {
			log = append(log, "mounted")
			return func() { log = append(log, "unmounted") }
		}, Once())
		return column(
			Text(fmt.Sprint(UseContext(ctx, testContext), " ", n.Get())),
			Button("More", func() { n.Set(n.Get() + 1) }),
			Button("Rename", func() { win.SetTitle("renamed") }))
	}
	w := open(t, func(ctx Context) Node {
		title, secondOpen = UseState(ctx, "title", "Second"), UseState(ctx, "open", false)
		var second Node
		if secondOpen.Get() {
			second = SubWindow(WindowProps{Title: title.Get(), Width: 200, Height: 100, OnClose: func() { secondOpen.Set(false) }},
				Component(counter))
		}
		return testContext.Provide("shared", column(Button("Open", func() { secondOpen.Set(true) }), second, Text("below")))
	})
	w.Click("Open")
	if len(w.Windows) != 1 {
		t.Fatalf("%d windows", len(w.Windows))
	}
	second := w.Windows[0]
	if second.Title != "Second" || second.Options.Width != 200 || second.Text() != "shared 0|More|Rename" {
		t.Errorf("window %q shows %q", second.Title, second.Text())
	}
	if w.Text() != "Open|below" {
		t.Errorf("the main window shows %q", w.Text())
	}
	second.Click("More")
	if second.Text() != "shared 1|More|Rename" {
		t.Errorf("after a click: %q", second.Text())
	}
	title.Set("Changed")
	w.Frame()
	if second.Title != "Changed" {
		t.Errorf("title %q", second.Title)
	}
	second.Click("Rename")
	if second.Title != "renamed" || w.Title == "renamed" {
		t.Errorf("UseWindow returned the wrong window")
	}

	second.Frame(backend.Event{Kind: backend.EventCloseRequest})
	w.Frame()
	if len(w.Windows) != 0 || strings.Join(log, " ") != "mounted unmounted" {
		t.Errorf("%d windows, log %q", len(w.Windows), log)
	}
	if len(second.Textures) != 0 {
		t.Errorf("%d textures left", len(second.Textures))
	}
	w.Click("Open") // again, with new state
	if got := w.Windows[0].Text(); got != "shared 0|More|Rename" {
		t.Errorf("reopened: %q", got)
	}
}

func TestStateChangeWakesTheOtherWindow(t *testing.T) {
	var n State[int]
	w := open(t, func(ctx Context) Node {
		n = UseState(ctx, "n", 0)
		return column(Text(fmt.Sprint("main ", n.Get())),
			SubWindow(WindowProps{}, Text(fmt.Sprint("sub ", n.Get())), Button("Add", func() { n.Set(n.Get() + 1) })))
	})
	w.Windows[0].Click("Add")
	if w.Text() != "main 1" || w.Windows[0].Text() != "sub 1|Add" {
		t.Errorf("%q, %q", w.Text(), w.Windows[0].Text())
	}
	n.Set(5)
	w.Frame()
	if w.Windows[0].Text() != "sub 5|Add" {
		t.Errorf("%q", w.Windows[0].Text())
	}
}

func TestModalWindowBlocksItsParent(t *testing.T) {
	clicks := 0
	var modal State[bool]
	w := open(t, func(ctx Context) Node {
		modal = UseState(ctx, "modal", true)
		var dialog Node
		if modal.Get() {
			dialog = SubWindow(WindowProps{Modal: true}, Button("OK", func() { modal.Set(false) }))
		}
		return column(Button("Main", func() { clicks++ }), dialog)
	})
	w.Click("Main")
	if clicks != 0 {
		t.Error("the blocked window received a click")
	}
	w.Windows[0].Click("OK")
	w.Frame()
	w.Click("Main")
	if clicks != 1 {
		t.Error("the window is still blocked")
	}
}

func TestUnsupportedWindowIsReportedOnce(t *testing.T) {
	w := openWith(t, backend.Capabilities{}, func(ctx Context) Node {
		return column(Text("main"), SubWindow(WindowProps{Title: "Second"}, Text("x")))
	})
	w.Frame()
	w.expect("main")
	if len(w.errs) != 1 {
		t.Errorf("%d reports", len(w.errs))
	}
	w.expectError(`window "Second"`, "not supported")
}

// menu is a button with a popup that contains a submenu.
func menu(log *[]string) func(Context) Node {
	return func(ctx Context) Node {
		menuOpen, subOpen := UseState(ctx, "open", false), UseState(ctx, "sub", false)
		add := func(s string) func() { return func() { *log = append(*log, s) } }
		var popup, sub Node
		if subOpen.Get() {
			sub = Popup(PopupProps{Placement: PlaceRight, OnDismiss: func() { subOpen.Set(false) }}, Button("Deep", add("deep")))
		}
		if menuOpen.Get() {
			popup = Popup(PopupProps{Gap: 2, OnDismiss: func() { menuOpen.Set(false); subOpen.Set(false) }},
				Button("Item", add("item")),
				Box(Button("More", func() { subOpen.Set(true) }), sub))
		}
		return column(
			BoxWithProps(BoxProps{Style: Style{AlignSelf: AlignStart}},
				Button("Menu", func() { menuOpen.Update(func(o bool) bool { return !o }) }), popup),
			Button("Behind", add("behind")))
	}
}

func TestPopups(t *testing.T) {
	for _, native := range []bool{false, true} {
		t.Run(fmt.Sprintf("native=%v", native), func(t *testing.T) {
			var log []string
			w := openWith(t, backend.Capabilities{MultiWindow: true, Popups: native}, menu(&log))
			menuRect := w.Find("Menu")
			// find returns the window that shows a text.
			find := func(s string) *headless.Window {
				t.Helper()
				all := []*headless.Window{w.Window}
				for i := 0; i < len(all); i++ {
					all = append(all, all[i].Windows...)
				}
				for _, x := range all {
					if slices.Contains(strings.Split(x.Text(), "|"), s) {
						return x
					}
				}
				t.Fatalf("%q is not shown", s)
				return nil
			}
			shown := func(want string) {
				t.Helper()
				w.Frame()
				var got []string
				var visit func(x *headless.Window)
				visit = func(x *headless.Window) {
					got = append(got, x.Text())
					for _, c := range x.Windows {
						visit(c)
					}
				}
				visit(w.Window)
				if g := strings.Join(got, "|"); g != want {
					t.Errorf("shown: %q, want %q", g, want)
				}
			}
			clicked := func(want string) {
				t.Helper()
				if got := strings.Join(log, " "); got != want {
					t.Errorf("clicked: %q, want %q", got, want)
				}
				log = nil
			}

			w.Click("Menu")
			shown("Menu|Behind|Item|More")
			if native {
				p := w.Windows[0]
				if !p.Options.Popup || p.Options.Y <= int(menuRect.Y) || p.Options.Width < 50 {
					t.Errorf("popup options: %+v", p.Options)
				}
			} else if item := w.Find("Item"); item.Y <= menuRect.Y+menuRect.H {
				t.Errorf("the popup is at %v", item)
			}
			find("Item").Click("Item") // covers the button behind
			clicked("item")

			find("More").Click("More")
			shown("Menu|Behind|Item|More|Deep")
			find("Deep").Click("Deep")
			clicked("deep")
			find("Item").Click("Item") // closes only the submenu
			shown("Menu|Behind|Item|More")
			clicked("")

			w.Click("Menu") // toggles
			shown("Menu|Behind")
			w.Click("Menu")
			shown("Menu|Behind|Item|More")

			// The keyboard belongs to the popup.
			w.Press(KeyTab, 0)
			w.Press(KeyEnter, 0)
			clicked("item")
			w.Press(KeyEscape, 0)
			shown("Menu|Behind")
			w.Click("Menu")
			w.Frame(backend.Event{Kind: backend.EventFocusLost})
			shown("Menu|Behind")
		})
	}
}

func TestOverlayPlacement(t *testing.T) {
	w := openWith(t, overlaysOnly, func(ctx Context) Node { // 400 by 300
		corner := func(a Align, p PopupProps, name string) Node {
			return BoxWithProps(BoxProps{Style: Style{AlignSelf: a, Width: Px(100), Height: Px(20)}},
				Popup(p, BoxWithProps(BoxProps{Style: Style{Width: Px(150), Height: Px(50)}}, Text(name))))
		}
		return ColumnWithProps(StackProps{Grow: 1, Justify: JustifySpaceBetween},
			corner(AlignStart, PopupProps{Placement: PlaceAbove, Gap: 5}, "flips down"),
			corner(AlignEnd, PopupProps{Placement: PlaceBelow}, "flips up"))
	})
	a, b := w.Find("flips down"), w.Find("flips up")
	if a.X != 0 || a.Y < 25 || a.Y > 30 {
		t.Errorf("above, without room: %v", a)
	}
	if b.X != 250 || b.Y < 230 || b.Y > 235 {
		t.Errorf("below in the corner, without room: %v", b)
	}
}

func TestPassivePopupIgnoresInput(t *testing.T) {
	clicks := 0
	w := openWith(t, overlaysOnly, func(ctx Context) Node {
		return column(BoxWithProps(BoxProps{Style: Style{Height: Px(20)}}, Popup(PopupProps{Passive: true}, Text("tooltip"))),
			Button("Under", func() { clicks++ }))
	})
	w.Click("tooltip")
	w.Press(KeyTab, 0)
	w.Press(KeyEnter, 0)
	if clicks != 2 {
		t.Errorf("%d clicks", clicks)
	}
	w.expect("Under|tooltip")
}

func TestDialogs(t *testing.T) {
	var log []string
	w := open(t, func(ctx Context) Node {
		win := UseWindow(ctx)
		last := UseState(ctx, "last", "none")
		return column(Text(last.Get()),
			Button("Ask", func() {
				win.ShowMessage(MessageDialog{Title: "Really?", Buttons: []string{"Yes", "No"}}, func(b int, err error) {
					last.Set(fmt.Sprint("button ", b, " ", err))
				})
			}),
			Button("Open", func() {
				win.ShowFileDialog(FileDialog{Multiple: true}, func(p []string, err error) { last.Set(fmt.Sprint(p, err)) })
			}))
	})
	w.Click("Ask")
	if w.Messages[0].Title != "Really?" {
		t.Errorf("%+v", w.Messages)
	}
	w.Messages[0].Done(1, nil)
	w.expect("button 1 <nil>|Ask|Open")
	w.Click("Open")
	w.Files[0].Done([]string{"/a", "/b"}, nil)
	w.expect("[/a /b] <nil>|Ask|Open")
	w.Click("Open")
	w.Files[0].Done(nil, errors.New("broken"))
	w.expect("[] broken|Ask|Open")
	_ = log
}

func TestTextInputIsRequestedOnlyWhenNeeded(t *testing.T) {
	w := open(t, func(ctx Context) Node {
		return column(Button("A", nil), BoxWithProps(BoxProps{Focusable: true, OnText: func(*TextEvent) {}}, Text("field")))
	})
	w.Click("A")
	if w.TextInput {
		t.Error("a button asks for text")
	}
	w.Click("field")
	if !w.TextInput {
		t.Error("a text field does not ask for text")
	}
	w.Click("A")
	if w.TextInput {
		t.Error("the text input was not ended")
	}
}

func TestAtlasGrowsAndRecovers(t *testing.T) {
	var size State[float64]
	w := openWith(t, backend.Capabilities{MaxTextureSize: 1024}, func(ctx Context) Node {
		size = UseState(ctx, "size", 14.0)
		return StyledText(TextStyle{Size: size.Get()}, "abcdefghijklmnopqrstuvwxyz ABCDEFGHIJKLMNOPQRSTUVWXYZ")
	})
	for s := 20.0; s < 80; s += 3 { // far more than fits at once
		size.Set(s)
		w.Frame()
		glyphs := 0
		for _, c := range w.Commands(backend.KindText) {
			tex := w.Textures[c.Texture]
			if tex == nil {
				t.Fatalf("size %v: the texture does not exist", s)
			}
			for _, g := range c.Glyphs {
				glyphs++
				if int(g.Source.X)+int(g.Source.W) > tex.Rect.Dx() || int(g.Source.Y)+int(g.Source.H) > tex.Rect.Dy() {
					t.Fatalf("size %v: glyph outside of the texture", s)
				}
			}
			if tex.RGBAAt(1, 1).A != 255 {
				t.Fatalf("size %v: the corner is not white", s)
			}
		}
		if glyphs < 30 {
			t.Errorf("size %v: only %d glyphs", s, glyphs)
		}
	}
}

func TestBehindCurrentWindows(t *testing.T) {
	for _, behind := range []bool{false, true} {
		b := headless.New(func(w *headless.Window) {
			if w.Options.BehindCurrentWindows != behind || len(w.Windows) != 1 || w.Windows[0].Options.BehindCurrentWindows != behind {
				t.Errorf("want %v: %+v", behind, w.Options)
			}
		})
		if err := Run(WindowOptions{Backend: b, BehindCurrentWindows: behind}, func(ctx Context) Node {
			return SubWindow(WindowProps{BehindCurrentWindows: behind})
		}); err != nil {
			t.Fatal(err)
		}
	}
}

func TestCloseRequest(t *testing.T) {
	var saved, guarded State[bool]
	closing := backend.Event{Kind: backend.EventCloseRequest}
	b := headless.New(func(w *headless.Window) {
		w.Frame(closing)
		if w.Closing() || w.Text() != "Save first" {
			t.Errorf("closing %v, %q", w.Closing(), w.Text())
		}
		saved.Set(true) // the current closure decides, not the first one
		w.Frame()
		w.Frame(closing)
		if !w.Closing() {
			t.Error("stays open although the component agrees")
		}
	})
	app := func(ctx Context) Node {
		saved, guarded = UseState(ctx, "saved", false), UseState(ctx, "asked", false)
		agrees := saved.Get()
		UseCloseRequest(ctx, "unsaved", func() bool {
			guarded.Set(!agrees)
			return agrees
		})
		if guarded.Get() {
			return Text("Save first")
		}
		return Text("Document")
	}
	if err := Run(WindowOptions{Backend: b}, app); err != nil {
		t.Fatal(err)
	}

	// Without the component, nobody is asked.
	var open State[bool]
	b = headless.New(func(w *headless.Window) {
		w.Frame(closing)
		if w.Closing() {
			t.Fatal("not asked")
		}
		open.Set(false)
		w.Frame()
		w.Frame(closing)
		if !w.Closing() {
			t.Error("a component that is gone was asked")
		}
	})
	refuse := func(ctx Context) Node {
		UseCloseRequest(ctx, "never", func() bool { return false })
		return Text("Document")
	}
	if err := Run(WindowOptions{Backend: b}, func(ctx Context) Node {
		open = UseState(ctx, "open", true)
		if !open.Get() {
			return nil
		}
		return Component(refuse)
	}); err != nil {
		t.Fatal(err)
	}
}
