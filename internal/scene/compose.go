package scene

import (
	"math"

	"github.com/mcisback/go-react-gui/backend"
	"github.com/mcisback/go-react-gui/geom"
	"github.com/mcisback/go-react-gui/internal/text"
)

// ComposeEvent describes text that an input method is still working on.
type ComposeEvent struct {
	propagation
	// Text is everything composed so far. It replaces the Text of the event before, and is empty at the end.
	Text string
	// From and To are the characters of Text that the user is choosing. The caret is at To.
	From, To int
}

func (e *ComposeEvent) locate(*Scene, *Node) {}

// composition is the text that an input method is still working on.
type composition struct {
	text        string
	node        *Node // had the focus
	unhandled   bool  // nobody shows it, so the scene does
	interrupted bool  // the input method has to be told that it ended
}

// Composing reports whether an input method is at work. Keys belong to it then.
func (s *Scene) Composing() bool {
	c := &s.composition
	return c.text != "" && c.node == s.focus.node && enabled(c.node)
}

// Compose handles a change of the text that an input method is working on.
func (s *Scene) Compose(t string, from, to int) {
	c := &s.composition
	n := s.focus.node
	if n == nil || t == "" && c.text == "" {
		return
	}
	length := len([]rune(t))
	to = max(0, min(to, length))
	from = max(0, min(from, to))
	c.text, c.node = t, n
	shown := false
	bubble(s, s.focusPath(), &ComposeEvent{Text: t, From: from, To: to}, "OnCompose", func(b *BoxProps) func(*ComposeEvent) {
		shown = shown || b.OnCompose != nil
		return b.OnCompose
	})
	c.unhandled = !shown && n.box.OnText != nil
	n.repaint()
}

// FinishComposing enters what was composed so far, since the user goes on with something else. Otherwise it would be lost: in
// Korean, for example, the last syllable is always unfinished. It returns the text.
func (s *Scene) FinishComposing() string {
	c := &s.composition
	t := c.text
	if t == "" {
		return ""
	}
	same := c.node == s.focus.node
	if same {
		s.Compose("", 0, 0)
		s.Text(t)
	}
	c.text, c.node, c.unhandled, c.interrupted = "", nil, false, true
	return t
}

// Interrupted reports once that a composition was ended by something else than the input method.
func (s *Scene) Interrupted() bool {
	i := s.composition.interrupted
	s.composition.interrupted = false
	return i
}

// caretBounds returns the place of the caret of an editable text in a box.
func (s *Scene) caretBounds(n *Node) (r geom.Rect, ok bool) {
	if n.text != nil {
		if !n.text.Edit.Active || n.text.Edit.Editor == nil {
			return r, false
		}
		e := &n.text.Edit
		l, runes := n.editLayout(s.host.text)
		k := lineOf(l, e.At)
		b := n.Bounds()
		c := contentRect(&n.Layout.Style, b)
		return geom.Rect{
			X: c.X - e.Editor.scroll + n.xOf(s.host.text, runes, l.Lines[k].From, e.At), Y: c.Y + float64(k)*l.LineHeight, W: caretWidth, H: l.LineHeight,
		}, true
	}
	for _, c := range n.children {
		if r, ok := s.caretBounds(c); ok {
			return r, true
		}
	}
	return r, false
}

// underline paints a line below the characters of an editable text that are still being composed.
func (p *painter) underline(n *Node, l *text.Layout, r geom.Rect, color backend.Color) {
	e := &n.text.Edit
	if !e.Active || e.MarkFrom >= e.MarkTo {
		return
	}
	runes := []rune(n.text.Text)
	for i, line := range l.Lines {
		from, to := max(e.MarkFrom, line.From), min(e.MarkTo, lineEnd(l, i, len(runes)))
		if from >= to {
			continue
		}
		x := n.xOf(p.host.text, runes, line.From, from)
		y := r.Y + float64(i)*l.LineHeight + l.Baseline + max(1, l.Descent/2)
		p.canvas.add(backend.Command{Kind: backend.KindFill, Color: color, Rect: geom.Rect{X: r.X + x, Y: y, W: n.xOf(p.host.text, runes, line.From, to) - x, H: 1}})
	}
}

// composed paints what is being composed below the focused box, if the box accepts text, but does not show this itself.
func (p *painter) composed(s *Scene, x, y float64, clip geom.Rect) {
	c := &s.composition
	n := s.focus.node
	if !c.unhandled || c.text == "" || n == nil || n != c.node || n.shown == nil {
		return
	}
	f := text.Font{Family: n.shown.Text.Family, Size: n.shown.Text.Size}
	l := p.host.text.Layout(c.text, f, 0, math.Inf(1), 1)
	b := n.Bounds()
	const space = 4
	r := geom.Rect{X: x + b.X, Y: y + b.Y + b.H, W: l.W + 2*space, H: l.H + 2*space}
	r.X, r.Y = max(0, min(r.X, x+s.w-r.W)), max(0, min(r.Y, y+s.h-r.H))
	p.canvas.add(backend.Command{Kind: backend.KindClip, Rect: clip})
	p.canvas.add(backend.Command{Kind: backend.KindFill, Rect: r, Radius: 3, Color: backend.Color{R: 250, G: 250, B: 250, A: 255}})
	p.canvas.add(backend.Command{Kind: backend.KindStroke, Rect: r, Radius: 3, Width: 1, Color: backend.Color{R: 120, G: 120, B: 120, A: 255}})
	black := backend.Color{A: 255}
	line := geom.Rect{X: r.X + space, Y: r.Y + space, W: l.W, H: l.H}
	p.canvas.text(line, line.Y+l.Baseline, l.Lines[0], f.Size, black)
	p.canvas.add(backend.Command{Kind: backend.KindFill, Rect: geom.Rect{X: line.X, Y: line.Y + l.Baseline + 2, W: l.W, H: 1}, Color: black})
}
