package ui

import (
	"math"

	"github.com/mcisback/go-react-gui/geom"
	"github.com/mcisback/go-react-gui/icons"
	"github.com/mcisback/go-react-gui/internal/scene"
	"github.com/mcisback/go-react-gui/internal/trace"
)

// Stack puts its children on top of each other, the last one in front. It is as large as
// the largest child. Align places the others horizontally and Justify vertically; by
// default they fill the stack. Its name in stylesheets is "stack".
func Stack(children ...Node) Node { return StackWithProps(StackProps{}, children...) }

// StackWithProps is a Stack with properties.
func StackWithProps(p StackProps, children ...Node) Node { return p.box("stack", children) }

// Wrap arranges its children from left to right and starts another line when there is no
// more room. Its name in stylesheets is "wrap".
func Wrap(children ...Node) Node { return WrapWithProps(StackProps{}, children...) }

// WrapWithProps is a Wrap with properties, such as the Gap between its children and lines.
func WrapWithProps(p StackProps, children ...Node) Node {
	p.Style.Direction, p.Style.Wrap = DirectionRow, true
	return p.box("wrap", children)
}

// GridProps configures GridWithProps.
type GridProps struct {
	ID         string
	CSSClasses []string
	// Columns is the number of columns, which are equally wide. With MinColumn instead,
	// there are as many as fit with at least that width.
	Columns   int
	MinColumn float64
	Gap       float64
	Style     Style
}

// Grid arranges its children in columns of equal width. A child covers several of them with
// Style.Span. Its name in stylesheets is "grid". How many columns there are is up to a stylesheet,
// or to GridWithProps; without either, there is one.
func Grid(children ...Node) Node { return GridWithProps(GridProps{}, children...) }

// GridWithProps is a Grid with properties:
//
//	ui.GridWithProps(ui.GridProps{MinColumn: 200, Gap: 12}, cards...)
func GridWithProps(p GridProps, children ...Node) Node {
	s := p.Style
	s.Columns, s.MinColumn = p.Columns, p.MinColumn
	if p.Columns == 0 && p.MinColumn == 0 {
		s.Columns = 1
	}
	if p.Gap != 0 {
		s.Gap = p.Gap
	}
	return box(&BoxProps{Name: "grid", ID: p.ID, CSSClasses: p.CSSClasses, Style: s}, false, children)
}

// Painter draws the content of a box; see BoxProps.Draw.
type Painter = scene.Painter

// TextOptions describe a text that a Painter draws.
type TextOptions = scene.TextOptions

// Path is a shape made of lines and curves, for a Painter.
type Path = scene.Path

// ParsePath reads a path in the notation of SVG, such as "M4 12h16M12 4v16".
func ParsePath(d string) (*Path, error) { return scene.ParsePath(d) }

// Point is a position.
type Point = geom.Point

// Rect is a rectangle given by its top-left corner and size.
type Rect = geom.Rect

// Canvas is a box that draws its content itself. draw is called whenever the window is
// painted, which can be often, so it should only draw and not compute much. Its name in
// stylesheets is "canvas".
func Canvas(p BoxProps, draw func(*Painter), children ...Node) Node {
	set(&p.Name, "canvas")
	p.Draw = draw
	return BoxWithProps(p, children...)
}

// IconProps configures an Icon.
type IconProps struct {
	ID         string
	CSSClasses []string
	Part       string
	Icon       *icons.Icon
	Size       float64 // 0 means 16
	Width      float64 // of the lines, on the grid of 24 units; 0 means that of the icon
	Color      Color   // by default that of the text
	Style      Style
}

// Icon shows an icon in the color of the text. Its name in stylesheets is "icon".
func Icon(p IconProps) Node {
	set(&p.Size, 16)
	st := p.Style
	set(&st.Width, Px(p.Size))
	set(&st.Height, Px(p.Size))
	set(&st.AlignSelf, AlignCenter)
	if p.Icon == nil {
		return BoxWithProps(BoxProps{Name: "icon", ID: p.ID, CSSClasses: p.CSSClasses, Part: p.Part, Style: st})
	}
	path, err := p.Icon.Path()
	if err != nil {
		return errorNode(err)
	}
	width := p.Width
	if width == 0 {
		width = p.Icon.Width
	}
	set(&width, 2)
	filled := p.Icon.Filled
	if p.Color.IsSet() {
		st.TextColor = p.Color
	}
	return BoxWithProps(BoxProps{Name: "icon", ID: p.ID, CSSClasses: p.CSSClasses, Part: p.Part, Style: st, Draw: func(c *Painter) {
		size := math.Min(c.Width, c.Height)
		if filled {
			c.FillIcon(path, 0, 0, size, c.Color)
			return
		}
		c.Icon(path, 0, 0, size, width, c.Color)
	}})
}

// Binding connects a control with a value. There are three ways to use a control:
//
//	Value: name.Bind()                  // it shows and changes a State
//	Value: ui.Bind(price, setPrice)     // it shows a value and reports changes
//	(nothing)                           // it keeps the value itself, starting with Default
//
// A Binding that is left out is therefore something else than one with a zero value.
type Binding[T any] struct {
	get func() T
	set func(T)
}

// Bind makes a Binding from a value and a function that receives changes. The control keeps
// showing the value until the application passes another one. set may be nil.
func Bind[T any](value T, set func(T)) Binding[T] {
	return Binding[T]{func() T { return value }, set}
}

// Bind connects a control with the state.
func (s State[T]) Bind() Binding[T] { return Binding[T]{s.Get, s.Set} }

// IsSet reports whether the binding was given.
func (b Binding[T]) IsSet() bool { return b.get != nil }

// Get returns the value.
func (b Binding[T]) Get() (v T) {
	if b.get != nil {
		v = b.get()
	}
	return v
}

// Set passes a change on.
func (b Binding[T]) Set(v T) {
	if b.set != nil {
		b.set(v)
	}
}

// UseBinding is for the implementation of controls. It returns b if it was given, and
// otherwise a binding to a state of the component that begins with initial. In both cases,
// changed, which may be nil, is called for changes that the control makes.
func UseBinding[T any](ctx Context, id string, b Binding[T], initial T, changed func(T)) Binding[T] {
	own := UseState(ctx, id, initial)
	if !b.IsSet() {
		b = own.Bind()
	}
	return Binding[T]{b.get, func(v T) {
		b.Set(v)
		if changed != nil {
			trace.Called("OnChange", changed)(v)
		}
	}}
}

// Follows makes a box move its first child sideways together with a ScrollView, for the
// header of a table.
func (p BoxProps) Follows(h *ScrollHandle) BoxProps {
	p.follow = &h.s
	return p
}

// Sticks keeps an absolute box at the left edge of the visible area while the content of a
// horizontal ScrollView, of which it is a part, moves. A frozen column of a table is made of
// such boxes.
func (p BoxProps) Sticks(h *ScrollHandle) BoxProps {
	p.stick = &h.s
	p.Style.Absolute = true
	return p
}
