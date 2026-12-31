package scene

import (
	"slices"

	"github.com/mcisback/go-react-gui/geom"
)

// Scroller holds the position of a box that scrolls. The first child of the box is the
// content, the second one the vertical thumb, and the third one, if there is one, the
// horizontal thumb. The scene moves them after the layout, so scrolling neither evaluates
// components nor lays anything out again.
type Scroller struct {
	// Changed is called after the position or the size of the visible area changed.
	Changed func()

	node      *Node
	x, y      axis
	followers []*Node // whose content moves sideways along with this one
	stuck     []*Node // that stay in place while the content moves sideways
	told      [4]float64
	wanted    *[2]float64 // heights to be shown after the next layout
}

// Reveal scrolls as little as necessary to show the content from one height to another. It
// waits for the next layout, so it also works for content that was just added.
func (s *Scroller) Reveal(from, to float64) {
	s.wanted = &[2]float64{from, to}
	if s.node != nil {
		if sc := s.node.Scene(); sc != nil {
			sc.scrollStale, sc.paintDirty = true, true
		}
	}
}

type axis struct {
	at            float64 // distance from the start of the content
	view, content float64
	thumb         float64
}

const minThumb = 28

func (a *axis) max() float64 { return max(0, a.content-a.view) }

func (a *axis) perThumb() float64 {
	if free := a.view - a.thumb; free > 0 {
		return a.max() / free
	}
	return 0
}

// measure sets the lengths and returns the place of the thumb.
func (a *axis) measure(view, content float64) (at, length float64) {
	a.view, a.content = view, content
	a.at = max(0, min(a.at, a.max()))
	a.thumb = 0
	if a.max() > 0.5 {
		a.thumb = min(a.view, max(minThumb, a.view*a.view/a.content))
	}
	if k := a.perThumb(); k > 0 {
		at = a.at / k
	}
	return at, a.thumb
}

// X and Y return the distance from the start of the content.
func (s *Scroller) X() float64 { return s.x.at }
func (s *Scroller) Y() float64 { return s.y.at }

// MaxX and MaxY return the largest distances.
func (s *Scroller) MaxX() float64 { return s.x.max() }
func (s *Scroller) MaxY() float64 { return s.y.max() }

// View returns the size of the visible part.
func (s *Scroller) View() (w, h float64) { return s.x.view, s.y.view }

// PerThumb returns how far the content moves while a thumb moves by one unit.
func (s *Scroller) PerThumb() (x, y float64) { return s.x.perThumb(), s.y.perThumb() }

// Set scrolls and reports whether that changed anything.
func (s *Scroller) Set(x, y float64) bool {
	x, y = max(0, min(x, s.x.max())), max(0, min(y, s.y.max()))
	if x == s.x.at && y == s.y.at || s.node == nil {
		return false
	}
	s.x.at, s.y.at = x, y
	s.place()
	if sc := s.node.Scene(); sc != nil {
		sc.paintDirty, sc.hoverStale = true, true
		sc.moves++
	}
	return true
}

func (s *Scroller) place() {
	n := s.node
	if n == nil || len(n.children) < 2 {
		return
	}
	l := &n.Layout
	b, pad := l.Style.Border, l.Style.Padding
	pad.Top, pad.Left = pad.Top+l.Style.Sides.Top, pad.Left+l.Style.Sides.Left
	pad.Bottom, pad.Right = pad.Bottom+l.Style.Sides.Bottom, pad.Right+l.Style.Sides.Right
	content := &n.children[0].Layout.Rect
	viewW, viewH := max(0, l.Rect.W-2*b), max(0, l.Rect.H-2*b)

	if w := s.wanted; w != nil {
		s.wanted = nil
		s.y.measure(viewH, content.H+pad.Vertical())
		if to := w[1] + pad.Vertical(); to > s.y.at+viewH {
			s.y.at = to - viewH
		}
		s.y.at = min(s.y.at, w[0])
	}
	thumb := &n.children[1].Layout.Rect
	at, length := s.y.measure(viewH, content.H+pad.Vertical())
	*thumb = geom.Rect{X: l.Rect.W - b - thumb.W - 2, Y: b + at, W: thumb.W, H: length}
	if len(n.children) > 2 {
		thumb := &n.children[2].Layout.Rect
		at, length := s.x.measure(viewW, content.W+pad.Horizontal())
		*thumb = geom.Rect{X: b + at, Y: l.Rect.H - b - thumb.H - 2, W: length, H: thumb.H}
	} else {
		s.x.view, s.x.content = viewW, viewW
	}
	content.X, content.Y = b+pad.Left-s.x.at, b+pad.Top-s.y.at
	for _, f := range s.followers {
		if len(f.children) > 0 {
			f.children[0].Layout.Rect.X = f.Layout.Style.Border + f.Layout.Style.Sides.Left + f.Layout.Style.Padding.Left - s.x.at
		}
	}
	for _, f := range s.stuck {
		f.Layout.Rect.X = s.x.at
	}
	if now := [4]float64{s.x.at, s.y.at, viewW, viewH}; now != s.told {
		s.told = now
		if s.Changed != nil {
			s.Changed()
		}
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
	s.revealRect(n, geom.Rect{W: n.Layout.Rect.W, H: n.Layout.Rect.H}, 8)
}

// revealRect scrolls so that a part of a node becomes visible.
func (s *Scene) revealRect(n *Node, r geom.Rect, margin float64) {
	// needed returns by how much to scroll.
	needed := func(at, length, view float64) float64 {
		if at < margin || length > view {
			return at - margin
		}
		return max(0, at+length+margin-view)
	}
	for c := n; c.parent != nil; c = c.parent {
		r.X, r.Y = r.X+c.Layout.Rect.X, r.Y+c.Layout.Rect.Y
		b := c.parent.box
		if b == nil || b.Scroller == nil || b.Scroller.node != c.parent {
			continue
		}
		sc := b.Scroller
		x, y := sc.x.at, sc.y.at
		dx := 0.0
		if sc.MaxX() > 0 {
			dx = needed(r.X, r.W, sc.x.view)
		}
		sc.Set(x+dx, y+needed(r.Y, r.H, sc.y.view))
		r.X, r.Y = r.X-(sc.x.at-x), r.Y-(sc.y.at-y)
	}
}

func (h *Host) bindBox(n *Node) {
	if s := n.box.Scroller; s != nil && s.node != n {
		s.node = n
		if !slices.Contains(h.scrollers, n) {
			h.scrollers = append(h.scrollers, n)
		}
	}
	if s := n.box.Follow; s != nil && !slices.Contains(s.followers, n) {
		s.followers = append(s.followers, n)
	}
	if s := n.box.Stick; s != nil && !slices.Contains(s.stuck, n) {
		s.stuck = append(s.stuck, n)
	}
	if f := n.box.Handle; f != nil {
		f.node, f.host = n, h
	}
}
