//go:build goreactgui_inspector

package style

import (
	"cmp"
	"fmt"
	"maps"
	"slices"
	"strconv"
	"strings"

	"github.com/mcisback/go-react-gui/backend"
)

// This file is only part of applications that are started with the inspector; see package inspector.

// edits are what the inspector changes while the application runs. The stylesheets themselves stay as they are.
type edits struct {
	rules map[*Rule]*ruleEdit
	token map[string]Value
}

type ruleEdit struct {
	list  []EditedDecl
	decls []Decl // those that apply
}

// EditedDecl is a declaration of a rule or an element in the inspector.
type EditedDecl struct {
	Decl
	Off    bool   // does not apply
	Added  bool   // is not in the source
	Before string // the value in the source if that is different, or empty
}

// Effective returns the declarations that apply.
func Effective(list []EditedDecl) (out []Decl) {
	for _, d := range list {
		if !d.Off {
			out = append(out, d.Decl)
		}
	}
	return out
}

func (e *edits) decls(r *Rule) []Decl {
	if x := e.rules[r]; x != nil {
		return x.decls
	}
	return r.Decls
}

// tokens changes the tokens of :root.
func (e *edits) tokens(c *Computed) {
	for name, v := range e.token {
		c.tokens.values[name] = v
	}
	c.deriveShades(e.token)
}

// RuleDecls returns the declarations of a rule with all changes.
func (t *Theme) RuleDecls(r *Rule) []EditedDecl {
	if x := t.edits.rules[r]; x != nil {
		return slices.Clone(x.list)
	}
	list := make([]EditedDecl, len(r.Decls))
	for i, d := range r.Decls {
		list[i] = EditedDecl{Decl: d}
	}
	return list
}

// EditRule changes the declarations of a rule for all elements that it applies to. nil restores the source.
func (t *Theme) EditRule(r *Rule, list []EditedDecl) {
	t.change(func() {
		if list == nil {
			delete(t.edits.rules, r)
			return
		}
		if t.edits.rules == nil {
			t.edits.rules = map[*Rule]*ruleEdit{}
		}
		t.edits.rules[r] = &ruleEdit{list, Effective(list)}
	})
}

// HasRule reports whether a rule still belongs to the theme. That ends when its stylesheet is loaded again.
func (t *Theme) HasRule(r *Rule, e *Element) bool {
	for _, s := range t.sheetsOf(e) {
		for i := range s.Rules {
			if &s.Rules[i] == r {
				return true
			}
		}
	}
	return false
}

// EditToken changes a token of :root. nil restores it.
func (t *Theme) EditToken(name string, v *Value) {
	t.change(func() {
		if v == nil {
			delete(t.edits.token, name)
			return
		}
		if t.edits.token == nil {
			t.edits.token = map[string]Value{}
		}
		t.edits.token[name] = *v
	})
}

// TokenInfo is a token of :root.
type TokenInfo struct {
	Name, Value, Resolved string
	Color                 Color
	Kind                  Kind // of the value in the end
	Changed               bool
}

// Tokens describes the tokens that rules refer to, also through other tokens.
func (t *Theme) Tokens(w Window, rules []MatchedRule) (out []TokenInfo) {
	root := t.Root(w)
	seen := map[string]bool{}
	var visit func(v Value)
	visit = func(v Value) {
		if v.Kind == KindToken && !seen[v.Str] {
			seen[v.Str] = true
			if x, ok := root.tokens.values[v.Str]; ok {
				_, changed := t.edits.token[v.Str]
				i := TokenInfo{Name: v.Str, Value: x.text(PropNone), Changed: changed}
				last := root.resolve(x)
				i.Kind = last.Kind
				if last.Kind == KindColor {
					i.Color = colorOf(last.RGBA)
				}
				if x.Kind == KindToken {
					i.Resolved = last.text(PropNone)
				}
				out = append(out, i)
				visit(x)
			}
		}
		if v.More != nil {
			if v.More.Fallback != nil {
				visit(*v.More.Fallback)
			}
			for _, s := range v.More.Shadows {
				visit(s.Color)
			}
			if v.More.Gradient != nil {
				for _, s := range v.More.Gradient.Stops {
					visit(s.Color)
				}
			}
		}
	}
	for _, r := range rules {
		for _, d := range r.Decls {
			visit(d.Raw)
		}
	}
	return out
}

