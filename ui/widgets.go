package ui

import (
	"image"

	"github.com/mcisback/go-react-gui/internal/layout"
	"github.com/mcisback/go-react-gui/internal/runtime"
	"github.com/mcisback/go-react-gui/internal/scene"
)

// BoxProps configures a Box, the primitive behind all containers and controls.
type BoxProps struct {
	Style  Style
	Hover  StateStyle // while the pointer is over the box
	Active StateStyle // while the box is also pressed; applied on top of Hover
	Focus  StateStyle // while the box was focused with the keyboard
	Cursor Cursor

	// Focusable lets the box receive keyboard input. It is focused by a click,
	// with Tab, and in the order of the tree. Enter and Space click it.
	Focusable bool

	// Disabled makes the box and everything inside ignore all input.
	Disabled bool

	// OnClick runs when the primary button is pressed and released on the box.
	OnClick        func(*PointerEvent)
	OnPointerDown  func(*PointerEvent)
	OnPointerUp    func(*PointerEvent)
	OnPointerMove  func(*PointerEvent)
	OnPointerEnter func(*PointerEvent) // not propagated
	OnPointerLeave func(*PointerEvent) // not propagated
	OnScroll       func(*ScrollEvent)

	// Keyboard input goes to the focused box and then to the boxes around it.
	OnKeyDown func(*KeyEvent)
	OnKeyUp   func(*KeyEvent)
	OnText    func(*TextEvent)
	OnFocus   func()
	OnBlur    func()
}

// Box is a rectangle that can be styled, react to the pointer and arrange
// children, from top to bottom unless Style.Direction says otherwise.
func Box(p BoxProps, children ...Node) Node {
	var states *scene.States
	if (p.Hover != StateStyle{} || p.Active != StateStyle{} || p.Focus != StateStyle{}) {
		states = &scene.States{Hover: p.Hover.paint(), Active: p.Active.paint(), Focus: p.Focus.paint()}
	}
	return runtime.Primitive(scene.BoxKind, &scene.BoxProps{
		Layout:         p.Style.layout(),
		Paint:          p.Style.paint(),
		States:         states,
		Clip:           p.Style.Clip,
		Cursor:         p.Cursor,
		Focusable:      p.Focusable,
		Disabled:       p.Disabled,
		OnClick:        p.OnClick,
		OnPointerDown:  p.OnPointerDown,
		OnPointerUp:    p.OnPointerUp,
		OnPointerMove:  p.OnPointerMove,
		OnPointerEnter: p.OnPointerEnter,
		OnPointerLeave: p.OnPointerLeave,
		OnScroll:       p.OnScroll,
		OnKeyDown:      p.OnKeyDown,
		OnKeyUp:        p.OnKeyUp,
		OnText:         p.OnText,
		OnFocus:        p.OnFocus,
		OnBlur:         p.OnBlur,
	}, children)
}

// StackProps configures a Row or Column. The fields other than Style are
// shorthands that take precedence over the same settings in Style.
type StackProps struct {
	Gap     float64
	Padding float64 // on all sides; use Style.Padding for individual sides
	Align   Align
	Justify Justify
	Grow    float64
	Style   Style
}

func (p StackProps) box(d Direction, children []Node) Node {
	s := p.Style
	s.Direction = d
	if p.Gap != 0 {
		s.Gap = p.Gap
	}
	if p.Padding != 0 {
		s.Padding = Insets(p.Padding)
	}
	if p.Align != AlignAuto {
		s.Align = p.Align
	}
	if p.Justify != JustifyStart {
		s.Justify = p.Justify
	}
	if p.Grow != 0 {
		s.Grow = p.Grow
	}
	return Box(BoxProps{Style: s}, children...)
}

// Column arranges its children from top to bottom.
func Column(p StackProps, children ...Node) Node { return p.box(DirectionColumn, children) }

// Row arranges its children from left to right.
func Row(p StackProps, children ...Node) Node { return p.box(DirectionRow, children) }

// Spacer takes up the free space between its siblings.
func Spacer() Node { return Box(BoxProps{Style: Style{Grow: 1}}) }

// Divider draws a thin line between the items of a Column.
func Divider() Node { return Memo(divider, false) }

// VerticalDivider draws a thin line between the items of a Row.
func VerticalDivider() Node { return Memo(divider, true) }

func divider(ctx Context, vertical bool) Node {
	s := Style{Background: UseTheme(ctx).Colors.Border, AlignSelf: AlignStretch}
	if vertical {
		s.Width = Px(1)
	} else {
		s.Height = Px(1)
	}
	return Box(BoxProps{Style: s})
}

type textProps struct {
	style   TextStyle
	content string
}

// Text shows text in the style of the theme. It wraps to the available width.
func Text(s string) Node { return Memo(textComponent, textProps{content: s}) }

// StyledText shows text in the given style.
func StyledText(style TextStyle, s string) Node {
	return Memo(textComponent, textProps{style, s})
}

