// Package sdl is the default backend, which uses SDL 3. In contrast to ebitengine it
// supports several windows, native popups and dialogs, and native Wayland windows.
//
//	ui.Run(ui.WindowOptions{Backend: sdl.New()}, App)
//
// SDL is written in C. This package contains it as a precompiled library and calls
// it without CGO. At the first start of an application the library is unpacked to
// the user's cache folder. The environment variable GOREACTGUI_SDL can be set to the
// path of another library, for example the one of the system. The library AccessKit, which connects
// screen readers, is included in the same way; with GOREACTGUI_ACCESSKIT=off it is not used.
package sdl

import (
	"errors"
	"math"
	"runtime"
	"slices"
	"sync"
	"sync/atomic"
	"time"
	"unsafe"

	"github.com/ebitengine/purego"

	"github.com/mcisback/go-react-gui/backend"
)

func init() {
	// Windows must be created and events handled on the main thread, which is the
	// one that runs init functions and then main.
	runtime.LockOSThread()
}

// maxTextureSize is supported by practically every GPU.
const maxTextureSize = 8192

// Backend is a backend.Backend.
type Backend struct{}

var _ backend.Backend = (*Backend)(nil)

// New returns the backend.
func New() *Backend { return &Backend{} }

// Name implements backend.Backend.
func (b *Backend) Name() string { return "sdl" }

// Capabilities implements backend.Backend.
func (b *Backend) Capabilities() backend.Capabilities {
	return backend.Capabilities{
		GPUAcceleration:    true,
		HighDPI:            true,
		VSync:              true,
		MultiWindow:        true,
		Popups:             true,
		Dialogs:            true,
		OffscreenRender:    true,
		Layers:             true,
		WindowTransparency: true,
		SystemAppearance:   true,
		Clipboard:          true,
		FileDrop:           true,
		SystemMenu:         systemMenu,
		MaxTextureSize:     maxTextureSize,
	}
}

// loop runs all windows.
type loop struct {
	windows []*window // in the order in which they were opened, the main one first
	pending []*window // to be started after the current frame
	later   []func()  // to be run when all windows are up to date
	settled time.Time // when that is the case

	mouse     *window // under the pointer
	secret    bool    // the system does not tell where windows are
	cursor    backend.Cursor
	cursors   [cursorCount]uintptr
	focusLost bool
	icon      icon
	focused   bool   // some window had the focus at least once
	add       uint32 // see addMode
	inFrame   bool

	interval time.Duration // between two frames that draw
	drew     time.Time

	mu     sync.Mutex // guards closed against Wake
	closed bool
}

var running atomic.Bool

// Run implements backend.Backend.
func (b *Backend) Run(o backend.WindowOptions, app backend.Application) error {
	if err := load(); err != nil {
		return err
	}
	if running.Swap(true) {
		return errors.New("sdl: already running")
	}
	defer running.Store(false)

	// Leave Ctrl+C in the terminal to Go.
	api.SetHint(hintNoSignalHandlers, "1")
	// Closing the last window is the application's decision.
	api.SetHint(hintQuitOnLastClose, "0")
	// A click that activates a window should also have its normal effect.
	api.SetHint(hintFocusClickthrough, "1")
	// With XInput2, SDL reports every click twice if the window manager uses
	// clicks to focus windows, as most do: once when the window manager holds
	// it back and once when it passes it on. This costs smooth scrolling and
	// touch on X11, but not on Wayland.
	api.SetHint(hintXInput2, "0")
	// Text fields show what an input method is working on. Its suggestions still come from the system.
	api.SetHint(hintComposition, "composition")
	if o.BehindCurrentWindows {
		// SDL would activate the application when it starts.
		api.SetHint(hintActivation, "0")
	} else {
		api.SetHint(hintActivation, "1")
	}
	api.SetAppMetadata(cString(o.Title), nil, cString(o.ID))
	if !api.Init(initVideo) {
		return sdlError("initialize")
	}
	defer api.Quit()

	l := &loop{interval: time.Second / 60, cursor: backend.CursorDefault, secret: api.GetCurrentVideoDriver() == "wayland"}
	l.icon.start(o.Icon)
	defer l.icon.native.free()
	defer func() {
		l.mu.Lock()
		l.closed = true
		l.mu.Unlock()
	}()
	main := &window{loop: l, app: app, options: o}
	if err := main.create(); err != nil {
		return err
	}
	main.start()
	defer func() {
		for len(l.windows) > 0 {
			l.windows[len(l.windows)-1].destroy()
		}
	}()
	if stop := l.watchResizing(); stop != nil {
		defer stop()
	}

	for !main.closing {
		l.wait()
		for _, w := range slices.Clone(l.windows) {
			if !w.closing && w.due.Swap(false) {
				w.frame()
			}
		}
		l.afterFrames()
		if !main.closing {
			l.readers()
		}
	}
	return main.err
}

