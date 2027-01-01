//go:build goreactgui_inspector

package scene

import (
	"cmp"
	"math"
	"reflect"
	"runtime"
	"slices"
	"strconv"
	"strings"

	"github.com/mcisback/go-react-gui/backend"
	"github.com/mcisback/go-react-gui/geom"
	"github.com/mcisback/go-react-gui/internal/layout"
	"github.com/mcisback/go-react-gui/internal/text"
	"github.com/mcisback/go-react-gui/internal/trace"
	"github.com/mcisback/go-react-gui/style"
)

// This file gives the inspector access to elements, and draws what it shows in the window of the application. See
// package inspector.

// edits are what the inspector changes for single elements while the application runs.
type edits struct{ nodes map[*Node][]style.EditedDecl }

func (e *edits) apply(n *Node, look, plain, parent *style.Computed) *style.Computed {
	if list := e.nodes[n]; list != nil {
		return look.With(list, plain, parent)
	}
	return look
}

func (e *edits) forget(n *Node) { delete(e.nodes, n) }

// Theme returns the theme of the element.
func (n *Node) Theme() *style.Theme {
	if n.ctx == nil {
		return nil
	}
	return n.ctx.Theme
}

// Element returns what stylesheets know about the element.
func (n *Node) Element() *style.Element { return &n.el }

// Edits returns what the inspector has changed for this element.
func (n *Node) Edits() []style.EditedDecl {
	if s := n.Scene(); s != nil {
		return slices.Clone(s.host.edits.nodes[n])
	}
	return nil
}

// Edit changes declarations for this element only. They win over everything else. nil ends that.
func (n *Node) Edit(list []style.EditedDecl) {
	s := n.Scene()
	if s == nil {
		return
	}
	if len(list) == 0 {
		delete(s.host.edits.nodes, n)
	} else {
		if s.host.edits.nodes == nil {
			s.host.edits.nodes = map[*Node][]style.EditedDecl{}
		}
		s.host.edits.nodes[n] = list
	}
	n.restyle()
	s.paintDirty = true
}

// Inspected describes an element for the inspector.
type Inspected struct {
	Kind    string // box, text, image, window or popup
	Name    string
	Part    string
	ID      string
	Classes []string
	States  []string
	Text    string // of a text, or the caption of a control

	Rect                    geom.Rect // in the window or popup, without transformations
	Margin, Border, Padding geom.Edges
	Hidden, Focusable       bool

	Computed []Property
	Rules    []style.MatchedRule
	Own      []style.MatchedDecl // what the code says, which has priority over stylesheets, and what the inspector adds
	Tokens   []style.TokenInfo
	Handlers []Handler
}

// Property is a property with its value as in a stylesheet.
type Property struct {
	Name, Value string
	Color       backend.Color // if it is one
}

// Handler is a function that reacts to something.
type Handler struct {
	Event, Name string
	At          string // the line, for functions of the application
}

// FunctionText returns the name of a function and where it is.
func FunctionText(fn any) string {
	h := handlerOf("", fn)
	return strings.TrimSpace(h.Name + "  " + h.At)
}

func handlerOf(event string, fn any) Handler {
	h := Handler{Event: event}
	if h.Name, h.At = trace.Function(fn); h.Name == "" {
		if f := runtime.FuncForPC(reflect.ValueOf(fn).Pointer()); f != nil {
			h.Name = trace.Short(f.Name()) + " (framework)"
		}
	}
	return h
}

// Original returns the function of the application behind one of the framework. It is set by package ui.
var Original func(fn any) any

// Selector returns the element as it would be written in a stylesheet.
func (n *Node) Selector() string {
	d := n.el.Name
	if n.portal != nil {
		d = [...]string{"window", "popup"}[n.portal.Mode]
	}
	if n.el.Part != "" {
		d = "::part(" + n.el.Part + ")"
	}
	if n.el.ID != "" {
		d += "#" + n.el.ID
	}
	for _, c := range n.el.Classes {
		d += "." + c
	}
	return d
}

