// Package headless is a backend without window or GPU. It records what an
// application draws and feeds it scripted input, which makes it suitable for
// tests of components and complete applications:
//
//	b := headless.New(func(w *headless.Window) {
//		w.Click("Increment")
//		if got := w.Text(); got != "Count: 1|Increment" {
//			t.Error(got)
//		}
//	})
//	err := ui.Run(ui.WindowOptions{Backend: b}, Counter)
//
// Everything runs on the calling goroutine and only when asked to, so tests are
// deterministic.
package headless

import (
	"errors"
	"fmt"
	"image"
	"image/draw"
	"slices"
	"strings"
	"sync/atomic"
	"time"

	"github.com/mcisback/go-react-gui/backend"
	"github.com/mcisback/go-react-gui/geom"
)

// Backend is a backend.Backend that runs a script instead of an event loop.
type Backend struct {
	// Limit replaces the reported capabilities, to test how an application copes
	// with a backend that can do less. The zero value reports everything that
	// this package simulates.
	Limit *backend.Capabilities

	script func(*Window)
}

var _ backend.Backend = (*Backend)(nil)

// New returns a backend that starts the application, shows a first frame, runs
// the script and then closes the window.
func New(script func(*Window)) *Backend { return &Backend{script: script} }

// Name implements backend.Backend.
func (b *Backend) Name() string { return "headless" }

// Capabilities implements backend.Backend.
func (b *Backend) Capabilities() backend.Capabilities {
	if b.Limit != nil {
		return *b.Limit
	}
	return backend.Capabilities{Clipboard: true, FileDrop: true, MultiWindow: true, Popups: true, Dialogs: true, Layers: true, SystemAppearance: true}
}

// Run implements backend.Backend.
func (b *Backend) Run(o backend.WindowOptions, app backend.Application) error {
	w := Open(o, app)
	defer w.Close()
	if b.script != nil {
		b.script(w)
	}
	return nil
}

// Window drives an application and records its output.
type Window struct {
	Options  backend.WindowOptions // with which it was opened
	Title    string
	Textures map[backend.Texture]*image.RGBA // that currently exist
	Output   backend.Output                  // of the last frame
	// Windows are the other windows and popups that were opened from this one
	// and are still open.
	Windows []*Window
	// Messages and Files are the open dialogs. Call Done to answer one.
	Messages []Message
	Files    []Files
	// Menu are the menus outside of the window. They are only used if Backend.Limit reports the capability.
	Menu []backend.MenuItem
	// Time is what animations see. It stands still unless it is changed.
	Time time.Time
	// Appearance is the color scheme of the simulated system.
	Appearance backend.Appearance
	// TextInput reports whether text is expected.
	TextInput bool
	// TextArea is where the text appears, next to which an input method shows its suggestions.
	TextArea geom.Rect

	app        backend.Application
	in         backend.Input
	next       backend.Texture
	x, y       int
	fullscreen bool
	clipboard  string
	woken      atomic.Bool
	parent     *Window
	pending    []*Window // opened during the current frame
	closing    bool      // CloseWindow was called
	closed     bool
}

// Message is an open message dialog.
type Message struct {
	backend.MessageDialog
	Done func(button int, err error)
}

// Files is an open file dialog.
type Files struct {
	backend.FileDialog
	Done func(paths []string, err error)
}

var (
	_ backend.Host         = (*Window)(nil)
	_ backend.Clipboard    = (*Window)(nil)
	_ backend.WindowOpener = (*Window)(nil)
	_ backend.WindowFinder = (*Window)(nil)
	_ backend.Dialogs      = (*Window)(nil)
	_ backend.TextInput    = (*Window)(nil)
	_ backend.SystemMenu   = (*Window)(nil)
)

// Open starts an application and shows its first frame. Most tests should use
// New instead.
func Open(o backend.WindowOptions, app backend.Application) *Window {
	w := newWindow(o, app)
	w.start()
	return w
}

func newWindow(o backend.WindowOptions, app backend.Application) *Window {
	w := &Window{Options: o, Title: o.Title, Textures: map[backend.Texture]*image.RGBA{}, app: app, x: o.X, y: o.Y, Time: time.Unix(1_000_000, 0)}
	w.in.Width, w.in.Height, w.in.Scale = float64(o.Width), float64(o.Height), 1
	return w
}

func (w *Window) start() {
	w.app.Start(w)
	w.Frame()
}

