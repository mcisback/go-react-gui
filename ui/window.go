package ui

import (
	"cmp"
	"errors"
	"fmt"
	"log"
	"os"
	"slices"

	"github.com/mcisback/go-react-gui/backend"
	"github.com/mcisback/go-react-gui/internal/engine"
	"github.com/mcisback/go-react-gui/internal/fonts"
	"github.com/mcisback/go-react-gui/internal/override"
	"github.com/mcisback/go-react-gui/internal/runtime"
	"github.com/mcisback/go-react-gui/internal/scene"
	"github.com/mcisback/go-react-gui/internal/text"
	"github.com/mcisback/go-react-gui/themes"
)

// FontFile is a TrueType or OpenType font. Registered families are also used for
// characters that the selected font lacks.
type FontFile = text.FontFile

// WindowOptions configures the application window.
type WindowOptions struct {
	Title               string
	Width, Height       int // logical units; 0 means 800 by 600
	MinWidth, MinHeight int
	FixedSize           bool // the user cannot resize the window

	// Theme is the appearance; nil means themes.Default, which follows the light or
	// dark appearance of the system.
	Theme *Theme
	// Transparent lets the desktop show through where the window is not opaque, if the
	// backend has the WindowTransparency capability.
	Transparent bool
	// BehindCurrentWindows opens the window without taking the focus from the application that the user
	// is working with. By default, the window appears in front of all others, like those of any
	// application. It does not stay there when the user changes to another one.
	BehindCurrentWindows bool
	Fonts                []FontFile

	// Icon is a PNG or JPEG file with the icon of the application, best with 1024 × 1024 pixels.
	// It is shown in the Dock, in the task bar and by the windows. nil means the logo of
	// GoReactGUI, or the icon of the package if the application was made with "greg package".
	// On macOS, an image without transparent corners gets the usual shape.
	Icon []byte
	// ID identifies the application to the desktop, such as "com.example.notes". Linux uses it to
	// find the menu entry that belongs to a window. "greg package" sets it.
	ID string

	// Backend opens the window and draws. nil means the default: SDL, or
	// Ebitengine on systems for which the SDL library is not included.
	Backend backend.Backend

	// OnError receives panics of components, effects and event handlers as
	// well as usage errors, on the UI thread. A component that failed shows an
	// error message in its place until it is evaluated successfully; the rest
	// of the application keeps running. By default errors go to the log.
	OnError func(error)

	// OnStartedAgain makes sure that the application runs only once for each user, if it is not nil. When the user starts it again,
	// its window comes to the front, and this function receives the arguments of the second start, such as a file to open,
	// on the UI thread. The second Run returns nil at once. It needs an ID, or a package made with "greg package".
	OnStartedAgain func(args []string)

	// Trace receives everything that happens: what the user does, which functions handle it, and what
	// that changes. It is for finding mistakes; see TraceText and TraceJSON. Passwords and other secrets are
	// left out if their names say so. It is called on any goroutine, but never at the same time, and must not
	// change states. If it is nil, the environment variable GOREACTGUI_TRACE decides.
	Trace func(TraceRecord)
}

// ComponentError is a panic in application code called by the framework.
type ComponentError = runtime.ComponentError

// Window controls a window. Its methods must be called on the UI thread, and not
// while a component is being evaluated: use them in event handlers, in effects or
// through Dispatch. They do nothing while the window is not open.
type Window struct{ handle *engine.Handle }

var windowContext = NewContext("window", Window{})

// UseWindow returns the window that shows the component.
func UseWindow(ctx Context) Window { return UseContext(ctx, windowContext) }

// UseCloseRequest lets a component decide what happens when the user wants to close the main
// window or quit the application, for example because something was not saved. ask is called on the
// UI thread. If it returns false, the window stays open, and the component can show a question.
// Window.Close closes the window without asking.
//
// It works while the component is part of the tree. If several components use it, all of them have
// to agree. Other windows have WindowProps.OnClose for this purpose.
func UseCloseRequest(ctx Context, id string, ask func() (close bool)) {
	window, latest := UseWindow(ctx), UseRef(ctx, id+"/ask", ask)
	latest.Current = ask
	UseEffect(ctx, id, func() func() {
		return window.handle.Guard(func() bool { return latest.Current() })
	}, Once())
}

// Display describes a monitor.
type Display = backend.Display

// Capabilities describes what the backend supports.
type Capabilities = backend.Capabilities

// ErrUnsupported is returned for operations that the backend does not support.
var ErrUnsupported = backend.ErrUnsupported

var errNotOpen = errors.New("the window is not open")

// host returns the native window, or nil if it is not open.
func (w Window) host() backend.Host {
	if v := w.handle.View(); v != nil {
		return v.Host()
	}
	return nil
}