func textComponent(ctx Context, p textProps) Node {
	th := UseTheme(ctx)
	font, lineHeight := p.style.font(&th)
	return runtime.Primitive(scene.TextKind, &scene.TextProps{
		Layout:     layout.Style{Shrink: 1},
		Text:       p.content,
		Font:       font,
		LineHeight: lineHeight,
		Align:      p.style.Align,
		Color:      p.style.Color,
		Fallback:   th.Colors.Text,
	}, nil)
}

// Bitmap is a decoded picture. Create it once and reuse it: its texture is
// uploaded to the GPU when it is first shown and kept while it is in use.
type Bitmap = scene.Bitmap

// NewBitmap wraps an image, which must not be modified afterwards.
func NewBitmap(img image.Image) *Bitmap { return &Bitmap{Img: img} }

// ImageProps configures an Image. If only one of width and height is given, the
// other follows from the aspect ratio.
type ImageProps struct {
	Width, Height Dimension
	Margin        Edges
	AlignSelf     Align // AlignStart unless set, so that images are not stretched
	Opacity       float64
}

// Image shows a bitmap, by default at one logical unit per pixel.
func Image(b *Bitmap, p ImageProps) Node {
	if p.AlignSelf == AlignAuto {
		p.AlignSelf = AlignStart
	}
	return runtime.Primitive(scene.ImageKind, &scene.ImageProps{
		Layout: layout.Style{Width: p.Width, Height: p.Height, Margin: p.Margin, AlignSelf: p.AlignSelf},
		Bitmap: b, Opacity: p.Opacity,
	}, nil)
}

// Variant selects the look of a button.
type Variant uint8

// Button variants.
const (
	Primary Variant = iota
	Secondary
	Ghost
	Danger
)

// ButtonProps configures a button.
type ButtonProps struct {
	Variant  Variant
	Disabled bool
	OnClick  func()

	// Style overrides the look given by the variant. Fields that are not set
	// keep their themed value.
	Style         Style
	Hover, Active StateStyle
	Focus         StateStyle

	children []Node
}

// Button shows a push button in the primary style of the theme.
func Button(label string, onClick func()) Node {
	return ButtonWith(ButtonProps{OnClick: onClick}, Text(label))
}

// ButtonWith shows a push button with arbitrary content.
func ButtonWith(p ButtonProps, children ...Node) Node {
	p.children = children
	return ComponentWith(button, p)
}

func button(ctx Context, p ButtonProps) Node {
	th := UseTheme(ctx)
	c := &th.Colors

	s := p.Style
	hover, active := StateStyle{}, StateStyle{}
	var background, foreground, border Color
	switch p.Variant {
	case Secondary:
		background, foreground, border = c.Surface, c.Text, c.Border
		hover.Background, active.Background = c.SurfaceHot, c.Border
	case Ghost:
		foreground = c.Text
		hover.Background, active.Background = c.Surface, c.SurfaceHot
	case Danger:
		background, foreground = c.Danger, c.OnDanger
		hover.Opacity, active.Opacity = 0.9, 0.8
	default:
		background, foreground = c.Accent, c.OnAccent
		hover.Background, active.Background = c.AccentHot, c.AccentActive
	}
	set(&s.Background, background)
	set(&s.TextColor, foreground)
	if border.IsSet() {
		set(&s.BorderColor, border)
		set(&s.BorderWidth, 1)
	}
	set(&s.BorderRadius, th.Radius)
	set(&s.Padding, InsetsXY(4*th.Spacing, 2*th.Spacing))
	set(&s.Gap, 2*th.Spacing)
	s.Direction = DirectionRow
	set(&s.Align, AlignCenter)
	set(&s.Justify, JustifyCenter)
	cursor := CursorPointer
	if p.Disabled {
		s.Opacity = 0.5
		cursor = CursorNotAllowed
	}

	return Box(BoxProps{
		Style:     s,
		Hover:     override(hover, p.Hover),
		Active:    override(active, p.Active),
		Focus:     override(StateStyle{Outline: Outline{Color: c.Accent, Width: 2, Offset: 2}}, p.Focus),
		Cursor:    cursor,
		Focusable: true,
		Disabled:  p.Disabled,
		OnClick: func(e *PointerEvent) {
			e.StopPropagation()
			if p.OnClick != nil {
				p.OnClick()
			}
		},
	}, p.children...)
}

// set assigns v unless the field already has a value.
func set[T comparable](field *T, v T) {
	var zero T
	if *field == zero {
		*field = v
	}
}

func override(base, o StateStyle) StateStyle {
	set(&o.Background, base.Background)
	set(&o.Gradient, base.Gradient)
	set(&o.BorderColor, base.BorderColor)
	set(&o.BorderRadius, base.BorderRadius)
	set(&o.Shadow, base.Shadow)
	set(&o.Outline, base.Outline)
	set(&o.Opacity, base.Opacity)
	set(&o.TextColor, base.TextColor)
	return o
}
