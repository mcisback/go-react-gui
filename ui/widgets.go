package ui

import (
	"image"
	"slices"

	"github.com/mcisback/go-react-gui/internal/layout"
	"github.com/mcisback/go-react-gui/internal/runtime"
	"github.com/mcisback/go-react-gui/internal/scene"
	"github.com/mcisback/go-react-gui/internal/text"
	"github.com/mcisback/go-react-gui/internal/trace"
)

// BoxProps configures a Box, the primitive behind all containers and controls.
type BoxProps struct {
	// ID, CSSClasses and Name are for stylesheets: #id, .class and name. The Name of
	// an ordinary box is "box".
	ID         string
	CSSClasses []string
	Name       string
	// Part makes the box a part of the control or Scoped component around it, which
	// is selected with ::part(name).
	Part  string
	State StyleState
	// Composite makes the box the owner of the parts inside, as if it were a control.
	Composite bool

	// Style has priority over all stylesheets.
	Style  Style
	Hover  StateStyle // while the pointer is over the box
	Active StateStyle // while the box is also pressed; applied on top of Hover
	Focus  StateStyle // while the box was focused with the keyboard
	Cursor Cursor

	// Focusable lets the box receive keyboard input. It is focused by a click,
	// with Tab, and in the order of the tree. Enter and Space click it.
	Focusable bool

	// Label is the name of something that shows none, such as a button with only an icon. Tests find it by this name, and
	// descriptions of the window contain it.
	Label string
	// Value is what a control of your own is set to, for example "30 %". It is only for descriptions of the window, too.
	Value string
	// Min and Max are the limits of a Value that is a number.
	Min, Max float64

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
	// OnCompose receives text that an input method is still working on, to show it at the caret. OnText follows with what is
	// entered in the end. Without OnCompose, a box with OnText shows the unfinished text below itself.
	OnCompose func(*ComposeEvent)
	OnFocus   func()
	OnBlur    func()

	// OnShortcut receives keys that were not handled at the focus, wherever that is,
	// for shortcuts of the whole window. Inner boxes come first.
	OnShortcut func(*KeyEvent)

	// Drag lets the user drag the box; see Drag. The primary button has to be pressed on it and
	// moved a little. Boxes inside that follow the pointer themselves with OnPointerMove, such as
	// sliders and text fields, keep it.
	Drag *DragSource
	// Drop accepts what the user drags; see Drop and DropFiles.
	Drop *DropTarget

	// Handle lets the component focus the box; see UseFocus.
	Handle *FocusHandle

	// Draw paints on the background of the box, below its children. It is called each time
	// the window is painted; see Canvas.
	Draw func(*Painter)

	scroller *scene.Scroller
	follow   *scene.Scroller
	stick    *scene.Scroller
	slot     bool
	row      int // in a list, from 1
	rows     int
	secret   bool // what the user types is not shown in traces
}

// FocusHandle focuses the box that it was given to.
type FocusHandle = scene.FocusHandle

// UseFocus returns a handle for BoxProps.Handle or TextFieldProps.Handle. Call its method
// Focus in event handlers and effects.
func UseFocus(ctx Context, id string) *FocusHandle { return UseRef(ctx, id, &FocusHandle{}).Current }

// Box groups its children, from top to bottom unless a stylesheet says otherwise. With
// BoxWithProps, it can be styled and reacts to the pointer and the keyboard.
func Box(children ...Node) Node { return BoxWithProps(BoxProps{}, children...) }

// BoxWithProps is a rectangle that can be styled, react to the pointer and arrange
// children, from top to bottom unless its style says otherwise.
func BoxWithProps(p BoxProps, children ...Node) Node { return box(&p, false, children) }

func box(p *BoxProps, composite bool, children []Node) Node {
	var states *scene.States
	if (p.Hover != StateStyle{} || p.Active != StateStyle{} || p.Focus != StateStyle{}) {
		states = &scene.States{Hover: p.Hover.paint(), Active: p.Active.paint(), Focus: p.Focus.paint()}
	}
	return runtime.Primitive(scene.BoxKind, &scene.BoxProps{
		Meta:           scene.Meta{Name: p.Name, ID: p.ID, Classes: p.CSSClasses, Part: p.Part, State: p.State, Composite: composite || p.Composite, Slot: p.slot},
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
		OnCompose:      p.OnCompose,
		OnFocus:        p.OnFocus,
		OnBlur:         p.OnBlur,
		OnShortcut:     p.OnShortcut,
		Label:          p.Label,
		Value:          p.Value,
		Min:            p.Min,
		Max:            p.Max,
		Row:            p.row,
		Rows:           p.rows,
		Handle:         p.Handle,
		Drag:           p.Drag,
		Drop:           p.Drop,
		Scroller:       p.scroller,
		Follow:         p.follow,
		Stick:          p.stick,
		Secret:         p.secret,
		Draw:           p.Draw,
	}, children)
}

// StackProps configures a Row or Column. The fields after CSSClasses are shorthands that
// take precedence over the same settings in Style and in stylesheets.
type StackProps struct {
	ID         string
	CSSClasses []string

	Gap     float64
	Padding float64 // on all sides; use Style.Padding for individual sides
	Align   Align
	Justify Justify
	Grow    float64
	Style   Style
}

