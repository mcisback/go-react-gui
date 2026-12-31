package stylecompiler

import (
	"cmp"
	"errors"
	"fmt"
	"os"
	"slices"
	"strings"

	"github.com/mcisback/go-react-gui/style"
)

// Diagnostic is a problem in a stylesheet.
type Diagnostic struct {
	Position
	Message, Note string
}

func (d Diagnostic) Error() string {
	s := fmt.Sprintf("%s\n\nerror: %s", d.Position, d.Message)
	if d.Note != "" {
		s += "\n" + d.Note
	}
	return s
}

// Errors are all problems found in a file.
type Errors []Diagnostic

func (e Errors) Error() string {
	parts := make([]string, len(e))
	for i, d := range e {
		parts[i] = d.Error()
	}
	return strings.Join(parts, "\n\n")
}

// CompileFile compiles an SCSS or CSS file.
func CompileFile(file string, o Options) (*style.Sheet, error) {
	src, err := os.ReadFile(file)
	if err != nil {
		return nil, err
	}
	return Compile(file, src, o)
}

// Compile compiles source code. The file name selects the language and is used for
// messages and relative imports.
func Compile(file string, src []byte, o Options) (*style.Sheet, error) {
	out, err := runSass(file, src, o)
	if err != nil {
		return nil, err
	}
	c := &compiler{out: out, sheet: &style.Sheet{Name: file}}
	starts := []int{0}
	for i := range len(out.css) {
		if out.css[i] == '\n' {
			starts = append(starts, i+1)
		}
	}
	c.lines = starts
	var root block
	parseBlocks(out.css, 0, &root)
	for _, d := range root.decls {
		c.report(d.at, "unexpected %q outside of a rule", d.name)
	}
	c.blocks(root.blocks, 0)
	if len(c.errs) > 0 {
		slices.SortStableFunc(c.errs, func(a, b Diagnostic) int {
			return cmp.Or(cmp.Compare(a.File, b.File), cmp.Compare(a.Line, b.Line), cmp.Compare(a.Col, b.Col))
		})
		// A mixin or loop may repeat the same mistake.
		return nil, Errors(slices.Compact(c.errs))
	}
	return c.sheet, nil
}

type compiler struct {
	out   *output
	lines []int
	sheet *style.Sheet
	errs  Errors
}

func (c *compiler) position(at int) Position {
	line, _ := slices.BinarySearch(c.lines, at+1)
	line--
	return c.out.pos(line, at-c.lines[line])
}

func (c *compiler) add(p *problem) {
	c.errs = append(c.errs, Diagnostic{c.position(p.at), p.msg, p.note})
}

func (c *compiler) report(at int, format string, args ...any) { c.add(fail(at, format, args...)) }

func (c *compiler) blocks(list []block, media int) {
	for i := range list {
		b := &list[i]
		if !strings.HasPrefix(b.prelude, "@") {
			c.rule(b, media)
			continue
		}
		name, rest, _ := strings.Cut(b.prelude[1:], " ")
		restAt := b.at + 2 + len(name)
		switch name {
		case "media":
			if media != 0 {
				c.report(b.at, "media queries cannot be nested in the compiled CSS")
				continue
			}
			m, err := parseMedia(rest, restAt)
			if err != nil {
				c.add(err)
				continue
			}
			c.sheet.Media = append(c.sheet.Media, m)
			c.blocks(b.blocks, len(c.sheet.Media))
		case "keyframes":
			c.keyframes(strings.TrimSpace(rest), b)
		default:
			c.add(&problem{b.at, fmt.Sprintf("unsupported rule \"@%s\"", name), "Supported are @media and @keyframes."})
		}
	}
}

