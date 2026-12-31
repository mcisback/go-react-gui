package stylecompiler

import (
	"fmt"
	"math"
	"strconv"
	"strings"

	"golang.org/x/image/colornames"

	"github.com/mcisback/go-react-gui/backend"
	"github.com/mcisback/go-react-gui/internal/layout"
	"github.com/mcisback/go-react-gui/style"
)

func number(s string) (v float32, unit string, ok bool) {
	i := len(s)
	for i > 0 && (s[i-1] == '%' || s[i-1] >= 'a' && s[i-1] <= 'z' || s[i-1] >= 'A' && s[i-1] <= 'Z') {
		i--
	}
	f, err := strconv.ParseFloat(s[:i], 32)
	return float32(f), strings.ToLower(s[i:]), err == nil
}

// rem is the length of the unit rem, the default font size of browsers.
const rem = 16

// single parses a value on its own: a number, length, color, token or keyword.
func (p *parser) single() (style.Value, *problem) {
	t := p.next()
	switch t.kind {
	case tokNumber:
		v, unit, ok := number(t.text)
		if !ok {
			return style.Value{}, fail(t.at, "invalid number %q", t.text)
		}
		switch unit {
		case "":
			return style.Value{Kind: style.KindNumber, Num: v}, nil
		case "px":
			return style.Value{Kind: style.KindPx, Num: v}, nil
		case "pt":
			return style.Value{Kind: style.KindPx, Num: v * 4 / 3}, nil
		case "rem":
			return style.Value{Kind: style.KindPx, Num: v * rem}, nil
		case "em":
			return style.Value{Kind: style.KindEm, Num: v}, nil
		case "%":
			return style.Value{Kind: style.KindPercent, Num: v}, nil
		}
		return style.Value{}, &problem{t.at, fmt.Sprintf("unsupported unit %q", unit), "Lengths can be given in px, pt, em, rem and %."}
	case tokHash:
		rgba, ok := hexColor(t.text)
		if !ok {
			return style.Value{}, fail(t.at, "invalid color \"#%s\"", t.text)
		}
		return style.Value{Kind: style.KindColor, RGBA: rgba}, nil
	case tokString:
		return style.Value{Kind: style.KindString, Str: t.text}, nil
	case tokIdent:
		name := strings.ToLower(t.text)
		switch name {
		case "transparent":
			return style.Value{Kind: style.KindColor}, nil
		case "currentcolor":
			return style.Value{Kind: style.KindCurrent}, nil
		case "inherit":
			return style.Value{Kind: style.KindInherit}, nil
		}
		if c, ok := colornames.Map[name]; ok {
			return style.Value{Kind: style.KindColor, RGBA: pack(float64(c.R), float64(c.G), float64(c.B), 1)}, nil
		}
		return style.Value{Kind: style.KindString, Str: t.text}, nil
	case tokFunc:
		switch t.text {
		case "var":
			return p.variable()
		case "rgb", "rgba", "hsl", "hsla":
			return p.colorFunc(t)
		case "calc", "min", "max", "clamp":
			return style.Value{}, &problem{t.at, fmt.Sprintf("unsupported function %s()", t.text), "Calculate with Sass at compile time instead."}
		}
		return style.Value{}, fail(t.at, "unsupported function %s()", t.text)
	}
	return style.Value{}, fail(t.at, "unexpected %q", t.text)
}

func (p *parser) variable() (style.Value, *problem) {
	p.space()
	n := p.next()
	if n.kind != tokIdent || !strings.HasPrefix(n.text, "--") {
		return style.Value{}, fail(n.at, "expected the name of a token such as --primary")
	}
	v := style.Value{Kind: style.KindToken, Str: n.text}
	p.space()
	if p.punct(",") {
		p.space()
		f, err := p.single()
		if err != nil {
			return v, err
		}
		v.More = &style.More{Fallback: &f}
		p.space()
	}
	if !p.punct(")") {
		return v, fail(p.peek().at, "expected \")\"")
	}
	return v, nil
}

