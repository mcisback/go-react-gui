package greg

import (
	"bytes"
	"os"
	"path/filepath"
	"slices"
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

	// A file that is not part of "greg dev", and a test program that must not run just because of new names.
	write(t, dir, "release.go", "//go:build !dev\n\npackage main\n\nimport \"github.com/mcisback/go-react-gui/ui\"\n\nvar _ = ui.StackProps{Classes: nil}\n")
	write(t, dir, "parts/main_test.go", "package parts\n\nimport (\n\t\"os\"\n\t\"testing\"\n)\n\nfunc TestMain(m *testing.M) {\n\tos.WriteFile(\"it-ran\", nil, 0o644)\n\tm.Run()\n}\n")
	write(t, dir, "rare.go", "//go:build rare && !rare\n\npackage main\n\nvar _ = ui.StackProps{Classes: nil}\n")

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
		"ui.Row(ui.StackProps{Classes:", "ui.RowWithProps(ui.StackProps{CSSClasses:", "ui.Column(ui.StackProps{Classes:", "ui.ColumnWithProps(ui.StackProps{CSSClasses:",
		"ui.Box(box)", "ui.BoxWithProps(box)").Replace(oldCode)
	got, _ := os.ReadFile(filepath.Join(dir, "app.go"))
	if string(got) != want {
		t.Errorf("the code is now:\n%s", got)
	}
	for _, s := range []string{"app.go: new names in 11 places", "parts/part.go: new names in 2 places", "parts/part_test.go", "release.go: new names", "look at  ", "rare.go"} {
		if !strings.Contains(out.String(), s) {
			t.Errorf("%q is missing in:\n%s", s, out.String())
		}
	}
	if _, err := os.Stat(filepath.Join(dir, "parts", "it-ran")); err == nil {
		t.Error("the tests of the application were started")
	}
	if out, err := program(dir, "go", "vet", "./...").CombinedOutput(); err != nil {
		t.Errorf("%v\n%s", err, out)
	}
	// Again, there is nothing to do.
	os.Remove(filepath.Join(dir, "rare.go"))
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

// Files for other systems have to be compiled for these.
func TestVariants(t *testing.T) {
	dir := t.TempDir()
	const old = "var x = ui.StackProps{Classes: nil}\n"
	write(t, dir, "new.go", "package main\n\nvar x = ui.StackProps{CSSClasses: nil}\n")
	if list, left, err := variants(dir); err != nil || len(list) > 0 || len(left) > 0 {
		t.Errorf("without old names: %v %v %v", list, left, err)
	}
	for name, constraint := range map[string]string{
		"app.go": "", "app_test.go": "", "menu_windows.go": "", "menu_darwin.go": "", "menu_linux.go": "", "other.go": "//go:build !windows\n\n", "release.go": "//go:build !dev\n\n",
		"never.go": "//go:build ignore\n\n", "_draft.go": "", "chip_arm64.go": "", "chip_amd64.go": "",
	} {
		write(t, dir, name, constraint+"package main\n\n"+old)
	}
	list, left, err := variants(dir)
	if err != nil || len(left) != 1 || filepath.Base(left[0]) != "never.go" {
		t.Errorf("left %v %v", left, err)
	}
	systems := map[string]bool{}
	for _, v := range list {
		systems[v.goos] = true
	}
	if len(systems) != 3 || !systems["windows"] || !systems["darwin"] || !systems["linux"] || !slices.ContainsFunc(list, func(v variant) bool { return v.tags == "" }) || len(list) > 6 {
		t.Errorf("variants %v", list)
	}
}

func TestRenamedFunctions(t *testing.T) {
	t.Parallel()
	dir := create(t, "Functions", "-template", "blank")
	const old = `package main

import (
	"github.com/mcisback/go-react-gui/ui"
	gui "github.com/mcisback/go-react-gui/ui"
)

type Props struct{ Text string }

func Part(ctx ui.Context, p Props) ui.Node { return ui.Text(p.Text) }

type mine struct{}

func (mine) ComponentWith(any, any) ui.Node { return nil }

// ui.ComponentWith stays in comments.
func All(ctx ui.Context) ui.Node {
	place := ui.ComponentWith[Props]
	return ui.Column(ui.StackProps{}, ui.ComponentWith(Part, Props{"ui.ComponentWith"}), gui.ComponentWith(Part, Props{}), place(Part, Props{}), other())
}

func other() ui.Node {
	ui := mine{}
	return ui.ComponentWith(nil, nil)
}
`
	write(t, dir, "all.go", old)
	write(t, dir, "menu_windows.go", "package main\n\nimport \"github.com/mcisback/go-react-gui/ui\"\n\nvar _ = ui.ComponentWith(Part, Props{})\n")
	var out bytes.Buffer
	c := &cli{out: &out, errs: &out}
	if err := c.updateCode(dir); err != nil {
		t.Fatal(err)
	}
	want := strings.NewReplacer("ui.StackProps{}, ", "", "place := ui.ComponentWith[", "place := ui.ComponentWithProps[", "ui.ComponentWith(Part", "ui.ComponentWithProps(Part").Replace(old)
	if got, _ := os.ReadFile(filepath.Join(dir, "all.go")); string(got) != want {
		t.Errorf("the code is now:\n%s", got)
	}
	if s := out.String(); !strings.Contains(s, "all.go: new names in 4 places") || !strings.Contains(s, "menu_windows.go: new names in 1 place") {
		t.Error(s)
	}
	if out, err := program(dir, "go", "vet", "./...").CombinedOutput(); err != nil {
		t.Errorf("%v\n%s", err, out)
	}
	out.Reset()
	if err := c.updateCode(dir); err != nil || out.Len() > 0 {
		t.Errorf("%v %s", err, out.String())
	}
}

