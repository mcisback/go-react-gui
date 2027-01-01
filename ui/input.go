package ui

import (
	"github.com/mcisback/go-react-gui/backend"
	"github.com/mcisback/go-react-gui/internal/scene"
)

// Events are delivered to the innermost box concerned first and then to the
// boxes around it, until a handler calls StopPropagation.

// PointerEvent describes a mouse event. While a button is held, all events go to
// the boxes where it was pressed, even if the pointer leaves them.
type PointerEvent = scene.PointerEvent

// ScrollEvent describes a turn of the mouse wheel or a scroll gesture.
type ScrollEvent = scene.ScrollEvent

// KeyEvent describes a key going down or up. StopPropagation also prevents the
// default action of the key, such as Tab moving the focus.
type KeyEvent = scene.KeyEvent

// TextEvent describes entered text, for which KeyEvent is not suited because it
// does not know about keyboard layouts.
type TextEvent = scene.TextEvent

// ComposeEvent describes text that an input method is still working on, as for Chinese, Japanese and Korean.
type ComposeEvent = scene.ComposeEvent

// MouseButton is a button of the mouse.
type MouseButton = backend.MouseButton

// Mouse buttons.
const (
	ButtonPrimary   = backend.ButtonPrimary
	ButtonSecondary = backend.ButtonSecondary
	ButtonMiddle    = backend.ButtonMiddle
)

// Modifiers is a set of modifier keys. Its method Primary tells whether the usual
// modifier for shortcuts on the current system is held.
type Modifiers = backend.Modifiers

// Modifier keys.
const (
	ModShift   = backend.ModShift
	ModControl = backend.ModControl
	ModAlt     = backend.ModAlt
	ModMeta    = backend.ModMeta
)

// Key is a key identified by its position on a US keyboard.
type Key = backend.Key

// Keys.
const (
	KeyUnknown        = backend.KeyUnknown
	KeyA              = backend.KeyA
	KeyB              = backend.KeyB
	KeyC              = backend.KeyC
	KeyD              = backend.KeyD
	KeyE              = backend.KeyE
	KeyF              = backend.KeyF
	KeyG              = backend.KeyG
	KeyH              = backend.KeyH
	KeyI              = backend.KeyI
	KeyJ              = backend.KeyJ
	KeyK              = backend.KeyK
	KeyL              = backend.KeyL
	KeyM              = backend.KeyM
	KeyN              = backend.KeyN
	KeyO              = backend.KeyO
	KeyP              = backend.KeyP
	KeyQ              = backend.KeyQ
	KeyR              = backend.KeyR
	KeyS              = backend.KeyS
	KeyT              = backend.KeyT
	KeyU              = backend.KeyU
	KeyV              = backend.KeyV
	KeyW              = backend.KeyW
	KeyX              = backend.KeyX
	KeyY              = backend.KeyY
	KeyZ              = backend.KeyZ
	KeyDigit0         = backend.KeyDigit0
	KeyDigit1         = backend.KeyDigit1
	KeyDigit2         = backend.KeyDigit2
	KeyDigit3         = backend.KeyDigit3
	KeyDigit4         = backend.KeyDigit4
	KeyDigit5         = backend.KeyDigit5
	KeyDigit6         = backend.KeyDigit6
	KeyDigit7         = backend.KeyDigit7
	KeyDigit8         = backend.KeyDigit8
	KeyDigit9         = backend.KeyDigit9
	KeyF1             = backend.KeyF1
	KeyF2             = backend.KeyF2
	KeyF3             = backend.KeyF3
	KeyF4             = backend.KeyF4
	KeyF5             = backend.KeyF5
	KeyF6             = backend.KeyF6
	KeyF7             = backend.KeyF7
	KeyF8             = backend.KeyF8
	KeyF9             = backend.KeyF9
	KeyF10            = backend.KeyF10
	KeyF11            = backend.KeyF11
	KeyF12            = backend.KeyF12
	KeyArrowLeft      = backend.KeyArrowLeft
	KeyArrowRight     = backend.KeyArrowRight
	KeyArrowUp        = backend.KeyArrowUp
	KeyArrowDown      = backend.KeyArrowDown
	KeyHome           = backend.KeyHome
	KeyEnd            = backend.KeyEnd
	KeyPageUp         = backend.KeyPageUp
	KeyPageDown       = backend.KeyPageDown
	KeyInsert         = backend.KeyInsert
	KeyDelete         = backend.KeyDelete
	KeyBackspace      = backend.KeyBackspace
	KeyEnter          = backend.KeyEnter
	KeyTab            = backend.KeyTab
	KeySpace          = backend.KeySpace
	KeyEscape         = backend.KeyEscape
	KeyShiftLeft      = backend.KeyShiftLeft
	KeyShiftRight     = backend.KeyShiftRight
	KeyControlLeft    = backend.KeyControlLeft
	KeyControlRight   = backend.KeyControlRight
	KeyAltLeft        = backend.KeyAltLeft
	KeyAltRight       = backend.KeyAltRight
	KeyMetaLeft       = backend.KeyMetaLeft
	KeyMetaRight      = backend.KeyMetaRight
	KeyContextMenu    = backend.KeyContextMenu
	KeyCapsLock       = backend.KeyCapsLock
	KeyMinus          = backend.KeyMinus
	KeyEqual          = backend.KeyEqual
	KeyBracketLeft    = backend.KeyBracketLeft
	KeyBracketRight   = backend.KeyBracketRight
	KeyBackslash      = backend.KeyBackslash
	KeySemicolon      = backend.KeySemicolon
	KeyQuote          = backend.KeyQuote
	KeyBackquote      = backend.KeyBackquote
	KeyComma          = backend.KeyComma
	KeyPeriod         = backend.KeyPeriod
	KeySlash          = backend.KeySlash
	KeyNumpad0        = backend.KeyNumpad0
	KeyNumpad1        = backend.KeyNumpad1
	KeyNumpad2        = backend.KeyNumpad2
	KeyNumpad3        = backend.KeyNumpad3
	KeyNumpad4        = backend.KeyNumpad4
	KeyNumpad5        = backend.KeyNumpad5
	KeyNumpad6        = backend.KeyNumpad6
	KeyNumpad7        = backend.KeyNumpad7
	KeyNumpad8        = backend.KeyNumpad8
	KeyNumpad9        = backend.KeyNumpad9
	KeyNumpadAdd      = backend.KeyNumpadAdd
	KeyNumpadSubtract = backend.KeyNumpadSubtract
	KeyNumpadMultiply = backend.KeyNumpadMultiply
	KeyNumpadDivide   = backend.KeyNumpadDivide
	KeyNumpadDecimal  = backend.KeyNumpadDecimal
	KeyNumpadEnter    = backend.KeyNumpadEnter
)