// AllTokens describes all tokens of :root, in alphabetical order.
func (t *Theme) AllTokens(w Window) []TokenInfo {
	var all MatchedRule
	for _, name := range slices.Sorted(maps.Keys(t.Root(w).tokens.values)) {
		all.Decls = append(all.Decls, MatchedDecl{Raw: Value{Kind: KindToken, Str: name}})
	}
	out := t.Tokens(w, []MatchedRule{all})
	slices.SortFunc(out, func(a, b TokenInfo) int { return cmp.Compare(a.Name, b.Name) })
	return out
}

// resolve follows tokens to a value.
func (c *Computed) resolve(v Value) Value {
	for depth := 0; v.Kind == KindToken && depth < 16; depth++ {
		next, ok := c.tokens.get(v.Str)
		if !ok {
			if v.More == nil || v.More.Fallback == nil {
				break
			}
			next = *v.More.Fallback
		}
		v = next
	}
	return v
}

// With returns the style with other declarations on top. plain is the style without what the code says, from which
// properties come back whose value in the code is turned off.
func (c *Computed) With(list []EditedDecl, plain, parent *Computed) *Computed {
	x := *c
	for _, d := range list {
		if !d.Off && d.Token == "" {
			x.apply(d.Prop, d.Value, parent, func(string) {})
		} else if d.Off && !d.Added {
			x.restore(d.Prop, plain)
		}
	}
	return &x
}

func (c *Computed) restore(p Prop, from *Computed) {
	l, o := &c.Layout, &from.Layout
	switch p {
	case Display:
		c.Hidden = from.Hidden
	case FlexDirection:
		l.Direction = o.Direction
	case JustifyContent:
		l.Justify = o.Justify
	case AlignItems:
		l.Align = o.Align
	case AlignSelf:
		l.AlignSelf = o.AlignSelf
	case FlexWrap:
		l.Wrap = o.Wrap
	case FlexShrink:
		l.Shrink = o.Shrink
	case Position:
		l.Absolute = o.Absolute
	case AspectRatio:
		l.Aspect = o.Aspect
	case LineClamp:
		c.LineClamp = from.LineClamp
	case BorderTopWidth:
		l.Sides.Top = o.Sides.Top
	case BorderRightWidth:
		l.Sides.Right = o.Sides.Right
	case BorderBottomWidth:
		l.Sides.Bottom = o.Sides.Bottom
	case BorderLeftWidth:
		l.Sides.Left = o.Sides.Left
	case FontFamily, FontSize, FontWeight, FontStyle, LineHeight, TextAlign:
		c.inherit(p, from)
	case TextColor:
		c.Text.Color, c.ColorSet = from.Text.Color, from.ColorSet
	default:
		Copy(c, from, p)
	}
}

// MatchedRule is a rule that applies to an element.
type MatchedRule struct {
	Rule     *Rule
	Selector string
	Sheet    string // the name of the stylesheet
	From     string // theme, application, component, override or this element
	Media    string
	Decls    []MatchedDecl
}

// MatchedDecl is a declaration of a rule that applies.
type MatchedDecl struct {
	Name, Value string
	Resolved    string // the value of the tokens in Value, if there are any
	Color       Color  // if it is one
	Overridden  bool   // by a rule with a higher priority
	Raw         Value
	EditedDecl
}