func TestSplitFunctions(t *testing.T) {
	t.Parallel()
	dir := create(t, "Split", "-template", "blank")
	const old = `package main

import (
	"github.com/mcisback/go-react-gui/ui"
	gui "github.com/mcisback/go-react-gui/ui"
	"github.com/mcisback/go-react-gui/widgets"
)

type own struct{}

func (own) Row(any, ...any) ui.Node { return nil }

// ui.Row(ui.StackProps{}, a) stays in comments.
func Old(ctx ui.Context) ui.Node {
	var rows []ui.Node
	a, b := ui.Text("a"), ui.Text("ui.Column(ui.StackProps{}, b)")
	props, boxes := ui.StackProps{Gap: 4}, []ui.BoxProps{{Name: "x"}}
	pointer := &props
	one := ui.Column(ui.StackProps{}, a, b)
	two := ui.Column(ui.StackProps{},
		a, // the first
		ui.Row(ui.StackProps{Gap: 8}, a, ui.Row(ui.StackProps{}, b)),
	)
	three := ui.Column(
		ui.StackProps{},
		a,
	)
	four := gui.Box(gui.BoxProps{}, ui.Column(props, a), ui.Box(boxes[0]), ui.Row(*pointer, rows...))
	five := []ui.Node{ui.Column(ui.StackProps{}), ui.Column(ui.StackProps{}, rows...), ui.ScrollView(ui.ScrollProps{Gap: 2}, rows...), ui.Grid(ui.GridProps{Columns: 2}, a), ui.Stack(ui.StackProps{}, a), ui.Wrap(ui.StackProps{Gap: 1}, a)}
	six := widgets.Toaster(widgets.ToasterProps{}, widgets.Card(widgets.CardProps{Title: "t"}, a), widgets.Card(widgets.CardProps{}, a), widgets.SplitView(widgets.SplitViewProps{}, a, b))
	seven := own{}.Row(ui.StackProps{}, a)
	return ui.Fragment(append(five, one, two, three, four, six, seven, ui.ButtonWith(ui.ButtonProps{Text: "x"}), ui.TextWith(ui.TextProps{}, "y"))...)
}
`
	const want = `package main

import (
	"github.com/mcisback/go-react-gui/ui"
	gui "github.com/mcisback/go-react-gui/ui"
	"github.com/mcisback/go-react-gui/widgets"
)

type own struct{}

func (own) Row(any, ...any) ui.Node { return nil }

// ui.Row(ui.StackProps{}, a) stays in comments.
func Old(ctx ui.Context) ui.Node {
	var rows []ui.Node
	a, b := ui.Text("a"), ui.Text("ui.Column(ui.StackProps{}, b)")
	props, boxes := ui.StackProps{Gap: 4}, []ui.BoxProps{{Name: "x"}}
	pointer := &props
	one := ui.Column(a, b)
	two := ui.Column(
		a, // the first
		ui.RowWithProps(ui.StackProps{Gap: 8}, a, ui.Row(b)),
	)
	three := ui.Column(
		a,
	)
	four := gui.Box(ui.ColumnWithProps(props, a), ui.BoxWithProps(boxes[0]), ui.RowWithProps(*pointer, rows...))
	five := []ui.Node{ui.Column(), ui.Column(rows...), ui.ScrollViewWithProps(ui.ScrollProps{Gap: 2}, rows...), ui.GridWithProps(ui.GridProps{Columns: 2}, a), ui.Stack(a), ui.WrapWithProps(ui.StackProps{Gap: 1}, a)}
	six := widgets.Toaster(widgets.CardWithProps(widgets.CardProps{Title: "t"}, a), widgets.Card(a), widgets.SplitView(a, b))
	seven := own{}.Row(ui.StackProps{}, a)
	return ui.Fragment(append(five, one, two, three, four, six, seven, ui.ButtonWithProps(ui.ButtonProps{Text: "x"}), ui.TextWithProps(ui.TextProps{}, "y"))...)
}
`
	write(t, dir, "old.go", old)
	write(t, dir, "old_test.go", "package main\n\nimport (\n\t\"testing\"\n\n\t\"github.com/mcisback/go-react-gui/ui\"\n)\n\nfunc TestOld(t *testing.T) {\n\tp := ui.StackProps{}\n\t_ = ui.Row(p)\n\t_ = ui.Row(p, ui.Text(\"x\"), ui.Row(p, ui.Text(\"y\")))\n}\n")
	if out, code := fast(t, dir, "", "build"); code == 0 || !strings.Contains(out, "takes only its content since GoReactGUI 0.10.0") {
		t.Errorf("exit code %d\n%s", code, out)
	}
	var out bytes.Buffer
	c := &cli{out: &out, errs: &out}
	if err := c.updateCode(dir); err != nil {
		t.Fatal(err)
	}
	if got, _ := os.ReadFile(filepath.Join(dir, "old.go")); string(got) != want {
		t.Errorf("the code is now:\n%s", got)
	}
	if out, err := program(dir, "go", "vet", "./...").CombinedOutput(); err != nil {
		t.Errorf("%v\n%s", err, out)
	}
	if s := out.String(); !strings.Contains(s, "old_test.go: new names in 3 places") {
		t.Error(s)
	}
	out.Reset()
	if err := c.updateCode(dir); err != nil || out.Len() > 0 {
		t.Errorf("again: %v %s", err, out.String())
	}
}
