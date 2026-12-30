package scene

import (
	"math"

	"github.com/mcisback/go-react-gui/backend"
	"github.com/mcisback/go-react-gui/geom"
	"github.com/mcisback/go-react-gui/internal/text"
)

// Edit makes a text editable: it stays on one line, scrolls sideways inside the box around
// it, and shows a caret and a selection. The zero Edit is for ordinary text.
type Edit struct {
	Editor   *Editor
	From, To int // selected characters
	At       int // the caret is before this character
	Active   bool
	Caret    bool // visible, for blinking
}

// Editor connects the owner of an editable text with what is on screen.
type Editor struct {
	node   *Node
	text   *text.Engine
	scroll float64
}

// advance returns the distance from the start of the text to a character.
func (n *Node) advance(e *text.Engine, i int) float64 {
	runes := []rune(n.text.Text)
	return n.layoutLine(e, string(runes[:max(0, min(i, len(runes)))])).W
}

// IndexAtPointer returns the gap between two characters that is closest to the pointer.
func (e *Editor) IndexAtPointer() int {
	n := e.node
	if n == nil {
		return 0
	}
	s := n.Scene()
	if s == nil {
		return 0
	}
	x := s.positionIn(n).X + e.scroll
	lo, hi := 0, len([]rune(n.text.Text))
	for lo < hi {
		mid := (lo + hi) / 2
		if (n.advance(e.text, mid)+n.advance(e.text, mid+1))/2 < x {
			lo = mid + 1
		} else {
			hi = mid
		}
	}
	return lo
}

// edit paints the selection and returns the place of the text and of the caret.
func (p *painter) edit(n *Node, r geom.Rect, in *inherited) (geom.Rect, geom.Rect) {
	e := &n.text.Edit
	const caretWidth = 1.5
	at := n.advance(p.host.text, e.At)
	if n.parent != nil {
		avail := contentRect(&n.parent.Layout.Style, n.parent.Layout.Rect).W - caretWidth
		sc := e.Editor.scroll
		sc = max(at-avail, min(sc, at))
		e.Editor.scroll = max(0, min(sc, n.layoutLine(p.host.text, n.text.Text).W-avail))
		if !e.Active {
			e.Editor.scroll = 0
		}
	}
	r.X -= e.Editor.scroll
	if e.Active && e.From != e.To {
		from, to := n.advance(p.host.text, e.From), n.advance(p.host.text, e.To)
		color, _, ok := n.ctx.Theme.Token("ring")
		if !ok || !color.IsSet() {
			color = in.color
		}
		color.A = 90
		p.canvas.add(backend.Command{
			Kind: backend.KindFill, Rect: geom.Rect{X: r.X + from, Y: r.Y, W: to - from, H: r.H}, Radius: 2, Color: color.Fade(in.opacity),
		})
	}
	caret := geom.Rect{}
	if e.Active && e.Caret {
		caret = geom.Rect{X: r.X + at, Y: r.Y + 1, W: caretWidth, H: r.H - 2}
	}
	return r, caret
}

func (n *Node) layoutLine(e *text.Engine, s string) *text.Layout {
	f, lh := n.font()
	return e.Layout(s, f, lh, math.Inf(1))
}

func (h *Host) bindText(n *Node) {
	if e := n.text.Edit.Editor; e != nil {
		e.node, e.text = n, h.text
	}
}
