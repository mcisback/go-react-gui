package style

import (
	"github.com/mcisback/go-react-gui/backend"
	"github.com/mcisback/go-react-gui/internal/layout"
)

// Text holds the inherited properties.
type Text struct {
	Color      Color
	Family     string
	Size       float64
	LineHeight float64 // multiple of Size
	Weight     int16
	Italic     bool
	Align      layout.Align
}

// BoxShadow is a shadow with a resolved color.
type BoxShadow struct {
	X, Y, Blur, Spread float64
	Color              Color
}

// Computed is the complete style of an element. It is immutable and shared by elements
// with equal styles.
type Computed struct {
	Layout layout.Style
	Hidden bool
	Clip   bool

	Background  Color
	Gradient    *backend.Gradient
	BorderColor Color
	BorderImage *backend.Gradient // instead of BorderColor
	SideColors  [4]Color          // of Layout.Sides, beginning at the top, clockwise
	Radius      float64
	Shadows     []BoxShadow

	OutlineWidth, OutlineOffset float64
	OutlineColor                Color

	Opacity   float64
	Isolate   bool
	Blur      float64 // of the element itself
	Backdrop  float64 // blur of what is behind it
	Refract   float64 // width of the rim that bends what is behind it
	Transform Transform

	Cursor      backend.Cursor
	AccentColor Color

	LineClamp int // 0 for any number of lines

	Text     Text
	ColorSet bool // the text color is not merely inherited

	Transitions []Transition
	Animations  []Animation

	tokens *tokens
}

// tokens are the custom properties of an element and, through parent, of its ancestors.
type tokens struct {
	values map[string]Value
	parent *tokens
}

// SameInherited reports whether elements inside of both styles inherit the same.
func SameInherited(a, b *Computed) bool { return a.Text == b.Text && a.tokens == b.tokens }

// setDefaults gives the built-in elements the properties without which they would not
// work. Every stylesheet can change them.
func (c *Computed) setDefaults(e *Element) {
	l := &c.Layout
	if e.Part != "" {
		return
	}
	switch e.Name {
	case "row", "wrap":
		l.Direction = layout.Row
	case "stack":
		l.Direction = layout.Stack
	case "spacer":
		l.Grow = 1
	case "text":
		l.Shrink = 1
	case "image":
		l.AlignSelf = layout.AlignStart
	case "button":
		l.Direction, l.Align, l.Justify = layout.Row, layout.AlignCenter, layout.JustifyCenter
	case "input":
		l.Direction, l.Align = layout.Row, layout.AlignCenter
	case "scroll":
		l.Grow, l.Shrink = 1, 1
	case "checkbox", "radio", "switch":
		l.Direction, l.Align, l.Fit = layout.Row, layout.AlignCenter, true
	}
}

func (t *tokens) get(name string) (Value, bool) {
	for ; t != nil; t = t.parent {
		if v, ok := t.values[name]; ok {
			return v, true
		}
	}
	return Value{}, false
}

func colorOf(rgba uint32) Color {
	return Color{R: uint8(rgba >> 24), G: uint8(rgba >> 16), B: uint8(rgba >> 8), A: uint8(rgba)}
}

