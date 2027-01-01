package stylecompiler

import (
	"strings"
	"testing"
)

// FuzzCompile looks for stylesheets that end the compiler. Whatever somebody writes, it has to return a stylesheet or an error.
func FuzzCompile(f *testing.F) {
	for _, s := range []string{
		".a { color: red }", "$x: 4px; .a { &:hover { padding: $x * 2 } }", `.a { font-family: "Arial", 'x y' }`, `.a { font-family: "Ar`, ".a { color: rgb(1, 2", "/* x", "}", "{", ".a {", ".a { : }",
		".a { color: }", ".a > .b::part(x):not(.c) { gap: 1e99px }", "@media (min-width: 300px) { .a { width: 50% } }", "@keyframes m { from { opacity: 0 } 50% { opacity: 1 } }", ".a { animation: m 1s infinite; }",
		".a { background: linear-gradient(90deg, red, blue 50%) }", ".a { box-shadow: 0 1px 2px rgba(0, 0, 0, .5), inset 0 0 1px red }", ".a { transform: scale(2) rotate(3deg) translate(1px, 2%) }",
		".a { transition: color .2s cubic-bezier(.1, .2, .3, .4) }", ":root { --x: 1px } .a { gap: var(--x, 2px) }", ".a { backdrop-filter: blur(4px) refract(18px) }", ".a { border: 1px solid }", "@", "\\", ".a { color: \\", ".a { filter: blur( }",
	} {
		f.Add(s, false)
		f.Add(s, true)
	}
	f.Fuzz(func(t *testing.T, src string, scss bool) {
		file := "fuzz.css"
		if scss {
			// These may run forever, or read other files, because their author said so.
			for _, s := range []string{"@while", "@for", "@each", "@import", "@use", "@include", "@function", "load-css"} {
				if strings.Contains(strings.ToLower(src), s) {
					t.Skip()
				}
			}
			file = "fuzz.scss"
		}
		sheet, err := Compile(file, []byte(src), Options{})
		if (sheet == nil) == (err == nil) {
			t.Errorf("stylesheet %v, error %v", sheet, err)
		}
		if err == nil {
			if _, err := Generate("p", "Styles", sheet); err != nil {
				t.Errorf("no Go code for it: %v", err)
			}
		}
	})
}
