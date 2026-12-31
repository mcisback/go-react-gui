package greg

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const oldCode = `package main

import (
	"github.com/mcisback/go-react-gui/ui"
	"github.com/mcisback/go-react-gui/widgets"
)

// Card has a field with the same name, and Classes is also in this comment.
type Card struct{ Classes []string }

func App(ctx ui.Context) ui.Node {
	card := Card{Classes: []string{"mine"}}
	box := ui.BoxProps{
		Name:    "x",
		Classes: []string{"ü"},
	}
	box.Classes = append(box.Classes, card.Classes...)
	list := widgets.ListProps[string, string]{Classes: []string{"list"}, Key: func(s string) string { return s }, Row: func(s string) ui.Node { return ui.Text(s) }}
	for range 2 {
		list.Classes = append(list.Classes, "Classes: []string")
	}
	return ui.Row(ui.StackProps{Classes: []string{"a"}}, ui.Column(ui.StackProps{Classes: nil}), ui.Box(box), widgets.List(list))
}
`

func TestRenamedProperties(t *testing.T) {
	t.Parallel()
	dir := create(t, "Before", "-template", "blank")
	write(t, dir, "app.go", oldCode)
	if err := os.Mkdir(filepath.Join(dir, "parts"), 0o755); err != nil {
		t.Fatal(err)
	}
	write(t, dir, "parts/part.go", "package parts\n\nimport \"github.com/mcisback/go-react-gui/ui\"\n\nvar Part = ui.TextWith(ui.TextProps{Classes: []string{\"p\"}}, \"part\")\n")
	write(t, dir, "parts/part_test.go", "package parts\n\nimport (\n\t\"testing\"\n\n\t\"github.com/mcisback/go-react-gui/ui\"\n)\n\nfunc TestPart(t *testing.T) { _ = ui.StackProps{Classes: nil} }\n")

	// Building says what to do.
	if out, code := fast(t, dir, "", "build"); code == 0 || !strings.Contains(out, "Classes is called CSSClasses since GoReactGUI") || !strings.Contains(out, "Replace Classes: with CSSClasses:") {
		t.Errorf("exit code %d\n%s", code, out)
	}
	var out bytes.Buffer
	c := &cli{out: &out, errs: &out}
	if err := c.updateCode(dir); err != nil {
		t.Fatal(err)
	}
	want := strings.NewReplacer(
		"box := ui.BoxProps{\n\t\tName:    \"x\",\n\t\tClasses: ", "box := ui.BoxProps{\n\t\tName:       \"x\",\n\t\tCSSClasses: ",
		"box.Classes = append(box.Classes, card.Classes...)", "box.CSSClasses = append(box.CSSClasses, card.Classes...)",
		"string]{Classes:", "string]{CSSClasses:", "list.Classes = append(list.Classes,", "list.CSSClasses = append(list.CSSClasses,",
		"StackProps{Classes:", "StackProps{CSSClasses:").Replace(oldCode)
	got, _ := os.ReadFile(filepath.Join(dir, "app.go"))
	if string(got) != want {
		t.Errorf("the code is now:\n%s", got)
	}
	for _, s := range []string{"app.go: new names of properties in 8 places", "parts/part.go: new names of properties in 1 place", "parts/part_test.go"} {
		if !strings.Contains(out.String(), s) {
			t.Errorf("%q is missing in:\n%s", s, out.String())
		}
	}
	if out, err := program(dir, "go", "vet", "./...").CombinedOutput(); err != nil {
		t.Errorf("%v\n%s", err, out)
	}
	// Again, there is nothing to do.
	out.Reset()
	if err := c.updateCode(dir); err != nil || out.Len() > 0 {
		t.Errorf("%v %s", err, out.String())
	}
	// Other mistakes stay as they are.
	write(t, dir, "parts/part.go", "package parts\n\nvar Part = missing\n")
	if err := c.updateCode(dir); err != nil || out.Len() > 0 {
		t.Errorf("%v %s", err, out.String())
	}
}

// An older greg that is installed does not know the new names, so the hint names the one of the project.
func TestRenameHint(t *testing.T) {
	const problem = "./app.go:35:24: unknown field Classes in struct literal of type ui.StackProps\n"
	p := &project{framework: "v0.8.0", tool: true}
	if hint := renameHint(problem, p); !strings.Contains(hint, "CSSClasses") || !strings.Contains(hint, "go tool greg upgrade v0.8.0") {
		t.Error(hint)
	}
	p.replaced = true
	if hint := renameHint(problem, p); !strings.Contains(hint, "Replace Classes: with CSSClasses:") || strings.Contains(hint, "upgrade") {
		t.Error(hint)
	}
	if hint := renameHint("./app.go:3:4: unknown field Classes in struct literal of type school.Room\n", p); hint != "" {
		t.Error(hint)
	}
}