// sheetsOf returns the stylesheets that can apply to an element.
func (t *Theme) sheetsOf(e *Element) (out []*Sheet) {
	t.mu.Lock()
	sheets, overrides := t.sheets, t.overrides
	t.mu.Unlock()
	out = append(out, sheets...)
	for s := e.Scope; s != nil; s = s.Parent {
		for _, o := range append([]*Sheet{s.Def.Sheet, s.Override}, overrides[s.Def.Name].sheets...) {
			if o != nil {
				out = append(out, o)
			}
		}
	}
	return out
}

// Inspect returns the rules that apply to an element with the computed style c, the most important one first.
func (t *Theme) Inspect(e *Element, w Window, c *Computed) (out []MatchedRule) {
	t.prepare()
	names := map[*Rule]string{}
	for _, s := range t.sheetsOf(e) {
		for i := range s.Rules {
			names[&s.Rules[i]] = s.Name
		}
	}
	set := map[string]bool{}
	for _, m := range slices.Backward(t.candidatesOf(e).list) {
		if !t.holds(m.media, w) || !m.selector.matches(e, e.scopeAt(m.depth)) {
			continue
		}
		from := map[uint64]string{
			layerTheme: "theme", layerApp: "application", layerComponent: "component", layerOverride: "override", layerInstance: "this element",
		}[m.priority>>60]
		r := MatchedRule{Rule: m.rule, Selector: m.selector.String(), Sheet: names[m.rule], From: from, Media: m.media.String()}
		for _, d := range t.RuleDecls(m.rule) {
			r.Decls = append(r.Decls, c.Describe(d))
		}
		// Within a rule, the last one counts.
		for i := len(r.Decls) - 1; i >= 0; i-- {
			if d := &r.Decls[i]; !d.Off {
				d.Overridden = set[d.Name]
				set[d.Name] = true
			}
		}
		if len(r.Decls) > 0 || len(m.rule.Decls) > 0 {
			out = append(out, r)
		}
	}
	return out
}

// Props returns all properties.
func Props() (out []Prop) {
	for p := PropNone + 1; p < propCount; p++ {
		out = append(out, p)
	}
	return out
}

// Describe writes a declaration as in a stylesheet.
func (c *Computed) Describe(d EditedDecl) MatchedDecl {
	name := d.Token
	if name == "" {
		name = d.Prop.String()
	}
	x := MatchedDecl{Name: name, Value: d.Value.text(d.Prop), Raw: d.Value, EditedDecl: d}
	v := c.resolve(d.Value)
	if d.Value.Kind == KindToken {
		x.Resolved = v.text(d.Prop)
	}
	switch v.Kind {
	case KindColor:
		x.Color = colorOf(v.RGBA)
	case KindCurrent:
		x.Color = c.Text.Color
	}
	return x
}

// Text writes the value of a declaration as in a stylesheet.
func (d Decl) Text() string { return d.Value.text(d.Prop) }

func number(v float32) string { return strconv.FormatFloat(float64(v), 'f', -1, 32) }

