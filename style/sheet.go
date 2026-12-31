package style

import "github.com/mcisback/go-react-gui/backend"

// Color is a color with straight alpha.
type Color = backend.Color

// Sheet is a compiled stylesheet. It is immutable and may be shared.
type Sheet struct {
	Name      string // of the source file, for messages
	Rules     []Rule
	Media     []Media // referred to by the rules
	Keyframes []Keyframes

	set *ruleSet // built on first use, on the UI thread
}

// Layer is the priority class of a rule within a theme.
type Layer uint8

const (
	// LayerTheme is for rules that come from a built-in theme.
	LayerTheme Layer = iota
	// LayerApp is for all others.
	LayerApp
)

// Rule applies declarations to the elements that match any of its selectors.
type Rule struct {
	Selectors []Selector
	Decls     []Decl
	Media     int // index in Sheet.Media plus 1, or 0
	Layer     Layer
}

// Selector is a sequence of compounds from the outermost to the matched element.
type Selector []Compound

// Compound is a set of conditions for one element.
type Compound struct {
	Name    string // element or component name; empty matches all
	ID      string
	Classes []string
	States  State
	Not     []Compound
	// Child requires the element to be a direct child of what the previous
	// compound matched.
	Child bool
	// Part selects a part of the element that the other conditions describe.
	Part        string
	PartStates  State
	PartClasses []string
	Host        bool // the root of the component that the sheet belongs to
	Root        bool // :root, which holds the tokens of a theme
}

// State is a set of conditions that an element can be in.
type State uint16

const (
	Hover State = 1 << iota
	Active
	Focus
	FocusVisible // focused with the keyboard
	FocusWithin
	Disabled
	Checked
	Selected
	Indeterminate
	Invalid
	ReadOnly
	Dragging  // the user drags it
	DropReady // what the user drags can be dropped here
	DropOver  // and it is over this element
)

// Media is a media query list; it holds if any of its queries does.
type Media []Query

// Query holds if all its conditions do. Zero fields impose none.
type Query struct {
	MinWidth, MaxWidth, MinHeight, MaxHeight float32
	Landscape, Portrait                      bool
	Dark, Light                              bool
	ReducedMotion, FullMotion                bool
	MoreContrast                             bool
	Never                                    bool // cannot hold, such as "print"
}

// Decl assigns a value to a property, or to a token if Token is not empty.
type Decl struct {
	Prop  Prop
	Token string
	Value Value
}

// Kind tells which fields of a Value are used.
type Kind uint8

const (
	KindNone       Kind = iota
	KindKeyword         // Num is a constant that belongs to the property
	KindNumber          // Num
	KindPx              // Num
	KindPercent         // Num
	KindEm              // Num
	KindColor           // RGBA
	KindCurrent         // the text color
	KindToken           // Str is the name; More.Fallback is optional
	KindString          // Str
	KindShadows         // More
	KindGradient        // More
	KindTransform       // More
	KindTransition      // More
	KindAnimation       // More
	KindInherit
)

// Value is a typed value.
type Value struct {
	Kind Kind
	Num  float32
	RGBA uint32 // 0xRRGGBBAA
	Str  string
	More *More
}

// More holds the values that do not fit into a Value.
type More struct {
	Fallback    *Value
	Shadows     []Shadow
	Gradient    *Gradient
	Transform   Transform
	Transitions []Transition
	Animations  []Animation
}

// Shadow is one box shadow. Color may refer to a token.
type Shadow struct {
	X, Y, Blur, Spread float32
	Color              Value
}

// Gradient is a linear gradient. An angle of 0 points up, 90 to the right.
type Gradient struct {
	Angle float32
	Stops []Stop
}

// Stop is a color of a gradient at a position from 0 to 1.
type Stop struct {
	Color Value
	At    float32
}

// Transform moves, rotates and scales an element around its center, without effect
// on the layout. The parts are applied in the order scale, rotate, translate.
type Transform struct {
	X, Y           float32
	ScaleX, ScaleY float32 // minus 1, so that the zero Transform does nothing
	Rotate         float32 // degrees
}

// Easing is a cubic Bézier curve from (0, 0) to (1, 1). The zero Easing is linear.
type Easing struct{ X1, Y1, X2, Y2 float32 }

// Transition animates changes of a property. PropNone stands for all of them.
type Transition struct {
	Prop            Prop
	Duration, Delay float32 // milliseconds
	Easing          Easing
}

// Direction and fill of an animation.
const (
	PlayNormal uint8 = iota
	PlayReverse
	PlayAlternate
	PlayAlternateReverse
)