// Title returns what is needed for a row in a list of all elements.
func (n *Node) Title() Inspected {
	d := Inspected{Kind: "box", Name: n.el.Name, Part: n.el.Part, ID: n.el.ID, Classes: n.el.Classes, Hidden: !n.displayed()}
	switch {
	case n.text != nil:
		d.Kind, d.Text = "text", n.text.Text
	case n.image != nil:
		d.Kind = "image"
	case n.portal != nil:
		d.Kind, d.Hidden = [...]string{"window", "popup"}[n.portal.Mode], false
		d.Name, d.Text, d.ID, d.Classes = d.Kind, n.portal.Title, n.portal.ID, n.portal.Classes
	}
	if p := n.parent; d.Text != "" && secret(n) && p != nil {
		d.Text = trace.HiddenValue
	}
	return d
}

// Transparent reports whether the box only groups others for the components.
func (n *Node) Transparent() bool { return n.transparent() }

// Parent returns the element around this one, also if that is in another window.
func (n *Node) Parent() *Node { return n.parent }

// InControl returns the input, checkbox or similar control that the node is a part of, or nil. These consist of several
// elements that only matter to the framework.
func (n *Node) InControl() *Node {
	part := n.el.Part != ""
	for p := n.parent; p != nil; p = p.parent {
		if editable(p) {
			return p
		}
		switch p.el.Name {
		case "checkbox", "radio", "switch", "slider", "progress", "rating", "ring", "spinner":
			if part { // the label is not
				return p
			}
		}
		part = part || p.el.Part != ""
	}
	return nil
}

// Control returns what people mean when they point at a node: the button around a caption, the field around its text, or
// the node itself.
func (n *Node) Control() *Node {
	if f := n.InControl(); f != nil && (n.box == nil || !n.box.Focusable) {
		return f
	}
	if n.text == nil || n.el.ID != "" || len(n.el.Classes) > 0 || n.el.Part != "" {
		return n
	}
	if p := n.parent; p != nil && p.box != nil && (p.box.Focusable || p.el.Composite) {
		return p
	}
	return n
}

// Inspect describes an element completely.
func (n *Node) Inspect() Inspected {
	d := n.Title()
	d.States = style.StateNames(n.el.State)
	d.Rect = n.Bounds()
	l := &n.Layout.Style
	b := l.Border
	d.Margin, d.Padding = l.Margin, l.Padding
	d.Border = geom.Edges{Top: b + l.Sides.Top, Right: b + l.Sides.Right, Bottom: b + l.Sides.Bottom, Left: b + l.Sides.Left}
	if n.portal != nil {
		return d
	}
	var own []Property
	if n.box != nil {
		d.Focusable = focusable(n)
		own = goStyle(&n.box.Layout, &n.box.Paint)
		d.Handlers = handlers(n.box)
		if n.text == nil && n.box.Focusable {
			d.Text = caption(n)
		}
	} else if n.image != nil {
		own = goStyle(&n.image.Layout, &Paint{})
	} else if n.text != nil {
		own = goText(n.text)
	}
	if n.shown != nil {
		d.Computed = computed(n.shown)
		if n.ctx != nil && n.ctx.Theme != nil {
			if s := n.Scene(); s != nil {
				d.Rules = n.ctx.Theme.Inspect(&n.el, s.window, n.shown)
				d.Tokens = n.ctx.Theme.Tokens(s.window, d.Rules)
			}
		}
		d.Own = n.declsInCode(own)
	}
	// What the code says wins over every rule.
	for i := range d.Rules {
		for j := range d.Rules[i].Decls {
			x := &d.Rules[i].Decls[j]
			x.Overridden = x.Overridden || slices.ContainsFunc(d.Own, func(p style.MatchedDecl) bool { return p.Name == x.Name && !p.Off })
		}
	}
	return d
}

// declsInCode merges what the code says with the changes of the inspector.
func (n *Node) declsInCode(code []Property) (out []style.MatchedDecl) {
	edits := n.Edits()
	for _, p := range code {
		x := style.MatchedDecl{Name: p.Name, Value: p.Value, Color: p.Color}
		for _, e := range edits {
			if !e.Added && e.Prop.String() == p.Name {
				x = n.shown.Describe(e)
				if e.Text() == p.Value {
					x.Before = ""
				}
			}
		}
		out = append(out, x)
	}
	for _, e := range edits {
		if e.Added {
			out = append(out, n.shown.Describe(e))
		}
	}
	return out
}

func num(v float64) string { return strconv.FormatFloat(math.Round(v*100)/100, 'f', -1, 64) }

