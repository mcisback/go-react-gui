package scene

import (
	"math"

	"github.com/mcisback/go-react-gui/backend"
	"github.com/mcisback/go-react-gui/geom"
	"github.com/mcisback/go-react-gui/internal/text"
)

type textLayout = text.Layout
type layoutOf = func(string) *textLayout

// Edit makes a text editable: it shows a caret and a selection. Unless it has several
// lines, it stays on one line and scrolls sideways inside the box around it. The zero Edit
// is for ordinary text.
type Edit struct {
	Editor   *Editor
	Multi    bool // several lines, which wrap
	From, To int  // selected characters
	At       int  // the caret is before this character
	Active   bool
	Caret    bool // visible, for blinking
	// MarkFrom and MarkTo are the characters that an input method is still working on.
	MarkFrom, MarkTo int
}

// Editor connects the owner of an editable text with what is on screen.
type Editor struct {
	node   *Node
	host   *Host
	scroll float64
}

const caretWidth = 1.5

func (h *Host) bindText(n *Node) {
	if e := n.text.Edit.Editor; e != nil {
		e.node, e.host = n, h
	}
}

func (n *Node) layoutLine(e *text.Engine, s string) *text.Layout {
	f, lh := n.font()
	return e.Layout(s, f, lh, math.Inf(1), 0)
}

// editLayout returns the lines on screen, and the text as characters.
func (n *Node) editLayout(e *text.Engine) (*text.Layout, []rune) {
	return n.layoutText(e, contentRect(&n.Layout.Style, n.Layout.Rect).W), []rune(n.text.Text)
}

// lineOf returns the line that contains a position.
func lineOf(l *text.Layout, i int) int {
	for k := len(l.Lines) - 1; k > 0; k-- {
		if l.Lines[k].From <= i {
			return k
		}
	}
	return 0
}

// lineEnd returns the last position in a line.
func lineEnd(l *text.Layout, line, length int) int {
	if line+1 < len(l.Lines) {
		return l.Lines[line+1].From - 1
	}
	return length
}

// xOf returns the distance of a position from the start of its line.
func (n *Node) xOf(e *text.Engine, runes []rune, from, i int) float64 {
	i = max(from, min(i, len(runes)))
	return n.layoutLine(e, string(runes[from:i])).W
}

// closest returns the position in a line that is closest to x.
func (n *Node) closest(e *text.Engine, l *text.Layout, runes []rune, line int, x float64) int {
	from := l.Lines[line].From
	lo, hi := from, lineEnd(l, line, len(runes))
	for lo < hi {
		mid := (lo + hi) / 2
		if (n.xOf(e, runes, from, mid)+n.xOf(e, runes, from, mid+1))/2 < x {
			lo = mid + 1
		} else {
			hi = mid
		}
	}
	return text.Snap(runes, lo)
}

func (e *Editor) ready() bool { return e.node != nil && e.node.Scene() != nil }

// IndexAtPointer returns the gap between two characters that is closest to the pointer.
func (e *Editor) IndexAtPointer() int {
	if !e.ready() {
		return 0
	}
	n := e.node
	at := &n.Scene().pointer
	p := positionIn(n, at.x, at.y)
	l, runes := n.editLayout(e.host.text)
	line := 0
	if n.text.Edit.Multi && l.LineHeight > 0 {
		line = max(0, min(int(math.Floor(p.Y/l.LineHeight)), len(l.Lines)-1))
	}
	return n.closest(e.host.text, l, runes, line, p.X+e.scroll)
}

// X returns the horizontal place of a position, to keep it while moving through lines.
func (e *Editor) X(at int) float64 {
	if !e.ready() {
		return 0
	}
	l, runes := e.node.editLayout(e.host.text)
	return e.node.xOf(e.host.text, runes, l.Lines[lineOf(l, at)].From, at)
}