// Capabilities returns what the backend supports.
func (w Window) Capabilities() (c Capabilities) {
	if v := w.handle.View(); v != nil {
		c = v.Capabilities()
	}
	return c
}

// Size returns the size of the content in logical units.
func (w Window) Size() (width, height float64) {
	if v := w.handle.View(); v != nil {
		return v.Size()
	}
	return 0, 0
}

// SetSize changes the size of the content.
func (w Window) SetSize(width, height int) {
	if h := w.host(); h != nil {
		h.SetSize(width, height)
	}
}

// SetTitle changes the title.
func (w Window) SetTitle(title string) {
	if h := w.host(); h != nil {
		h.SetTitle(title)
	}
}

// Position returns the position relative to the display. Wayland does not tell it.
func (w Window) Position() (x, y int) {
	if h := w.host(); h != nil {
		return h.Position()
	}
	return 0, 0
}

// SetPosition moves the window. It has no effect on Wayland.
func (w Window) SetPosition(x, y int) {
	if h := w.host(); h != nil {
		h.SetPosition(x, y)
	}
}

// Fullscreen reports whether the window covers the whole display.
func (w Window) Fullscreen() bool {
	h := w.host()
	return h != nil && h.Fullscreen()
}

// SetFullscreen turns fullscreen mode on or off.
func (w Window) SetFullscreen(on bool) {
	if h := w.host(); h != nil {
		h.SetFullscreen(on)
	}
}

// Display returns the display that shows the window.
func (w Window) Display() (d Display) {
	if h := w.host(); h != nil {
		d = h.Display()
	}
	return d
}

// Close closes the main window, which ends Run. A SubWindow is closed by not
// rendering it anymore.
func (w Window) Close() {
	if h := w.host(); h != nil {
		h.CloseWindow()
	}
}

// ReadClipboard returns the text on the clipboard, which is empty if it holds
// something else. The error is ErrUnsupported if the backend has no clipboard.
func (w Window) ReadClipboard() (string, error) {
	switch h := w.host().(type) {
	case nil:
		return "", errNotOpen
	case backend.Clipboard:
		return h.ReadClipboard()
	}
	return "", ErrUnsupported
}

// WriteClipboard replaces the content of the clipboard with text. The error is
// ErrUnsupported if the backend has no clipboard. On Linux, the text is available
// only while the application runs, unless the desktop has a clipboard manager.
func (w Window) WriteClipboard(text string) error {
	switch h := w.host().(type) {
	case nil:
		return errNotOpen
	case backend.Clipboard:
		return h.WriteClipboard(text)
	}
	return ErrUnsupported
}

// MessageDialog is a native message box.
type MessageDialog = backend.MessageDialog

// Kinds of messages.
const (
	DialogInfo    = backend.DialogInfo
	DialogWarning = backend.DialogWarning
	DialogError   = backend.DialogError
)

// FileDialog is a native dialog for choosing files or folders.
type FileDialog = backend.FileDialog

// FileFilter limits the files that a FileDialog shows.
type FileFilter = backend.FileFilter

// Modes of a FileDialog.
const (
	FileOpen   = backend.FileOpen
	FileSave   = backend.FileSave
	FolderOpen = backend.FolderOpen
)

// ShowMessage shows a message box. done, which may be nil, receives the index of the
// chosen button, or -1 if the box was closed in another way. It runs on the UI
// thread. The error is ErrUnsupported if the backend has no dialogs.
func (w Window) ShowMessage(m MessageDialog, done func(button int, err error)) {
	if done == nil {
		done = func(int, error) {}
	}
	v := w.handle.View()
	if v == nil {
		done(-1, errNotOpen)
		return
	}
	d, ok := v.Host().(backend.Dialogs)
	if !ok || !v.Capabilities().Dialogs {
		done(-1, ErrUnsupported)
		return
	}
	d.ShowMessage(m, func(button int, err error) { v.Dispatch(func() { done(button, err) }) })
}

// SystemMenuItem is a row of a menu of the system; see Window.SetSystemMenu.
type SystemMenuItem = backend.MenuItem

// SetSystemMenu replaces the menus that the application has outside of its window, at the top of the screen of macOS.
// Each item at the top has Items. Most applications should use widgets.SystemMenuBar instead. The error is ErrUnsupported if
// the system has no such place.
func (w Window) SetSystemMenu(items []SystemMenuItem) error {
	v := w.handle.View()
	if v == nil {
		return errNotOpen
	}
	m, ok := v.Host().(backend.SystemMenu)
	if !ok || !v.Capabilities().SystemMenu {
		return ErrUnsupported
	}
	var wrap func([]SystemMenuItem) []SystemMenuItem
	wrap = func(items []SystemMenuItem) []SystemMenuItem {
		items = slices.Clone(items)
		for i := range items {
			items[i].Items = wrap(items[i].Items)
			if run := items[i].Run; run != nil {
				items[i].Run = func() { v.Dispatch(run) }
			}
		}
		return items
	}
	m.SetSystemMenu(wrap(items))
	return nil
}

