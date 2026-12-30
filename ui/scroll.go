package ui

import (
	"github.com/mcisback/go-react-gui/internal/scene"
)

// ScrollProps configures a ScrollView.
type ScrollProps struct {
	ID      string
	Classes []string
	Gap     float64 // between the children
	Style   Style   // of the visible area
}

// ScrollView shows its children from top to bottom in an area that scrolls if they do not
// fit. Without a fixed height, it takes the free space of the Column around it. The mouse
// wheel, the thumb, and the keys Page Up, Page Down, Home and End move the content, and so
// does the focus when it reaches something that is not visible.
//
// Its name in stylesheets is "scroll"; its parts are content and thumb. All children are
// evaluated and laid out, visible or not.
func ScrollView(p ScrollProps, children ...Node) Node {
	return ComponentWith(scrollView, scrollProps{p, children})
}

type scrollProps struct {
	ScrollProps
	children []Node
}

func scrollView(ctx Context, p scrollProps) Node {
	s := UseRef(ctx, "scroller", &scene.Scroller{}).Current
	drag := UseRef(ctx, "drag", struct {
		on       bool
		at, from float64
	}{})
	st := p.Style
	st.Clip = true
	if st.Height == (Dimension{}) && st.Basis == (Dimension{}) {
		st.Basis = Px(0)
	}
	return box(&BoxProps{
		Name: "scroll", ID: p.ID, Classes: p.Classes, Style: st, scroller: s,
		OnScroll: func(e *ScrollEvent) {
			// At the end, the scroll view around this one continues.
			if s.SetY(s.Y() + e.DY) {
				e.StopPropagation()
			}
		},
		OnKeyDown: func(e *KeyEvent) {
			to := s.Y()
			switch e.Key {
			case KeyPageUp:
				to -= s.View() * 0.9
			case KeyPageDown:
				to += s.View() * 0.9
			case KeyHome:
				to = 0
			case KeyEnd:
				to = s.Max()
			default:
				return
			}
			if s.SetY(to) {
				e.StopPropagation()
			}
		},
	}, true, []Node{
		box(&BoxProps{Part: "content", Style: Style{Gap: p.Gap}}, false, p.children),
		box(&BoxProps{
			Part: "thumb", Style: Style{AlignSelf: AlignStart},
			OnPointerDown: func(e *PointerEvent) {
				if e.Button == ButtonPrimary {
					drag.Current.on, drag.Current.at, drag.Current.from = true, e.WindowY, s.Y()
				}
			},
			OnPointerMove: func(e *PointerEvent) {
				if drag.Current.on {
					s.SetY(drag.Current.from + (e.WindowY-drag.Current.at)*s.PerThumb())
				}
			},
			OnPointerUp: func(*PointerEvent) { drag.Current.on = false },
			OnClick:     func(e *PointerEvent) { e.StopPropagation() },
		}, false, nil),
	})
}