// Close closes the window and the ones opened from it, and stops the application.
// Further calls do nothing.
func (w *Window) Close() {
	if w.closed {
		return
	}
	w.closed = true
	for len(w.Windows) > 0 {
		w.Windows[len(w.Windows)-1].Close()
	}
	w.app.Stop()
	if w.parent != nil {
		w.parent.Windows = slices.DeleteFunc(w.parent.Windows, func(o *Window) bool { return o == w })
	}
}

// Closing reports whether the application asked to close the window. Windows other
// than the main one are closed right after the frame.
func (w *Window) Closing() bool { return w.closing }

// Frame runs one frame with the given events and reports whether the application
// drew something new. Afterwards it also runs frames of the other windows that were
// opened or woken.
func (w *Window) Frame(events ...backend.Event) (changed bool) {
	changed = w.frame(events)
	root := w
	for root.parent != nil {
		root = root.parent
	}
	// Windows may wake each other, but while something is animated they would go on
	// forever, since time stands still.
	for current := w; ; current = nil {
		again := root.settle(current)
		if !again || current == nil {
			return changed
		}
	}
}

func (w *Window) frame(events []backend.Event) (changed bool) {
	w.woken.Store(false)
	w.in.Events, w.in.Time, w.in.Appearance = events, w.Time, w.Appearance
	w.Output = w.app.Frame(&w.in)
	w.in.TexturesLost = false
	return w.Output.Changed
}

// Advance lets time pass and shows the next frame.
func (w *Window) Advance(d time.Duration) (changed bool) {
	w.Time = w.Time.Add(d)
	return w.Frame()
}

// settle opens and closes windows, and runs frames of woken ones other than current. It
// reports whether there was anything to do.
func (w *Window) settle(current *Window) (any bool) {
	pending := w.pending
	w.pending = nil
	for _, o := range pending {
		any = true
		w.Windows = append(w.Windows, o)
		o.Time, o.Appearance = w.Time, w.Appearance
		o.app.Start(o)
		o.frame(nil)
	}
	for _, o := range slices.Clone(w.Windows) {
		o.Time, o.Appearance = w.Time, w.Appearance
		if o.settle(current) {
			any = true
		}
		if o.closing {
			any = true
			o.Close()
		} else if o != current && !o.closed && o.woken.Load() {
			any = true
			o.frame(nil)
		}
	}
	if w.parent == nil && w != current && w.woken.Load() {
		any = true
		w.frame(nil)
	}
	return any
}

// Woken reports whether Wake was called since the last frame began.
func (w *Window) Woken() bool { return w.woken.Load() }

// LoseTextures simulates a reset of the GPU before the next frame.
func (w *Window) LoseTextures() {
	clear(w.Textures)
	w.in.TexturesLost = true
}

// Move moves the pointer.
func (w *Window) Move(x, y float64) {
	w.Frame(backend.Event{Kind: backend.EventPointerMove, X: x, Y: y})
}

// Button presses or releases the primary mouse button.
func (w *Window) Button(down bool) {
	w.Frame(backend.Event{Kind: backend.EventPointerButton, Down: down})
}

// Drag presses the primary button at one position, moves the pointer to another and releases the
// button there.
func (w *Window) Drag(fromX, fromY, toX, toY float64) {
	w.Move(fromX, fromY)
	w.Button(true)
	for i := 1.0; i <= 4; i++ {
		w.Move(fromX+(toX-fromX)*i/4, fromY+(toY-fromY)*i/4)
	}
	w.Button(false)
}

// DragTo drags the first line of text that equals from to the one that equals to. It panics if one of
// them is missing.
func (w *Window) DragTo(from, to string) {
	a, b := w.Find(from), w.Find(to)
	w.Drag(a.X+1, a.Y+a.H/2, b.X+1, b.Y+b.H/2)
}

// DropFiles simulates that the user drags files from another application over the window and drops
// them at a position.
func (w *Window) DropFiles(x, y float64, paths ...string) {
	w.Frame(backend.Event{Kind: backend.EventDragOver, X: x, Y: y})
	var events []backend.Event
	for _, p := range paths {
		events = append(events, backend.Event{Kind: backend.EventDropFile, Text: p})
	}
	w.Frame(append(events, backend.Event{Kind: backend.EventDrop, X: x, Y: y})...)
}

// ClickAt clicks a position.
func (w *Window) ClickAt(x, y float64) {
	w.Move(x, y)
	w.Button(true)
	w.Button(false)
}

// Click clicks the first line of text that equals s. It panics if there is none.
func (w *Window) Click(s string) {
	r := w.Find(s)
	w.ClickAt(r.X+1, r.Y+r.H/2)
}

