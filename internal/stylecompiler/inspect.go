//go:build goreactgui_inspector

package stylecompiler

import (
	"errors"
	"slices"
	"strings"

	"golang.org/x/image/colornames"

	"github.com/mcisback/go-react-gui/style"
)

// Declarations compiles declarations such as "padding: 4px 8px; color: red" for the inspector.
func Declarations(text string) (out []style.Decl, err error) {
	if err := complete(text); err != nil {
		return nil, err
	}
	var root block
	parseBlocks(text, 0, &root)
	for _, d := range root.decls {
		var found []style.Decl
		var p *problem
		switch {
		case strings.HasPrefix(d.name, "--"):
			found = make([]style.Decl, 1)
			found[0].Token = d.name
			found[0].Value, p = customProperty(d)
		case strings.TrimSpace(d.value) == "":
			return nil, errors.New("there is no value")
		case strings.Contains(d.value, "!important"):
			return nil, errors.New("!important is not supported")
		default:
			found, p = parseDeclaration(strings.ToLower(d.name), d)
		}
		if p != nil {
			return nil, errors.New(strings.TrimSpace(p.msg + ". " + p.note))
		}
		out = append(out, found...)
	}
	if len(out) == 0 {
		return nil, errors.New("write it like in a stylesheet: color: red")
	}
	return out, nil
}

// complete checks that everything that begins in a text also ends. While the user types, that is often not the case, and the
// compiler does not expect it, since Sass has checked its input.
func complete(text string) error {
	depth := 0
	for i := 0; i < len(text); i++ {
		switch c := text[i]; c {
		case '"', '\'':
			for i++; i < len(text) && text[i] != c; i++ {
				if text[i] == '\\' {
					i++
				}
			}
			if i >= len(text) {
				return errors.New("the closing " + string(c) + " is missing")
			}
		case '/':
			if strings.HasPrefix(text[i:], "/*") {
				n := strings.Index(text[i+2:], "*/")
				if n < 0 {
					return errors.New("the closing */ is missing")
				}
				i += n + 3
			}
		case '(':
			depth++
		case ')':
			if depth--; depth < 0 {
				return errors.New("there is no ( for this )")
			}
		case '{', '}':
			return errors.New("write it like in a stylesheet: color: red")
		}
	}
	if depth > 0 {
		return errors.New("the closing ) is missing")
	}
	return nil
}

// Properties returns the names of all properties that stylesheets can use, in alphabetical order.
func Properties() (out []string) {
	for _, p := range style.Props() {
		if p != style.BackdropRefraction { // is written into backdrop-filter
			out = append(out, p.String())
		}
	}
	for name := range shorthands {
		if name != "border-style" { // there are only solid lines
			out = append(out, name)
		}
	}
	slices.Sort(out)
	return slices.Compact(out)
}

// values are suggestions for properties whose values are not only a fixed set of words.
var values = map[string][]string{
	"width": {"auto", "fit-content", "100%", "50%"}, "height": {"auto", "100%"}, "flex-basis": {"auto", "0", "100%"}, "flex": {"1", "1 1 0", "none", "auto"},
	"min-width": {"auto", "0"}, "min-height": {"auto", "0"}, "max-width": {"auto", "100%"}, "max-height": {"auto", "100%"},
	"font-weight": {"400", "500", "600", "700", "800"}, "font-family": {"system-ui", "monospace"}, "opacity": {"0", "0.5", "1"},
	"background-image": {"none", "linear-gradient("}, "background": {"none", "linear-gradient("}, "border-image": {"none", "linear-gradient("},
	"filter": {"none", "blur("}, "backdrop-filter": {"none", "blur(", "refract("}, "box-shadow": {"none", "0 2px 8px"},
	"transform": {"none", "translate(", "translateX(", "translateY(", "scale(", "rotate("},
	"border":    {"none", "solid", "1px solid"}, "border-top": {"none", "solid", "1px solid"}, "border-right": {"none", "solid", "1px solid"}, "border-bottom": {"none", "solid", "1px solid"},
	"border-left": {"none", "solid", "1px solid"}, "outline": {"none", "solid", "2px solid"},
	"transition": {"none", "all", "ease", "ease-in", "ease-out", "ease-in-out", "linear", "cubic-bezier("},
	"animation":  {"none", "infinite", "alternate", "reverse", "forwards", "backwards", "both", "ease", "ease-in", "ease-out", "ease-in-out", "linear"},
}

// Values returns what can be written for a property: its words, and the beginnings of functions, which end with a
// parenthesis. The names of colors are left out; see ColorNames.
func Values(name string) (out []string) {
	prop := style.PropByName(name)
	for word, v := range keywords[prop] {
		// Of several words for the same, the usual one.
		if d := (style.Decl{Prop: prop, Value: keyword(v)}); d.Text() == word {
			out = append(out, word)
		}
	}
	slices.Sort(out)
	out = append(out, values[name]...)
	if name == "transition" {
		var names []string
		for _, p := range style.Animatable {
			if p != style.BackdropRefraction {
				names = append(names, p.String())
			}
		}
		slices.Sort(names)
		out = append(out, names...)
	}
	if AcceptsColor(name) {
		out = append(out, "transparent", "currentColor")
	}
	if prop != style.PropNone && prop != style.AnimationProp && accepts(name, "inherit") {
		out = append(out, "inherit")
	}
	return out
}

// AcceptsColor and AcceptsLength tell what a property can be set to.
func AcceptsColor(name string) bool { return accepts(name, "#102030") }

func AcceptsLength(name string) bool { return accepts(name, "3px") }

func accepts(name, value string) bool {
	_, err := Declarations(name + ": " + value)
	return err == nil
}

// ColorNames returns the names of colors, such as tomato.
func ColorNames() []string { return colornames.Names }