func hexColor(h string) (uint32, bool) {
	if len(h) == 3 || len(h) == 4 {
		var b []byte
		for i := range len(h) {
			b = append(b, h[i], h[i])
		}
		h = string(b)
	}
	if len(h) == 6 {
		h += "ff"
	}
	v, err := strconv.ParseUint(h, 16, 32)
	return uint32(v), err == nil && len(h) == 8
}

func pack(r, g, b, a float64) uint32 {
	ch := func(v float64) uint32 { return uint32(math.Round(max(0, min(255, v)))) }
	return ch(r)<<24 | ch(g)<<16 | ch(b)<<8 | ch(a*255)
}

func (p *parser) colorFunc(f token) (style.Value, *problem) {
	var v [4]float64
	v[3] = 1
	n := 0
	for {
		p.space()
		if p.punct(")") {
			break
		}
		if p.punct(",") || p.punct("/") {
			continue
		}
		t := p.next()
		if t.kind == tokFunc && t.text == "var" {
			return style.Value{}, &problem{t.at, "a token cannot be used inside of " + f.text + "()", "Define a token for the complete color."}
		}
		x, unit, ok := number(t.text)
		if t.kind != tokNumber || !ok || n > 3 {
			return style.Value{}, fail(t.at, "invalid color")
		}
		v[n] = float64(x)
		if unit == "%" {
			if n == 3 || strings.HasPrefix(f.text, "hsl") {
				v[n] /= 100
			} else {
				v[n] *= 2.55
			}
		}
		n++
	}
	if n < 3 {
		return style.Value{}, fail(f.at, "%s() needs three or four values", f.text)
	}
	if strings.HasPrefix(f.text, "hsl") {
		h, s, l := math.Mod(math.Mod(v[0], 360)+360, 360)/30, v[1], v[2]
		ch := func(n float64) float64 {
			k := math.Mod(n+h, 12)
			return 255 * (l - s*min(l, 1-l)*max(-1, min(k-3, 9-k, 1)))
		}
		v[0], v[1], v[2] = ch(0), ch(8), ch(4)
	}
	return style.Value{Kind: style.KindColor, RGBA: pack(v[0], v[1], v[2], v[3])}, nil
}

func isLength(v style.Value) bool {
	switch v.Kind {
	case style.KindPx, style.KindEm, style.KindToken:
		return true
	case style.KindNumber:
		return v.Num == 0
	}
	return false
}

func isColor(v style.Value) bool {
	return v.Kind == style.KindColor || v.Kind == style.KindCurrent || v.Kind == style.KindToken
}

// commaList calls item for each part of a list separated by commas.
func (p *parser) commaList(item func() *problem) *problem {
	for {
		p.space()
		if err := item(); err != nil {
			return err
		}
		p.space()
		if p.done() {
			return nil
		}
		if !p.punct(",") {
			return fail(p.peek().at, "unexpected %q", p.peek().text)
		}
	}
}

func (p *parser) endOfItem() bool {
	p.space()
	return p.done() || p.peek().kind == tokPunct && (p.peek().text == "," || p.peek().text == ")")
}

// isNone reports whether the whole value is "none", and consumes it then.
func (p *parser) isNone() bool {
	none := len(p.toks) == 1 && p.toks[0].kind == tokIdent && p.toks[0].text == "none"
	if none {
		p.i = 1
	}
	return none
}