// Press presses and releases a key, while the given modifiers are held. Afterwards they are not.
func (w *Window) Press(k backend.Key, mods backend.Modifiers) {
	w.Frame(backend.Event{Kind: backend.EventKey, Key: k, Mods: mods, Down: true})
	events := []backend.Event{{Kind: backend.EventKey, Key: k, Mods: mods}}
	for _, m := range []struct {
		mod backend.Modifiers
		key backend.Key
	}{{backend.ModShift, backend.KeyShiftLeft}, {backend.ModControl, backend.KeyControlLeft}, {backend.ModAlt, backend.KeyAltLeft}, {backend.ModMeta, backend.KeyMetaLeft}} {
		if mods.Has(m.mod) {
			mods &^= m.mod
			events = append(events, backend.Event{Kind: backend.EventKey, Key: m.key, Mods: mods})
		}
	}
	w.Frame(events...)
}

// Type enters text.
func (w *Window) Type(s string) { w.Frame(backend.Event{Kind: backend.EventText, Text: s}) }

// Compose simulates an input method that is working on a text, with the caret at its end. Type enters the result, and
// an empty text cancels it.
func (w *Window) Compose(s string) {
	n := len([]rune(s))
	w.Frame(backend.Event{Kind: backend.EventCompose, Text: s, From: n, To: n})
}

// Find returns the bounds of the first line of text that equals s. It panics if
// there is none.
func (w *Window) Find(s string) geom.Rect {
	for i := range w.Output.Commands {
		if c := &w.Output.Commands[i]; c.Kind == backend.KindText && c.Text == s {
			return c.Rect
		}
	}
	panic(fmt.Sprintf("headless: %q is not on screen; there is %q", s, w.Text()))
}

// Locate returns the middle of the element that people would call by a text: a button with this caption, a field with
// this label, or else the text itself. It prefers what matches exactly, but also finds a part of a caption.
func (w *Window) Locate(text string) (x, y float64, ok bool) {
	if a, can := w.app.(interface {
		Locate(string) (float64, float64, bool)
	}); can {
		return a.Locate(text)
	}
	return 0, 0, false
}

// Outline describes what is on screen as an indented list: controls with their captions, values and states, and all
// texts. In contrast to Text, it shows what belongs together, what is selected or disabled, and where the
// keyboard is. It is for finding out why a test fails, and for programs that use an application.
func (w *Window) Outline() string {
	if a, ok := w.app.(interface{ Outline() string }); ok {
		return a.Outline()
	}
	return ""
}

// Elements describes what is on screen in this window as data: what each thing is, how it is called, and what it is set to. It
// contains what a person has to know who cannot see the window, and what screen readers receive. Popups are at the end. Outline is
// similar, as text.
func (w *Window) Elements() []backend.Element {
	list, _ := w.describe()
	return list
}

// Focused returns the element that the keyboard belongs to, which screen readers announce. In a list, that is the current row.
func (w *Window) Focused() (e backend.Element, ok bool) {
	list, id := w.describe()
	var find func([]backend.Element)
	find = func(list []backend.Element) {
		for _, o := range list {
			if o.ID == id {
				e, ok = o, true
			}
			find(o.Inside)
		}
	}
	find(list)
	return e, ok
}

func (w *Window) describe() ([]backend.Element, uint64) {
	if a, ok := w.app.(backend.Accessible); ok {
		return a.Describe()
	}
	return nil, 0
}

// Act does something with an element, as a screen reader would. value is only for backend.ActionSetValue.
func (w *Window) Act(e backend.Element, a backend.Action, value string) {
	w.Frame(backend.Event{Kind: backend.EventAction, Element: e.ID, Action: a, Text: value})
}

// Text returns all visible lines of text in drawing order, separated by "|".
func (w *Window) Text() string {
	var lines []string
	for _, c := range w.Commands(backend.KindText) {
		if c.Text != "" {
			lines = append(lines, c.Text)
		}
	}
	return strings.Join(lines, "|")
}

// Commands returns the current commands of one kind.
func (w *Window) Commands(k backend.Kind) (out []backend.Command) {
	for _, c := range w.Output.Commands {
		if c.Kind == k {
			out = append(out, c)
		}
	}
	return out
}

// The rest implements backend.Host.

// CreateTexture implements backend.Textures.
func (w *Window) CreateTexture(img *image.RGBA) (backend.Texture, error) {
	if img == nil || img.Bounds().Empty() {
		return 0, errors.New("empty image")
	}
	w.next++
	c := image.NewRGBA(img.Rect)
	copy(c.Pix, img.Pix)
	w.Textures[w.next] = c
	return w.next, nil
}