func (p *StackProps) box(name string, children []Node) Node {
	s := p.Style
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
	return box(&BoxProps{Name: name, ID: p.ID, CSSClasses: p.CSSClasses, Style: s}, false, children)
}

// Column arranges its children from top to bottom. Its name in stylesheets is "column".
func Column(children ...Node) Node { return ColumnWithProps(StackProps{}, children...) }

// ColumnWithProps is a Column with properties, such as the Gap between its children:
//
//	ui.ColumnWithProps(ui.StackProps{Gap: 8}, title, text)
func ColumnWithProps(p StackProps, children ...Node) Node { return p.box("column", children) }

// Row arranges its children from left to right. Its name in stylesheets is "row".
func Row(children ...Node) Node { return RowWithProps(StackProps{}, children...) }

// RowWithProps is a Row with properties, such as the Gap between its children.
func RowWithProps(p StackProps, children ...Node) Node { return p.box("row", children) }

// Spacer takes up the free space between its siblings.
func Spacer() Node { return BoxWithProps(BoxProps{Name: "spacer"}) }

// Divider draws a thin line between the items of a Column.
func Divider() Node { return BoxWithProps(BoxProps{Name: "divider"}) }

var verticalClass = []string{"vertical"}

// VerticalDivider draws a thin line between the items of a Row. It is a divider with the
// class "vertical".
func VerticalDivider() Node {
	return BoxWithProps(BoxProps{Name: "divider", CSSClasses: verticalClass})
}

// TextProps configures TextWithProps.
type TextProps struct {
	ID         string
	CSSClasses []string
	Part       string
	// MaxLines cuts longer texts off with an ellipsis; 0 means no limit.
	MaxLines int
	Style    TextStyle // has priority over stylesheets
}

// Text shows text, which wraps to the available width.
func Text(s string) Node { return TextWithProps(TextProps{}, s) }

// StyledText shows text in the given style.
func StyledText(style TextStyle, s string) Node { return TextWithProps(TextProps{Style: style}, s) }

// TextWith is the former name of TextWithProps, and does the same.
//
// Deprecated: Use TextWithProps. "greg upgrade" changes it in your code.
func TextWith(p TextProps, s string) Node { return TextWithProps(p, s) }

