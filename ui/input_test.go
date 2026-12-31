package ui

import (
	"errors"
	"image"
	"strings"
	"testing"

	"github.com/mcisback/go-react-gui/backend"
	"github.com/mcisback/go-react-gui/backend/headless"
	"github.com/mcisback/go-react-gui/internal/fonts"
	"github.com/mcisback/go-react-gui/internal/text"
)

func TestKeyboardOperatesButtons(t *testing.T) {
	var log []string
	var disabled State[bool]
	w := open(t, func(ctx Context) Node {
		disabled = UseState(ctx, "disabled", false)
		add := func(s string) func() { return func() { log = append(log, s) } }
		return column(
			Button("A", add("a")),
			ButtonWithProps(ButtonProps{OnClick: add("b"), Disabled: disabled.Get()}, Text("B")),
			Button("C", add("c")))
	})
	outlines := func() int { return len(w.Commands(backend.KindStroke)) }
	check := func(step, want string) {
		t.Helper()
		if got := strings.Join(log, ""); got != want {
			t.Errorf("%s: clicked %q, want %q", step, got, want)
		}
		log = nil
	}

	w.Press(KeyEnter, 0)
	check("nothing focused", "")
	w.Press(KeyTab, 0)
	if outlines() != 1 {
		t.Error("the focus is not visible")
	}
	w.Press(KeyEnter, 0)
	w.Press(KeyTab, 0)
	w.Press(KeySpace, 0)
	check("enter and space", "ab")
	w.Press(KeyEnter, ModControl)
	w.Frame(backend.Event{Kind: backend.EventKey, Key: KeyEnter, Down: true, Repeat: true})
	check("modified and repeated keys", "")

	disabled.Set(true)
	w.Press(KeyEnter, 0)
	check("disabled", "")
	w.Press(KeyTab, 0) // continues after the disabled button
	w.Press(KeyEnter, 0)
	check("after the disabled button", "c")
	w.Press(KeyTab, ModShift)
	w.Press(KeyEnter, 0)
	check("backwards, skipping the disabled button", "a")
	w.Press(KeyTab, ModShift)
	w.Press(KeyEnter, 0)
	check("wrapped around", "c")

	w.Click("A")
	if outlines() != 0 {
		t.Error("a click shows the focus outline")
	}
	w.Press(KeyEnter, 0)
	check("focused by click", "aa")
}

func TestKeyAndTextEvents(t *testing.T) {
	var log []string
	add := func(s string) { log = append(log, s) }
	w := open(t, func(ctx Context) Node {
		return BoxWithProps(BoxProps{
			OnKeyDown: func(e *KeyEvent) { add("outer down") },
			OnText:    func(e *TextEvent) { add("outer " + e.Text) },
		},
			BoxWithProps(BoxProps{
				Style: Style{Height: Px(20)}, Focusable: true,
				OnKeyDown: func(e *KeyEvent) {
					if e.Key == KeyTab {
						e.StopPropagation()
					}
					add("down")
				},
				OnKeyUp: func(e *KeyEvent) { add("up") },
				OnText:  func(e *TextEvent) { add(e.Text) },
				OnFocus: func() { add("focus") },
				OnBlur:  func() { add("blur") },
			}),
			Button("Other", nil))
	})
	w.ClickAt(5, 5)
	w.Type("é")
	w.Press(KeyA, 0)
	w.Press(KeyTab, 0) // stopped: the focus stays
	w.Type("x")
	w.Click("Other")
	w.Type("y")
	want := "focus|é|outer é|down|outer down|up|down|up|x|outer x|blur|outer y"
	if got := strings.Join(log, "|"); got != want {
		t.Errorf("\n got %s\nwant %s", got, want)
	}
}

func TestFocusedBoxIsRemoved(t *testing.T) {
	var gone State[bool]
	w := open(t, func(ctx Context) Node {
		gone = UseState(ctx, "gone", false)
		if gone.Get() {
			return Button("B", nil)
		}
		return column(Button("A", func() { t.Error("clicked") }))
	})
	w.Press(KeyTab, 0)
	gone.Set(true)
	w.Press(KeyEnter, 0)
	w.Press(KeyTab, 0)
	w.expect("B")
}

func TestScroll(t *testing.T) {
	inner, outer := 0.0, 0.0
	w := open(t, func(ctx Context) Node {
		return BoxWithProps(BoxProps{OnScroll: func(e *ScrollEvent) { outer += e.DY }},
			BoxWithProps(BoxProps{Style: Style{Height: Px(20)}, OnScroll: func(e *ScrollEvent) {
				inner += e.DY
				if e.Y != 5 {
					t.Errorf("position %v", e.Y)
				}
				e.StopPropagation()
			}}),
			BoxWithProps(BoxProps{Style: Style{Height: Px(20)}}))
	})
	scroll := backend.Event{Kind: backend.EventScroll, DY: 40}
	w.at(5, 5, scroll)
	w.at(5, 25, scroll, scroll)
	w.at(5, 100, scroll)
	if inner != 40 || outer != 80 {
		t.Errorf("inner %v, outer %v", inner, outer)
	}
}