// text writes a value as in a stylesheet.
func (v Value) text(p Prop) string {
	switch v.Kind {
	case KindNone:
		switch p {
		case PropNone, BorderImage, BackgroundImage, ShadowProp, TransformProp, TransitionProp, AnimationProp:
			return "none"
		}
		return "auto"
	case KindKeyword:
		return keyword(p, v.Num)
	case KindNumber:
		return number(v.Num)
	case KindPx, KindEm:
		s := number(v.Num) + map[Kind]string{KindPx: "px", KindEm: "em"}[v.Kind]
		if v.Num == 0 {
			s = "0"
		}
		if p == Filter || p == BackdropFilter {
			return "blur(" + s + ")"
		}
		return s
	case KindPercent:
		return number(v.Num) + "%"
	case KindColor:
		return ColorText(colorOf(v.RGBA))
	case KindCurrent:
		return "currentColor"
	case KindToken:
		if v.More != nil && v.More.Fallback != nil {
			return "var(" + v.Str + ", " + v.More.Fallback.text(p) + ")"
		}
		return "var(" + v.Str + ")"
	case KindString:
		return cmp.Or(v.Str, "system-ui")
	case KindInherit:
		return "inherit"
	case KindShadows:
		var all []string
		for _, s := range v.More.Shadows {
			one := number(s.X) + "px " + number(s.Y) + "px " + number(s.Blur) + "px "
			if s.Spread != 0 {
				one += number(s.Spread) + "px "
			}
			all = append(all, one+s.Color.text(p))
		}
		return cmp.Or(strings.Join(all, ", "), "none")
	case KindGradient:
		all := []string{number(v.More.Gradient.Angle) + "deg"}
		for _, s := range v.More.Gradient.Stops {
			all = append(all, s.Color.text(p)+" "+number(s.At*100)+"%")
		}
		return "linear-gradient(" + strings.Join(all, ", ") + ")"
	case KindTransform:
		t := v.More.Transform
		var all []string
		if t.X != 0 || t.Y != 0 {
			all = append(all, "translate("+number(t.X)+"px, "+number(t.Y)+"px)")
		}
		if t.Rotate != 0 {
			all = append(all, "rotate("+number(t.Rotate)+"deg)")
		}
		if t.ScaleX != 0 || t.ScaleY != 0 {
			all = append(all, "scale("+number(1+t.ScaleX)+", "+number(1+t.ScaleY)+")")
		}
		return cmp.Or(strings.Join(all, " "), "none")
	case KindTransition:
		var all []string
		for _, x := range v.More.Transitions {
			all = append(all, cmp.Or(x.Prop.String(), "all")+times(x.Duration, x.Delay, x.Easing))
		}
		return cmp.Or(strings.Join(all, ", "), "none")
	case KindAnimation:
		var all []string
		for _, x := range v.More.Animations {
			s := x.Name + times(x.Duration, x.Delay, x.Easing)
			if x.Iterations < 0 {
				s += " infinite"
			} else if x.Iterations != 1 {
				s += " " + number(x.Iterations)
			}
			s += [...]string{"", " reverse", " alternate", " alternate-reverse"}[x.Direction]
			if x.Forwards {
				s += " forwards"
			}
			if x.Backwards {
				s += " backwards"
			}
			all = append(all, s)
		}
		return cmp.Or(strings.Join(all, ", "), "none")
	}
	return "?"
}

func times(duration, delay float32, e Easing) string {
	s := " " + number(duration) + "ms"
	switch e {
	case Easing{X1: .25, Y1: .1, X2: .25, Y2: 1}: // ease, which needs no mention
	case Easing{}:
		s += " linear"
	default:
		s += " cubic-bezier(" + number(e.X1) + ", " + number(e.Y1) + ", " + number(e.X2) + ", " + number(e.Y2) + ")"
	}
	if delay != 0 {
		s += " " + number(delay) + "ms"
	}
	return s
}

func keyword(p Prop, v float32) string {
	pick := func(list ...string) string {
		if i := int(v); i >= 0 && i < len(list) && list[i] != "" {
			return list[i]
		}
		return number(v)
	}
	switch p {
	case Display:
		return pick("flex", "none")
	case FlexDirection:
		return pick("column", "row", "stack")
	case JustifyContent:
		return pick("flex-start", "center", "flex-end", "space-between", "space-around", "space-evenly")
	case AlignItems, AlignSelf:
		return pick("auto", "stretch", "flex-start", "center", "flex-end")
	case TextAlign:
		return pick("left", "left", "left", "center", "right")
	case Overflow:
		return pick("visible", "hidden")
	case Position:
		return pick("relative", "absolute")
	case FlexWrap:
		return pick("nowrap", "wrap")
	case Isolation:
		return pick("auto", "isolate")
	case FontStyle:
		return pick("normal", "italic")
	case Width:
		return "fit-content"
	case Cursor:
		return CursorText(backend.Cursor(v))
	}
	return number(v)
}

