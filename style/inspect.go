//go:build goreactgui_inspector

package style

import (
	"cmp"
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/mcisback/go-react-gui/backend"
)

// This file is only part of applications that are started with the inspector; see package inspector.

// MatchedRule is a rule that applies to an element.
type MatchedRule struct {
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
}

// Inspect returns the rules that apply to an element with the computed style c, the most important one first.
func (t *Theme) Inspect(e *Element, w Window, c *Computed) (out []MatchedRule) {
	t.prepare()
	names := map[*Rule]string{}
	note := func(s *Sheet) {
		if s != nil {
			for i := range s.Rules {
				names[&s.Rules[i]] = s.Name
			}
		}
	}
	t.mu.Lock()
	sheets, overrides := t.sheets, t.overrides
	t.mu.Unlock()
	for _, s := range sheets {
		note(s)
	}
	for s := e.Scope; s != nil; s = s.Parent {
		note(s.Def.Sheet)
		note(s.Override)
		for _, o := range overrides[s.Def.Name].sheets {
			note(o)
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
		r := MatchedRule{Selector: m.selector.String(), Sheet: names[m.rule], From: from, Media: m.media.String()}
		for _, d := range m.rule.Decls {
			name := d.Token
			if name == "" {
				name = d.Prop.String()
			}
			x := MatchedDecl{Name: name, Value: d.Value.text(d.Prop)}
			v := d.Value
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
			if d.Value.Kind == KindToken {
				x.Resolved = v.text(d.Prop)
			}
			switch v.Kind {
			case KindColor:
				x.Color = colorOf(v.RGBA)
			case KindCurrent:
				x.Color = c.Text.Color
			}
			r.Decls = append(r.Decls, x)
		}
		// Within a rule, the last one counts.
		for i := len(r.Decls) - 1; i >= 0; i-- {
			r.Decls[i].Overridden = set[r.Decls[i].Name]
			set[r.Decls[i].Name] = true
		}
		if len(r.Decls) > 0 {
			out = append(out, r)
		}
	}
	return out
}

func number(v float32) string { return strconv.FormatFloat(float64(v), 'f', -1, 32) }

// text writes a value as in a stylesheet.
func (v Value) text(p Prop) string {
	switch v.Kind {
	case KindNone:
		if p == BorderImage || p == BackgroundImage {
			return "none"
		}
		return "auto"
	case KindKeyword:
		return keyword(p, v.Num)
	case KindNumber:
		return number(v.Num)
	case KindPx:
		if v.Num == 0 {
			return "0"
		}
		return number(v.Num) + "px"
	case KindPercent:
		return number(v.Num) + "%"
	case KindEm:
		return number(v.Num) + "em"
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
			all = append(all, cmp.Or(x.Prop.String(), "all")+" "+number(x.Duration)+"ms")
		}
		return cmp.Or(strings.Join(all, ", "), "none")
	case KindAnimation:
		var all []string
		for _, x := range v.More.Animations {
			all = append(all, x.Name+" "+number(x.Duration)+"ms")
		}
		return cmp.Or(strings.Join(all, ", "), "none")
	}
	return "?"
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
	return fmt.Sprintf("rgba(%d, %d, %d, %s)", c.R, c.G, c.B, strconv.FormatFloat(float64(c.A)/255, 'f', 2, 64))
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