func TestTextureLifetime(t *testing.T) {
	a, b := NewBitmap(image.NewRGBA(image.Rect(0, 0, 4, 4))), NewBitmap(image.NewRGBA(image.Rect(0, 0, 8, 8)))
	var step State[int]
	w := open(t, func(ctx Context) Node {
		step = UseState(ctx, "step", 0)
		switch step.Get() {
		case 0:
			return column(Image(a, ImageProps{}), Image(a, ImageProps{}))
		case 1:
			return column(Box(Image(a, ImageProps{}))) // another node
		case 2:
			return column(Box(Image(b, ImageProps{})))
		case 3: // never visible
			return BoxWithProps(BoxProps{Style: Style{Height: Px(10), Clip: true}},
				BoxWithProps(BoxProps{Style: Style{Height: Px(20)}}), Image(a, ImageProps{}))
		}
		return nil
	})
	handle := func() backend.Texture { return w.Commands(backend.KindImage)[0].Texture }
	count := func() int { return len(w.Textures) - 1 } // without the glyphs
	first := handle()
	if count() != 1 {
		t.Errorf("%d textures for one bitmap", count())
	}
	step.Set(1)
	w.Frame()
	if handle() != first || count() != 1 {
		t.Error("moving a bitmap to another node created a new texture")
	}
	w.LoseTextures()
	if !w.Frame() || w.Textures[handle()] == nil {
		t.Error("the texture was not restored")
	}
	step.Set(2)
	w.Frame()
	if count() != 1 || w.Textures[handle()].Bounds().Dx() != 8+2 {
		t.Error("the texture was not replaced")
	}
	step.Set(3)
	w.Frame()
	if count() != 0 {
		t.Error("an invisible image has a texture")
	}
	step.Set(4)
	w.Frame()
}

func TestTooLargeImageIsReportedOnce(t *testing.T) {
	big := NewBitmap(image.NewAlpha(image.Rect(0, 0, 101, 1)))
	var tick State[int]
	w := openWith(t, backend.Capabilities{MaxTextureSize: 100}, func(ctx Context) Node {
		tick = UseState(ctx, "tick", 0)
		return column(Text(strings.Repeat("x", tick.Get()+1)), Image(big, ImageProps{}))
	})
	tick.Set(1)
	w.expect("xx")
	if len(w.errs) != 1 {
		t.Errorf("reported %d times", len(w.errs))
	}
	w.expectError("101 by 1", "98 pixels")
}

func TestWindow(t *testing.T) {
	var win Window
	w := open(t, func(ctx Context) Node {
		win = UseWindow(ctx)
		return Text("x")
	})
	win.SetTitle("title")
	win.SetSize(123, 45)
	win.SetPosition(6, 7)
	win.SetFullscreen(true)
	w.Frame()
	width, height := win.Size()
	x, y := win.Position()
	if w.Title != "title" || width != 123 || height != 45 || x != 6 || y != 7 || !win.Fullscreen() || win.Display().Scale != 1 {
		t.Error("window operations did not arrive")
	}
	win.Close()
	if !w.Closing() {
		t.Error("not closing")
	}
}

type hostOnly struct{ backend.Host }

type limited struct{ backend.Application }

func (l limited) Start(b backend.Host) { l.Application.Start(hostOnly{b}) }

func TestMissingFeaturesAreErrors(t *testing.T) {
	var win Window
	var errs []error
	loaded, err := text.LoadFonts(fonts.Builtin())
	if err != nil {
		t.Fatal(err)
	}
	app := newApplication(WindowOptions{OnError: func(err error) { errs = append(errs, err) }}, func(ctx Context) Node {
		win = UseWindow(ctx)
		return SubWindow(WindowProps{Title: "Second"}, Text("x"))
	}, backend.Capabilities{}, loaded)
	w := headless.Open(backend.WindowOptions{Width: 100, Height: 100}, limited{app})
	defer w.Close()
	_, read := win.ReadClipboard()
	errs = append(errs, read, win.WriteClipboard("x"))
	win.ShowMessage(MessageDialog{}, func(_ int, err error) { errs = append(errs, err) })
	win.ShowFileDialog(FileDialog{}, func(_ []string, err error) { errs = append(errs, err) })
	w.Frame()
	if len(errs) != 5 {
		t.Errorf("%d errors: %v", len(errs), errs)
	}
	for _, err := range errs {
		if !errors.Is(err, ErrUnsupported) {
			t.Errorf("unexpected error %v", err)
		}
	}
}

func TestWakeFromState(t *testing.T) {
	var s State[int]
	w := open(t, func(ctx Context) Node { s = UseState(ctx, "s", 0); return nil })
	w.Frame()
	if w.Woken() {
		t.Error("woken without a reason")
	}
	s.Set(1)
	if !w.Woken() {
		t.Error("a state change did not wake the backend")
	}
}