// CursorText returns the name of a cursor in stylesheets.
func CursorText(c backend.Cursor) string {
	return cmp.Or(map[backend.Cursor]string{
		backend.CursorDefault: "default", backend.CursorPointer: "pointer", backend.CursorText: "text", backend.CursorCrosshair: "crosshair",
		backend.CursorNotAllowed: "not-allowed", backend.CursorResizeHorizontal: "ew-resize", backend.CursorResizeVertical: "ns-resize", backend.CursorMove: "move",
	}[c], "auto")
}

// ColorText writes a color as in a stylesheet.
func ColorText(c Color) string {
	switch c.A {
	case 255:
		return fmt.Sprintf("#%02x%02x%02x", c.R, c.G, c.B)
	case 0:
		return "transparent"
	}
	// As few digits as possible, but so many that they mean the same.
	alpha := ""
	for digits := 1; digits <= 3; digits++ {
		alpha = strconv.FormatFloat(float64(c.A)/255, 'f', digits, 64)
		if a, err := strconv.ParseFloat(alpha, 64); err == nil && c.WithAlpha(a).A == c.A {
			break
		}
	}
	return fmt.Sprintf("rgba(%d, %d, %d, %s)", c.R, c.G, c.B, alpha)
}

// StateNames lists states as in a stylesheet.
func StateNames(s State) (out []string) {
	for i, name := range [...]string{
		"hover", "active", "focus", "focus-visible", "focus-within", "disabled", "checked", "selected", "indeterminate", "invalid", "read-only",
		"dragging", "drop-ready", "drop-over",
	} {
		if s&(1<<i) != 0 {
			out = append(out, name)
		}
	}
	return out
}

func (s Selector) String() string {
	var b strings.Builder
	for i := range s {
		if i > 0 {
			b.WriteByte(' ')
			if s[i].Child {
				b.WriteString("> ")
			}
		}
		b.WriteString(s[i].String())
	}
	return b.String()
}

func (c *Compound) String() string {
	var b strings.Builder
	if c.Root {
		b.WriteString(":root")
	}
	if c.Host {
		b.WriteString(":host")
	}
	b.WriteString(c.Name)
	if c.ID != "" {
		b.WriteString("#" + c.ID)
	}
	for _, x := range c.Classes {
		b.WriteString("." + x)
	}
	for _, x := range StateNames(c.States) {
		b.WriteString(":" + x)
	}
	for i := range c.Not {
		b.WriteString(":not(" + c.Not[i].String() + ")")
	}
	if c.Part != "" {
		b.WriteString("::part(" + c.Part + ")")
		for _, x := range c.PartClasses {
			b.WriteString("." + x)
		}
		for _, x := range StateNames(c.PartStates) {
			b.WriteString(":" + x)
		}
	}
	if b.Len() == 0 {
		return "*"
	}
	return b.String()
}

func (m Media) String() string {
	var all []string
	for _, q := range m {
		var c []string
		add := func(on bool, s string) {
			if on {
				c = append(c, s)
			}
		}
		for _, x := range [...]struct {
			v    float32
			name string
		}{{q.MinWidth, "min-width"}, {q.MaxWidth, "max-width"}, {q.MinHeight, "min-height"}, {q.MaxHeight, "max-height"}} {
			add(x.v > 0, "("+x.name+": "+number(x.v)+"px)")
		}
		add(q.Landscape, "(orientation: landscape)")
		add(q.Portrait, "(orientation: portrait)")
		add(q.Dark, "(prefers-color-scheme: dark)")
		add(q.Light, "(prefers-color-scheme: light)")
		add(q.ReducedMotion, "(prefers-reduced-motion: reduce)")
		add(q.FullMotion, "(prefers-reduced-motion: no-preference)")
		add(q.MoreContrast, "(prefers-contrast: more)")
		all = append(all, strings.Join(c, " and "))
	}
	return strings.Join(all, ", ")
}