func px(v float64) string {
	if v == 0 {
		return "0"
	}
	return num(v) + "px"
}

// Edges writes the lengths of four sides as short as in a stylesheet.
func Edges(e geom.Edges) string {
	switch {
	case e.Top == e.Bottom && e.Left == e.Right && e.Top == e.Left:
		return num(e.Top)
	case e.Top == e.Bottom && e.Left == e.Right:
		return num(e.Top) + " " + num(e.Left)
	}
	return num(e.Top) + " " + num(e.Right) + " " + num(e.Bottom) + " " + num(e.Left)
}

type list []Property

func (l *list) add(on bool, name, value string) {
	if on {
		*l = append(*l, Property{Name: name, Value: value})
	}
}

func (l *list) color(on bool, name string, c backend.Color) {
	if on {
		*l = append(*l, Property{name, style.ColorText(c), c})
	}
}

func (l *list) edges(name string, e geom.Edges) {
	l.add(e.Top != 0, name+"-top", px(e.Top))
	l.add(e.Right != 0, name+"-right", px(e.Right))
	l.add(e.Bottom != 0, name+"-bottom", px(e.Bottom))
	l.add(e.Left != 0, name+"-left", px(e.Left))
}

var (
	directions = [...]string{"column", "row", "stack"}
	justifies  = [...]string{"flex-start", "center", "flex-end", "space-between", "space-around", "space-evenly"}
	aligns     = [...]string{"auto", "stretch", "flex-start", "center", "flex-end"}
)

func (l *list) layout(s *layout.Style, all bool) {
	var none layout.Dimension
	l.add(all || s.Direction != 0, "flex-direction", directions[s.Direction])
	l.add(s.Justify != 0, "justify-content", justifies[s.Justify])
	l.add(s.Align != 0, "align-items", aligns[s.Align])
	l.add(s.AlignSelf != 0, "align-self", aligns[s.AlignSelf])
	l.add(s.Wrap, "flex-wrap", "wrap")
	l.add(s.Gap != 0, "gap", px(s.Gap))
	for _, d := range [...]struct {
		name string
		v    layout.Dimension
	}{
		{"width", s.Width}, {"height", s.Height}, {"min-width", s.MinWidth}, {"min-height", s.MinHeight}, {"max-width", s.MaxWidth}, {"max-height", s.MaxHeight},
		{"flex-basis", s.Basis}, {"top", s.Top}, {"right", s.Right}, {"bottom", s.Bottom}, {"left", s.Left},
	} {
		l.add(d.v != none, d.name, d.v.Text())
	}
	l.add(s.Grow != 0, "flex-grow", num(s.Grow))
	l.add(s.Shrink != 0, "flex-shrink", num(s.Shrink))
	l.add(s.Absolute, "position", "absolute")
	l.add(s.Aspect != 0, "aspect-ratio", num(s.Aspect))
	l.add(s.Columns != 0, "columns", strconv.Itoa(s.Columns))
	l.add(s.Span > 1, "span", strconv.Itoa(s.Span))
	l.edges("margin", s.Margin)
	l.edges("padding", s.Padding)
	l.add(s.Border != 0, "border-width", px(s.Border))
	l.add(s.Sides.Top != 0, "border-top-width", px(s.Sides.Top))
	l.add(s.Sides.Right != 0, "border-right-width", px(s.Sides.Right))
	l.add(s.Sides.Bottom != 0, "border-bottom-width", px(s.Sides.Bottom))
	l.add(s.Sides.Left != 0, "border-left-width", px(s.Sides.Left))
}

// goStyle lists what the properties of an element in Go set.
func goStyle(s *layout.Style, p *Paint) []Property {
	var l list
	l.layout(s, false)
	l.color(p.Background.IsSet(), "background-color", p.Background)
	if g := p.Gradient; g != (Gradient{}) {
		angle := 180.0
		if g.Horizontal {
			angle = 90
		}
		l.add(true, "background-image", gradientText(&backend.Gradient{Angle: angle, Stops: []backend.GradientStop{{Color: g.From}, {Color: g.To, At: 1}}}))
	}
	l.color(p.BorderColor.IsSet(), "border-color", p.BorderColor)
	l.color(p.TextColor.IsSet(), "color", p.TextColor)
	l.add(p.Radius != 0, "border-radius", px(p.Radius))
	l.add(p.Shadow != (Shadow{}), "box-shadow", px(p.Shadow.OffsetX)+" "+px(p.Shadow.OffsetY)+" "+px(p.Shadow.Blur)+" "+style.ColorText(p.Shadow.Color))
	l.add(p.Outline != (Outline{}), "outline-width", px(p.Outline.Width))
	l.color(p.Outline != (Outline{}), "outline-color", p.Outline.Color)
	l.add(p.Opacity != 0, "opacity", num(p.Opacity))
	return l
}