// TextWithProps shows text that stylesheets can select. The name of all texts is "text".
func TextWithProps(p TextProps, s string) Node {
	return runtime.Primitive(scene.TextKind, &scene.TextProps{
		Meta:       scene.Meta{ID: p.ID, Classes: p.CSSClasses, Part: p.Part},
		Text:       s,
		Font:       text.Font{Family: p.Style.Family, Size: p.Style.Size, Weight: int16(p.Style.Weight), Italic: p.Style.Italic},
		LineHeight: p.Style.LineHeight,
		Align:      p.Style.Align,
		Color:      p.Style.Color,
		MaxLines:   p.MaxLines,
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
	ID            string
	CSSClasses    []string
	Width, Height Dimension
	Margin        Edges
	AlignSelf     Align // AlignStart unless set, so that images are not stretched
	Opacity       float64
	// Label says what the image shows, for people who cannot see it. Leave it empty for decoration.
	Label string
}

// Image shows a bitmap, by default at one logical unit per pixel. Its name in stylesheets
// is "image".
func Image(b *Bitmap, p ImageProps) Node {
	return runtime.Primitive(scene.ImageKind, &scene.ImageProps{
		Meta:   scene.Meta{ID: p.ID, Classes: p.CSSClasses},
		Layout: layout.Style{Width: p.Width, Height: p.Height, Margin: p.Margin, AlignSelf: p.AlignSelf},
		Bitmap: b, Opacity: p.Opacity, Label: p.Label,
	}, nil)
}

// Variant selects the look of a button. In stylesheets it is a class, such as
// button.primary.
type Variant uint8

// Button variants.
const (
	Primary Variant = iota
	Secondary
	Ghost
	Danger
	Success
	Warning
	Outlined
	Link
)

var variantClasses = [...][]string{
	Primary: {"primary"}, Secondary: {"secondary"}, Ghost: {"ghost"}, Danger: {"danger"},
	Success: {"success"}, Warning: {"warning"}, Outlined: {"outline"}, Link: {"link"},
}

// ButtonProps configures a button.
type ButtonProps struct {
	ID         string
	CSSClasses []string // in addition to the one of the Variant
	Variant    Variant
	State      StyleState
	Disabled   bool
	OnClick    func()
	// Text is shown before the children.
	Text string
	// Label is the name of a button without text, such as one with only an icon. It is not shown.
	Label  string
	Handle *FocusHandle // see UseFocus

	// Style has priority over all stylesheets.
	Style         Style
	Hover, Active StateStyle
	Focus         StateStyle
}

// Button shows a push button in the primary style of the theme. onClick is called for clicks, and for Enter and
// Space with the focus:
//
//	addButton := ui.Button("Add", add)
//
// Without a function, the button does nothing by itself. Its clicks then go to what is around it, for example to
// Listen, which can connect all elements of a component in one place.
func Button(label string, onClick ...func()) Node {
	p := ButtonProps{Text: label}
	switch len(onClick) {
	case 0:
	case 1:
		p.OnClick = onClick[0]
	default:
		all := slices.Clone(onClick)
		p.OnClick = func() {
			for _, fn := range all {
				if fn != nil {
					trace.Called("OnClick", fn)()
				}
			}
		}
	}
	return ButtonWithProps(p)
}

// ButtonWith is the former name of ButtonWithProps, and does the same.
//
// Deprecated: Use ButtonWithProps. "greg upgrade" changes it in your code.
func ButtonWith(p ButtonProps, children ...Node) Node { return ButtonWithProps(p, children...) }

// ButtonWithProps shows a push button with arbitrary content. Its name in stylesheets is
// "button".
func ButtonWithProps(p ButtonProps, children ...Node) Node {
	classes := variantClasses[p.Variant]
	if len(p.CSSClasses) > 0 {
		classes = append(slices.Clone(classes), p.CSSClasses...)
	}
	if p.Text != "" {
		children = append([]Node{Text(p.Text)}, children...)
	}
	return box(&BoxProps{
		Name: "button", ID: p.ID, CSSClasses: classes, State: p.State,
		Style: p.Style, Hover: p.Hover, Active: p.Active, Focus: p.Focus,
		Focusable: true, Disabled: p.Disabled, OnClick: clicked(p.OnClick), Handle: p.Handle, Label: p.Label,
	}, true, children)
}

// clicked adapts a handler of a control. A control that handles clicks does not pass them on.
func clicked(fn func()) func(*PointerEvent) {
	if fn == nil {
		return ignored
	}
	return remember(func(e *PointerEvent) {
		e.StopPropagation()
		trace.Called("OnClick", fn)()
	}, fn)
}

// ignored makes a control without a function react to the keyboard like the others, for those around it.
func ignored(*PointerEvent) {}

// CheckProps configures a Checkbox or Switch.
type CheckProps struct {
	ID         string
	CSSClasses []string
	Label      string
	Checked    bool
	// Indeterminate shows neither of the two states, for example for a group of
	// which only some are checked.
	Indeterminate bool
	Disabled      bool
	// OnChange receives the new value. The control changes only if the application
	// passes it back as Checked.
	OnChange func(bool)
}

func (p *CheckProps) state() (s StyleState) {
	if p.Checked {
		s |= StateChecked
	}
	if p.Indeterminate {
		s |= StateIndeterminate
	}
	return s
}

// toggle returns what a click does, or nil if nobody wants to know.
func (p *CheckProps) toggle() func() {
	if p.OnChange == nil {
		return nil
	}
	return func() { trace.Called("OnChange", p.OnChange)(!p.Checked) }
}

// control builds a labeled control with an indicator.
func control(name, id string, classes []string, label string, st StyleState, disabled bool, onClick func(), mark ...Node) Node {
	children := []Node{box(&BoxProps{Part: "indicator", State: st}, false, mark), nil}
	if label != "" {
		children[1] = TextWithProps(TextProps{Part: "label"}, label)
	}
	return box(&BoxProps{
		Name: name, ID: id, CSSClasses: classes, State: st, Focusable: true, Disabled: disabled, OnClick: clicked(onClick),
	}, true, children)
}

// Checkbox shows a box that can be checked, with a label. Its name in stylesheets is
// "checkbox"; its parts are indicator, check-short, check-long, dash and label.
func Checkbox(p CheckProps) Node {
	return control("checkbox", p.ID, p.CSSClasses, p.Label, p.state(), p.Disabled, p.toggle(), BoxWithProps(BoxProps{Part: "check-short"}), BoxWithProps(BoxProps{Part: "check-long"}), BoxWithProps(BoxProps{Part: "dash"}))
}

// Switch shows an on/off switch with a label. Its name in stylesheets is "switch"; its
// parts are indicator, thumb and label.
func Switch(p CheckProps) Node {
	return control("switch", p.ID, p.CSSClasses, p.Label, p.state(), p.Disabled, p.toggle(), BoxWithProps(BoxProps{Part: "thumb"}))
}

// RadioProps configures a Radio.
type RadioProps struct {
	ID         string
	CSSClasses []string
	Label      string
	Checked    bool
	Disabled   bool
	OnSelect   func()
}

// Radio shows one of several choices. The application makes sure that only one of them is
// Checked. Its name in stylesheets is "radio"; its parts are indicator, dot and label.
func Radio(p RadioProps) Node {
	var st StyleState
	if p.Checked {
		st = StateChecked
	}
	var choose func()
	if p.OnSelect != nil {
		choose = func() {
			if !p.Checked {
				trace.Called("OnSelect", p.OnSelect)()
			}
		}
	}
	return control("radio", p.ID, p.CSSClasses, p.Label, st, p.Disabled, choose, BoxWithProps(BoxProps{Part: "dot"}))
}

// set assigns v unless the field already has a value.
func set[T comparable](field *T, v T) {
	var zero T
	if *field == zero {
		*field = v
	}
}