func (p *parser) shadows() (style.Value, *problem) {
	if p.isNone() {
		return style.Value{}, nil
	}
	m := &style.More{}
	err := p.commaList(func() *problem {
		s := style.Shadow{Color: style.Value{Kind: style.KindColor, RGBA: 0xff}}
		var lengths []float32
		at := p.peek().at
		for !p.endOfItem() {
			t := p.peek()
			v, err := p.single()
			switch {
			case err != nil:
				return err
			case v.Kind == style.KindString && v.Str == "inset":
				return fail(t.at, "inset shadows are not supported")
			case v.Kind == style.KindPx || v.Kind == style.KindNumber && v.Num == 0:
				lengths = append(lengths, v.Num)
			case isColor(v):
				s.Color = v
			default:
				return fail(t.at, "unexpected %q in a shadow", t.text)
			}
		}
		if len(lengths) < 2 || len(lengths) > 4 {
			return fail(at, "a shadow needs two to four lengths and a color")
		}
		lengths = append(lengths, 0, 0)
		s.X, s.Y, s.Blur, s.Spread = lengths[0], lengths[1], lengths[2], lengths[3]
		m.Shadows = append(m.Shadows, s)
		return nil
	})
	return style.Value{Kind: style.KindShadows, More: m}, err
}

func angle(t token) (float32, bool) {
	v, unit, ok := number(t.text)
	switch {
	case !ok || t.kind != tokNumber:
		return 0, false
	case unit == "deg" || v == 0:
		return v, true
	case unit == "turn":
		return v * 360, true
	case unit == "rad":
		return v * 180 / math.Pi, true
	}
	return 0, false
}

func (p *parser) gradient() (style.Value, *problem) {
	if p.isNone() {
		return style.Value{}, nil
	}
	f := p.next()
	if f.kind != tokFunc || f.text != "linear-gradient" {
		return style.Value{}, &problem{f.at, fmt.Sprintf("unsupported background image %q", f.text), "Only linear-gradient() is supported. Pictures are shown with ui.Image."}
	}
	g := &style.Gradient{Angle: 180}
	p.space()
	if a, ok := angle(p.peek()); ok {
		g.Angle = a
		p.i++
		p.space()
		p.punct(",")
	} else if t := p.peek(); t.kind == tokIdent && t.text == "to" {
		p.i++
		x, y := 0.0, 0.0
		for !p.endOfItem() {
			switch d := p.next(); d.text {
			case "right":
				x = 1
			case "left":
				x = -1
			case "bottom":
				y = -1
			case "top":
				y = 1
			default:
				return style.Value{}, fail(d.at, "invalid direction %q", d.text)
			}
		}
		g.Angle = float32(math.Mod(math.Atan2(x, y)*180/math.Pi+360, 360))
		p.punct(",")
	}
	var set []bool
	for {
		p.space()
		c, err := p.single()
		if err != nil {
			return style.Value{}, err
		}
		if !isColor(c) {
			return style.Value{}, fail(f.at, "expected a color in the gradient")
		}
		s, has := style.Stop{Color: c}, false
		if !p.endOfItem() {
			t := p.next()
			v, unit, ok := number(t.text)
			if !ok || unit != "%" && v != 0 {
				return style.Value{}, fail(t.at, "positions in a gradient must be given in %%")
			}
			s.At, has = v/100, true
		}
		g.Stops, set = append(g.Stops, s), append(set, has)
		p.space()
		if p.punct(")") {
			break
		}
		if !p.punct(",") {
			return style.Value{}, fail(p.peek().at, "unexpected %q in the gradient", p.peek().text)
		}
	}
	n := len(g.Stops)
	if n < 2 {
		return style.Value{}, fail(f.at, "a gradient needs at least two colors")
	}
	if !set[0] {
		set[0] = true
	}
	if !set[n-1] {
		g.Stops[n-1].At, set[n-1] = 1, true
	}
	for i := 1; i < n; i++ { // spread the others evenly
		if !set[i] {
			j := i
			for !set[j] {
				j++
			}
			from, to := g.Stops[i-1].At, g.Stops[j].At
			for k := i; k < j; k++ {
				g.Stops[k].At, set[k] = from+(to-from)*float32(k-i+1)/float32(j-i+1), true
			}
		}
		g.Stops[i].At = max(g.Stops[i].At, g.Stops[i-1].At)
	}
	return style.Value{Kind: style.KindGradient, More: &style.More{Gradient: g}}, nil
}