// ShowFileDialog lets the user choose files or folders. done receives the paths, or
// none if the user canceled. It runs on the UI thread. The error is ErrUnsupported
// if the backend has no dialogs.
func (w Window) ShowFileDialog(f FileDialog, done func(paths []string, err error)) {
	v := w.handle.View()
	if v == nil {
		done(nil, errNotOpen)
		return
	}
	d, ok := v.Host().(backend.Dialogs)
	if !ok || !v.Capabilities().Dialogs {
		done(nil, ErrUnsupported)
		return
	}
	d.ShowFileDialog(f, func(paths []string, err error) { v.Dispatch(func() { done(paths, err) }) })
}

// restarted reports whether "greg dev" started the application again after a change. Then it
// must not take the focus from the editor.
func restarted() bool { return os.Getenv("GREG_RESTARTED") != "" }

// Run opens a window that shows the given component and blocks until it is
// closed. It must be called from the main goroutine.
func Run(o WindowOptions, app func(Context) Node) error {
	if o.Width <= 0 {
		o.Width = 800
	}
	if o.Height <= 0 {
		o.Height = 600
	}
	b := o.Backend
	if b == nil {
		if b = defaultBackend(); b == nil {
			return errors.New("ui: WindowOptions.Backend is not set and this build has no default backend")
		}
	}
	if override.Backend != nil {
		b = override.Backend // see "greg drive"
	}
	if o.OnStartedAgain != nil && b.Capabilities().GPUAcceleration { // several tests can run at the same time
		once, end, err := runOnce(&o, app)
		if errors.Is(err, errStarted) {
			return nil
		} else if err != nil {
			return fmt.Errorf("ui: %w", err)
		}
		defer end()
		app = once
	}
	loaded, err := text.LoadFonts(append(slices.Clone(o.Fonts), fonts.Builtin()...))
	if err != nil {
		return fmt.Errorf("ui: %w", err)
	}
	if override.Trace != nil {
		o.Trace = override.Trace
	}
	if o.Trace == nil {
		if o.Trace, err = traceFromEnvironment(); err != nil {
			return fmt.Errorf("ui: %w", err)
		}
	}
	icon, err := applicationIcon(o.Icon)
	if err != nil {
		return fmt.Errorf("ui: %w", err)
	}
	err = b.Run(backend.WindowOptions{
		Icon: icon, ID: cmp.Or(o.ID, packagedID),
		Title: o.Title, Width: o.Width, Height: o.Height,
		MinWidth: o.MinWidth, MinHeight: o.MinHeight, FixedSize: o.FixedSize,
		Transparent: o.Transparent, BehindCurrentWindows: o.BehindCurrentWindows || restarted(),
	}, newApplication(o, app, b.Capabilities(), loaded))
	if err != nil {
		return fmt.Errorf("ui: %w", err)
	}
	return nil
}

func newApplication(o WindowOptions, app func(Context) Node, c backend.Capabilities, f *text.Fonts) backend.Application {
	theme := o.Theme
	if theme == nil {
		theme = themes.Default()
	}
	report := o.OnError
	if report == nil {
		report = logError
	}
	theme.Warn = func(s string) { report(errors.New(s)) }
	main := &engine.Handle{}
	return engine.New(engine.Config{
		Capabilities: c,
		Fonts:        f,
		SystemFonts:  c.GPUAcceleration, // tests without a window give the same result on each system
		Report:       report,
		ErrorNode:    errorNode,
		Trace:        o.Trace,
		Main:         main,
		Context:      &scene.Context{Theme: theme},
		Preview:      func(content Node) Node { return BoxWithProps(BoxProps{Name: "dragpreview"}, content) },
		Root: BoxWithProps(BoxProps{Name: "window"},
			windowContext.Provide(Window{main}, ThemeProvider(theme, Component(app)))),
	})
}

func logError(err error) {
	var ce *ComponentError
	if errors.As(err, &ce) {
		log.Printf("ui: %v\n%s", ce, ce.Stack)
		return
	}
	log.Printf("ui: %v", err)
}

// errorNode stands in for a component that failed.
func errorNode(err error) Node {
	return BoxWithProps(BoxProps{Style: Style{
		Padding: Insets(12), Background: Hex("#FEF2F2"), TextColor: Hex("#991B1B"),
		BorderColor: Hex("#DC2626"), BorderWidth: 1, BorderRadius: 6,
	}}, Text(err.Error()))
}
