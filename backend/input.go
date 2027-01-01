package backend

import (
	"runtime"
	"time"
)

// Input is everything that happened since the previous frame.
type Input struct {
	Width, Height float64 // of the window, in logical units
	Scale         float64 // physical pixels per logical unit
	// Time is the current time for animations; the zero Time means time.Now.
	Time time.Time
	// Appearance is the color scheme of the operating system.
	Appearance Appearance
	// Events are in the order in which they happened, as far as the backend
	// can tell.
	Events []Event
	// TexturesLost reports that all textures became invalid.
	TexturesLost bool
}

// Appearance is a color scheme.
type Appearance uint8

const (
	AppearanceUnknown Appearance = iota
	AppearanceLight
	AppearanceDark
)

// EventKind selects which fields of an Event are used.
type EventKind uint8

const (
	// EventPointerMove: the pointer is now at X, Y, which may be outside of the
	// window.
	EventPointerMove EventKind = iota
	// EventPointerButton: Button went Down or up at the current position.
	EventPointerButton
	// EventScroll: the content under the pointer should move by DX, DY logical
	// units towards its end; scrolling down is positive.
	EventScroll
	// EventKey: Key went Down or up. Repeat marks further downs of a held key.
	EventKey
	// EventText: Text was entered. Text input is separate from keys, because
	// layouts, dead keys and input methods decide what a key produces.
	EventText
	// EventCloseRequest: the user wants to close the window. The application
	// decides whether to call CloseWindow.
	EventCloseRequest
	// EventFocusLost: none of the application's windows has the keyboard focus
	// anymore.
	EventFocusLost
	// EventDragOver: the user drags files of another application over the window. The
	// pointer is at X, Y. What the files are is not known yet.
	EventDragOver
	// EventDragLeave: these files are not over the window anymore, and were not dropped.
	EventDragLeave
	// EventDropFile: Text is the path of a file or folder that was dropped on the window. For
	// several of them, there are several events. EventDrop follows.
	EventDropFile
	// EventDrop: the files of the events before were dropped at X, Y. Some backends report
	// this without an EventDragOver before.
	EventDrop
	// EventCompose: an input method, as for Chinese, Japanese and Korean, is working on Text, which
	// is not entered yet. It replaces the Text of the event before. The user is choosing the
	// characters between From and To, and the caret is at To. At the end, Text is empty; an
	// EventText follows if something is entered.
	EventCompose
	// EventAction: a screen reader, or a similar program, does Action with an Element. Text is the new value for
	// ActionSetValue.
	EventAction
)

// Event is one input event. It is a plain value, so that a frame's events fit
// into one reusable slice.
type Event struct {
	Kind   EventKind
	Button MouseButton
	Down   bool
	Repeat bool
	Key    Key
	Mods   Modifiers // held during EventKey
	X, Y   float64
	DX, DY float64
	Text   string
	// From and To are characters of the Text of an EventCompose.
	From, To int
	// Element is the ID of the one that Action belongs to.
	Element uint64
	Action  Action
}

// MouseButton is a button of the mouse.
type MouseButton uint8

const (
	ButtonPrimary MouseButton = iota
	ButtonSecondary
	ButtonMiddle
)

// Modifiers is a set of modifier keys.
type Modifiers uint8

const (
	ModShift Modifiers = 1 << iota
	ModControl
	ModAlt
	ModMeta // Command on macOS, the Windows key elsewhere
)

// Has reports whether all modifiers of m2 are in m.
func (m Modifiers) Has(m2 Modifiers) bool { return m&m2 == m2 }

// Primary reports whether the usual modifier for shortcuts is held: Command on
// macOS, Control elsewhere.
func (m Modifiers) Primary() bool {
	if runtime.GOOS == "darwin" {
		return m.Has(ModMeta)
	}
	return m.Has(ModControl)
}

// Cursor is the shape of the mouse pointer. Backends show the default shape for
// those they do not have.
type Cursor uint8

const (
	CursorAuto Cursor = iota // inherited from the parent box; never sent to a backend
	CursorDefault
	CursorPointer
	CursorText
	CursorCrosshair
	CursorNotAllowed
	CursorResizeHorizontal
	CursorResizeVertical
	CursorMove // something is being dragged
)

// Key is a key identified by its position on a US keyboard, whatever the active
// layout: KeyQ is the key labeled A on a French keyboard. Use text events for
// characters.
type Key uint16

const (
	KeyUnknown Key = iota
	KeyA
	KeyB
	KeyC
	KeyD
	KeyE
	KeyF
	KeyG
	KeyH
	KeyI
	KeyJ
	KeyK
	KeyL
	KeyM
	KeyN
	KeyO
	KeyP
	KeyQ
	KeyR
	KeyS
	KeyT
	KeyU
	KeyV
	KeyW
	KeyX
	KeyY
	KeyZ
	KeyDigit0
	KeyDigit1
	KeyDigit2
	KeyDigit3
	KeyDigit4
	KeyDigit5
	KeyDigit6
	KeyDigit7
	KeyDigit8
	KeyDigit9
	KeyF1
	KeyF2
	KeyF3
	KeyF4
	KeyF5
	KeyF6
	KeyF7
	KeyF8
	KeyF9
	KeyF10
	KeyF11
	KeyF12
	KeyArrowLeft
	KeyArrowRight
	KeyArrowUp
	KeyArrowDown
	KeyHome
	KeyEnd
	KeyPageUp
	KeyPageDown
	KeyInsert
	KeyDelete
	KeyBackspace
	KeyEnter
	KeyTab
	KeySpace
	KeyEscape
	KeyShiftLeft
	KeyShiftRight
	KeyControlLeft
	KeyControlRight
	KeyAltLeft
	KeyAltRight
	KeyMetaLeft
	KeyMetaRight
	KeyContextMenu
	KeyCapsLock
	KeyMinus
	KeyEqual
	KeyBracketLeft
	KeyBracketRight
	KeyBackslash
	KeySemicolon
	KeyQuote
	KeyBackquote
	KeyComma
	KeyPeriod
	KeySlash
	KeyNumpad0
	KeyNumpad1
	KeyNumpad2
	KeyNumpad3
	KeyNumpad4
	KeyNumpad5
	KeyNumpad6
	KeyNumpad7
	KeyNumpad8
	KeyNumpad9
	KeyNumpadAdd
	KeyNumpadSubtract
	KeyNumpadMultiply
	KeyNumpadDivide
	KeyNumpadDecimal
	KeyNumpadEnter
)