func (p *parser) transform() (style.Value, *problem) {
	if p.isNone() {
		return style.Value{}, nil
	}
	m := &style.More{}
	tr := &m.Transform
	used := map[string]bool{}
	for !p.done() {
		f := p.next()
		if f.kind == tokSpace {
			continue
		}
		var args []token
		for {
			p.space()
			if p.punct(")") || p.done() {
				break
			}
			if p.punct(",") {
				continue
			}
			args = append(args, p.next())
		}
		group := strings.TrimRight(f.text, "xy")
		if used[f.text] || used[group] && f.text == group {
			return style.Value{}, fail(f.at, "%s() is used twice", f.text)
		}
		used[f.text], used[group] = true, true
		length := func(i int) (float32, *problem) {
			if i >= len(args) {
				return 0, fail(f.at, "%s() needs more values", f.text)
			}
			v, unit, ok := number(args[i].text)
			if !ok || unit != "px" && v != 0 {
				return 0, fail(args[i].at, "%s() needs lengths in px", f.text)
			}
			return v, nil
		}
		factor := func(i int) (float32, *problem) {
			if i >= len(args) {
				return 0, fail(f.at, "%s() needs a number", f.text)
			}
			v, unit, ok := number(args[i].text)
			if unit == "%" {
				v, unit = v/100, ""
			}
			if !ok || unit != "" {
				return 0, fail(args[i].at, "%s() needs a number", f.text)
			}
			return v - 1, nil
		}
		var err *problem
		switch f.text {
		case "translate":
			tr.X, err = length(0)
			if err == nil && len(args) > 1 {
				tr.Y, err = length(1)
			}
		case "translatex":
			tr.X, err = length(0)
		case "translatey":
			tr.Y, err = length(0)
		case "scale":
			tr.ScaleX, err = factor(0)
			tr.ScaleY = tr.ScaleX
			if err == nil && len(args) > 1 {
				tr.ScaleY, err = factor(1)
			}
		case "scalex":
			tr.ScaleX, err = factor(0)
		case "scaley":
			tr.ScaleY, err = factor(0)
		case "rotate", "rotatez":
			ok := len(args) == 1
			if ok {
				tr.Rotate, ok = angle(args[0])
			}
			if !ok {
				err = fail(f.at, "rotate() needs an angle")
			}
		default:
			err = &problem{f.at, fmt.Sprintf("unsupported transformation %s()", f.text), "Supported are translate, scale and rotate."}
		}
		if err != nil {
			return style.Value{}, err
		}
	}
	return style.Value{Kind: style.KindTransform, More: m}, nil
}

// filter parses the value of filter and backdrop-filter. Only the latter can bend light.
func (p *parser) filter(backdrop bool) (blur, refraction style.Value, err *problem) {
	blur, refraction = style.Value{Kind: style.KindPx}, style.Value{Kind: style.KindPx}
	if p.isNone() {
		return blur, refraction, nil
	}
	supported := "Only blur() is supported."
	if backdrop {
		supported = "Supported are blur() and refract()."
	}
	seen := map[string]bool{}
	for first := true; first || !p.done(); first = false {
		f := p.next()
		if f.kind != tokFunc || f.text != "blur" && (f.text != "refract" || !backdrop) {
			return blur, refraction, &problem{f.at, fmt.Sprintf("unsupported filter %q", f.text), supported}
		}
		if seen[f.text] {
			return blur, refraction, fail(f.at, "%s() can be used only once", f.text)
		}
		seen[f.text] = true
		p.space()
		v, err := p.single()
		if err != nil {
			return blur, refraction, err
		}
		p.space()
		if !isLength(v) || !p.punct(")") {
			return blur, refraction, fail(f.at, "%s() needs a length", f.text)
		}
		if f.text == "blur" {
			blur = v
		} else {
			refraction = v
		}
		p.space()
	}
	return blur, refraction, nil
}