func goText(t *TextProps) []Property {
	var l list
	l.color(t.Color.IsSet(), "color", t.Color)
	l.add(t.Font.Family != "", "font-family", t.Font.Family)
	l.add(t.Font.Size != 0, "font-size", px(t.Font.Size))
	l.add(t.Font.Weight != 0, "font-weight", strconv.Itoa(int(t.Font.Weight)))
	l.add(t.Font.Italic, "font-style", "italic")
	l.add(t.Align != 0, "text-align", [...]string{"", "left", "left", "center", "right"}[t.Align])
	l.add(t.MaxLines != 0, "line-clamp", strconv.Itoa(t.MaxLines))
	return l
}

// computed lists what an element looks like in the end.
func computed(c *style.Computed) []Property {
	var l list
	l.add(c.Hidden, "display", "none")
	l.layout(&c.Layout, true)
	l.color(c.Background.A > 0, "background-color", c.Background)
	if g := c.Gradient; g != nil {
		l.add(true, "background-image", gradientText(g))
	}
	l.color(c.Layout.Border > 0 && c.BorderImage == nil, "border-color", c.BorderColor)
	if g := c.BorderImage; g != nil {
		l.add(true, "border-image", gradientText(g))
	}
	l.add(c.Radius != 0, "border-radius", px(c.Radius))
	for _, s := range c.Shadows {
		l.color(true, "box-shadow", s.Color)
		x := &l[len(l)-1]
		x.Value = px(s.X) + " " + px(s.Y) + " " + px(s.Blur) + " " + px(s.Spread) + " " + x.Value
	}
	if c.OutlineWidth > 0 {
		l.color(true, "outline", c.OutlineColor)
		x := &l[len(l)-1]
		x.Value = px(c.OutlineWidth) + " " + x.Value
	}
	l.color(true, "color", c.Text.Color)
	l.add(true, "font-family", cmp.Or(c.Text.Family, "system-ui"))
	l.add(true, "font-size", px(c.Text.Size))
	l.add(true, "font-weight", strconv.Itoa(int(cmp.Or(c.Text.Weight, 400))))
	l.add(c.Text.Italic, "font-style", "italic")
	l.add(c.Text.LineHeight != 0, "line-height", num(c.Text.LineHeight))
	l.add(c.LineClamp != 0, "line-clamp", strconv.Itoa(c.LineClamp))
	l.add(c.Opacity < 1, "opacity", num(c.Opacity))
	l.add(c.Blur != 0, "filter", "blur("+px(c.Blur)+")")
	if c.Backdrop != 0 || c.Refract != 0 {
		l.add(true, "backdrop-filter", strings.TrimSpace(map[bool]string{true: "blur(" + px(c.Backdrop) + ") "}[c.Backdrop != 0]+map[bool]string{true: "refract(" + px(c.Refract) + ")"}[c.Refract != 0]))
	}
	if t := c.Transform; t != (style.Transform{}) {
		l.add(true, "transform", "translate("+px(float64(t.X))+", "+px(float64(t.Y))+") rotate("+num(float64(t.Rotate))+"deg) scale("+num(1+float64(t.ScaleX))+", "+num(1+float64(t.ScaleY))+")")
	}
	l.add(c.Clip, "overflow", "hidden")
	l.add(c.Cursor != backend.CursorAuto, "cursor", style.CursorText(c.Cursor))
	return l
}

func gradientText(g *backend.Gradient) string {
	all := []string{num(g.Angle) + "deg"}
	for _, s := range g.Stops {
		all = append(all, style.ColorText(s.Color)+" "+num(s.At*100)+"%")
	}
	return "linear-gradient(" + strings.Join(all, ", ") + ")"
}