// UpdateTexture implements backend.Textures.
func (w *Window) UpdateTexture(t backend.Texture, x, y int, img *image.RGBA) error {
	dst := w.Textures[t]
	r := image.Rectangle{Min: image.Pt(x, y), Max: image.Pt(x, y).Add(img.Rect.Size())}
	if dst == nil || !r.In(dst.Rect) {
		return fmt.Errorf("no texture %d with the area %v", t, r)
	}
	draw.Draw(dst, r, img, img.Rect.Min, draw.Src)
	return nil
}

// DestroyTexture implements backend.Textures. It panics if the texture does not
// exist, because that is a mistake in the framework.
func (w *Window) DestroyTexture(t backend.Texture) {
	if w.Textures[t] == nil {
		panic(fmt.Sprintf("headless: texture %d does not exist", t))
	}
	delete(w.Textures, t)
}

// SetTitle implements backend.Window.
func (w *Window) SetTitle(s string) { w.Title = s }

// SetSize implements backend.Window.
func (w *Window) SetSize(width, height int) {
	w.in.Width, w.in.Height = float64(width), float64(height)
	w.Wake()
}

// Position implements backend.Window.
func (w *Window) Position() (x, y int) { return w.x, w.y }

// SetPosition implements backend.Window.
func (w *Window) SetPosition(x, y int) { w.x, w.y = x, y }

// Fullscreen implements backend.Window.
func (w *Window) Fullscreen() bool { return w.fullscreen }

// SetFullscreen implements backend.Window.
func (w *Window) SetFullscreen(on bool) { w.fullscreen = on }

// Display implements backend.Window.
func (w *Window) Display() backend.Display {
	return backend.Display{Name: "headless", Width: 1920, Height: 1080, Scale: 1}
}

// CloseWindow implements backend.Window.
func (w *Window) CloseWindow() { w.closing = true }

// Wake implements backend.Host.
func (w *Window) Wake() { w.woken.Store(true) }

// ReadClipboard implements backend.Clipboard.
func (w *Window) ReadClipboard() (string, error) { return w.clipboard, nil }

// WriteClipboard implements backend.Clipboard.
func (w *Window) WriteClipboard(s string) error { w.clipboard = s; return nil }

// OpenWindow implements backend.WindowOpener.
func (w *Window) OpenWindow(o backend.WindowOptions, app backend.Application) error {
	child := newWindow(o, app)
	child.parent = w
	w.pending = append(w.pending, child)
	return nil
}

// place returns the position on the simulated display.
func (w *Window) place() (x, y float64) {
	x, y = float64(w.x), float64(w.y)
	if w.Options.Popup && w.parent != nil {
		px, py := w.parent.place()
		x, y = x+px, y+py
	}
	return x, y
}

// WindowAt implements backend.WindowFinder. The window itself is in front of all others, except for
// popups.
func (w *Window) WindowAt(x, y float64) (backend.Host, float64, float64) {
	root := w
	for root.parent != nil {
		root = root.parent
	}
	var all []*Window
	var visit func(*Window)
	visit = func(o *Window) {
		all = append(all, o)
		for _, c := range o.Windows {
			visit(c)
		}
	}
	visit(root)
	slices.Reverse(all)
	slices.SortStableFunc(all, func(a, b *Window) int {
		rank := func(o *Window) int {
			switch {
			case o.Options.Popup:
				return 0
			case o == w:
				return 1
			}
			return 2
		}
		return rank(a) - rank(b)
	})
	ox, oy := w.place()
	for _, o := range all {
		px, py := o.place()
		hx, hy := ox+x-px, oy+y-py
		if !o.closed && !o.Options.Passive && hx >= 0 && hy >= 0 && hx < o.in.Width && hy < o.in.Height {
			return o, hx, hy
		}
	}
	return nil, 0, 0
}

// ShowMessage implements backend.Dialogs.
func (w *Window) ShowMessage(m backend.MessageDialog, done func(int, error)) {
	w.Messages = append(w.Messages, Message{m, func(b int, err error) {
		w.Messages = w.Messages[1:]
		done(b, err)
		w.Frame()
	}})
}

// ShowFileDialog implements backend.Dialogs.
func (w *Window) ShowFileDialog(f backend.FileDialog, done func([]string, error)) {
	w.Files = append(w.Files, Files{f, func(paths []string, err error) {
		w.Files = w.Files[1:]
		done(paths, err)
		w.Frame()
	}})
}

// SetTextInput implements backend.TextInput.
func (w *Window) SetTextInput(active bool, area geom.Rect) { w.TextInput, w.TextArea = active, area }

// SetSystemMenu implements backend.SystemMenu.
func (w *Window) SetSystemMenu(items []backend.MenuItem) { w.Menu = items }
