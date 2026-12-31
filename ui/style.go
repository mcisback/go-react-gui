package ui

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/mcisback/go-react-gui/backend"
	"github.com/mcisback/go-react-gui/geom"
	"github.com/mcisback/go-react-gui/internal/fonts"
	"github.com/mcisback/go-react-gui/internal/layout"
	"github.com/mcisback/go-react-gui/internal/scene"
)

// All lengths are in logical units, which the framework converts to physical
// pixels according to the scale of the display.

// Color is a color with straight alpha. The zero Color means "not set".
type Color = backend.Color

// Transparent is invisible, but unlike the zero Color it counts as set and can
// therefore override another color.
var Transparent = Color{R: 1}

// RGB returns an opaque color.
func RGB(r, g, b uint8) Color { return Color{R: r, G: g, B: b, A: 255} }

// RGBA returns a color with the given alpha, from 0 to 255.
func RGBA(r, g, b, a uint8) Color { return Color{R: r, G: g, B: b, A: a} }

// ParseHex parses "#RGB", "#RRGGBB" or "#RRGGBBAA".
func ParseHex(s string) (Color, error) {
	h := strings.TrimPrefix(s, "#")
	if len(h) == 3 {
		h = string([]byte{h[0], h[0], h[1], h[1], h[2], h[2]})
	}
	if len(h) == 6 {
		h += "ff"
	}
	v, err := strconv.ParseUint(h, 16, 32)
	if err != nil || len(h) != 8 {
		return Color{}, fmt.Errorf("invalid color %q: want #RGB, #RRGGBB or #RRGGBBAA", s)
	}
	return Color{R: uint8(v >> 24), G: uint8(v >> 16), B: uint8(v >> 8), A: uint8(v)}, nil
}

// Hex is like ParseHex but panics if s is malformed. It is meant for constants.
func Hex(s string) Color {
	c, err := ParseHex(s)
	if err != nil {
		panic(err)
	}
	return c
}

// Dimension is a length that is automatic (the zero value), fixed or relative.
type Dimension = layout.Dimension

// Px returns a fixed length in logical units.
func Px(v float64) Dimension { return layout.Px(v) }

// Percent returns a length relative to the content area of the parent. It acts
// as automatic if the parent's length itself depends on its content.
func Percent(v float64) Dimension { return layout.Percent(v) }

// Edges holds one length per side.
type Edges = geom.Edges

// Insets returns equal lengths on all sides.
func Insets(all float64) Edges { return Edges{Top: all, Right: all, Bottom: all, Left: all} }

// InsetsXY returns horizontal and vertical lengths.
func InsetsXY(x, y float64) Edges { return Edges{Top: y, Right: x, Bottom: y, Left: x} }

// Direction is the axis along which a box places its children.
type Direction = layout.Direction

// Directions. The zero value is DirectionColumn.
const (
	DirectionColumn = layout.Column
	DirectionRow    = layout.Row
	DirectionStack  = layout.Stack // on top of each other
)

// Align positions children across the direction of their container.
type Align = layout.Align

// Alignments. Containers stretch their children unless told otherwise.
const (
	AlignAuto    = layout.AlignAuto
	AlignStretch = layout.AlignStretch
	AlignStart   = layout.AlignStart
	AlignCenter  = layout.AlignCenter
	AlignEnd     = layout.AlignEnd
)

// Justify distributes free space along the direction of a container.
type Justify = layout.Justify

// Justifications. The zero value is JustifyStart.
const (
	JustifyStart        = layout.JustifyStart
	JustifyCenter       = layout.JustifyCenter
	JustifyEnd          = layout.JustifyEnd
	JustifySpaceBetween = layout.JustifySpaceBetween
	JustifySpaceAround  = layout.JustifySpaceAround
	JustifySpaceEvenly  = layout.JustifySpaceEvenly
)

// Cursor is the shape of the mouse pointer over a box.
type Cursor = backend.Cursor

// Cursors. The zero value, CursorAuto, uses the cursor of the parent.
const (
	CursorAuto             = backend.CursorAuto
	CursorDefault          = backend.CursorDefault
	CursorPointer          = backend.CursorPointer
	CursorText             = backend.CursorText
	CursorCrosshair        = backend.CursorCrosshair
	CursorNotAllowed       = backend.CursorNotAllowed
	CursorResizeHorizontal = backend.CursorResizeHorizontal
	CursorResizeVertical   = backend.CursorResizeVertical
	CursorMove             = backend.CursorMove
)