// apply sets a property. missing is called for tokens that do not exist.
func (c *Computed) apply(p Prop, v Value, parent *Computed, missing func(string)) {
	for depth := 0; v.Kind == KindToken; depth++ {
		t, ok := c.tokens.get(v.Str)
		switch {
		case ok && depth < 16:
			v = t
		case v.More != nil && v.More.Fallback != nil && depth < 16:
			v = *v.More.Fallback
		default:
			missing(v.Str)
			return
		}
	}
	if v.Kind == KindInherit {
		c.inherit(p, parent)
		return
	}
	num := float64(v.Num)
	length := func() float64 {
		if v.Kind == KindEm {
			return num * c.Text.Size
		}
		return num
	}
	color := func(v Value) Color { return c.color(v, missing) }
	gradient := func(v Value) *backend.Gradient {
		g := &backend.Gradient{Angle: float64(v.More.Gradient.Angle)}
		for _, s := range v.More.Gradient.Stops {
			g.Stops = append(g.Stops, backend.GradientStop{Color: color(s.Color), At: float64(s.At)})
		}
		return g
	}
	dimension := func() layout.Dimension {
		switch v.Kind {
		case KindPx, KindEm, KindNumber:
			return layout.Px(length())
		case KindPercent:
			return layout.Percent(num)
		}
		return layout.Dimension{} // auto
	}
	l := &c.Layout
	switch p {
	case Display:
		c.Hidden = v.Num == 1
	case FlexDirection:
		l.Direction = layout.Direction(v.Num)
	case FlexGrow:
		l.Grow = num
	case FlexShrink:
		l.Shrink = num
	case FlexBasis:
		l.Basis = dimension()
	case JustifyContent:
		l.Justify = layout.Justify(v.Num)
	case AlignItems:
		l.Align = layout.Align(v.Num)
	case AlignSelf:
		l.AlignSelf = layout.Align(v.Num)
	case Gap:
		l.Gap = length()
	case Width:
		if l.Fit = v.Kind == KindKeyword; l.Fit {
			l.Width = layout.Dimension{}
			break
		}
		l.Width = dimension()
	case Height:
		l.Height = dimension()
	case MinWidth:
		l.MinWidth = dimension()
	case MinHeight:
		l.MinHeight = dimension()
	case MaxWidth:
		l.MaxWidth = dimension()
	case MaxHeight:
		l.MaxHeight = dimension()
	case PaddingTop:
		l.Padding.Top = length()
	case PaddingRight:
		l.Padding.Right = length()
	case PaddingBottom:
		l.Padding.Bottom = length()
	case PaddingLeft:
		l.Padding.Left = length()
	case MarginTop:
		l.Margin.Top = length()
	case MarginRight:
		l.Margin.Right = length()
	case MarginBottom:
		l.Margin.Bottom = length()
	case MarginLeft:
		l.Margin.Left = length()
	case BorderTopWidth:
		l.Sides.Top = length()
	case BorderTopColor:
		c.SideColors[0] = color(v)
	case BorderRightWidth:
		l.Sides.Right = length()
	case BorderRightColor:
		c.SideColors[1] = color(v)
	case BorderBottomWidth:
		l.Sides.Bottom = length()
	case BorderBottomColor:
		c.SideColors[2] = color(v)
	case BorderLeftWidth:
		l.Sides.Left = length()
	case BorderLeftColor:
		c.SideColors[3] = color(v)
	case Position:
		l.Absolute = v.Num == 1
	case Top:
		l.Top = dimension()
	case Right:
		l.Right = dimension()
	case Bottom:
		l.Bottom = dimension()
	case Left:
		l.Left = dimension()
	case FlexWrap:
		l.Wrap = v.Num == 1
	case AspectRatio:
		l.Aspect = num
	case LineClamp:
		c.LineClamp = int(num)
	case Overflow:
		c.Clip = v.Num == 1
	case BorderWidth:
		l.Border = length()
	case BackgroundColor:
		c.Background = color(v)
	case BackgroundImage:
		c.Gradient = nil
		if v.Kind == KindGradient {
			c.Gradient = gradient(v)
		}
	case BorderImage:
		c.BorderImage = nil
		if v.Kind == KindGradient {
			c.BorderImage = gradient(v)
		}
	case BorderColor:
		c.BorderColor = color(v)
	case BorderRadius:
		c.Radius = length()
	case ShadowProp:
		c.Shadows = nil
		if v.Kind == KindShadows {
			for _, s := range v.More.Shadows {
				c.Shadows = append(c.Shadows, BoxShadow{float64(s.X), float64(s.Y), float64(s.Blur), float64(s.Spread), color(s.Color)})
			}
		}
	case OutlineWidth:
		c.OutlineWidth = length()
	case OutlineColor:
		c.OutlineColor = color(v)
	case OutlineOffset:
		c.OutlineOffset = length()
	case Opacity:
		if v.Kind == KindPercent {
			num /= 100
		}
		c.Opacity = max(0, min(1, num))
	case Isolation:
		c.Isolate = v.Num == 1
	case Filter:
		c.Blur = length()
	case BackdropFilter:
		c.Backdrop = length()
	case BackdropRefraction:
		c.Refract = length()
	case TransformProp:
		c.Transform = Transform{}
		if v.Kind == KindTransform {
			c.Transform = v.More.Transform
		}
	case Cursor:
		c.Cursor = backend.Cursor(v.Num)
	case AccentColor:
		c.AccentColor = color(v)
	case TextColor:
		c.Text.Color, c.ColorSet = color(v), true
	case FontFamily:
		c.Text.Family = v.Str
	case FontSize:
		switch v.Kind {
		case KindEm:
			c.Text.Size = num * parent.Text.Size
		case KindPercent:
			c.Text.Size = num / 100 * parent.Text.Size
		default:
			c.Text.Size = num
		}
	case FontWeight:
		c.Text.Weight = int16(v.Num)
	case FontStyle:
		c.Text.Italic = v.Num == 1
	case LineHeight:
		switch v.Kind {
		case KindPx:
			if c.Text.Size > 0 {
				c.Text.LineHeight = num / c.Text.Size
			}
		case KindPercent:
			c.Text.LineHeight = num / 100
		default:
			c.Text.LineHeight = num
		}
	case TextAlign:
		c.Text.Align = layout.Align(v.Num)
	case TransitionProp:
		c.Transitions = nil
		if v.Kind == KindTransition {
			c.Transitions = v.More.Transitions
		}
	case AnimationProp:
		c.Animations = nil
		if v.Kind == KindAnimation {
			c.Animations = v.More.Animations
		}
	}
}