// Animation plays keyframes.
type Animation struct {
	Name            string
	Duration, Delay float32 // milliseconds
	Easing          Easing
	Iterations      float32 // negative means forever
	Direction       uint8
	Forwards        bool // keep the last frame
	Backwards       bool // show the first frame during the delay
}

// Keyframes is a named sequence of styles.
type Keyframes struct {
	Name   string
	Frames []Frame // sorted
}

// Frame is the style at a position from 0 to 1.
type Frame struct {
	At    float32
	Decls []Decl
}

// Prop identifies a property.
type Prop uint8

const (
	PropNone Prop = iota
	Display       // 0 flex, 1 none
	FlexDirection
	FlexGrow
	FlexShrink
	FlexBasis
	JustifyContent
	AlignItems
	AlignSelf
	Gap
	Width
	Height
	MinWidth
	MinHeight
	MaxWidth
	MaxHeight
	PaddingTop
	PaddingRight
	PaddingBottom
	PaddingLeft
	MarginTop
	MarginRight
	MarginBottom
	MarginLeft
	Overflow // 0 visible, 1 hidden
	BorderWidth
	BackgroundColor
	BackgroundImage
	BorderColor
	BorderRadius
	ShadowProp
	OutlineWidth
	OutlineColor
	OutlineOffset
	Opacity
	Isolation // 1 isolate
	Filter    // blur radius
	BackdropFilter
	TransformProp
	Cursor
	AccentColor
	TextColor
	FontFamily
	FontSize
	FontWeight
	FontStyle // 1 italic
	LineHeight
	TextAlign
	TransitionProp
	AnimationProp
	Position // 1 absolute
	Top
	Right
	Bottom
	Left
	FlexWrap // 1 wrap
	AspectRatio
	LineClamp
	BorderTopWidth
	BorderRightWidth
	BorderBottomWidth
	BorderLeftWidth
	BorderTopColor
	BorderRightColor
	BorderBottomColor
	BorderLeftColor
	BorderImage
	BackdropRefraction // a part of backdrop-filter

	propCount
)

// names are those of CSS. Shorthands are resolved by the compiler.
var names = [propCount]string{
	Display: "display", FlexDirection: "flex-direction", FlexGrow: "flex-grow", FlexShrink: "flex-shrink",
	FlexBasis: "flex-basis", JustifyContent: "justify-content", AlignItems: "align-items", AlignSelf: "align-self",
	Gap: "gap", Width: "width", Height: "height", MinWidth: "min-width", MinHeight: "min-height",
	MaxWidth: "max-width", MaxHeight: "max-height", PaddingTop: "padding-top", PaddingRight: "padding-right",
	PaddingBottom: "padding-bottom", PaddingLeft: "padding-left", MarginTop: "margin-top", MarginRight: "margin-right",
	MarginBottom: "margin-bottom", MarginLeft: "margin-left", Overflow: "overflow", BorderWidth: "border-width",
	BackgroundColor: "background-color", BackgroundImage: "background-image", BorderColor: "border-color",
	BorderRadius: "border-radius", ShadowProp: "box-shadow", OutlineWidth: "outline-width", OutlineColor: "outline-color",
	OutlineOffset: "outline-offset", Opacity: "opacity", Isolation: "isolation", Filter: "filter",
	BackdropFilter: "backdrop-filter", TransformProp: "transform", Cursor: "cursor", AccentColor: "accent-color",
	TextColor: "color", FontFamily: "font-family", FontSize: "font-size", FontWeight: "font-weight",
	FontStyle: "font-style", LineHeight: "line-height", TextAlign: "text-align", TransitionProp: "transition",
	AnimationProp: "animation", Position: "position", Top: "top", Right: "right", Bottom: "bottom", Left: "left",
	FlexWrap: "flex-wrap", AspectRatio: "aspect-ratio", LineClamp: "line-clamp",
	BorderTopWidth: "border-top-width", BorderTopColor: "border-top-color",
	BorderRightWidth: "border-right-width", BorderRightColor: "border-right-color",
	BorderBottomWidth: "border-bottom-width", BorderBottomColor: "border-bottom-color",
	BorderLeftWidth: "border-left-width", BorderLeftColor: "border-left-color",
	BorderImage: "border-image", BackdropRefraction: "backdrop-refraction",
}

// String returns the name of the property in CSS.
func (p Prop) String() string { return names[p] }

// PropByName returns the property with a CSS name, or PropNone.
func PropByName(name string) Prop {
	for p, n := range names {
		if n == name && n != "" {
			return Prop(p)
		}
	}
	return PropNone
}
