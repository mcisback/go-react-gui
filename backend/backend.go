package backend

import (
	"errors"
	"image"

	"github.com/mcisback/go-react-gui/geom"
)

// ErrUnsupported is returned for operations that a backend or the operating
// system does not offer.
var ErrUnsupported = errors.New("not supported by this backend")

// Backend opens a window and runs an application in it.
type Backend interface {
	// Name identifies the backend in messages.
	Name() string
	// Capabilities describes what this implementation supports on the current
	// system. The result does not change.
	Capabilities() Capabilities
	// Run opens a window, drives the application and returns after the window
	// was closed. It is called on the main goroutine.
	Run(WindowOptions, Application) error
}

// Application is implemented by the framework and driven by a Backend.
type Application interface {
	Start(Host)
	// Frame handles the input since the previous call and returns what the
	// window has to show. The backend may reuse the Input afterwards.
	Frame(*Input) Output
	Stop()
}

// Output is the result of a frame.
type Output struct {
	// Commands draw the complete window in order.
	Commands []Command
	// Changed reports whether Commands differ from those of the previous
	// frame. If not, the backend should keep what is on screen.
	Changed bool
	Cursor  Cursor
}

// Host is what a running backend offers to the application: one window and the
// resources for drawing into it. It may additionally implement Clipboard, Capturer,
// WindowOpener, WindowFinder, Dialogs and TextInput.
type Host interface {
	Textures
	Window

	// Wake makes sure that Frame is called again soon for this window, even if
	// the backend is waiting for input. It can be called from any goroutine at
	// any time, including after Stop, when it does nothing.
	Wake()
}

// Texture identifies an image that is ready for drawing in one window. The zero
// Texture means none.
type Texture uint32

// Textures manages images. Backends keep them until they are destroyed; if a
// backend loses them, for example because the GPU was reset, it sets
// Input.TexturesLost and the application creates them again.
type Textures interface {
	// CreateTexture copies the image, which is no larger than
	// Capabilities.MaxTextureSize.
	CreateTexture(*image.RGBA) (Texture, error)
	// UpdateTexture replaces the part of a texture that has its top-left corner
	// at x, y and the size of the image.
	UpdateTexture(t Texture, x, y int, img *image.RGBA) error
	// DestroyTexture releases a texture. The output of the current frame does
	// not use it anymore, but that of the previous frame may have.
	DestroyTexture(Texture)
}

// Window controls the window. Sizes and positions are in logical units.
type Window interface {
	SetTitle(string)
	SetSize(width, height int)
	// Position is relative to the current display, or to the parent window for
	// a popup. Some systems keep it secret and do not let applications change
	// it, except for popups.
	Position() (x, y int)
	SetPosition(x, y int)
	Fullscreen() bool
	SetFullscreen(bool)
	// Display describes the display that shows the window.
	Display() Display
	// CloseWindow closes the window after the current frame. Closing the main
	// window closes all others and ends Run.
	CloseWindow()
}

// WindowOpener is implemented by a Host whose backend reports the MultiWindow
// capability.
type WindowOpener interface {
	// OpenWindow opens another window that belongs to this one and is driven by
	// its own Application on the same UI thread. Its Start is called after the
	// current frame.
	OpenWindow(WindowOptions, Application) error
}

// WindowFinder is implemented by a Host that knows where the windows of the application are, so that
// the user can drag something from one to another.
type WindowFinder interface {
	// WindowAt returns the topmost window of the application at a position of this one, which may
	// be outside of it, and the position there. It returns nil if there is none, or if the system
	// keeps secret where windows are. Popups that are Passive do not count.
	WindowAt(x, y float64) (h Host, hx, hy float64)
}

// Dialogs is implemented by a Host whose backend reports the Dialogs capability.
// Both methods return immediately or after the dialog was closed, and call done
// exactly once, from any goroutine.
type Dialogs interface {
	// ShowMessage reports the index of the chosen button, or -1 if the dialog
	// was closed in another way.
	ShowMessage(m MessageDialog, done func(button int, err error))
	// ShowFileDialog reports the chosen paths, or none if it was canceled.
	ShowFileDialog(f FileDialog, done func(paths []string, err error))
}

// DialogKind selects the icon of a message.
type DialogKind uint8

const (
	DialogInfo DialogKind = iota
	DialogWarning
	DialogError
)

// MessageDialog is a native message box.
type MessageDialog struct {
	Kind    DialogKind
	Title   string
	Text    string
	Buttons []string // none means a single "OK"; the first is the default
}

// FileDialogMode selects what a file dialog is for.
type FileDialogMode uint8

const (
	FileOpen FileDialogMode = iota
	FileSave
	FolderOpen
)

// FileDialog is a native dialog for choosing files or folders.
type FileDialog struct {
	Mode     FileDialogMode
	Path     string // initial folder or file
	Multiple bool   // allow choosing several, except for FileSave
	Filters  []FileFilter
}