var easings = map[string]style.Easing{
	"linear": {}, "ease": {X1: .25, Y1: .1, X2: .25, Y2: 1}, "ease-in": {X1: .42, X2: 1, Y2: 1},
	"ease-out": {X2: .58, Y2: 1}, "ease-in-out": {X1: .42, X2: .58, Y2: 1},
}

func (p *parser) easing(t token) (style.Easing, bool, *problem) {
	if t.kind == tokIdent {
		e, ok := easings[t.text]
		return e, ok, nil
	}
	if t.kind != tokFunc || t.text != "cubic-bezier" {
		if t.kind == tokFunc {
			return style.Easing{}, false, fail(t.at, "unsupported easing %s()", t.text)
		}
		return style.Easing{}, false, nil
	}
	var v []float32
	for {
		p.space()
		if p.punct(")") || p.done() {
			break
		}
		if p.punct(",") {
			continue
		}
		n, unit, ok := number(p.next().text)
		if !ok || unit != "" {
			return style.Easing{}, false, fail(t.at, "cubic-bezier() needs four numbers")
		}
		v = append(v, n)
	}
	if len(v) != 4 || v[0] < 0 || v[0] > 1 || v[2] < 0 || v[2] > 1 {
		return style.Easing{}, false, fail(t.at, "cubic-bezier() needs four numbers, the first and third of them from 0 to 1")
	}
	return style.Easing{X1: v[0], Y1: v[1], X2: v[2], Y2: v[3]}, true, nil
}

func duration(t token) (float32, bool) {
	v, unit, ok := number(t.text)
	if !ok || t.kind != tokNumber {
		return 0, false
	}
	switch unit {
	case "ms":
		return v, true
	case "s":
		return v * 1000, true
	}
	return 0, false
}

func (p *parser) transitions() (style.Value, *problem) {
	if p.isNone() {
		return style.Value{}, nil
	}
	m := &style.More{}
	err := p.commaList(func() *problem {
		t := style.Transition{Easing: easings["ease"]}
		props := []style.Prop{style.PropNone}
		times := 0
		for !p.endOfItem() {
			x := p.next()
			if d, ok := duration(x); ok {
				if times == 0 {
					t.Duration = d
				} else {
					t.Delay = d
				}
				times++
				continue
			}
			if e, ok, err := p.easing(x); err != nil {
				return err
			} else if ok {
				t.Easing = e
				continue
			}
			if x.kind == tokIdent && x.text == "all" {
				continue
			}
			props = nil
			for _, name := range longhands(x.text) {
				if prop := style.PropByName(name); prop != style.PropNone && animatable(prop) {
					props = append(props, prop)
				}
			}
			if x.kind != tokIdent || len(props) == 0 {
				return fail(x.at, "%q cannot be animated", x.text)
			}
		}
		for _, prop := range props {
			t.Prop = prop
			m.Transitions = append(m.Transitions, t)
		}
		return nil
	})
	return style.Value{Kind: style.KindTransition, More: m}, err
}

func animatable(p style.Prop) bool {
	for _, a := range style.Animatable {
		if a == p {
			return true
		}
	}
	return false
}