// Gradient is a linear gradient. The zero Gradient means "not set".
type Gradient = scene.Gradient

// Shadow is a soft shadow. The zero Shadow means "not set".
type Shadow = scene.Shadow

// Style describes the size, arrangement and appearance of a box. Styles are
// plain values: share them through variables and adapt copies as needed. The
// zero value of every field means "not set".
type Style struct {
	// Arrangement of the children.
	Direction Direction
	Gap       float64
	Padding   Edges
	Align     Align
	Justify   Justify

	// Placement within the parent. Sizes include padding and border.
	Width, Height       Dimension
	MinWidth, MinHeight Dimension
	MaxWidth, MaxHeight Dimension
	Margin              Edges
	AlignSelf           Align
	Basis               Dimension // size before growing and shrinking
	Grow                float64   // share of the free space to take up
	Shrink              float64   // share of the missing space to give up
	Aspect              float64   // width divided by height, if only the width is known

	// Absolute takes the box out of the normal arrangement and places it by its distance
	// from the edges of its parent.
	Absolute                 bool
	Top, Right, Bottom, Left Dimension

	// Several lines; see Wrap and Grid.
	Wrap      bool
	Columns   int
	MinColumn float64
	Span      int // columns that the box covers in a Grid

	scrollX bool

	// Appearance.
	Background   Color
	Gradient     Gradient // drawn instead of Background
	BorderColor  Color
	BorderWidth  float64
	BorderRadius float64
	Shadow       Shadow
	Outline      Outline
	Opacity      float64 // applied to each descendant on its own; 0 is not set
	TextColor    Color   // for all text inside that does not set its own
	Clip         bool    // cut off children at the inner edge of the border
}

// Outline is a line around a box that takes up no space, typically to show the
// keyboard focus. The zero Outline means "not set".
type Outline = scene.Outline

// StateStyle changes the appearance of a box while it is in some state. It
// cannot affect layout, so state changes are cheap and never move anything.
type StateStyle struct {
	Background   Color
	Gradient     Gradient
	BorderColor  Color
	BorderRadius float64
	Shadow       Shadow
	Outline      Outline
	Opacity      float64
	TextColor    Color
}

func (s *Style) layout() layout.Style {
	return layout.Style{
		Direction: s.Direction, Justify: s.Justify, Align: s.Align, AlignSelf: s.AlignSelf,
		Gap: s.Gap, Padding: s.Padding, Margin: s.Margin, Border: s.BorderWidth,
		Width: s.Width, Height: s.Height,
		MinWidth: s.MinWidth, MinHeight: s.MinHeight,
		MaxWidth: s.MaxWidth, MaxHeight: s.MaxHeight,
		Basis: s.Basis, Grow: s.Grow, Shrink: s.Shrink, Aspect: s.Aspect,
		Absolute: s.Absolute, Top: s.Top, Right: s.Right, Bottom: s.Bottom, Left: s.Left,
		Wrap: s.Wrap, Columns: s.Columns, MinColumn: s.MinColumn, Span: s.Span, ScrollX: s.scrollX,
	}
}

func (s *Style) paint() scene.Paint {
	return scene.Paint{
		Background: s.Background, Gradient: s.Gradient, BorderColor: s.BorderColor,
		TextColor: s.TextColor, Radius: s.BorderRadius, Shadow: s.Shadow, Outline: s.Outline, Opacity: s.Opacity,
	}
}

func (s *StateStyle) paint() scene.Paint {
	return scene.Paint{
		Background: s.Background, Gradient: s.Gradient, BorderColor: s.BorderColor,
		TextColor: s.TextColor, Radius: s.BorderRadius, Shadow: s.Shadow, Outline: s.Outline, Opacity: s.Opacity,
	}
}

// Font weights.
const (
	WeightRegular = 400
	WeightMedium  = 500
	WeightBold    = 700
)

// FamilyMonospace is the built-in fixed-width font family. The built-in
// sans-serif family has the empty name.
const FamilyMonospace = fonts.Monospace

// TextStyle describes the appearance of text. Unset fields are taken from the
// stylesheets.
type TextStyle struct {
	Family     string
	Size       float64
	Weight     int
	Italic     bool
	LineHeight float64 // multiple of Size
	Color      Color
	Align      Align // AlignStart, AlignCenter or AlignEnd
}
