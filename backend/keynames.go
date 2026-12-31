package backend

import "strings"

var keyNames = [...]string{
	KeyUnknown: "Unknown", KeyA: "A", KeyB: "B", KeyC: "C", KeyD: "D", KeyE: "E", KeyF: "F", KeyG: "G", KeyH: "H", KeyI: "I", KeyJ: "J", KeyK: "K",
	KeyL: "L", KeyM: "M", KeyN: "N", KeyO: "O", KeyP: "P", KeyQ: "Q", KeyR: "R", KeyS: "S", KeyT: "T", KeyU: "U", KeyV: "V", KeyW: "W", KeyX: "X",
	KeyY: "Y", KeyZ: "Z", KeyDigit0: "0", KeyDigit1: "1", KeyDigit2: "2", KeyDigit3: "3", KeyDigit4: "4", KeyDigit5: "5", KeyDigit6: "6", KeyDigit7: "7",
	KeyDigit8: "8", KeyDigit9: "9", KeyF1: "F1", KeyF2: "F2", KeyF3: "F3", KeyF4: "F4", KeyF5: "F5", KeyF6: "F6", KeyF7: "F7", KeyF8: "F8", KeyF9: "F9",
	KeyF10: "F10", KeyF11: "F11", KeyF12: "F12", KeyArrowLeft: "Left", KeyArrowRight: "Right", KeyArrowUp: "Up", KeyArrowDown: "Down", KeyHome: "Home",
	KeyEnd: "End", KeyPageUp: "PageUp", KeyPageDown: "PageDown", KeyInsert: "Insert", KeyDelete: "Delete", KeyBackspace: "Backspace", KeyEnter: "Enter",
	KeyTab: "Tab", KeySpace: "Space", KeyEscape: "Escape", KeyShiftLeft: "ShiftLeft", KeyShiftRight: "ShiftRight", KeyControlLeft: "ControlLeft",
	KeyControlRight: "ControlRight", KeyAltLeft: "AltLeft", KeyAltRight: "AltRight", KeyMetaLeft: "MetaLeft", KeyMetaRight: "MetaRight",
	KeyContextMenu: "ContextMenu", KeyCapsLock: "CapsLock", KeyMinus: "Minus", KeyEqual: "Equal", KeyBracketLeft: "BracketLeft",
	KeyBracketRight: "BracketRight", KeyBackslash: "Backslash", KeySemicolon: "Semicolon", KeyQuote: "Quote", KeyBackquote: "Backquote",
	KeyComma: "Comma", KeyPeriod: "Period", KeySlash: "Slash", KeyNumpad0: "Numpad0", KeyNumpad1: "Numpad1", KeyNumpad2: "Numpad2", KeyNumpad3: "Numpad3",
	KeyNumpad4: "Numpad4", KeyNumpad5: "Numpad5", KeyNumpad6: "Numpad6", KeyNumpad7: "Numpad7", KeyNumpad8: "Numpad8", KeyNumpad9: "Numpad9",
	KeyNumpadAdd: "NumpadAdd", KeyNumpadSubtract: "NumpadSubtract", KeyNumpadMultiply: "NumpadMultiply", KeyNumpadDivide: "NumpadDivide",
	KeyNumpadDecimal: "NumpadDecimal", KeyNumpadEnter: "NumpadEnter",
}

// String returns the name of the key, such as "A", "Enter" or "Left".
func (k Key) String() string {
	if int(k) < len(keyNames) {
		return keyNames[k]
	}
	return "Unknown"
}

// Printable reports whether the key usually enters a character.
func (k Key) Printable() bool {
	return k >= KeyA && k <= KeyDigit9 || k == KeySpace || k >= KeyMinus && k <= KeyNumpadDecimal
}

// KeyByName returns the key with a name that String returns, or KeyUnknown. It does not distinguish between
// small and capital letters.
func KeyByName(name string) Key {
	for k, n := range keyNames {
		if strings.EqualFold(n, name) {
			return Key(k)
		}
	}
	return KeyUnknown
}
