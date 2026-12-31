package scene

import (
	"strconv"
	"strings"

	"github.com/mcisback/go-react-gui/internal/trace"
	"github.com/mcisback/go-react-gui/style"
)

// describe names a node for people: button "Log in", or input "Email".
func describe(n *Node) string {
	if n == nil {
		return "nothing"
	}
	name := n.el.Name
	if n.el.Part != "" {
		name += "::" + n.el.Part
		for o := n.parent; o != nil; o = o.parent {
			if o.el.Composite {
				name = o.el.Name + "::" + n.el.Part
				break
			}
		}
	}
	if n.el.ID != "" {
		name += "#" + n.el.ID
	}
	if s := caption(n); s != "" && (n.text != nil || editable(n) || n.box != nil && (n.box.Focusable || n.box.OnClick != nil || n.box.Drag != nil)) {
		if r := []rune(s); len(r) > 40 {
			s = string(r[:39]) + "…"
		}
		return name + " " + strconv.Quote(s)
	}
	if n.el.ID == "" && len(n.el.Classes) > 0 {
		name += "." + strings.Join(n.el.Classes, ".")
	}
	return name
}

// editable reports whether a node is a field, whose text is a value instead of a caption.
func editable(n *Node) bool { return n.el.Name == "input" || n.el.Name == "textarea" }

// caption returns the text by which people know an element. For a field, that is its label.
func caption(n *Node) string {
	if !editable(n) {
		return firstText(n)
	}
	for o, i := n.parent, 0; o != nil && i < 5; o, i = o.parent, i+1 {
		if o.el.Name == "field" {
			if l := within(o, "label"); l != nil {
				return firstText(l)
			}
		}
	}
	if p := within(n, "placeholder"); p != nil {
		return p.text.Text
	}
	return ""
}

func firstText(n *Node) string {
	if n.text != nil {
		return n.text.Text
	}
	if editable(n) || n.shown != nil && n.shown.Hidden {
		return ""
	}
	for _, c := range n.children {
		if s := firstText(c); s != "" {
			return s
		}
	}
	return ""
}

// within returns a text or box that is a part of an element.
func within(n *Node, name string) *Node {
	for _, c := range n.children {
		if c.el.Part == name {
			return c
		}
		if found := within(c, name); found != nil {
			return found
		}
	}
	return nil
}

// states are listed in an outline.
var states = []struct {
	state style.State
	name  string
}{
	{style.Focus, "focused"}, {style.Disabled, "disabled"}, {style.Checked, "checked"}, {style.Selected, "selected"},
	{style.Indeterminate, "indeterminate"}, {style.Invalid, "invalid"}, {style.ReadOnly, "read-only"},
}

// Outline writes what is on screen as an indented list, for people and programs that cannot see it:
// controls and other named elements with their captions, values and states, and all texts.
func (s *Scene) Outline(b *strings.Builder, depth int) { outline(b, s.Root, depth) }

func outline(b *strings.Builder, n *Node, depth int) {
	if n.shown == nil || n.shown.Hidden {
		return
	}
	line := func(s string) {
		b.WriteString(strings.Repeat("  ", depth))
		b.WriteString(s)
		for _, x := range states {
			if n.el.State&x.state != 0 {
				b.WriteString(" (" + x.name + ")")
			}
		}
		b.WriteByte('\n')
	}
	switch {
	case n.text != nil:
		if n.text.Text != "" {
			line(strconv.Quote(n.text.Text))
		}
		return
	case n.image != nil:
		line("image")
		return
	case editable(n):
		s := describe(n)
		if v := within(n, "value"); v != nil && v.text != nil {
			s += " = " + strconv.Quote(v.text.Text)
		}
		line(s)
		return
	}
	// Boxes that only arrange others are left out.
	if n.el.Part == "" || n.el.State&(style.Selected|style.Checked) != 0 {
		switch n.el.Name {
		case "box", "row", "column", "wrap", "grid", "stack", "spacer", "divider", "listrow", "hover", "window", "scroll":
			if n.el.ID != "" || n.box != nil && n.box.OnClick != nil {
				line(describe(n))
				depth++
			}
		default:
			if n.box != nil && n.box.Focusable && single(n) {
				line(describe(n)) // its text is its caption
				return
			}
			name := n.el.Name
			if n.el.Part != "" {
				name = n.el.Part
			}
			if n.el.ID != "" {
				name += "#" + n.el.ID
			}
			line(name)
			depth++
		}
	}
	for _, c := range n.children {
		outline(b, c, depth)
	}
}

// single reports whether an element contains at most one text, and nothing to use.
func single(n *Node) bool {
	texts := 0
	var visit func(*Node) bool
	visit = func(n *Node) bool {
		if n.shown == nil || n.shown.Hidden {
			return true
		}
		if n.text != nil && n.text.Text != "" {
			texts++
		}
		for _, c := range n.children {
			if c.box != nil && c.box.Focusable || !visit(c) {
				return false
			}
		}
		return texts < 2
	}
	return visit(n)
}

// input reports what the user did with a node, as the cause of what follows until end is called. lazy leaves it out if nothing does.
func (s *Scene) input(name string, n *Node, value, note string, lazy bool) (end func()) {
	t := s.host.Trace
	if t == nil {
		return func() {}
	}
	r := trace.Record{Kind: trace.Input, Name: name, Value: value, Note: note}
	if n != nil {
		r.Target = describe(n)
		r.Path = s.host.where(n)
	}
	if lazy {
		return t.BeginLazy(r)
	}
	return t.Begin(r)
}

// clickTarget returns the element of a path that people would name: the innermost one that reacts to
// clicks, or the innermost at all. The note says why nothing will happen.
func clickTarget(path []*Node) (n *Node, note string) {
	for _, n := range path {
		if n.box != nil && n.box.Disabled {
			return n, "it is disabled"
		}
		if n.box != nil && (n.box.OnClick != nil || n.box.OnPointerDown != nil) {
			return n, ""
		}
	}
	if len(path) == 0 {
		return nil, "nothing is there"
	}
	return path[0], "nothing here reacts to clicks"
}

// secret reports whether what the user types while a node has the focus can be a password. The node may also be
// something inside of the field, such as the button that shows the password.
func secret(n *Node) bool {
	for ; n != nil; n = n.parent {
		if !editable(n) {
			continue
		}
		if n.box != nil && n.box.Secret || trace.Secret(caption(n)) || trace.Secret(n.el.ID) {
			return true
		}
	}
	return false
}
