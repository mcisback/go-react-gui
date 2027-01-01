//go:build goreactgui_inspector

package stylecompiler

import (
	"reflect"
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