func (c *Computed) color(v Value, missing func(string)) Color {
	for depth := 0; v.Kind == KindToken; depth++ {
		t, ok := c.tokens.get(v.Str)
		switch {
		case ok && depth < 16:
			v = t
		case v.More != nil && v.More.Fallback != nil && depth < 16:
			v = *v.More.Fallback
		default:
			missing(v.Str)
			return Color{}
		}
	}
	switch v.Kind {
	case KindColor:
		return colorOf(v.RGBA)
	case KindCurrent:
		return c.Text.Color
	}
	return Color{}
}

// inherit takes a property from the parent, whether it is normally inherited or not.
func (c *Computed) inherit(p Prop, from *Computed) {
	switch p {
	case TextColor:
		c.Text.Color, c.ColorSet = from.Text.Color, false
	case FontFamily:
		c.Text.Family = from.Text.Family
	case FontSize:
		c.Text.Size = from.Text.Size
	case FontWeight:
		c.Text.Weight = from.Text.Weight
	case FontStyle:
		c.Text.Italic = from.Text.Italic
	case LineHeight:
		c.Text.LineHeight = from.Text.LineHeight
	case TextAlign:
		c.Text.Align = from.Text.Align
	case Cursor:
		c.Cursor = backend.CursorAuto
	default:
		Copy(c, from, p)
	}
}

// Copy copies a property that can be animated, or all of them for PropNone.
func Copy(dst, src *Computed, p Prop) {
	switch p {
	case BackgroundColor:
		dst.Background = src.Background
	case BackgroundImage:
		dst.Gradient = src.Gradient
	case BorderColor:
		dst.BorderColor = src.BorderColor
	case OutlineColor:
		dst.OutlineColor = src.OutlineColor
	case OutlineWidth:
		dst.OutlineWidth = src.OutlineWidth
	case OutlineOffset:
		dst.OutlineOffset = src.OutlineOffset
	case AccentColor:
		dst.AccentColor = src.AccentColor
	case TextColor:
		dst.Text.Color, dst.ColorSet = src.Text.Color, src.ColorSet
	case Opacity:
		dst.Opacity = src.Opacity
	case TransformProp:
		dst.Transform = src.Transform
	case BorderRadius:
		dst.Radius = src.Radius
	case ShadowProp:
		dst.Shadows = src.Shadows
	case Filter:
		dst.Blur = src.Blur
	case BackdropFilter:
		dst.Backdrop = src.Backdrop
	case BackdropRefraction:
		dst.Refract = src.Refract
	case BorderImage:
		dst.BorderImage = src.BorderImage
	default:
		if f := lengthOf(&dst.Layout, p); f != nil {
			*f = *lengthOf(&src.Layout, p)
		} else if d := dimensionOf(&dst.Layout, p); d != nil {
			*d = *dimensionOf(&src.Layout, p)
		}
	}
}