func (c *compiler) rule(b *block, media int) {
	sel, err := parseSelectors(b.prelude, b.at)
	if err != nil {
		c.add(err)
		return
	}
	for _, n := range b.blocks {
		c.report(n.at, "nested rules need SCSS")
	}
	r := style.Rule{Selectors: sel, Media: media, Layer: style.LayerApp}
	if c.position(b.at).builtin() {
		r.Layer = style.LayerTheme
	}
	r.Decls = c.declarations(b.decls)
	if len(r.Decls) > 0 {
		c.sheet.Rules = append(c.sheet.Rules, r)
	}
}

func (c *compiler) keyframes(name string, b *block) {
	k := style.Keyframes{Name: strings.Trim(name, `"'`)}
	for i := range b.blocks {
		f := &b.blocks[i]
		decls := c.declarations(f.decls)
		for _, d := range decls {
			if d.Token == "" && !animatable(d.Prop) {
				c.report(f.at, "%s cannot be animated", d.Prop)
			}
		}
		for at := range strings.SplitSeq(f.prelude, ",") {
			at = strings.TrimSpace(at)
			pos := float32(0)
			switch at {
			case "from":
			case "to":
				pos = 1
			default:
				v, unit, ok := number(at)
				if !ok || unit != "%" || v < 0 || v > 100 {
					c.report(f.at, "invalid position %q in keyframes", at)
				}
				pos = v / 100
			}
			k.Frames = append(k.Frames, style.Frame{At: pos, Decls: decls})
		}
	}
	slices.SortStableFunc(k.Frames, func(a, b style.Frame) int { return cmp.Compare(a.At, b.At) })
	c.sheet.Keyframes = append(c.sheet.Keyframes, k)
}

func (c *compiler) declarations(list []declaration) (out []style.Decl) {
	for _, d := range list {
		if strings.HasPrefix(d.name, "--") {
			v, err := customProperty(d)
			if err != nil {
				c.add(err)
				continue
			}
			out = append(out, style.Decl{Token: d.name, Value: v})
			continue
		}
		if strings.Contains(d.value, "!important") {
			c.add(&problem{d.valueAt, "!important is not supported", "The layers of the cascade decide about priority; see docs/styling.md."})
			continue
		}
		decls, err := parseDeclaration(strings.ToLower(d.name), d)
		if err != nil {
			c.add(err)
			continue
		}
		out = append(out, decls...)
	}
	return out
}

// customProperty parses the value of a custom property, whose type follows from its form.
func customProperty(d declaration) (style.Value, *problem) {
	p := func() *parser { return newParser(d.value, d.valueAt) }
	if q := p(); q.isNone() {
		return style.Value{}, nil
	} else if !q.done() {
		if q.peek().kind == tokFunc && q.peek().text == "linear-gradient" {
			return q.gradient()
		}
		v, err := q.single()
		if err != nil {
			return v, err
		}
		if q.space(); q.done() {
			if v.Kind == style.KindString {
				if f, ok := families[strings.ToLower(v.Str)]; ok {
					v.Str = f
				}
			}
			return v, nil
		}
		if strings.HasPrefix(d.value, "\"") || v.Kind == style.KindString {
			return fontFamily(p())
		}
	}
	return p().shadows()
}

func fontFamily(p *parser) (style.Value, *problem) {
	// The first name counts, since missing characters are taken from all other
	// fonts anyway.
	v, err := p.single()
	if err != nil {
		return v, err
	}
	if v.Kind == style.KindToken {
		return v, nil
	}
	for !p.done() && p.peek().kind != tokPunct {
		if t := p.next(); t.kind == tokIdent {
			v.Str += " " + t.text
		}
	}
	if f, ok := families[strings.ToLower(v.Str)]; ok {
		v.Str = f
	}
	v.Kind = style.KindString
	return v, nil
}

