package scene

import (
	"slices"
	"strings"

	"github.com/mcisback/go-react-gui/backend"
	"github.com/mcisback/go-react-gui/geom"
	"github.com/mcisback/go-react-gui/style"
)

// roles are what elements are for people who cannot see them, by their names in stylesheets. What only arranges others has none.
var roles = map[string]string{
	"button": "button", "input": "text field", "textarea": "text area", "checkbox": "checkbox", "switch": "switch", "radio": "radio button",
	"slider": "slider", "progress": "progress", "ring": "progress", "spinner": "progress", "rating": "slider", "select": "select",
	"tabs": "tabs", "tab": "tab", "menubar": "menu bar", "menuitem": "menu item", "option": "option", "segment": "radio button", "segmented": "group",
	"radiogroup": "group", "checkboxgroup": "group", "groupbox": "group", "dialog": "dialog", "drawer": "dialog", "toast": "message",
	"list": "list", "tree": "tree", "datagrid": "table", "calendar": "calendar", "navlist": "navigation", "navitem": "link", "breadcrumb": "navigation",
	"chart": "image", "pie": "image", "heatmap": "image", "filedrop": "button", "pininput": "text field", "swatches": "group", "chip": "button",
}

// partRoles are the same for parts that can have the focus.
var partRoles = map[string]string{"handle": "splitter", "item": "menu item", "header": "button", "list": "group"}

// rowRoles are the same for parts of lists, which have the focus as a whole.
var rowRoles = map[string]string{"row": "row", "cell": "cell", "tip": "note"}

// containers are only called by a Label. The name of others is their first text, too.
var containers = map[string]bool{
	"group": true, "tabs": true, "menu bar": true, "dialog": true, "message": true, "list": true, "tree": true, "table": true, "calendar": true, "navigation": true, "image": true,
	"menu": true, "option list": true, "tooltip": true, "cell": true,
}

// Elements describes what is on screen as data, with places moved by dx and dy. Outline is the same for people.
func (s *Scene) Elements(dx, dy float64) []backend.Element { return s.elements(s.Root, dx, dy, nil) }

func (s *Scene) elements(n *Node, dx, dy float64, out []backend.Element) []backend.Element {
	if n.shown == nil || n.shown.Hidden {
		return out
	}
	if n.id == 0 {
		s.host.described++
		n.id = s.host.described
	}
	r := n.Bounds()
	e := backend.Element{ID: n.id, Rect: geom.Rect{X: r.X + dx, Y: r.Y + dy, W: r.W, H: r.H}, Actions: backend.ActionShow}
	for _, x := range states {
		if n.el.State&x.state != 0 {
			e.States = append(e.States, x.name)
		}
	}
	switch {
	case n.text != nil:
		if n.text.Text == "" {
			return out
		}
		e.Role, e.Name = "text", n.text.Text
		for i, class := range []string{"h1", "h2", "h3", "h4"} {
			if slices.Contains(n.el.Classes, class) {
				e.Role, e.Level = "heading", i+1
			}
		}
		return append(out, e)
	case n.image != nil:
		e.Role, e.Name = "image", n.image.Label
		return append(out, e)
	case n.box == nil:
		return out
	}
	e.Role = role(n)
	var inside []backend.Element
	for _, c := range n.children {
		inside = s.elements(c, dx, dy, inside)
	}
	if e.Role == "" {
		return append(out, inside...)
	}
	s.describeBox(n, &e)
	if editable(n) {
		for _, c := range inside { // such as a button to clear it; its texts are known already
			if c.Role != "text" {
				e.Inside = append(e.Inside, c)
			}
		}
		return append(out, e)
	}
	onlyTexts := !slices.ContainsFunc(inside, func(c backend.Element) bool { return c.Role != "text" })
	switch {
	case n.box.Focusable && !containers[e.Role] && single(n),
		onlyTexts && (e.Role == "row" || e.Role == "option" || e.Role == "menu item" || e.Role == "note" || e.Role == "cell" && e.Value != ""):
		return append(out, e) // its text is its name
	}
	e.Inside = inside
	return append(out, e)
}

// role returns what a box is, or nothing if it only arranges others.
func role(n *Node) string {
	r := ""
	switch {
	case n.el.Name == "popup" && slices.Contains(n.el.Classes, "options"):
		r = "option list"
	case n.el.Name == "popup" && slices.Contains(n.el.Classes, "menu"):
		r = "menu"
	case n.el.Name == "popup" && slices.Contains(n.el.Classes, "tooltip"):
		r = "tooltip"
	case n.el.Part == "" && editable(n) && n.box.Secret:
		r = "password field"
	case n.el.Part == "":
		r = roles[n.el.Name]
	case n.box.Focusable:
		r = partRoles[n.el.Part]
	default:
		r = rowRoles[n.el.Part]
	}
	switch {
	case r == "" && n.box.Focusable:
		return "control"
	case r == "" && n.box.Label != "":
		return "group"
	}
	return r
}

