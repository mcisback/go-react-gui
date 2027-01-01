package sdl

import (
	"reflect"
	"slices"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"unicode"

	"github.com/ebitengine/purego"

	"github.com/mcisback/go-react-gui/backend"
	chars "github.com/mcisback/go-react-gui/internal/text"
)

// reader tells screen readers what is in a window, and passes on what they do. It does nothing until the system says that one is
// running.
type reader struct {
	w       *window
	adapter uintptr
	key     uintptr
	active  atomic.Bool
	fresh   atomic.Bool // everything has to be sent

	sent    map[uint64]akNode
	focus   uint64
	focused bool
	bounds  akRect

	next      map[uint64]akNode // to be sent
	nextFocus uint64

	mu   sync.Mutex
	todo []backend.Event
}

// akNode is an Element together with the order of those inside.
type akNode struct {
	e      backend.Element // without Inside
	inside []uint64
	line   string // for a line of a field; then e has only an ID
	scale  float64
}

const (
	rootID  = 1 << 60 // the window
	lineBit = 1 << 61 // for lines in fields, followed by their number
)

// readers are found by a number, because C code cannot keep pointers of Go.
var readers = struct {
	sync.Mutex
	list map[uintptr]*reader
	last uintptr
}{list: map[uintptr]*reader{}}

func readerOf(key uintptr) *reader {
	readers.Lock()
	defer readers.Unlock()
	return readers.list[key]
}

type callbacks struct{ activate, act, deactivate, update uintptr }

// readerCallbacks can arrive on any thread, except for update.
var readerCallbacks = sync.OnceValue(func() callbacks {
	return callbacks{
		activate: purego.NewCallback(func(key uintptr) uintptr {
			if r := readerOf(key); r != nil {
				r.fresh.Store(true)
				r.active.Store(true)
				r.w.Wake()
			}
			return 0 // the content follows
		}),
		deactivate: purego.NewCallback(func(key uintptr) uintptr {
			if r := readerOf(key); r != nil {
				r.active.Store(false)
			}
			return 0
		}),
		act: purego.NewCallback(func(q *akRequest, key uintptr) uintptr {
			defer ak.RequestFree(q)
			r := readerOf(key)
			action := map[uint8]backend.Action{
				akClick: backend.ActionClick, akFocus: backend.ActionFocus, akIncrement: backend.ActionMore, akDecrement: backend.ActionLess,
				akScrollIntoView: backend.ActionShow, akSetValue: backend.ActionSetValue, akExpand: backend.ActionOpen, akCollapse: backend.ActionClose,
			}[q.action]
			if r == nil || action == 0 {
				return 0
			}
			e := backend.Event{Kind: backend.EventAction, Element: q.node, Action: action}
			if action == backend.ActionSetValue {
				if !q.hasData || q.tag != akDataValue {
					return 0
				}
				e.Text = goString(q.text)
			}
			r.mu.Lock()
			r.todo = append(r.todo, e)
			r.mu.Unlock()
			r.w.Wake()
			return 0
		}),
		update: purego.NewCallback(func(key uintptr) uintptr { return readerOf(key).build() }),
	}
})

// newReader connects a window, which must not be visible yet. It returns nil if that is not possible.
func newReader(w *window) *reader {
	if _, ok := w.app.(backend.Accessible); !ok || loadAccessKit() != nil {
		return nil
	}
	r := &reader{w: w}
	readers.Lock()
	readers.last++
	r.key = readers.last
	readers.list[r.key] = r
	readers.Unlock()
	if r.adapter = newAdapter(w, r.key); r.adapter == 0 {
		r.close()
		return nil
	}
	return r
}

func (r *reader) close() {
	if r == nil {
		return
	}
	if r.adapter != 0 {
		ak.Free(r.adapter)
	}
	readers.Lock()
	delete(readers.list, r.key)
	readers.Unlock()
}