// handlers lists the functions of a box that react to something.
func handlers(b *BoxProps) (out []Handler) {
	v := reflect.ValueOf(b).Elem()
	for i := range v.NumField() {
		f, name := v.Field(i), v.Type().Field(i).Name
		if f.Kind() != reflect.Func || f.IsNil() || !strings.HasPrefix(name, "On") {
			continue
		}
		fn := f.Interface()
		if Original != nil {
			fn = Original(fn)
			if fn == nil {
				continue // only there for the keyboard
			}
		}
		out = append(out, handlerOf(name, fn))
	}
	return out
}

// InspectAt returns the innermost element at a position, also inside of disabled ones.
func (s *Scene) InspectAt(x, y float64) *Node {
	var found *Node
	var visit func(n *Node, x, y float64) bool
	visit = func(n *Node, x, y float64) bool {
		x, y = n.toLocal(x, y)
		inside := x >= 0 && y >= 0 && x < n.Layout.Rect.W && y < n.Layout.Rect.H
		if n.shown == nil || n.shown.Hidden || n.shown.Clip && !inside {
			return false
		}
		for _, c := range slices.Backward(n.children) {
			if visit(c, x, y) {
				return true
			}
		}
		if inside && !n.transparent() {
			found = n
			return true
		}
		return false
	}
	visit(s.Root, x, y)
	if found == nil {
		return nil
	}
	return found.Control()
}

// InspectScroll scrolls what is at a position, without moving the pointer there.
func (s *Scene) InspectScroll(x, y, dx, dy float64) { s.scroll(s.hit(x, y), dx, dy) }

// Moves changes whenever elements may have moved.
func (s *Scene) Moves() int { return s.moves + s.Restyled }

// Run is a part of a label in one color.
type Run struct {
	Text  string
	Color backend.Color
	Bold  bool
	Mark  bool // a small square in this color before the text, which is then gray
}

// Colors of the highlight, as in the developer tools of browsers: what belongs to the content is blue.
var (
	contentColor = backend.Color{R: 86, G: 156, B: 255, A: 110}
	paddingColor = backend.Color{R: 120, G: 200, B: 110, A: 120}
	borderColor  = backend.Color{R: 255, G: 212, B: 90, A: 150}
	marginColor  = backend.Color{R: 250, G: 160, B: 70, A: 120}
	edgeColor    = backend.Color{R: 30, G: 110, B: 255, A: 255}
	labelColor   = backend.Color{R: 28, G: 30, B: 38, A: 245}
	grayColor    = backend.Color{R: 190, G: 194, B: 206, A: 255}
)

// MarginColor and PaddingColor are used for labels, too.
var MarginColor, BorderColor, PaddingColor = marginColor.WithAlpha(1), borderColor.WithAlpha(1), paddingColor.WithAlpha(1)

// place returns where the painter draws a node, if the scene is at x, y.
func (n *Node) place(x, y float64) (r geom.Rect, m *backend.Matrix) {
	var chain []*Node
	for p := n; p != nil; p = p.parent {
		chain = append(chain, p)
	}
	for _, p := range slices.Backward(chain) {
		r = p.Layout.Rect
		r.X, r.Y = r.X+x, r.Y+y
		x, y = r.X, r.Y
		if p.shown != nil && p.shown.Transform != (style.Transform{}) {
			own := matrixOf(p.shown.Transform, r)
			if m != nil {
				own = m.Mul(own)
			}
			m = &own
		}
	}
	return r, m
}

