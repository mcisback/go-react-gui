package greg

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
)

// TestAllEvents checks that the list for copying contains every event, and that each line works after removing the //.
func TestAllEvents(t *testing.T) {
	// What the packages have.
	missing := map[string]bool{}
	for _, pkg := range []string{"ui", "widgets", "charts", "files"} {
		names, _ := filepath.Glob("../../" + pkg + "/*.go")
		for _, name := range names {
			if strings.HasSuffix(name, "_test.go") {
				continue
			}
			f, err := parser.ParseFile(token.NewFileSet(), name, nil, parser.SkipObjectResolution)
			if err != nil {
				t.Fatal(err)
			}
			ast.Inspect(f, func(n ast.Node) bool {
				typ, ok := n.(*ast.TypeSpec)
				if !ok || !typ.Name.IsExported() {
					return true
				}
				s, ok := typ.Type.(*ast.StructType)
				if !ok {
					return true
				}
				for _, field := range s.Fields.List {
					if _, ok := field.Type.(*ast.FuncType); ok {
						for _, n := range field.Names {
							if strings.HasPrefix(n.Name, "On") {
								missing[pkg+"."+typ.Name.Name+"."+n.Name] = true
							}
						}
					}
				}
				return true
			})
		}
	}
	// They belong to the application or to the generator for forms, not to a component.
	for _, other := range []string{"ui.WindowOptions.OnError", "widgets.FormOptions.OnSuccess"} {
		if !missing[other] {
			t.Errorf("%s does not exist", other)
		}
		delete(missing, other)
	}

	// What people get, without the // and with different names.
	list := eventList("C", "view.go")
	lines := regexp.MustCompile(`(?m)^//\t(func \(c \*C\) )(\w+)(\(.*)$`).FindAllStringSubmatch(list, -1)
	var code strings.Builder
	i := 0
	for _, group := range allEvents {
		for _, e := range group.events {
			name, _, _ := strings.Cut(e.method, "(")
			if i >= len(lines) || lines[i][2] != name {
				t.Fatalf("the list has no line for %s", e.method)
			}
			fmt.Fprintf(&code, "%s%s%d%s\n", lines[i][1], name, i, lines[i][3])
			for _, in := range strings.Fields(e.in) {
				fmt.Fprintf(&code, "var _ = %s{%s: (&C{}).%[2]s%d}\n", in, name, i)
				props, _, _ := strings.Cut(in, "[")
				delete(missing, props+"."+name)
			}
			i++
		}
	}
	for name := range missing {
		t.Errorf("the list lacks %s", name)
	}
	if testing.Short() {
		return
	}
	dir := create(t, "listed", "-template", "blank")
	if err := os.Mkdir(filepath.Join(dir, "all"), 0o755); err != nil {
		t.Fatal(err)
	}
	text := "type C struct{ ui.Controller }\n\n" + code.String()
	write(t, dir, "all/all.go", "package all\n\nimport (\n"+importLines(importsOf(text, "ui"))+")\n\n"+text)
	if out, err := program(dir, "go", "vet", "./all").CombinedOutput(); err != nil {
		t.Errorf("%v\n%s", err, out)
	}
	if !slices.Contains(strings.Split(list, "\n"), "//\tfunc (c *C) OnHover(over bool) {} // true when the pointer comes, false when it goes") {
		t.Error(list)
	}
}
