package ui

import (
	"math"

	"github.com/mcisback/go-react-gui/internal/scene"
)

// ScrollProps configures a ScrollView.
type ScrollProps struct {
	ID         string
	CSSClasses []string
	Gap        float64 // between the children
	Style      Style   // of the visible area
	// Horizontal also scrolls sideways. The content is then as wide as it needs to be.
	Horizontal bool
	// ContentWidth fixes the width of the content if Horizontal is set.
	ContentWidth float64
	// Handle controls the position; see UseScroll.
	Handle *ScrollHandle
}

// ScrollHandle controls the position of a ScrollView or VirtualList. Its methods must be
// called on the UI thread, in handlers and effects.
type ScrollHandle struct{ s scene.Scroller }

// UseScroll returns a handle for ScrollProps.Handle.
func UseScroll(ctx Context, id string) *ScrollHandle {
	return UseRef[*ScrollHandle](ctx, id, &ScrollHandle{}).Current
}

// Position returns how far the content was scrolled.
func (h *ScrollHandle) Position() (x, y float64) { return h.s.X(), h.s.Y() }

// Max returns how far the content can be scrolled.
func (h *ScrollHandle) Max() (x, y float64) { return h.s.MaxX(), h.s.MaxY() }

// View returns the size of the visible area.
func (h *ScrollHandle) View() (width, height float64) { return h.s.View() }

// ScrollTo scrolls to a position, or as far as possible. It reports whether anything moved.
func (h *ScrollHandle) ScrollTo(x, y float64) bool { return h.s.Set(x, y) }

// ContentAt converts a position in the window, such as WindowX and WindowY of an event, to one in
// the content, of which only a part is visible.
func (h *ScrollHandle) ContentAt(windowX, windowY float64) (x, y float64) {
	return h.s.Contents(windowX, windowY)
}

// Reveal scrolls as little as necessary to show the content from one height to another. That
// happens after the next update, so it also works for something that was just added.
func (h *ScrollHandle) Reveal(from, to float64) { h.s.Reveal(from, to) }

// ScrollView shows its children from top to bottom in an area that scrolls if they do not
// fit. Without a fixed height, it takes the free space of the Column around it. The mouse
// wheel, the thumb, and the keys Page Up, Page Down, Home and End move the content, and so
// does the focus when it reaches something that is not visible.
//
// Its name in stylesheets is "scroll"; its parts are content and thumb. All children are
// evaluated and laid out, visible or not. For long lists, use VirtualList.
func ScrollView(children ...Node) Node { return ScrollViewWithProps(ScrollProps{}, children...) }

// ScrollViewWithProps is a ScrollView with properties.
func ScrollViewWithProps(p ScrollProps, children ...Node) Node {
	return ComponentWithProps(scrollView, scrollProps{p, children})
}

type scrollProps struct {
	ScrollProps
	children []Node
}

func scrollView(ctx Context, p scrollProps) Node {
	own := UseScroll(ctx, "scroller")
	if p.Handle == nil {
		p.Handle = own
	}
	s := &p.Handle.s
	type dragging struct {
		on           bool
		at, from, by float64
	}
	drag := UseRef(ctx, "drag", dragging{})
	st := p.Style
	st.Clip = true
	st.scrollX = p.Horizontal
	if st.Height == (Dimension{}) && st.Basis == (Dimension{}) {
		st.Basis = Px(0)
	}
	thumb := func(horizontal bool) Node {
		position := func(e *PointerEvent) float64 {
			if horizontal {
				return e.WindowX
			}
			return e.WindowY
		}
		class := []string{"vertical"}
		if horizontal {
			class = []string{"horizontal"}
		}
		return box(&BoxProps{
			Part: "thumb", CSSClasses: class, Style: Style{AlignSelf: AlignStart},
			OnPointerDown: func(e *PointerEvent) {
				if e.Button != ButtonPrimary {
					return
				}
				kx, ky := s.PerThumb()
				if horizontal {
					drag.Current = dragging{true, position(e), s.X(), kx}
				} else {
					drag.Current = dragging{true, position(e), s.Y(), ky}
				}
			},
			OnPointerMove: func(e *PointerEvent) {
				if d := drag.Current; d.on {
					to := d.from + (position(e)-d.at)*d.by
					if horizontal {
						s.Set(to, s.Y())
					} else {
						s.Set(s.X(), to)
					}
				}
			},
			OnPointerUp: func(*PointerEvent) { drag.Current.on = false },
			OnClick:     func(e *PointerEvent) { e.StopPropagation() },
		}, false, nil)
	}
	content := Style{Gap: p.Gap}
	if p.Horizontal {
		content.MinWidth = Percent(100)
		if p.ContentWidth > 0 {
			content.Width = Px(p.ContentWidth)
		}
	}
	children := []Node{box(&BoxProps{Part: "content", Style: content, slot: true}, false, p.children), thumb(false)}
	if p.Horizontal {
		children = append(children, thumb(true))
	}
	return box(&BoxProps{
		Name: "scroll", ID: p.ID, CSSClasses: p.CSSClasses, Style: st, scroller: s,
		OnScroll: func(e *ScrollEvent) {
			// At the end, the scroll view around this one continues.
			if s.Set(s.X()+e.DX, s.Y()+e.DY) {
				e.StopPropagation()
			}
		},
		OnKeyDown: func(e *KeyEvent) {
			to := s.Y()
			_, view := s.View()
			switch e.Key {
			case KeyPageUp:
				to -= view * 0.9
			case KeyPageDown:
				to += view * 0.9
			case KeyHome:
				to = 0
			case KeyEnd:
				to = s.MaxY()
			default:
				return
			}
			if s.Set(s.X(), to) {
				e.StopPropagation()
			}
		},
	}, true, children)
}