func (p *parser) animations() (style.Value, *problem) {
	if p.isNone() {
		return style.Value{}, nil
	}
	m := &style.More{}
	err := p.commaList(func() *problem {
		a := style.Animation{Easing: easings["ease"], Iterations: 1}
		times := 0
		at := p.peek().at
		for !p.endOfItem() {
			x := p.next()
			if d, ok := duration(x); ok {
				if times == 0 {
					a.Duration = d
				} else {
					a.Delay = d
				}
				times++
				continue
			}
			if e, ok, err := p.easing(x); err != nil {
				return err
			} else if ok {
				a.Easing = e
				continue
			}
			if v, unit, ok := number(x.text); ok && x.kind == tokNumber && unit == "" {
				a.Iterations = v
				continue
			}
			switch x.text {
			case "infinite":
				a.Iterations = -1
			case "normal":
				a.Direction = style.PlayNormal
			case "reverse":
				a.Direction = style.PlayReverse
			case "alternate":
				a.Direction = style.PlayAlternate
			case "alternate-reverse":
				a.Direction = style.PlayAlternateReverse
			case "forwards":
				a.Forwards = true
			case "backwards":
				a.Backwards = true
			case "both":
				a.Forwards, a.Backwards = true, true
			default:
				if a.Name != "" || x.kind != tokIdent && x.kind != tokString {
					return fail(x.at, "unexpected %q in an animation", x.text)
				}
				a.Name = x.text
			}
		}
		if a.Name == "" {
			return fail(at, "an animation needs the name of its keyframes")
		}
		m.Animations = append(m.Animations, a)
		return nil
	})
	return style.Value{Kind: style.KindAnimation, More: m}, err
}

func keyword(v float32) style.Value { return style.Value{Kind: style.KindKeyword, Num: v} }

var alignments = map[string]float32{
	"stretch": float32(layout.AlignStretch), "flex-start": float32(layout.AlignStart), "start": float32(layout.AlignStart),
	"center": float32(layout.AlignCenter), "flex-end": float32(layout.AlignEnd), "end": float32(layout.AlignEnd),
	"normal": float32(layout.AlignStretch), "auto": float32(layout.AlignAuto),
}

// keywords are the properties that take only these words.
var keywords = map[style.Prop]map[string]float32{
	style.Display:       {"flex": 0, "block": 0, "none": 1},
	style.FlexDirection: {"column": float32(layout.Column), "row": float32(layout.Row)},
	style.JustifyContent: {
		"flex-start": float32(layout.JustifyStart), "start": float32(layout.JustifyStart), "normal": float32(layout.JustifyStart),
		"center": float32(layout.JustifyCenter), "flex-end": float32(layout.JustifyEnd), "end": float32(layout.JustifyEnd),
		"space-between": float32(layout.JustifySpaceBetween), "space-around": float32(layout.JustifySpaceAround),
		"space-evenly": float32(layout.JustifySpaceEvenly),
	},
	style.AlignItems: alignments,
	style.AlignSelf:  alignments,
	style.Overflow:   {"visible": 0, "hidden": 1, "clip": 1},
	style.Position:   {"relative": 0, "static": 0, "absolute": 1},
	style.FlexWrap:   {"nowrap": 0, "wrap": 1},
	style.Isolation:  {"auto": 0, "isolate": 1},
	style.FontStyle:  {"normal": 0, "italic": 1, "oblique": 1},
	style.TextAlign: {
		"left": float32(layout.AlignStart), "start": float32(layout.AlignStart), "center": float32(layout.AlignCenter),
		"right": float32(layout.AlignEnd), "end": float32(layout.AlignEnd),
	},
	style.Cursor: {
		"auto": float32(backend.CursorAuto), "default": float32(backend.CursorDefault), "pointer": float32(backend.CursorPointer),
		"text": float32(backend.CursorText), "crosshair": float32(backend.CursorCrosshair), "not-allowed": float32(backend.CursorNotAllowed),
		"ew-resize": float32(backend.CursorResizeHorizontal), "col-resize": float32(backend.CursorResizeHorizontal),
		"ns-resize": float32(backend.CursorResizeVertical), "row-resize": float32(backend.CursorResizeVertical),
		"move": float32(backend.CursorMove),
	},
}

// families maps generic names to the built-in fonts. An empty family is the built-in
// sans-serif font.
var families = map[string]string{
	"system-ui": "", "sans-serif": "", "ui-sans-serif": "", "-apple-system": "", "blinkmacsystemfont": "",
	"monospace": "monospace", "ui-monospace": "monospace",
}