func lengthOf(l *layout.Style, p Prop) *float64 {
	switch p {
	case Gap:
		return &l.Gap
	case PaddingTop:
		return &l.Padding.Top
	case PaddingRight:
		return &l.Padding.Right
	case PaddingBottom:
		return &l.Padding.Bottom
	case PaddingLeft:
		return &l.Padding.Left
	case MarginTop:
		return &l.Margin.Top
	case MarginRight:
		return &l.Margin.Right
	case MarginBottom:
		return &l.Margin.Bottom
	case MarginLeft:
		return &l.Margin.Left
	case BorderWidth:
		return &l.Border
	case FlexGrow:
		return &l.Grow
	case BorderTopWidth:
		return &l.Sides.Top
	case BorderRightWidth:
		return &l.Sides.Right
	case BorderBottomWidth:
		return &l.Sides.Bottom
	case BorderLeftWidth:
		return &l.Sides.Left
	}
	return nil
}

func dimensionOf(l *layout.Style, p Prop) *layout.Dimension {
	switch p {
	case Width:
		return &l.Width
	case Height:
		return &l.Height
	case MinWidth:
		return &l.MinWidth
	case MinHeight:
		return &l.MinHeight
	case MaxWidth:
		return &l.MaxWidth
	case MaxHeight:
		return &l.MaxHeight
	case FlexBasis:
		return &l.Basis
	case Top:
		return &l.Top
	case Right:
		return &l.Right
	case Bottom:
		return &l.Bottom
	case Left:
		return &l.Left
	}
	return nil
}

// Animatable are the properties that can change gradually.
var Animatable = []Prop{
	BackgroundColor, BackgroundImage, BorderColor, OutlineColor, OutlineWidth, OutlineOffset, AccentColor, TextColor,
	Opacity, TransformProp, BorderRadius, ShadowProp, Filter, BackdropFilter, BackdropRefraction, BorderImage,
	Gap, PaddingTop, PaddingRight, PaddingBottom, PaddingLeft, MarginTop, MarginRight, MarginBottom, MarginLeft,
	BorderWidth, FlexGrow, Width, Height, MinWidth, MinHeight, MaxWidth, MaxHeight, FlexBasis, Top, Right, Bottom, Left,
}

// AffectsLayout reports whether a change of the property moves elements.
func AffectsLayout(p Prop) bool {
	var l layout.Style
	return lengthOf(&l, p) != nil || dimensionOf(&l, p) != nil
}

// Same reports whether two styles have the same value of an animatable property.
func Same(a, b *Computed, p Prop) bool {
	switch p {
	case BackgroundColor:
		return a.Background == b.Background
	case BackgroundImage:
		return a.Gradient == b.Gradient
	case BorderColor:
		return a.BorderColor == b.BorderColor
	case OutlineColor:
		return a.OutlineColor == b.OutlineColor
	case OutlineWidth:
		return a.OutlineWidth == b.OutlineWidth
	case OutlineOffset:
		return a.OutlineOffset == b.OutlineOffset
	case AccentColor:
		return a.AccentColor == b.AccentColor
	case TextColor:
		return a.Text.Color == b.Text.Color
	case Opacity:
		return a.Opacity == b.Opacity
	case TransformProp:
		return a.Transform == b.Transform
	case BorderRadius:
		return a.Radius == b.Radius
	case ShadowProp:
		return sameShadows(a.Shadows, b.Shadows)
	case Filter:
		return a.Blur == b.Blur
	case BackdropFilter:
		return a.Backdrop == b.Backdrop
	case BackdropRefraction:
		return a.Refract == b.Refract
	case BorderImage:
		return a.BorderImage == b.BorderImage
	}
	if f := lengthOf(&a.Layout, p); f != nil {
		return *f == *lengthOf(&b.Layout, p)
	}
	if d := dimensionOf(&a.Layout, p); d != nil {
		return *d == *dimensionOf(&b.Layout, p)
	}
	return true
}

func sameShadows(a, b []BoxShadow) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

