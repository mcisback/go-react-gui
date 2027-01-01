//go:build goreactgui_inspector

package stylecompiler

import "testing"

// FuzzDeclarations looks for texts that end the inspector while somebody types.
func FuzzDeclarations(f *testing.F) {
	for _, s := range []string{"color: red", `font-family: "Ar`, "'", "margin: 1px 2px; gap", "var(--", "rgb(1, 2", "--primary: \"", "/* x", "a:b:c", ";", ":", "transform: scale(", "background: linear-gradient(red)", `content: "\`} {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, text string) {
		if out, err := Declarations(text); (len(out) == 0) == (err == nil) {
			t.Errorf("%d declarations, error %v", len(out), err)
		}
	})
}
