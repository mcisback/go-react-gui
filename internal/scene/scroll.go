package scene

import (
	"slices"

	"github.com/mcisback/go-react-gui/geom"
)

// Scroller holds the position of a box that scrolls. The first child of the box is the
// content and the second one the thumb. The scene moves both after the layout, so
// scrolling neither evaluates components nor lays anything out again.
type Scroller struct {
	node          *Node
	y             float64
	view, content float64 // heights
	thumb         float64
}

const minThumb = 28

// Y returns the distance from the top of the content.
func (s *Scroller) Y() float64 { return s.y }

// Max returns the largest distance.
func (s *Scroller) Max() float64 { return max(0, s.content-s.view) }

// View returns the height of the visible part.
func (s *Scroller) View() float64 { return s.view }

// PerThumb returns how far the content moves while the thumb moves by one unit.
func (s *Scroller) PerThumb() float64 {
	if free := s.view - s.thumb; free > 0 {
		return s.Max() / free
	}
	return 0
}

// SetY scrolls and reports whether that changed anything.
func (s *Scroller) SetY(y float64) bool {
	y = max(0, min(y, s.Max()))
	if y == s.y || s.node == nil {
		return false
	}
	s.y = y
	s.place()
	if sc := s.node.Scene(); sc != nil {
		sc.paintDirty, sc.hoverStale = true, true
	}
	return true
}

func (s *Scroller) place() {
	n := s.node
	if n == nil || len(n.children) != 2 {
		return
	}
	l := &n.Layout
	content, thumb := &n.children[0].Layout.Rect, &n.children[1].Layout.Rect
	top := l.Style.Border + l.Style.Padding.Top
	s.view = l.Rect.H - 2*l.Style.Border
	s.content = content.H + l.Style.Padding.Vertical()
	s.y = max(0, min(s.y, s.Max()))
	content.Y = top - s.y

	s.thumb = 0
	if s.Max() > 0.5 {
		s.thumb = min(s.view, max(minThumb, s.view*s.view/s.content))
	}
	*thumb = geom.Rect{X: l.Rect.W - l.Style.Border - thumb.W - 2, Y: l.Style.Border, W: thumb.W, H: s.thumb}
	if k := s.PerThumb(); k > 0 {
		thumb.Y += s.y / k
	}
}

// placeScrolled moves the content of all scrolling boxes to its place after the layout.
func (s *Scene) placeScrolled() {
	for _, n := range s.host.scrollers {
		if n.Scene() == s {
			n.box.Scroller.place()
		}
	}
}

// reveal scrolls so that a node becomes visible.
func (s *Scene) reveal(n *Node) {
	const margin = 8
	top, height := 0.0, n.Layout.Rect.H
	for c := n; c.parent != nil; c = c.parent {
		top += c.Layout.Rect.Y
		b := c.parent.box
		if b == nil || b.Scroller == nil || b.Scroller.node != c.parent {
			continue
		}
		sc, before := b.Scroller, b.Scroller.y
		if top < margin || height > sc.view {
			sc.SetY(sc.y + top - margin)
		} else if over := top + height + margin - sc.view; over > 0 {
			sc.SetY(sc.y + over)
		}
		top -= sc.y - before
	}
}

func (h *Host) bindBox(n *Node) {
	if s := n.box.Scroller; s != nil && s.node != n {
		s.node = n
		if !slices.Contains(h.scrollers, n) {
			h.scrollers = append(h.scrollers, n)
		}
	}
	if f := n.box.Handle; f != nil {
		f.node, f.host = n, h
	}
}