var shorthands = map[string][]string{
	"padding":       {"padding-top", "padding-right", "padding-bottom", "padding-left"},
	"margin":        {"margin-top", "margin-right", "margin-bottom", "margin-left"},
	"border":        {"border-width", "border-color", "border-image"},
	"border-top":    {"border-top-width", "border-top-color"},
	"border-right":  {"border-right-width", "border-right-color"},
	"border-bottom": {"border-bottom-width", "border-bottom-color"},
	"border-left":   {"border-left-width", "border-left-color"},
	"outline":       {"outline-width", "outline-color"},
	"background":    {"background-color", "background-image"},
	"inset":         {"top", "right", "bottom", "left"},
	"flex":          {"flex-grow", "flex-shrink", "flex-basis"},
	"border-style":  {},
	// The two parts of its value are kept separately.
	"backdrop-filter": {"backdrop-filter", "backdrop-refraction"},
}

func longhands(name string) []string {
	if l, ok := shorthands[name]; ok {
		return l
	}
	return []string{name}
}

// hints explain why common CSS is missing.
var hints = map[string]string{
	"grid":       "The current layout engine does not support CSS grid layout.",
	"float":      "Use a row instead.",
	"z-index":    "Later elements are always above earlier ones.",
	"font":       "Set font-size, font-weight and font-family separately.",
	"overflow-x": "Use overflow.", "overflow-y": "Use overflow.",
}

