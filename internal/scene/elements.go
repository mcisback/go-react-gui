package scene

import (
	"github.com/mcisback/go-react-gui/backend"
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
var partRoles = map[string]string{"handle": "splitter", "item": "menu", "header": "button", "list": "group"}

// containers are only called by a Label. The name of others is their first text, too.
var containers = map[string]bool{
	"group": true, "tabs": true, "menu bar": true, "dialog": true, "message": true, "list": true, "tree": true, "table": true, "calendar": true, "navigation": true, "image": true,
}

// Elements describes what is on screen as data. Outline is the same for people.
func (s *Scene) Elements() []backend.Element { return elements(s.Root, nil) }

func elements(n *Node, out []backend.Element) []backend.Element {
	if n.shown == nil || n.shown.Hidden {
		return out
	}
	e := backend.Element{Rect: n.Bounds()}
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
		return append(out, e)
	case n.image != nil:
		e.Role = "image"
		return append(out, e)
	case n.box == nil:
		return out
	}
	if n.el.Part == "" {
		e.Role = roles[n.el.Name]
	} else if n.box.Focusable {
		e.Role = partRoles[n.el.Part]
	}
	switch {
	case e.Role == "" && n.box.Focusable:
		e.Role = "control"
	case e.Role == "" && n.box.Label != "":
		e.Role = "group"
	}
	var inside []backend.Element
	for _, c := range n.children {
		inside = elements(c, inside)
	}
	if e.Role == "" {
		return append(out, inside...)
	}
	e.Value = n.box.Value
	if e.Name = n.box.Label; e.Name == "" && !containers[e.Role] {
		e.Name = caption(n)
	}
	if editable(n) {
		if v := within(n, "value"); v != nil && v.text != nil {
			e.Value = v.text.Text // dots for a password
		}
		for _, c := range inside { // such as a button to clear it; its texts are known already
			if c.Role != "text" {
				e.Inside = append(e.Inside, c)
			}
		}
		return append(out, e)
	}
	if n.box.Focusable && !containers[e.Role] && single(n) {
		return append(out, e) // its text is its name
	}
	e.Inside = inside
	return append(out, e)
}