// afterFrames does what windows asked for during their frames.
func (l *loop) afterFrames() {
	for len(l.pending) > 0 {
		w := l.pending[0]
		l.pending = l.pending[1:]
		w.start()
	}
	for i := len(l.windows) - 1; i > 0; i-- {
		if i < len(l.windows) && l.windows[i].closing {
			l.windows[i].destroy()
		}
	}
	if len(l.later) > 0 && time.Now().After(l.settled) {
		later := l.later
		l.later = nil
		for _, fn := range later {
			fn()
		}
	}
}

// settleTime is how long the system may take to redraw what a closed popup covered.
const settleTime = 60 * time.Millisecond

// afterSettling runs fn, which will block the loop, when nothing is left to draw.
func (l *loop) afterSettling(fn func()) {
	l.later = append(l.later, fn)
	l.settled = time.Now().Add(settleTime)
}

// wait blocks until a window needs a frame, and collects all events.
func (l *loop) wait() {
	// Presenting waits for the display only in the main window, so that several
	// windows do not slow each other down. This limits the rate of the others.
	if rest := l.interval - time.Since(l.drew); rest > 0 {
		time.Sleep(rest)
	}
	var e event
	for _, w := range l.windows {
		if w.due.Load() || w.closing {
			l.poll(&e)
			return
		}
	}
	if len(l.later) > 0 {
		time.Sleep(settleTime / 10)
	} else if api.WaitEvent(&e) {
		l.handle(&e)
	}
	l.poll(&e)
}

func (l *loop) poll(e *event) {
	for api.PollEvent(e) {
		l.handle(e)
	}
	l.menuKeys()
	if l.focusLost {
		l.focusLost = false
		if api.GetKeyboardFocus() == 0 {
			for _, w := range l.windows {
				w.add(backend.Event{Kind: backend.EventFocusLost})
			}
		}
	}
}

func (l *loop) byID(id uint32) *window {
	for _, w := range l.windows {
		if w.id == id {
			return w
		}
	}
	return nil
}

func (l *loop) handle(e *event) {
	kind := e.kind()
	if kind == evQuit { // Quit in the menu of macOS
		l.windows[0].add(backend.Event{Kind: backend.EventCloseRequest})
		return
	}
	if kind == evSystemTheme {
		for _, w := range l.windows {
			w.due.Store(true)
		}
		return
	}
	if kind >= evUser {
		return // only ends the wait
	}
	w := l.byID(e.window())
	if w == nil {
		return
	}
	switch kind {
	case evWindowExposed, evWindowResized, evWindowPixelSize, evWindowDisplay, evWindowScale, evRenderTargetsReset:
		w.redraw = true
		w.due.Store(true)
	case evRenderDeviceReset, evRenderDeviceLost:
		w.lost = true
		w.due.Store(true)
	case evWindowClose:
		w.add(backend.Event{Kind: backend.EventCloseRequest})
	case evWindowFocusGained:
		l.focused = true
	case evWindowFocusLost:
		l.focusLost = true
	case evWindowMouseLeave:
		if w.held == 0 {
			w.move(-1, -1)
		}
		if l.mouse == w {
			l.mouse = nil
		}
	case evMouseMotion:
		l.mouse = w
		w.move(e.f32(28)/w.unit, e.f32(32)/w.unit)
	case evMouseDown, evMouseUp:
		l.mouse = w
		w.move(e.f32(28)/w.unit, e.f32(32)/w.unit)
		if b := e.u8(24); b >= 1 && b <= 3 {
			button := [...]backend.MouseButton{backend.ButtonPrimary, backend.ButtonMiddle, backend.ButtonSecondary}[b-1]
			down := kind == evMouseDown
			if down {
				w.held |= 1 << b
			} else {
				w.held &^= 1 << b
			}
			w.add(backend.Event{Kind: backend.EventPointerButton, Button: button, Down: down})
		}
	case evDropPosition:
		w.dropX, w.dropY = e.f32(20)/w.unit, e.f32(24)/w.unit
		w.add(backend.Event{Kind: backend.EventDragOver, X: w.dropX, Y: w.dropY})
	case evDropFile:
		if s := goString(e.ptr(40)); s != "" {
			w.dropped = append(w.dropped, s)
		}
	case evDropComplete:
		// SDL also reports this when the user leaves the window without dropping anything, or
		// drops something that is not a file.
		if len(w.dropped) == 0 {
			w.add(backend.Event{Kind: backend.EventDragLeave})
			break
		}
		for _, s := range w.dropped {
			w.add(backend.Event{Kind: backend.EventDropFile, Text: s})
		}
		w.dropped = nil
		w.add(backend.Event{Kind: backend.EventDrop, X: w.dropX, Y: w.dropY})
	case evMouseWheel:
		// SDL counts notches, up and right being positive.
		const unit = 40
		w.add(backend.Event{Kind: backend.EventScroll, DX: e.f32(24) * unit, DY: -e.f32(28) * unit})
	case evKeyDown, evKeyUp:
		if code := e.u32(24); code < uint32(len(keys)) && keys[code] != backend.KeyUnknown {
			w.add(backend.Event{
				Kind: backend.EventKey, Key: keys[code], Mods: modifiers(e.u16(32)),
				Down: kind == evKeyDown, Repeat: e.u8(37) != 0,
			})
		}
	case evTextEditing:
		s := goString(e.ptr(24))
		if s != "" || w.composing {
			w.composing = s != ""
			from, to := composed(s, int32(e.u32(32)), int32(e.u32(36)))
			w.add(backend.Event{Kind: backend.EventCompose, Text: s, From: from, To: to})
		}
	case evTextInput:
		w.composing = false
		if s := goString(e.ptr(24)); s != "" {
			w.add(backend.Event{Kind: backend.EventText, Text: s})
		}
	}
}