// Vertical returns the position some lines further down, closest to x. Beyond the first and
// last line, it is the start or end of the text.
func (e *Editor) Vertical(at, lines int, x float64) int {
	if !e.ready() {
		return at
	}
	l, runes := e.node.editLayout(e.host.text)
	switch to := lineOf(l, at) + lines; {
	case to < 0:
		return 0
	case to >= len(l.Lines):
		return len(runes)
	default:
		return e.node.closest(e.host.text, l, runes, to, x)
	}
}

// Line returns the first and last position of the line on screen that contains at.
func (e *Editor) Line(at int) (from, to int) {
	if !e.ready() {
		return at, at
	}
	l, runes := e.node.editLayout(e.host.text)
	k := lineOf(l, at)
	return l.Lines[k].From, lineEnd(l, k, len(runes))
}

// PageLines returns how many lines are visible at once.
func (e *Editor) PageLines() int {
	if !e.ready() {
		return 1
	}
	l, _ := e.node.editLayout(e.host.text)
	for p := e.node.parent; p != nil; p = p.parent {
		if p.box != nil && p.box.Scroller != nil && l.LineHeight > 0 {
			return max(1, int(p.box.Scroller.y.view/l.LineHeight)-1)
		}
	}
	return 1
}

// Reveal scrolls to the caret after the next update.
func (e *Editor) Reveal() {
	if e.node != nil {
		e.host.follow = e.node
		e.node.repaint()
	}
}

// revealCaret carries out Editor.Reveal.
func (s *Scene) revealCaret() {
	n := s.host.follow
	if n == nil || n.Scene() != s {
		return
	}
	s.host.follow = nil
	if !n.text.Edit.Multi {
		return // done while painting
	}
	l, runes := n.editLayout(s.host.text)
	at := n.text.Edit.At
	k := lineOf(l, at)
	s.revealRect(n, geom.Rect{
		X: n.xOf(s.host.text, runes, l.Lines[k].From, at), Y: float64(k) * l.LineHeight, W: caretWidth, H: l.LineHeight,
	}, 2)
}

// edit paints the selection and returns the place of the text and of the caret.
func (p *painter) edit(n *Node, l *text.Layout, r geom.Rect, in *inherited) (geom.Rect, geom.Rect) {
	e, engine := &n.text.Edit, p.host.text
	runes := []rune(n.text.Text)
	k := lineOf(l, e.At)
	at := n.xOf(engine, runes, l.Lines[k].From, e.At)
	if n.parent != nil && !e.Multi {
		avail := contentRect(&n.parent.Layout.Style, n.parent.Layout.Rect).W - caretWidth
		sc := e.Editor.scroll
		sc = max(at-avail, min(sc, at))
		e.Editor.scroll = max(0, min(sc, l.W-avail))
		if !e.Active {
			e.Editor.scroll = 0
		}
	}
	r.X -= e.Editor.scroll
	if e.Active && e.From != e.To {
		color, _, ok := n.ctx.Theme.Token("ring")
		if !ok || !color.IsSet() {
			color = in.color
		}
		color.A = 90
		for i, line := range l.Lines {
			end := lineEnd(l, i, len(runes))
			from, to := max(e.From, line.From), min(e.To, end)
			area := geom.Rect{X: r.X, Y: r.Y + float64(i)*l.LineHeight, H: l.LineHeight}
			if from > to || !visible(geom.Rect{X: r.X, Y: area.Y, W: max(1, r.W), H: area.H}, in) {
				continue
			}
			x := n.xOf(engine, runes, line.From, from)
			area.X += x
			area.W = n.xOf(engine, runes, line.From, to) - x
			if e.To > end {
				area.W += 4 // the line break is selected, too
			}
			if area.W > 0 {
				p.canvas.add(backend.Command{Kind: backend.KindFill, Rect: area, Radius: 2, Color: color.Fade(in.opacity)})
			}
		}
	}
	caret := geom.Rect{}
	if e.Active && e.Caret {
		caret = geom.Rect{X: r.X + at, Y: r.Y + float64(k)*l.LineHeight + 1, W: caretWidth, H: l.LineHeight - 2}
	}
	return r, caret
}