// PaintHighlight draws colored areas above elements of the scene, which is at x, y, and a label next to them. Each line
// of the label consists of runs.
func (s *Scene) PaintHighlight(c *Canvas, nodes []*Node, label [][]Run, x, y float64, window geom.Rect) {
	c.add(backend.Command{Kind: backend.KindClip, Rect: window})
	var all geom.Rect
	for i, n := range nodes {
		r, m := n.place(x, y)
		if m != nil {
			c.add(backend.Command{Kind: backend.KindTransform, Matrix: m})
		}
		l := &n.Layout.Style
		shrink := func(r geom.Rect, e geom.Edges) geom.Rect {
			return geom.Rect{X: r.X + e.Left, Y: r.Y + e.Top, W: max(0, r.W-e.Horizontal()), H: max(0, r.H-e.Vertical())}
		}
		margin := geom.Rect{X: r.X - l.Margin.Left, Y: r.Y - l.Margin.Top, W: r.W + l.Margin.Horizontal(), H: r.H + l.Margin.Vertical()}
		inner := shrink(r.Inset(l.Border), l.Sides)
		content := shrink(inner, l.Padding)
		if len(nodes) > 1 { // a component with several elements
			content, inner, margin = r, r, r
		}
		c.between(margin, r, marginColor)
		c.between(r, inner, borderColor)
		c.between(inner, content, paddingColor)
		c.fill(content, contentColor)
		c.add(backend.Command{Kind: backend.KindStroke, Rect: r, Width: 1, Color: edgeColor})
		if m != nil {
			c.add(backend.Command{Kind: backend.KindTransform})
			margin = m.Bounds(margin)
		}
		if i == 0 {
			all = margin
		} else {
			all = union(all, margin)
		}
	}
	if len(nodes) > 0 && len(label) > 0 {
		s.label(c, label, all, window)
	}
}

func (c *Canvas) fill(r geom.Rect, color backend.Color) {
	if !r.Empty() {
		c.add(backend.Command{Kind: backend.KindFill, Rect: r, Color: color})
	}
}

// between fills what lies between two rectangles, one inside of the other.
func (c *Canvas) between(outer, inner geom.Rect, color backend.Color) {
	bottom, right := inner.Y+inner.H, inner.X+inner.W
	c.fill(geom.Rect{X: outer.X, Y: outer.Y, W: outer.W, H: inner.Y - outer.Y}, color)
	c.fill(geom.Rect{X: outer.X, Y: bottom, W: outer.W, H: outer.Y + outer.H - bottom}, color)
	c.fill(geom.Rect{X: outer.X, Y: inner.Y, W: inner.X - outer.X, H: inner.H}, color)
	c.fill(geom.Rect{X: right, Y: inner.Y, W: outer.X + outer.W - right, H: inner.H}, color)
}

// label draws lines of text below an area, or above it if there is more room, inside of the window.
func (s *Scene) label(c *Canvas, lines [][]Run, at, window geom.Rect) {
	const size, pad, mark = 12, 9, 12
	type part struct {
		*text.Layout
		Run
	}
	var rows [][]part
	w, h := 0.0, 0.0
	for _, line := range lines {
		var row []part
		x := 0.0
		for _, run := range line {
			f := text.Font{Size: size}
			if run.Bold {
				f.Weight = 700
			}
			l := s.host.text.Layout(run.Text, f, 1.5, math.Inf(1), 1)
			row = append(row, part{l, run})
			x += l.W
			if run.Mark {
				x += mark
			}
		}
		rows = append(rows, row)
		w, h = max(w, x), h+size*1.5
	}
	box := geom.Rect{W: math.Ceil(w) + 2*pad, H: math.Ceil(h) + 2*pad - 4}
	box.X, box.Y = at.X, at.Y+at.H+6
	if box.Y+box.H > window.Y+window.H {
		box.Y = at.Y - box.H - 6
	}
	box.X = math.Round(max(window.X+4, min(box.X, window.X+window.W-box.W-4)))
	box.Y = math.Round(max(window.Y+4, min(box.Y, window.Y+window.H-box.H-4)))
	c.add(backend.Command{Kind: backend.KindShadow, Rect: box, Radius: 7, Width: 10, Color: backend.Color{A: 70}})
	c.add(backend.Command{Kind: backend.KindFill, Rect: box, Radius: 7, Color: labelColor})
	y := box.Y + pad - 2
	for _, row := range rows {
		x := box.X + pad
		for _, p := range row {
			color := p.Color
			if p.Mark {
				c.add(backend.Command{Kind: backend.KindFill, Rect: geom.Rect{X: x, Y: y + 5, W: 8, H: 8}, Radius: 2, Color: p.Color})
				x, color = x+mark, grayColor
			}
			if color.A == 0 {
				color = grayColor
			}
			for _, line := range p.Lines {
				c.text(geom.Rect{X: x, Y: y, W: line.Width, H: p.LineHeight}, y+p.Baseline, line, size, color)
			}
			x += p.W
		}
		y += size * 1.5
	}
}
