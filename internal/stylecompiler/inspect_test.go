//go:build goreactgui_inspector

package stylecompiler

import (
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/mcisback/go-react-gui/style"
)

// What the inspector shows for a declaration means exactly that declaration, so that editing one part of a value does not
// change the others.
func TestWrittenDeclarationsMeanTheSame(t *testing.T) {
	files, err := Find([]string{"../../themes", "../../examples"})
	if err != nil {
		t.Fatal(err)
	}
	checked := 0
	for _, f := range files {
		sheet, err := CompileFile(f, Options{})
		if err != nil {
			t.Fatal(err)
		}
		for _, r := range sheet.Rules {
			for _, d := range r.Decls {
				name := d.Token
				if name == "" {
					name = d.Prop.String()
				}
				got, err := Declarations(name + ": " + d.Text())
				if err != nil {
					t.Errorf("%s: %s: %s: %v", f, name, d.Text(), err)
					continue
				}
				same := false
				for _, g := range got {
					zero := g.Value.Num == 0 && d.Value.Num == 0 && isZeroable(g.Value.Kind) && isZeroable(d.Value.Kind) // 0 needs no unit
					same = same || g.Prop == d.Prop && g.Token == d.Token && (zero || reflect.DeepEqual(g.Value, d.Value) || d.Text() == "none")
				}
				if !same {
					t.Errorf("%s: %s: %s became %+v, not %+v", f, name, d.Text(), got, d.Value)
				}
				checked++
			}
		}
	}
	if checked < 3000 {
		t.Errorf("only %d declarations", checked)
	}
}

func isZeroable(k style.Kind) bool {
	return k == style.KindPx || k == style.KindEm || k == style.KindNumber
}

func TestMistakesInDeclarations(t *testing.T) {
	for in, want := range map[string]string{
		"padding: 4px 8px": "", "color: red; gap: 1px": "", "--x: 4px": "",
		"": "like in a stylesheet", "red": "no value", "color:": "no value", "color: blurple": "", "width: wide": "", "grid-area: a": "CSS grid",
		"a { color: red }": "like in a stylesheet", "color: red } b { color: blue": "like in a stylesheet", "gap: 1px !important": "not supported",
	} {
		got, err := Declarations(in)
		bad := want != "" || strings.Contains(in, "blurple") || strings.Contains(in, "wide")
		if bad != (err != nil) || err != nil && !strings.Contains(err.Error(), want) {
			t.Errorf("%q: %v, %v", in, got, err)
		}
	}
	if d, _ := Declarations("padding: 4px 8px"); len(d) != 4 || d[1].Prop != style.PaddingRight || d[1].Value.Num != 8 {
		t.Errorf("padding: %v", d)
	}
}

// Everything that the inspector suggests is valid.
func TestSuggestions(t *testing.T) {
	all := Properties()
	for _, want := range []string{"justify-content", "padding", "padding-left", "border", "box-shadow", "backdrop-filter", "flex", "color"} {
		if !slices.Contains(all, want) {
			t.Errorf("%s is missing", want)
		}
	}
	if len(all) < 70 || slices.Contains(all, "justify-items") || slices.Contains(all, "") {
		t.Errorf("%d properties: %v", len(all), all)
	}
	// What completes the beginning of a function.
	rest := map[string]string{"linear-gradient(": "red, blue)", "blur(": "2px)", "refract(": "2px)", "translate(": "1px, 2px)", "translateX(": "1px)", "translateY(": "1px)",
		"scale(": "2)", "rotate(": "3deg)", "cubic-bezier(": "0, 0, 1, 1)"}
	for _, p := range all {
		values := Values(p)
		for _, v := range values {
			text := v
			if strings.HasSuffix(v, "(") {
				if text = v + rest[v]; rest[v] == "" {
					t.Errorf("%s: unknown function %s", p, v)
				}
			}
			if p == "animation" && v != "none" {
				text = "appear 1s " + text
			}
			if _, err := Declarations(p + ": " + text); err != nil {
				t.Errorf("%s: %s: %v", p, v, err)
			}
		}
		if unique := slices.Compact(slices.Sorted(slices.Values(values))); len(unique) != len(values) {
			t.Errorf("%s: something is twice: %v", p, values)
		}
		if !AcceptsLength(p) && !AcceptsColor(p) && len(values) < 2 && !strings.Contains("aspect-ratio flex-grow flex-shrink line-clamp line-height", p) {
			t.Errorf("there is nothing to suggest for %s", p)
		}
	}
	if v := Values("justify-content"); !slices.Equal(v, []string{"center", "flex-end", "flex-start", "space-around", "space-between", "space-evenly", "inherit"}) {
		t.Errorf("justify-content: %v", v)
	}
	for _, c := range ColorNames() {
		if !accepts("color", c) {
			t.Errorf("the color %s", c)
		}
	}
}

// While the user types, every quote, bracket and comment is open for a moment.
func TestUnfinishedDeclarations(t *testing.T) {
	for text, want := range map[string]string{
		`color: "re`: `closing "`, `font-family: "Ar`: `closing "`, `font-family: 'Ar`: "closing '", `font-family: "`: `closing "`, `font-family: "a\`: `closing "`,
		`font-family: "a\"`: `closing "`, `"`: `closing "`, "color: rgb(1, 2": "closing )", "font-family: Arial, (": "closing )", "gap: 1px; /*": "closing */",
		"gap: 1px /*/": "closing */", "font-family: a)": "no (", "color: red}": "like in a stylesheet", "gap: 1px {": "like in a stylesheet", "}": "like in a stylesheet", "": "like in a stylesheet",
	} {
		if d, err := Declarations(text); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%s: %v, %v, want %q", text, d, err, want)
		}
	}
	for _, text := range []string{`font-family: "Arial", 'x(}'`, "gap: 1px /* ( } \" */", "color: rgb(1, 2, 3);", `font-family: "a\"b"`, "/**/ gap: 1px"} {
		if d, err := Declarations(text); err != nil || len(d) != 1 {
			t.Errorf("%s: %v, %v", text, d, err)
		}
	}
	// The compiler itself survives it, too.
	for _, css := range []string{`a { b: "c`, `a { b: "c\`, `a { b: 'c }`, `"`, `a { b: (`, "a { /*", "a {", "}"} {
		parseBlocks(css, 0, &block{})
	}
}

// TestTypingEverything types all values of all properties one character after the other, with something unexpected in
// between. Nothing may panic.
func TestTypingEverything(t *testing.T) {
	if testing.Short() {
		t.Skip("millions of texts")
	}
	unexpected := []string{"", `"`, "'", `\`, `"\`, "(", ")", "{", "}", "/", "/*", "*/", ",", ";", ":", "-", ".", "#", "%", "!", "@", "é", "\x00", "var(", "0", "1e", "+"}
	more := []string{`"Arial", 'x'`, "rgb(1, 2, 3)", "var(--a, var(--b, 2px))", "1px solid red", "linear-gradient(to right, red 10%, blue)", "2s ease, color 1s cubic-bezier(1, 2, 3, 4)", "1e99px", "-1", ""}
	text := ""
	defer func() {
		if r := recover(); r != nil {
			t.Fatalf("%q: panic: %v", text, r)
		}
	}()
	for _, name := range append(Properties(), "--x", "nonsense") {
		for _, v := range append(Values(name), more...) {
			full := name + ": " + v + ";"
			for i := range len(full) + 1 {
				for _, u := range unexpected {
					text = full[:i] + u
					Declarations(text)
					text += full[i:]
					Declarations(text)
				}
			}
		}
	}
}