// events returns what a screen reader did since the last call.
func (r *reader) events() []backend.Event {
	if r == nil {
		return nil
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	out := r.todo
	r.todo = nil
	return out
}

// update sends what has changed. It is called after frames of the window and of its popups.
func (r *reader) update(focused bool) {
	if r == nil {
		return
	}
	if focused != r.focused && ak.SetFocused != nil {
		raise(ak.SetFocused(r.adapter, focused))
	}
	r.focused = focused
	if !r.active.Load() {
		return
	}
	r.place()
	if r.fresh.Swap(false) {
		r.sent, r.focus = nil, 0
	}
	elements, focus := r.w.app.(backend.Accessible).Describe()
	all := map[uint64]akNode{}
	root := akNode{scale: r.w.scale, e: backend.Element{ID: rootID, Role: "window", Name: r.w.title}}
	root.inside = flatten(elements, "", r.w.scale, all)
	all[rootID] = root
	if focus == 0 {
		focus = rootID
	}
	r.next = map[uint64]akNode{}
	for id, n := range all {
		if old, ok := r.sent[id]; !ok || !reflect.DeepEqual(old, n) {
			r.next[id] = n
		}
	}
	r.nextFocus = focus
	if len(r.next) > 0 || focus != r.focus {
		raise(ak.Update(r.adapter, readerCallbacks().update, r.key))
	}
	r.sent, r.focus, r.next = all, focus, nil
}

// flatten collects elements by their IDs and returns those at the top.
func flatten(list []backend.Element, around string, scale float64, all map[uint64]akNode) (ids []uint64) {
	for _, e := range list {
		n := akNode{scale: scale, e: e}
		around := around
		if e.Role == "table" || e.Role == "tree" {
			around = e.Role
		} else if e.Role == "row" && around != "" {
			n.e.Role = "row of " + around
		}
		n.inside = flatten(e.Inside, around, scale, all)
		n.e.Inside = nil
		if field(e.Role) {
			for i, l := range strings.SplitAfter(e.Value, "\n") {
				id := lineBit | uint64(i)<<40 | e.ID
				all[id] = akNode{scale: scale, e: backend.Element{ID: id, Rect: e.Rect}, line: l}
				n.inside = append(n.inside, id)
				if i == 1<<20-1 {
					break // nobody listens to more
				}
			}
		}
		all[e.ID] = n
		ids = append(ids, e.ID)
	}
	return ids
}

func field(role string) bool {
	return role == "text field" || role == "text area" || role == "password field"
}

// akRoles are the numbers of accesskit_role.
var akRoles = map[string]uint8{
	"text":           3,
	"heading":        80,
	"image":          4,
	"link":           5,
	"button":         18,
	"control":        18,
	"checkbox":       15,
	"switch":         29,
	"radio button":   16,
	"slider":         113,
	"progress":       101,
	"splitter":       115,
	"select":         56,
	"text field":     17,
	"text area":      31,
	"password field": 40,
	"list":           24,
	"row":            7,
	"option list":    87,
	"option":         10,
	"table":          25,
	"row of table":   6,
	"cell":           2,
	"tree":           129,
	"row of tree":    9,
	"menu bar":       93,
	"menu":           30,
	"menu item":      11,
	"tabs":           121,
	"tab":            120,
	"navigation":     98,
	"dialog":         66,
	"message":        44,
	"note":           3,
	"tooltip":        128,
	"group":          78,
	"calendar":       78,
	"window":         133,
	"decoration":     14,
	"line":           1,
}

// build makes the update for AccessKit, which takes over everything in it.
func (r *reader) build() uintptr {
	u := ak.UpdateNew(r.nextFocus)
	for id, n := range r.next {
		ak.UpdatePush(u, id, n.build(id))
	}
	if r.sent == nil {
		t := ak.TreeNew(rootID)
		ak.TreeSetToolkit(t, "GoReactGUI")
		ak.UpdateSetTree(u, t)
	}
	return u
}

func (n *akNode) build(id uint64) uintptr {
	e := &n.e
	if id&lineBit != 0 {
		return n.buildLine()
	}
	role := akRoles[e.Role]
	if e.Role == "image" && e.Name == "" {
		role = akRoles["decoration"] // which is left out
	}
	o := ak.NodeNew(role)
	if e.Role != "window" {
		ak.SetBounds(o, n.bounds())
	}
	if len(n.inside) > 0 {
		ak.SetChildren(o, uintptr(len(n.inside)), bytesOf(n.inside))
	}
	switch name := clean(e.Name); {
	case name == "":
	case e.Role == "text" || e.Role == "note":
		ak.SetValue(o, name) // of a label
	default:
		ak.SetLabel(o, name)
	}
	if e.Value != "" && !field(e.Role) { // AccessKit takes the text of a field from its lines
		if v, err := strconv.ParseFloat(e.Value, 64); err == nil && e.Min < e.Max {
			ak.SetNumber(o, v)
			ak.SetMin(o, e.Min)
			ak.SetMax(o, e.Max)
		} else {
			ak.SetValue(o, clean(e.Value))
		}
	}
	if e.Level > 0 {
		ak.SetLevel(o, uintptr(e.Level))
	}
	if e.Rows > 0 {
		ak.SetPosition(o, uintptr(e.Row))
		ak.SetSize(o, uintptr(e.Rows))
	}
	is := func(state string) bool { return slices.Contains(e.States, state) }
	switch e.Role {
	case "checkbox", "switch", "radio button":
		v := uint8(0)
		if is("checked") || is("selected") {
			v = 1
		} else if is("indeterminate") {
			v = 2
		}
		ak.SetToggled(o, v)
	case "option":
		ak.SetSelected(o, is("checked"))
	case "row", "row of table", "row of tree", "tab", "link":
		ak.SetSelected(o, is("selected"))
	case "menu item":
		if is("checked") {
			ak.SetToggled(o, 1)
		}
	case "button", "cell":
		if is("selected") {
			ak.SetSelected(o, true)
		}
	case "select":
		ak.SetExpanded(o, is("open"))
	case "message", "note":
		ak.SetLive(o, 1) // read when it appears, after what is being said
	}
	if e.Role == "row of tree" && (is("open") || is("closed")) {
		ak.SetExpanded(o, is("open"))
	}
	if is("disabled") {
		ak.SetDisabled(o)
	}
	if is("read-only") {
		ak.SetReadOnly(o)
	}
	if is("invalid") {
		ak.SetInvalid(o, 0)
	}
	if field(e.Role) {
		ak.SetSelection(o, akSelection{position(e, e.Anchor), position(e, e.Caret)})
	}
	for a, number := range map[backend.Action]uint8{
		backend.ActionClick: akClick, backend.ActionFocus: akFocus, backend.ActionMore: akIncrement, backend.ActionLess: akDecrement,
		backend.ActionShow: akScrollIntoView, backend.ActionSetValue: akSetValue, backend.ActionOpen: akExpand, backend.ActionClose: akCollapse,
	} {
		if e.Actions&a != 0 {
			ak.AddAction(o, number)
		}
	}
	return o
}

func (n *akNode) bounds() akRect {
	r, s := n.e.Rect, n.scale
	return akRect{r.X * s, r.Y * s, (r.X + r.W) * s, (r.Y + r.H) * s}
}

// buildLine describes the characters of a line, so that they can be read one by one.
func (n *akNode) buildLine() uintptr {
	o := ak.NodeNew(akRoles["line"])
	ak.SetBounds(o, n.bounds())
	line := clean(n.line)
	ak.SetValue(o, line)
	runes := []rune(line)
	var lengths, words []byte
	before := true // a space, or nothing
	for i := 0; i < len(runes); {
		next := chars.Next(runes, i)
		if space := unicode.IsSpace(runes[i]); before && !space && len(lengths) < 256 {
			words = append(words, byte(len(lengths)))
			before = false
		} else if space {
			before = true
		}
		lengths = append(lengths, byte(min(255, len(string(runes[i:next])))))
		i = next
	}
	ak.SetCharacters(o, uintptr(len(lengths)), bytesOf(lengths))
	ak.SetWords(o, uintptr(len(words)), bytesOf(words))
	return o
}

// position returns a place in the value of a field as a line and a visible character in it.
func position(e *backend.Element, at int) akPosition {
	lines := strings.SplitAfter(e.Value, "\n")
	for i, l := range lines {
		runes := []rune(l)
		if at < len(runes) || i == len(lines)-1 {
			n := uint64(0)
			for k := 0; k < min(at, len(runes)); k = chars.Next(runes, k) {
				n++
			}
			return akPosition{lineBit | uint64(i)<<40 | e.ID, n}
		}
		at -= len(runes)
	}
	return akPosition{}
}

// clean leaves out what would end a text in C.
func clean(s string) string { return strings.ReplaceAll(s, "\x00", " ") }

// raise reports events to the system.
func raise(events uintptr) {
	if events != 0 && ak.RaiseEvents != nil {
		ak.RaiseEvents(events)
	}
}

// place says where the window is, which only Linux needs to be told.
func (r *reader) place() {
	if ak.UnixSetBounds == nil || r.w.loop.secret {
		return
	}
	var x, y, w, h int32
	api.GetWindowPosition(r.w.ptr, &x, &y)
	api.GetWindowSize(r.w.ptr, &w, &h)
	if b := (akRect{float64(x), float64(y), float64(x + w), float64(y + h)}); b != r.bounds {
		r.bounds = b
		ak.UnixSetBounds(r.adapter, b, b)
	}
}

// readers tells the screen readers about all windows after the frames. Popups belong to the window around them.
func (l *loop) readers() {
	top := func(w *window) *window {
		for w.options.Popup && w.parent != nil {
			w = w.parent
		}
		return w
	}
	var keyboard *window
	if f := api.GetKeyboardFocus(); f != 0 {
		if w := l.byID(api.GetWindowID(f)); w != nil {
			keyboard = top(w)
		}
	}
	for _, w := range l.windows {
		if w.described {
			w.described = false
			top(w).changed = true
		}
	}
	for _, w := range l.windows {
		if w.reader != nil && (w.changed || w.reader.focused != (w == keyboard)) {
			w.changed = false
			w.reader.update(w == keyboard)
		}
	}
}