func parseDeclaration(name string, d declaration) ([]style.Decl, *problem) {
	p := newParser(d.value, d.valueAt)
	one := func(prop style.Prop, v style.Value, err *problem) ([]style.Decl, *problem) {
		if err != nil {
			return nil, err
		}
		if p.space(); !p.done() {
			return nil, fail(p.peek().at, "unexpected %q in the value of %s", p.peek().text, name)
		}
		return []style.Decl{{Prop: prop, Value: v}}, nil
	}
	values := func() (out []style.Value, err *problem) {
		for p.space(); !p.done(); p.space() {
			v, err := p.single()
			if err != nil {
				return nil, err
			}
			out = append(out, v)
		}
		return out, nil
	}
	invalid := func(want string) *problem {
		return fail(d.valueAt, "invalid value %q for %s, which needs %s", d.value, name, want)
	}

	switch name {
	case "padding", "margin", "inset":
		v, err := values()
		if err != nil {
			return nil, err
		}
		if len(v) == 0 || len(v) > 4 || slices.ContainsFunc(v, func(v style.Value) bool { return !isLength(v) }) {
			return nil, invalid("one to four lengths")
		}
		sides := [4]style.Value{v[0], v[0], v[0], v[0]}
		if len(v) > 1 {
			sides[1], sides[3] = v[1], v[1]
		}
		if len(v) > 2 {
			sides[2] = v[2]
		}
		if len(v) > 3 {
			sides[3] = v[3]
		}
		var out []style.Decl
		for i, n := range shorthands[name] {
			out = append(out, style.Decl{Prop: style.PropByName(n), Value: sides[i]})
		}
		return out, nil
	case "border", "outline", "border-top", "border-right", "border-bottom", "border-left":
		v, err := values()
		if err != nil {
			return nil, err
		}
		width, color := style.PropByName(name+"-width"), style.PropByName(name+"-color")
		if len(v) == 1 && (v[0].Kind == style.KindString && v[0].Str == "none" || v[0].Kind == style.KindNumber && v[0].Num == 0) {
			return []style.Decl{{Prop: width, Value: style.Value{Kind: style.KindPx}}}, nil
		}
		w, col := style.Value{Kind: style.KindPx, Num: 3}, style.Value{Kind: style.KindCurrent}
		haveWidth := false
		for _, x := range v {
			switch {
			case x.Kind == style.KindString && x.Str == "solid":
			case x.Kind == style.KindString && (x.Str == "dashed" || x.Str == "dotted" || x.Str == "double"):
				return nil, fail(d.valueAt, "only solid lines are supported")
			case isLength(x) && !haveWidth && (x.Kind != style.KindToken || len(v) > 1 && x == v[0]):
				w, haveWidth = x, true
			case isColor(x):
				col = x
			default:
				return nil, invalid("a width, \"solid\" and a color")
			}
		}
		out := []style.Decl{{Prop: width, Value: w}, {Prop: color, Value: col}}
		if name == "border" { // a gradient would hide the color
			out = append(out, style.Decl{Prop: style.BorderImage})
		}
		return out, nil
	case "border-style", "outline-style":
		if d.value == "solid" {
			return nil, nil
		}
		if d.value == "none" {
			return []style.Decl{{Prop: style.PropByName(strings.TrimSuffix(name, "style") + "width"), Value: style.Value{Kind: style.KindPx}}}, nil
		}
		return nil, fail(d.valueAt, "only solid lines are supported")
	case "background":
		if t := p.peek(); t.kind == tokFunc && t.text == "linear-gradient" {
			v, err := p.gradient()
			return one(style.BackgroundImage, v, err)
		}
		if p.isNone() {
			return []style.Decl{{Prop: style.BackgroundColor, Value: style.Value{Kind: style.KindColor}}, {Prop: style.BackgroundImage}}, nil
		}
		v, err := p.single()
		if err == nil && !isColor(v) {
			err = invalid("a color or linear-gradient()")
		}
		out, err := one(style.BackgroundColor, v, err)
		if err != nil {
			return nil, err
		}
		return append(out, style.Decl{Prop: style.BackgroundImage}), nil
	case "flex":
		v, err := values()
		if err != nil {
			return nil, err
		}
		num := func(n float32) style.Value { return style.Value{Kind: style.KindNumber, Num: n} }
		zero := style.Value{Kind: style.KindPx}
		out := []style.Decl{{Prop: style.FlexGrow, Value: num(0)}, {Prop: style.FlexShrink, Value: num(1)}, {Prop: style.FlexBasis, Value: zero}}
		switch {
		case d.value == "none":
			out[1].Value, out[2].Value = num(0), style.Value{}
		case d.value == "auto":
			out[0].Value, out[2].Value = num(1), style.Value{}
		case len(v) > 0 && len(v) <= 3:
			n := 0
			for _, x := range v {
				if x.Kind == style.KindNumber && n < 2 {
					out[n].Value = x
					n++
				} else if x.Kind == style.KindString && x.Str == "auto" {
					out[2].Value = style.Value{}
				} else if isLength(x) || x.Kind == style.KindPercent {
					out[2].Value = x
				} else {
					return nil, invalid("numbers and a length")
				}
			}
		default:
			return nil, invalid("numbers and a length")
		}
		return out, nil
	case "box-shadow":
		if t := p.peek(); t.kind == tokFunc && t.text == "var" {
			v, err := p.single()
			if p.space(); p.done() {
				return one(style.ShadowProp, v, err)
			}
			p = newParser(d.value, d.valueAt)
		}
		v, err := p.shadows()
		return one(style.ShadowProp, v, err)
	case "background-image":
		if t := p.peek(); t.kind == tokFunc && t.text == "var" {
			v, err := p.single()
			return one(style.BackgroundImage, v, err)
		}
		v, err := p.gradient()
		return one(style.BackgroundImage, v, err)
	case "transform":
		v, err := p.transform()
		return one(style.TransformProp, v, err)
	case "border-image":
		if t := p.peek(); t.kind == tokFunc && t.text == "var" {
			v, err := p.single()
			return one(style.BorderImage, v, err)
		}
		v, err := p.gradient()
		if p.space(); err == nil && p.peek().kind == tokNumber {
			// The usual "1" after the gradient, which says which part of a picture belongs to the border.
			if t := p.next(); t.text != "1" {
				return nil, &problem{t.at, "unsupported border-image", "Write only a gradient, or a gradient and 1."}
			}
		}
		return one(style.BorderImage, v, err)
	case "filter":
		v, _, err := p.filter(false)
		return one(style.Filter, v, err)
	case "backdrop-filter":
		blur, refraction, err := p.filter(true)
		if err != nil {
			return nil, err
		}
		out, err := one(style.BackdropFilter, blur, nil)
		if err != nil {
			return nil, err
		}
		return append(out, style.Decl{Prop: style.BackdropRefraction, Value: refraction}), nil
	case "transition":
		v, err := p.transitions()
		return one(style.TransitionProp, v, err)
	case "animation":
		v, err := p.animations()
		return one(style.AnimationProp, v, err)
	case "font-family":
		v, err := fontFamily(p)
		if err != nil {
			return nil, err
		}
		return []style.Decl{{Prop: style.FontFamily, Value: v}}, nil
	}

	prop := style.PropByName(name)
	if prop == style.PropNone {
		key := name
		if strings.HasPrefix(name, "grid") {
			key = "grid"
		}
		return nil, &problem{d.at, fmt.Sprintf("Unsupported property %q", name), hints[key]}
	}
	v, err := p.single()
	if err != nil {
		return nil, err
	}
	if v.Kind == style.KindToken || v.Kind == style.KindInherit {
		return one(prop, v, nil)
	}
	if words, ok := keywords[prop]; ok {
		k, ok := words[strings.ToLower(v.Str)]
		if v.Kind != style.KindString || !ok {
			if prop == style.Display {
				return nil, &problem{d.at, fmt.Sprintf("Unsupported property \"display:%s\"", d.value), hints[strings.TrimPrefix(d.value, "inline-")]}
			}
			names := make([]string, 0, len(words))
			for n := range words {
				names = append(names, n)
			}
			slices.Sort(names)
			return nil, invalid("one of " + strings.Join(names, ", "))
		}
		return one(prop, keyword(k), nil)
	}
	switch prop {
	case style.BackgroundColor, style.BorderColor, style.OutlineColor, style.AccentColor, style.TextColor,
		style.BorderTopColor, style.BorderRightColor, style.BorderBottomColor, style.BorderLeftColor:
		if !isColor(v) {
			return nil, invalid("a color")
		}
	case style.Width, style.Height, style.MinWidth, style.MinHeight, style.MaxWidth, style.MaxHeight, style.FlexBasis,
		style.Top, style.Right, style.Bottom, style.Left:
		if prop == style.Width && v.Kind == style.KindString && v.Str == "fit-content" {
			v = keyword(1)
		} else if v.Kind == style.KindString && (v.Str == "auto" || v.Str == "none") {
			v = style.Value{}
		} else if !isLength(v) && v.Kind != style.KindPercent {
			return nil, invalid("a length, a percentage or auto")
		}
	case style.FlexGrow, style.FlexShrink, style.AspectRatio, style.LineClamp:
		if v.Kind != style.KindNumber || v.Num < 0 {
			return nil, invalid("a number")
		}
	case style.Opacity:
		if v.Kind != style.KindNumber && v.Kind != style.KindPercent {
			return nil, invalid("a number from 0 to 1")
		}
	case style.LineHeight:
		if v.Kind == style.KindString && v.Str == "normal" {
			v = style.Value{Kind: style.KindNumber}
		} else if v.Kind != style.KindNumber && v.Kind != style.KindPx && v.Kind != style.KindPercent {
			return nil, invalid("a number or a length")
		}
	case style.FontWeight:
		if v.Kind == style.KindString {
			w, ok := map[string]float32{"normal": 400, "bold": 700}[v.Str]
			if !ok {
				return nil, invalid("a number from 100 to 900, normal or bold")
			}
			v = style.Value{Kind: style.KindNumber, Num: w}
		} else if v.Kind != style.KindNumber || v.Num < 1 || v.Num > 1000 {
			return nil, invalid("a number from 100 to 900, normal or bold")
		}
	case style.FontSize:
		if !isLength(v) && v.Kind != style.KindPercent {
			return nil, invalid("a length")
		}
	default:
		if !isLength(v) {
			return nil, invalid("a length")
		}
	}
	return one(prop, v, nil)
}

// Problems returns the diagnostics in an error, if it consists of them.
func Problems(err error) (e Errors, ok bool) { ok = errors.As(err, &e); return e, ok }