// addMode returns the blend mode that adds colors and alpha.
func (l *loop) addMode() uint32 {
	if l.add == 0 {
		const one, operationAdd = 2, 1 // SDL_BLENDFACTOR_ONE, SDL_BLENDOPERATION_ADD
		l.add = api.ComposeCustomBlendMode(one, one, operationAdd, one, one, operationAdd)
	}
	return l.add
}

func modifiers(m uint16) (out backend.Modifiers) {
	for _, x := range [...]struct {
		mask uint16
		mod  backend.Modifiers
	}{{0x3, backend.ModShift}, {0xc0, backend.ModControl}, {0x300, backend.ModAlt}, {0xc00, backend.ModMeta}} {
		if m&x.mask != 0 {
			out |= x.mod
		}
	}
	return out
}

// systemCursors are the values of SDL_SystemCursor.
var systemCursors = [cursorCount]int32{
	backend.CursorDefault: 0, backend.CursorPointer: 11, backend.CursorText: 1, backend.CursorCrosshair: 3,
	backend.CursorNotAllowed: 10, backend.CursorResizeHorizontal: 7, backend.CursorResizeVertical: 8,
	backend.CursorMove: 9,
}

func (l *loop) setCursor(c backend.Cursor) {
	if c == l.cursor || int(c) >= len(systemCursors) {
		return
	}
	l.cursor = c
	if l.cursors[c] == 0 {
		l.cursors[c] = api.CreateSystemCursor(systemCursors[c])
	}
	api.SetCursor(l.cursors[c])
}

// resizing receives the events of the current loop; callbacks cannot be released,
// so there is only one.
var (
	resizing         atomic.Pointer[loop]
	resizingCallback = sync.OnceValue(func() uintptr {
		return purego.NewCallback(func(_ uintptr, e *event) uintptr {
			l := resizing.Load()
			if l == nil || e.kind() != evWindowExposed || l.inFrame {
				return 1
			}
			if w := l.byID(e.window()); w != nil && !w.closing {
				w.redraw = true
				w.frame()
			}
			return 1
		})
	})
)

// watchResizing keeps windows up to date while the user resizes them on systems
// that do not return to the event loop during that time.
func (l *loop) watchResizing() (stop func()) {
	if runtime.GOOS != "windows" && runtime.GOOS != "darwin" {
		return nil
	}
	resizing.Store(l)
	api.AddEventWatch(resizingCallback(), 0)
	return func() {
		api.RemoveEventWatch(resizingCallback(), 0)
		resizing.Store(nil)
	}
}

func roundInt(v float64) int32 { return int32(math.Floor(v + 0.5)) }

func pointer[T any](s []T) *T { return unsafe.SliceData(s) }
