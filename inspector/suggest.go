//go:build goreactgui_inspector

package inspector

import (
	"slices"
	"strings"

	"github.com/mcisback/go-react-gui/internal/stylecompiler"
	"github.com/mcisback/go-react-gui/style"
	"github.com/mcisback/go-react-gui/ui"
)

// suggestion is something that completes what the user types.
type suggestion struct {
	text  string
	note  string   // the value of a variable
	color ui.Color // if it is one
}

// completion is what the user types at the moment, and what it could become.
type completion struct {
	from     int // where the part that is replaced begins
	list     []suggestion
	property bool // the name of a property, after which its value follows
	free     bool // other texts make sense, too, so nothing is chosen until the user does
	at       int  // the one that is there already, or the best one
}

// split finds the part of a text that is being typed: the name of a property, or the last word of its value.
func split(text, property string) (name string, from int, isName bool) {
	start := 0
	if property == "" { // the whole declaration, perhaps after others
		start = strings.LastIndexByte(text, ';') + 1
		colon := strings.IndexByte(text[start:], ':')
		if colon < 0 {
			return "", start + len(text[start:]) - len(strings.TrimLeft(text[start:], " ")), true
		}
		name = strings.ToLower(strings.TrimSpace(text[start : start+colon]))
		start += colon + 1
	} else {
		name = property
	}
	from = start
	for i := start; i < len(text); i++ {
		switch text[i] {
		case ' ', ',':
			from = i + 1
		case '(':
			if !strings.HasSuffix(text[:i], "var") {
				from = i + 1
			}
		}
	}
	return name, from, false
}

// complete returns what fits to a text. touched tells that the user has changed it; before that, all values are shown, with
// the current one chosen. tokens are the variables of the theme.
func complete(text, property string, touched, everything bool, tokens []style.TokenInfo) (c completion) {
	name, from, isName := split(text, property)
	c.from = from
	word := strings.ToLower(text[from:])
	var all []suggestion
	if isName {
		c.property = true
		if word == "" && !everything {
			return c
		}
		for _, p := range stylecompiler.Properties() {
			all = append(all, suggestion{text: p})
		}
	} else {
		variable := strings.HasPrefix(name, "--")
		color, length := variable || stylecompiler.AcceptsColor(name), variable || stylecompiler.AcceptsLength(name)
		for _, v := range stylecompiler.Values(name) {
			all = append(all, suggestion{text: v})
		}
		for _, t := range tokens {
			fits := t.Name != name && (color && t.Kind == style.KindColor || length && t.Kind == style.KindPx || name == "box-shadow" && t.Kind == style.KindShadows)
			if fits {
				note := t.Resolved
				if note == "" {
					note = t.Value
				}
				all = append(all, suggestion{text: "var(" + t.Name + ")", note: note, color: t.Color})
			}
		}
		if color && word != "" {
			for _, n := range stylecompiler.ColorNames() {
				if c, err := ui.ParseColor(n); err == nil {
					all = append(all, suggestion{text: n, color: c})
				}
			}
		}
		c.free = name == "font-family" || name == "animation"
	}
	if !touched && !isName && from == len(text)-len(strings.TrimLeft(text, " ")) {
		// The field was just opened: this is a choice.
		if i := slices.IndexFunc(all, func(s suggestion) bool { return s.text == text }); i >= 0 {
			c.list, c.at = all, i
			return c
		}
	}
	if word != "" && strings.ContainsRune("0123456789.#-", rune(word[0])) && !strings.HasPrefix(word, "--") && !isName {
		return c // numbers and colors are typed
	}
	seen := map[string]bool{}
	first := strings.TrimSpace(text[:from]) == "" || strings.HasSuffix(strings.TrimSpace(text[:from]), ":")
	add := func(match func(string) bool) {
		for _, s := range all {
			if strings.Contains(s.text, " ") && !first {
				continue // a complete value does not fit into the middle of another one
			}
			if t := strings.ToLower(s.text); !seen[t] && match(t) {
				seen[t] = true
				c.list = append(c.list, s)
			}
		}
	}
	add(func(t string) bool { return t == word })
	add(func(t string) bool {
		return strings.HasPrefix(t, word) || strings.HasPrefix(strings.TrimPrefix(t, "var("), word) || strings.HasPrefix(strings.TrimPrefix(t, "var(--"), word)
	})
	if len(word) > 1 {
		add(func(t string) bool { return strings.Contains(t, word) })
	}
	if len(c.list) == 1 && strings.ToLower(c.list[0].text) == word {
		c.list = nil // there is nothing to complete
	}
	if c.free {
		c.at = -1
	}
	return c
}

// with returns the text with the chosen suggestion in place of what was typed.
func (c *completion) with(text string, i int) string {
	s := text[:c.from] + c.list[i].text
	if c.property {
		s += ": "
	}
	return s
}

// suggestions shows the list below the field. It leaves the keyboard to the field.
func suggestions(ctx ui.Context, p suggestionProps) ui.Node {
	scroll := ui.UseScroll(ctx, "scroll")
	ui.UseEffect(ctx, "reveal", func() func() {
		if p.at >= 0 {
			scroll.Reveal(float64(p.at)*rowHeight, float64(p.at+1)*rowHeight)
		}
		return nil
	}, ui.On(p.at))
	return ui.Popup(ui.PopupProps{CSSClasses: css("menu", "suggestions"), Gap: 3, Inside: true, Persistent: true},
		ui.VirtualList(ui.VirtualListProps{
			Count: len(p.list), RowHeight: rowHeight, Handle: scroll, Key: func(i int) any { return p.list[i].text },
			Style: ui.Style{Height: ui.Px(float64(min(len(p.list), 9)) * rowHeight), Width: ui.Px(300)},
			Row: func(i int) ui.Node {
				s := p.list[i]
				var state ui.StyleState
				if i == p.at {
					state = ui.StateSelected
				}
				var swatch ui.Node
				if s.color.IsSet() {
					swatch = ui.BoxWithProps(ui.BoxProps{CSSClasses: css("swatch"), Style: ui.Style{Background: s.color}})
				}
				return ui.BoxWithProps(ui.BoxProps{Name: "suggestion", State: state, OnPointerDown: func(*ui.PointerEvent) { p.take(i) }},
					swatch, ui.TextWithProps(ui.TextProps{MaxLines: 1}, s.text), ui.Spacer(), ui.TextWithProps(ui.TextProps{CSSClasses: css("muted"), MaxLines: 1}, s.note))
			},
		}),
	)
}

type suggestionProps struct {
	list []suggestion
	at   int
	take func(int)
}
