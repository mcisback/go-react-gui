package sdl

import (
	"slices"
	"strings"
	"sync"

	"github.com/ebitengine/purego/objc"

	"github.com/mcisback/go-react-gui/backend"
)

const systemMenu = true

// menus is what this package has added to the menu bar. It is only used on the main thread.
var menus struct {
	window  *window // that has set them
	added   []objc.ID
	items   []backend.MenuItem // by the tags of the items
	pressed []backend.MenuItem // chosen with their keys, and not passed on yet
}

func send(o objc.ID, name string, args ...any) objc.ID {
	return o.Send(objc.RegisterName(name), args...)
}

func nsString(s string) objc.ID {
	return send(objc.ID(objc.GetClass("NSString")), "stringWithUTF8String:", strings.ReplaceAll(s, "\x00", "")+"\x00")
}

func application() objc.ID { return send(objc.ID(objc.GetClass("NSApplication")), "sharedApplication") }

// menuTarget is an object whose method is called when something is chosen.
var menuTarget = sync.OnceValue(func() objc.ID {
	class, err := objc.RegisterClass("GoReactGUIMenuTarget", objc.GetClass("NSObject"), nil, nil, []objc.MethodDef{
		{Cmd: objc.RegisterName("choose:"), Fn: func(_ objc.ID, _ objc.SEL, item objc.ID) {
			choose(objc.Send[int](item, objc.RegisterName("tag")), pressed(item))
		}},
	})
	if err != nil {
		return 0
	}
	return send(send(objc.ID(class), "alloc"), "init")
})

func choose(tag int, withKeys bool) {
	if tag < 0 || tag >= len(menus.items) {
		return
	}
	m := menus.items[tag]
	if withKeys {
		menus.pressed = append(menus.pressed, m)
		menus.window.Wake() // the loop may be waiting for an event of SDL
	} else if m.Run != nil {
		m.Run()
	}
}

// menuKeys gives the keys that the menu has taken to the application, which decides what they do, as with all others. Should SDL
// have reported them as well, they arrive only once.
func (l *loop) menuKeys() {
	list := menus.pressed
	menus.pressed = nil
	for _, m := range list {
		w := menus.window
		if f := api.GetKeyboardFocus(); f != 0 {
			if o := l.byID(api.GetWindowID(f)); o != nil {
				w = o
			}
		}
		if !slices.ContainsFunc(w.events, func(e backend.Event) bool { return e.Kind == backend.EventKey && e.Key == m.Key && e.Down }) {
			w.add(backend.Event{Kind: backend.EventKey, Key: m.Key, Mods: m.Mods, Down: true})
			w.add(backend.Event{Kind: backend.EventKey, Key: m.Key, Mods: m.Mods})
		}
	}
}

// pressed reports whether an item was chosen with its keys.
func pressed(item objc.ID) bool {
	const keyDown = 10 // NSEventTypeKeyDown
	e := send(application(), "currentEvent")
	if e == 0 || objc.Send[uint](e, objc.RegisterName("type")) != keyDown {
		return false
	}
	own := send(item, "keyEquivalent")
	return objc.Send[uint](own, objc.RegisterName("length")) > 0 &&
		objc.Send[bool](send(send(e, "charactersIgnoringModifiers"), "lowercaseString"), objc.RegisterName("isEqualToString:"), own)
}

// SetSystemMenu implements backend.SystemMenu. The first menu, with the name of the application, and those for the window are made by
// SDL.
func (w *window) SetSystemMenu(items []backend.MenuItem) {
	pool := send(send(objc.ID(objc.GetClass("NSAutoreleasePool")), "alloc"), "init")
	defer send(pool, "drain")
	bar := send(application(), "mainMenu")
	if bar == 0 {
		return
	}
	for _, m := range menus.added {
		if objc.Send[int](bar, objc.RegisterName("indexOfItem:"), m) >= 0 { // SDL may have made a new bar
			send(bar, "removeItem:", m)
		}
		send(m, "release")
	}
	menus.window, menus.added, menus.items = w, nil, nil
	for i, m := range items {
		item := newItem(m)
		at := min(i+1, objc.Send[int](bar, objc.RegisterName("numberOfItems")))
		send(bar, "insertItem:atIndex:", item, at)
		menus.added = append(menus.added, item)
	}
}

// newItem makes an item, which has to be released.
func newItem(m backend.MenuItem) objc.ID {
	if m.Separator {
		return send(send(objc.ID(objc.GetClass("NSMenuItem")), "separatorItem"), "retain")
	}
	item := send(objc.ID(objc.GetClass("NSMenuItem")), "alloc")
	if len(m.Items) > 0 {
		item = send(item, "initWithTitle:action:keyEquivalent:", nsString(m.Label), objc.SEL(0), nsString(""))
		menu := send(send(objc.ID(objc.GetClass("NSMenu")), "alloc"), "initWithTitle:", nsString(m.Label))
		send(menu, "setAutoenablesItems:", false)
		for _, c := range m.Items {
			child := newItem(c)
			send(menu, "addItem:", child)
			send(child, "release")
		}
		send(item, "setSubmenu:", menu)
		send(menu, "release")
	} else {
		item = send(item, "initWithTitle:action:keyEquivalent:", nsString(m.Label), objc.RegisterName("choose:"), nsString(equivalent(m.Key)))
		send(item, "setTarget:", menuTarget())
		send(item, "setTag:", len(menus.items))
		menus.items = append(menus.items, m)
		mask := uint(0)
		for mod, flag := range map[backend.Modifiers]uint{backend.ModShift: 1 << 17, backend.ModControl: 1 << 18, backend.ModAlt: 1 << 19, backend.ModMeta: 1 << 20} {
			if m.Mods.Has(mod) {
				mask |= flag
			}
		}
		send(item, "setKeyEquivalentModifierMask:", mask)
	}
	send(item, "setEnabled:", !m.Disabled)
	if m.Checked {
		send(item, "setState:", 1)
	}
	return item
}

// equivalent returns how macOS calls a key in a menu, or nothing.
func equivalent(k backend.Key) string {
	switch {
	case k >= backend.KeyA && k <= backend.KeyZ:
		return string(rune('a' + k - backend.KeyA))
	case k >= backend.KeyDigit0 && k <= backend.KeyDigit9:
		return string(rune('0' + k - backend.KeyDigit0))
	case k >= backend.KeyF1 && k <= backend.KeyF12:
		return string(rune(0xf704 + int(k-backend.KeyF1)))
	}
	return map[backend.Key]string{
		backend.KeyEnter: "\r", backend.KeyEscape: "\x1b", backend.KeyBackspace: "\b", backend.KeyDelete: "\uf728", backend.KeySpace: " ", backend.KeyTab: "\t",
		backend.KeyArrowUp: "\uf700", backend.KeyArrowDown: "\uf701", backend.KeyArrowLeft: "\uf702", backend.KeyArrowRight: "\uf703",
		backend.KeyHome: "\uf729", backend.KeyEnd: "\uf72b", backend.KeyPageUp: "\uf72c", backend.KeyPageDown: "\uf72d",
		backend.KeyComma: ",", backend.KeyPeriod: ".", backend.KeyMinus: "-", backend.KeyEqual: "=", backend.KeySlash: "/",
	}[k]
}