// FileFilter limits the files shown. Extensions are given without a dot; none
// means all files.
type FileFilter struct {
	Name       string
	Extensions []string
}

// TextInput is implemented by a Host that needs to know when text is expected, for
// example to turn an input method on or off.
type TextInput interface {
	// SetTextInput is called when this changes. area is where the text appears,
	// so that candidates can be shown next to it.
	SetTextInput(active bool, area geom.Rect)
}

// Display describes a monitor.
type Display struct {
	Name          string
	Width, Height int     // logical units
	Scale         float64 // physical pixels per logical unit
}

// Clipboard is implemented by a Host whose backend reports the Clipboard
// capability. Both methods block the window, so they must not wait for long.
type Clipboard interface {
	// ReadClipboard returns the text on the clipboard, or an empty string if
	// it holds no text. Lines end with "\n", also on Windows.
	ReadClipboard() (string, error)
	// WriteClipboard replaces the content. Texts of up to 240 kB must work.
	WriteClipboard(string) error
}

// Raiser is implemented by a Host that can bring its window in front of all others. Some systems, such as
// Wayland, do not let applications do that.
type Raiser interface {
	// Raise shows the window in front and gives it the focus, also if it was minimized.
	Raise()
}

// SystemMenu is implemented by a Host whose backend reports the SystemMenu capability: the system has a place for
// menus outside of the window, as macOS does at the top of the screen.
type SystemMenu interface {
	// SetSystemMenu replaces the menus of the application. Each item at the top has Items. Those of
	// the system, such as the one with "Quit", stay. Run is called on the UI thread.
	SetSystemMenu([]MenuItem)
}

// MenuItem is a row of a system menu: something to choose, a submenu if it has Items, or a line.
type MenuItem struct {
	Label     string
	Items     []MenuItem
	Separator bool
	Disabled  bool
	Checked   bool
	// Key is only shown, together with Mods. Pressing it must not call Run, since the application
	// receives keys in the usual way.
	Key Key
	// Mods are held together with Key.
	Mods Modifiers
	// Run is called when the user chooses the item.
	Run func()
}

// Capturer is implemented by a Host whose backend reports the OffscreenRender
// capability. It is meant for tests and screenshots, not for normal drawing.
type Capturer interface {
	// Capture draws commands into an image of the given size in physical
	// pixels, on a transparent background.
	Capture(commands []Command, width, height int, scale float64) (*image.RGBA, error)
}

// WindowOptions describes the window to open.
type WindowOptions struct {
	Title               string
	Width, Height       int // logical units
	MinWidth, MinHeight int // 0 means no limit
	FixedSize           bool
	// Transparent lets the desktop show through where nothing opaque is drawn.
	Transparent bool
	// BehindCurrentWindows opens the window without activating it. Otherwise it appears in front of the
	// windows of other applications and gets the focus, but is not kept there.
	BehindCurrentWindows bool
	// ID identifies the application to the desktop, such as "com.example.notes". It may be empty.
	// Only for the main window, like Icon.
	ID string
	// Icon returns the icon of the application in the given sizes, in pixels per side and in the
	// way in which the system shows icons. It can be called from any goroutine and takes some time.
	// nil means that the system knows the icon already.
	Icon func(sizes ...int) []*image.NRGBA

	// Modal blocks the parent window. Only for OpenWindow.
	Modal bool

	// Popup asks for a window without decorations at X, Y relative to the
	// parent, on a transparent background, such as a menu. Only for OpenWindow
	// and if the Popups capability is reported.
	Popup bool
	X, Y  int
	// Passive popups, such as tooltips, never receive input.
	Passive bool
}

// Capabilities describes what a backend really does, so that the framework and
// applications can adapt. All fields default to "not supported".
type Capabilities struct {
	GPUAcceleration bool
	HighDPI         bool // draws at the physical resolution of the display
	VSync           bool // frames follow the refresh rate of the display
	MultiWindow     bool // the Host is a WindowOpener
	Popups          bool // OpenWindow supports WindowOptions.Popup
	Dialogs         bool // the Host implements Dialogs
	OffscreenRender bool // the Host is a Capturer
	// Layers tells that KindLayer and KindBackdrop work. Without it, elements are
	// drawn without blur and translucent groups element by element.
	Layers             bool
	WindowTransparency bool // WindowOptions.Transparent works
	SystemAppearance   bool // Input.Appearance is reported
	CustomShaders      bool
	Clipboard          bool // the Host is a Clipboard
	SystemMenu         bool // the Host is a SystemMenu
	FileDrop           bool // files dropped by other applications are reported
	TextComposition    bool // text input through input method editors
	MaxTextureSize     int  // longest side of a texture in pixels; 0 means no limit
}