// Mix sets a property of dst to the value between a and b at t, where 0 is a and 1 is b.
// Values that cannot be mixed change in the middle.
func Mix(dst, a, b *Computed, p Prop, t float64) {
	num := func(x, y float64) float64 { return x + (y-x)*t }
	switch p {
	case BackgroundColor:
		dst.Background = mixColor(a.Background, b.Background, t)
	case BorderColor:
		dst.BorderColor = mixColor(a.BorderColor, b.BorderColor, t)
	case OutlineColor:
		dst.OutlineColor = mixColor(a.OutlineColor, b.OutlineColor, t)
	case AccentColor:
		dst.AccentColor = mixColor(a.AccentColor, b.AccentColor, t)
	case TextColor:
		dst.Text.Color, dst.ColorSet = mixColor(a.Text.Color, b.Text.Color, t), true
	case OutlineWidth:
		dst.OutlineWidth = max(0, num(a.OutlineWidth, b.OutlineWidth))
	case OutlineOffset:
		dst.OutlineOffset = num(a.OutlineOffset, b.OutlineOffset)
	case Opacity:
		dst.Opacity = max(0, min(1, num(a.Opacity, b.Opacity)))
	case BorderRadius:
		dst.Radius = max(0, num(a.Radius, b.Radius))
	case Filter:
		dst.Blur = max(0, num(a.Blur, b.Blur))
	case BackdropFilter:
		dst.Backdrop = max(0, num(a.Backdrop, b.Backdrop))
	case BackdropRefraction:
		dst.Refract = max(0, num(a.Refract, b.Refract))
	case TransformProp:
		x, y := a.Transform, b.Transform
		mix := func(x, y float32) float32 { return float32(num(float64(x), float64(y))) }
		dst.Transform = Transform{mix(x.X, y.X), mix(x.Y, y.Y), mix(x.ScaleX, y.ScaleX), mix(x.ScaleY, y.ScaleY), mix(x.Rotate, y.Rotate)}
	case ShadowProp:
		// Missing shadows are transparent ones.
		n := max(len(a.Shadows), len(b.Shadows))
		dst.Shadows = make([]BoxShadow, n)
		for i := range n {
			var x, y BoxShadow
			if i < len(a.Shadows) {
				x = a.Shadows[i]
			}
			if i < len(b.Shadows) {
				y = b.Shadows[i]
			}
			dst.Shadows[i] = BoxShadow{num(x.X, y.X), num(x.Y, y.Y), max(0, num(x.Blur, y.Blur)), num(x.Spread, y.Spread), mixColor(x.Color, y.Color, t)}
		}
	default:
		if f := lengthOf(&dst.Layout, p); f != nil {
			*f = num(*lengthOf(&a.Layout, p), *lengthOf(&b.Layout, p))
			return
		}
		if d := dimensionOf(&dst.Layout, p); d != nil {
			if v, ok := layout.MixDimensions(*dimensionOf(&a.Layout, p), *dimensionOf(&b.Layout, p), t); ok {
				*d = v
				return
			}
		}
		from := a
		if t >= 0.5 {
			from = b
		}
		Copy(dst, from, p)
	}
}

// mixColor mixes with premultiplied alpha, so that a transparent color does not
// contribute its hue.
func mixColor(a, b Color, t float64) Color {
	t = max(0, min(1, t))
	aa, ba := float64(a.A)*(1-t), float64(b.A)*t
	alpha := aa + ba
	if alpha <= 0 {
		return Color{}
	}
	ch := func(x, y uint8) uint8 { return uint8((float64(x)*aa+float64(y)*ba)/alpha + 0.5) }
	return Color{R: ch(a.R, b.R), G: ch(a.G, b.G), B: ch(a.B, b.B), A: uint8(alpha + 0.5)}
}

// At evaluates the curve for a progress from 0 to 1.
func (e Easing) At(x float64) float64 {
	if e == (Easing{}) || x <= 0 || x >= 1 {
		return max(0, min(1, x))
	}
	bezier := func(a, b, t float64) float64 {
		u := 1 - t
		return 3*u*u*t*a + 3*u*t*t*b + t*t*t
	}
	// The x coordinate grows with t, so bisection is safe for all valid curves.
	lo, hi := 0.0, 1.0
	for range 24 {
		mid := (lo + hi) / 2
		if bezier(float64(e.X1), float64(e.X2), mid) < x {
			lo = mid
		} else {
			hi = mid
		}
	}
	return bezier(float64(e.Y1), float64(e.Y2), (lo+hi)/2)
}
