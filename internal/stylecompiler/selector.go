package stylecompiler

import (
	"fmt"
	"strings"

	"github.com/mcisback/go-react-gui/style"
)

var states = map[string]style.State{
	"hover": style.Hover, "active": style.Active, "focus": style.Focus, "focus-visible": style.FocusVisible,
	"focus-within": style.FocusWithin, "disabled": style.Disabled, "checked": style.Checked, "selected": style.Selected,
	"indeterminate": style.Indeterminate, "invalid": style.Invalid, "read-only": style.ReadOnly,
	"dragging": style.Dragging, "drop-ready": style.DropReady, "drop-over": style.DropOver,
}

type problem struct {
	at        int
	msg, note string
}

type parser struct {
	toks []token
	i    int
	end  int // offset of the end
}

func newParser(s string, at int) *parser { return &parser{toks: tokenize(s, at), end: at + len(s)} }

func (p *parser) peek() token {
	if p.i < len(p.toks) {
		return p.toks[p.i]
	}
	return token{kind: tokPunct, at: p.end}
}

func (p *parser) next() token {
	t := p.peek()
	p.i++
	return t
}

func (p *parser) done() bool { return p.i >= len(p.toks) }

func (p *parser) space() (any bool) {
	for !p.done() && p.peek().kind == tokSpace {
		p.i++
		any = true
	}
	return any
}

func (p *parser) punct(s string) bool {
	if t := p.peek(); !p.done() && t.kind == tokPunct && t.text == s {
		p.i++
		return true
	}
	return false
}

func fail(at int, format string, args ...any) *problem {
	return &problem{at: at, msg: fmt.Sprintf(format, args...)}
}

func parseSelectors(s string, at int) ([]style.Selector, *problem) {
	p := newParser(s, at)
	var out []style.Selector
	for {
		p.space()
		sel, err := p.selector()
		if err != nil {
			return nil, err
		}
		out = append(out, sel)
		p.space()
		if p.done() {
			return out, nil
		}
		if !p.punct(",") {
			return nil, fail(p.peek().at, "unexpected %q in selector", p.peek().text)
		}
	}
}

func (p *parser) selector() (style.Selector, *problem) {
	var sel style.Selector
	child := false
	for {
		at := p.peek().at
		c, err := p.compound()
		if err != nil {
			return nil, err
		}
		c.Child = child
		if len(sel) > 0 && sel[len(sel)-1].Part != "" {
			return nil, fail(at, "nothing can be selected inside of a part")
		}
		sel = append(sel, c)
		spaced := p.space()
		child = false
		switch t := p.peek(); {
		case p.done() || t.kind == tokPunct && (t.text == "," || t.text == ")"):
			return sel, nil
		case t.kind == tokPunct && t.text == ">":
			p.i++
			p.space()
			child = true
		case t.kind == tokPunct && (t.text == "+" || t.text == "~"):
			return nil, &problem{t.at, fmt.Sprintf("unsupported combinator %q", t.text), "Only descendants (a b) and children (a > b) can be selected."}
		case !spaced:
			return nil, fail(t.at, "unexpected %q in selector", t.text)
		}
	}
}

func (p *parser) compound() (c style.Compound, err *problem) {
	start := p.i
	for !p.done() {
		t := p.peek()
		switch {
		case t.kind == tokIdent && p.i == start:
			p.i++
			c.Name = t.text
		case t.kind == tokPunct && t.text == "*" && p.i == start:
			p.i++
		case t.kind == tokHash:
			p.i++
			c.ID = t.text
		case t.kind == tokPunct && t.text == ".":
			p.i++
			n := p.next()
			if n.kind != tokIdent {
				return c, fail(n.at, "expected a class name")
			}
			if c.Part != "" {
				c.PartClasses = append(c.PartClasses, n.text)
			} else {
				c.Classes = append(c.Classes, n.text)
			}
		case t.kind == tokPunct && t.text == ":":
			p.i++
			if err := p.pseudo(&c); err != nil {
				return c, err
			}
		case t.kind == tokPunct && t.text == "[":
			return c, &problem{t.at, "unsupported attribute selector", "Use a class or an ID."}
		default:
			if p.i == start {
				return c, fail(t.at, "expected a selector")
			}
			return c, nil
		}
	}
	if p.i == start {
		return c, fail(p.end, "expected a selector")
	}
	return c, nil
}