// VirtualListProps configures a VirtualList.
type VirtualListProps struct {
	ID         string
	CSSClasses []string
	Style      Style

	Count     int     // of rows
	RowHeight float64 // of each row; 0 means 32
	// Row returns the content of a row, which gets the full width.
	Row func(index int) Node
	// Key returns what identifies the row, so that its state follows it. By default that
	// is the index.
	Key func(index int) any

	Horizontal   bool // see ScrollProps
	ContentWidth float64
	Handle       *ScrollHandle
}

// VirtualList shows any number of rows of equal height, but evaluates only those that are
// visible and a few more. It scrolls like a ScrollView and has the same name and parts in
// stylesheets.
//
// A row loses its state when it is scrolled out of sight. Keep in the application what
// must survive that.
func VirtualList(p VirtualListProps) Node { return ComponentWithProps(virtualList, p) }

const overscan = 4 // rows beyond the visible ones

func virtualList(ctx Context, p VirtualListProps) Node {
	own := UseScroll(ctx, "handle")
	if p.Handle == nil {
		p.Handle = own
	}
	set(&p.RowHeight, 32)
	visible := UseState(ctx, "visible", [2]int{0, 20})
	count, height := UseRef(ctx, "count", 0), UseRef(ctx, "height", 0.0)
	count.Current, height.Current = p.Count, p.RowHeight
	p.Handle.s.Changed = func() {
		_, y := p.Handle.Position()
		_, view := p.Handle.View()
		// In steps of several rows, so that most movements change nothing.
		first := int(y/height.Current) - overscan
		first -= ((first % overscan) + overscan) % overscan
		last := int(math.Ceil((y+view)/height.Current)) + overscan
		last += (overscan - last%overscan) % overscan
		visible.Set([2]int{max(0, first), last})
	}
	first := max(0, min(visible.Get()[0], p.Count-1))
	last := max(first, min(visible.Get()[1], p.Count))

	rows := make([]Node, 0, last-first+2)
	space := func(n int) Node {
		return Keyed("space", BoxWithProps(BoxProps{Style: Style{Height: Px(float64(n) * p.RowHeight)}}))
	}
	if first > 0 {
		rows = append(rows, space(first))
	}
	for i := first; i < last; i++ {
		key := any(i)
		if p.Key != nil {
			key = p.Key(i)
		}
		rows = append(rows, Keyed(key, BoxWithProps(BoxProps{Name: "listrow", row: i + 1, rows: p.Count, Style: Style{Height: Px(p.RowHeight), Clip: true}}, p.Row(i))))
	}
	if n := p.Count - last; n > 0 {
		rows = append(rows, BoxWithProps(BoxProps{Style: Style{Height: Px(float64(n) * p.RowHeight)}}))
	}
	return ScrollViewWithProps(ScrollProps{
		ID: p.ID, CSSClasses: p.CSSClasses, Style: p.Style, Horizontal: p.Horizontal, ContentWidth: p.ContentWidth, Handle: p.Handle,
	}, rows...)
}