func (s *Scene) describeBox(n *Node, e *backend.Element) {
	b := n.box
	e.Value, e.Min, e.Max = b.Value, b.Min, b.Max
	switch e.Name = b.Label; {
	case e.Name != "" || containers[e.Role]:
	case e.Role == "row" || e.Role == "option" || e.Role == "note":
		e.Name = allText(n)
	case e.Role == "select":
		if v := within(n, "value"); v != nil {
			e.Value = firstText(v)
		}
		if e.Name = fieldLabel(n); e.Name == "" {
			e.Name = caption(n)
		}
	default:
		e.Name = caption(n)
	}
	switch e.Role {
	case "row", "cell":
		if slices.Contains(n.el.Classes, "current") {
			e.States = append(e.States, "current")
		}
		for _, class := range []string{"open", "closed"} { // a branch of a tree
			if slices.Contains(n.el.Classes, class) {
				e.States = append(e.States, class)
			}
		}
	case "option", "menu item":
		if n.el.State&style.Selected != 0 && !b.Focusable { // in a bar, it is the open one
			e.States = append(e.States, "current")
		}
	}
	if len(n.portals) > 0 && (e.Role == "select" || e.Role == "menu item") {
		e.States = append(e.States, "open")
	}
	if e.Role == "row" || e.Role == "option" {
		for o := n.parent; o != nil; o = o.parent {
			if o.el.Name == "listrow" {
				e.Row, e.Rows = o.box.Row, o.box.Rows
				break
			}
		}
	}
	if v := within(n, "value"); editable(n) && v != nil && v.text != nil {
		e.Value = v.text.Text // dots for a password
		if t := v.text.Edit; t.Active {
			e.Anchor, e.Caret = t.From, t.At
			if t.At == t.From {
				e.Anchor = t.To
			}
		}
	}
	if !enabled(n) {
		return
	}
	switch is := func(state string) bool { return slices.Contains(e.States, state) }; {
	case is("open"):
		e.Actions |= backend.ActionClose
	case is("closed") || e.Role == "select" || e.Role == "menu item" && b.Focusable:
		e.Actions |= backend.ActionOpen
	}
	if b.Focusable {
		e.Actions |= backend.ActionFocus
	}
	if !editable(n) && e.Role != "slider" && (b.OnClick != nil || b.OnPointerDown != nil) {
		e.Actions |= backend.ActionClick
	}
	if editable(n) && n.el.State&style.ReadOnly == 0 {
		e.Actions |= backend.ActionSetValue
	}
	if e.Role == "slider" {
		e.Actions |= backend.ActionMore | backend.ActionLess
	}
}

// allText returns the texts in a row, one after the other.
func allText(n *Node) string {
	var all []string
	var visit func(*Node)
	visit = func(n *Node) {
		switch {
		case n.shown == nil || n.shown.Hidden || editable(n):
		case n.text != nil && n.text.Text != "":
			all = append(all, n.text.Text)
		default:
			for _, c := range n.children {
				visit(c)
			}
		}
	}
	visit(n)
	return strings.Join(all, ", ")
}

// nodeOf returns the node of an Element, or nil.
func (s *Scene) nodeOf(id uint64) *Node {
	var find func(*Node) *Node
	find = func(n *Node) *Node {
		if n.id == id {
			return n
		}
		for _, c := range n.children {
			if found := find(c); found != nil {
				return found
			}
		}
		return nil
	}
	return find(s.Root)
}

// Has reports whether an Element is in this scene.
func (s *Scene) Has(id uint64) bool { return id != 0 && s.nodeOf(id) != nil }

// IsRow reports whether an Element is a row of a list or tree.
func (s *Scene) IsRow(id uint64) bool {
	n := s.nodeOf(id)
	return n != nil && role(n) == "row"
}

// Show scrolls until an Element is visible.
func (s *Scene) Show(id uint64) {
	if n := s.nodeOf(id); n != nil {
		s.reveal(n)
		s.Repaint()
	}
}

// Focus gives the keyboard to an Element, and reports whether that is possible.
func (s *Scene) Focus(id uint64) bool {
	n := s.nodeOf(id)
	if n == nil || !focusable(n) {
		return false
	}
	s.setFocus(n, true)
	s.reveal(n)
	return true
}

// Click does what a click with the mouse in the middle of an Element does, also if something covers it.
func (s *Scene) Click(id uint64) {
	n := s.nodeOf(id)
	if n == nil || !enabled(n) || !n.displayed() {
		return
	}
	s.reveal(n)
	var path []*Node
	for o := n; o != nil; o = o.parent {
		path = append(path, o)
	}
	p := &s.pointer
	x, y := p.x, p.y
	r := n.Bounds()
	p.x, p.y = r.X+r.W/2, r.Y+r.H/2
	defer func() { p.x, p.y = x, y }()
	defer s.input("click", n, "", "by a screen reader", false)()
	s.focusFromPointer(path)
	bubble(s, path, &PointerEvent{Clicks: 1}, "OnPointerDown", func(b *BoxProps) func(*PointerEvent) { return b.OnPointerDown })
	bubble(s, path, &PointerEvent{}, "OnPointerUp", func(b *BoxProps) func(*PointerEvent) { return b.OnPointerUp })
	bubble(s, path, &PointerEvent{}, "OnClick", func(b *BoxProps) func(*PointerEvent) { return b.OnClick })
}