func (p *parser) pseudo(c *style.Compound) *problem {
	if p.punct(":") {
		t := p.next()
		if t.kind != tokFunc || t.text != "part" {
			return &problem{t.at, fmt.Sprintf("unsupported pseudo-element \"::%s\"", t.text), "Parts of elements are selected with ::part(name)."}
		}
		p.space()
		n := p.next()
		p.space()
		if n.kind != tokIdent || !p.punct(")") {
			return fail(n.at, "expected the name of a part")
		}
		c.Part = n.text
		return nil
	}
	t := p.next()
	if t.kind == tokIdent {
		switch s, ok := states[t.text]; {
		case ok && c.Part != "":
			c.PartStates |= s
		case ok:
			c.States |= s
		case t.text == "host":
			c.Host = true
		case t.text == "root":
			c.Root = true
		case t.text == "enabled":
			c.Not = append(c.Not, style.Compound{States: style.Disabled})
		default:
			return &problem{t.at, fmt.Sprintf("unsupported pseudo-class \":%s\"", t.text), "See docs/styling.md for the supported states."}
		}
		return nil
	}
	if t.kind == tokFunc && (t.text == "host" || t.text == "not") {
		p.space()
		at := p.peek().at
		inner, err := p.compound()
		if err != nil {
			return err
		}
		p.space()
		if !p.punct(")") {
			return fail(p.peek().at, ":%s() takes a single simple selector", t.text)
		}
		if inner.Part != "" {
			return fail(at, "a part cannot be used in :%s()", t.text)
		}
		if t.text == "not" {
			c.Not = append(c.Not, inner)
			return nil
		}
		if c.Name != "" && inner.Name != "" {
			return fail(at, "the element is named twice")
		}
		c.Host = true
		if inner.Name != "" {
			c.Name = inner.Name
		}
		if inner.ID != "" {
			c.ID = inner.ID
		}
		c.Classes = append(c.Classes, inner.Classes...)
		c.States |= inner.States
		c.Not = append(c.Not, inner.Not...)
		return nil
	}
	return fail(t.at, "unsupported pseudo-class \":%s\"", t.text)
}

func parseMedia(s string, at int) (style.Media, *problem) {
	var out style.Media
	p := newParser(s, at)
	for {
		var q style.Query
		for {
			p.space()
			t := p.next()
			switch {
			case t.kind == tokIdent && (t.text == "screen" || t.text == "all" || t.text == "and" || t.text == "only"):
			case t.kind == tokIdent && (t.text == "print" || t.text == "speech"):
				q.Never = true
			case t.kind == tokPunct && t.text == "(":
				if err := p.feature(&q); err != nil {
					return nil, err
				}
			default:
				return nil, fail(t.at, "unsupported media query near %q", t.text)
			}
			p.space()
			if p.done() || p.peek().kind == tokPunct && p.peek().text == "," {
				break
			}
		}
		out = append(out, q)
		if p.done() {
			return out, nil
		}
		p.i++
	}
}

func (p *parser) feature(q *style.Query) *problem {
	p.space()
	name := p.next()
	p.space()
	value := token{}
	if p.punct(":") {
		p.space()
		value = p.next()
		p.space()
	}
	if name.kind != tokIdent || !p.punct(")") {
		return &problem{name.at, "unsupported media feature", "Ranges such as (width < 600px) have to be written as (max-width: 599px)."}
	}
	length := func(dst *float32) *problem {
		v, unit, ok := number(value.text)
		if value.kind != tokNumber || !ok || unit != "px" && v != 0 {
			return fail(value.at, "%s needs a length in px", name.text)
		}
		*dst = v
		return nil
	}
	choice := func(options map[string]*bool) *problem {
		dst, ok := options[value.text]
		if !ok {
			return fail(value.at, "unsupported value %q of %s", value.text, name.text)
		}
		if dst != nil {
			*dst = true
		}
		return nil
	}
	switch strings.ToLower(name.text) {
	case "min-width":
		return length(&q.MinWidth)
	case "max-width":
		return length(&q.MaxWidth)
	case "min-height":
		return length(&q.MinHeight)
	case "max-height":
		return length(&q.MaxHeight)
	case "orientation":
		return choice(map[string]*bool{"landscape": &q.Landscape, "portrait": &q.Portrait})
	case "prefers-color-scheme":
		return choice(map[string]*bool{"dark": &q.Dark, "light": &q.Light})
	case "prefers-reduced-motion":
		return choice(map[string]*bool{"reduce": &q.ReducedMotion, "no-preference": &q.FullMotion, "": &q.ReducedMotion})
	case "prefers-contrast":
		return choice(map[string]*bool{"more": &q.MoreContrast, "": &q.MoreContrast})
	}
	return fail(name.at, "unsupported media feature %q", name.text)
}
