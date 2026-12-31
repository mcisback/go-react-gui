package greg

import (
	"fmt"
	"path/filepath"
	"slices"
	"strings"
)

const makeControllerHelp = `
  greg make:controller LoginForm          for the component LoginForm in components
  greg make:controller pages/Reports      for something in another folder

A controller holds the state of a component and has a method for each event, in a file of its
own. The component is then only the view. For a new component, "greg make:component LoginForm
-controller" creates both and connects them.

flags:
  -test          with a test of the logic, which needs no window
  -dir folder    where the component is; the default is components
  -force         replace existing files`

// controllerSource returns the file with the logic of a component.
func (b *blueprint) controllerSource() ([]byte, error) {
	name := b.Name + "Controller"
	var s strings.Builder
	fmt.Fprintf(&s, "// %s is the logic of %s: its state, and a method for each event.\ntype %[1]s struct {\n\tui.Controller\n", name, b.Name)
	if b.widget != nil && b.widget.value != "" {
		fmt.Fprintf(&s, "\tValue ui.State[%s] // what the user has entered\n", b.widget.value)
	}
	if b.widget == nil {
		s.WriteString("\tCount ui.State[int] // an example\n")
	}
	fmt.Fprintf(&s, "}\n\n// New%s creates it. States that should not begin empty are set here: Name: ui.StateOf(\"Ada\").\nfunc New%[1]s() *%[1]s {\n\treturn ui.NewController(&%[1]s{})\n}\n", name)
	if b.widget == nil {
		fmt.Fprintf(&s, "\n// Click runs on a click on the button.\nfunc (c *%s) Click() {\n\tc.Count.Set(c.Count.Get() + 1)\n}\n", name)
	}
	for _, e := range b.handled {
		typ, _ := e.signature()
		about := "runs " + e.about
		if e.name == "Change" {
			about = "runs after every change. c.Value has the new value already"
		}
		_, body, _ := strings.Cut(e.handler(b.Name), "\n")
		fmt.Fprintf(&s, "\n// %s %s.\nfunc (c *%s) %s%s {\n%s\n", e.name, about, name, e.name, strings.TrimPrefix(typ, "func"), body)
	}
	code := s.String()
	return render("make/widget.go", struct {
		Package string
		Imports [][]string
		Code    string
	}{b.Package, importsOf(code, "ui"), code})
}

// controllerTest returns a test of the logic.
func (b *blueprint) controllerTest() ([]byte, error) {
	name := b.Name + "Controller"
	var s strings.Builder
	fmt.Fprintf(&s, "func Test%s(t *testing.T) {\n\tc := New%[1]s()\n", name)
	switch {
	case b.widget == nil:
		s.WriteString("\tc.Click()\n\tif n := c.Count.Get(); n != 1 {\n\t\tt.Errorf(\"counted %d\", n)\n\t}\n")
	default:
		for _, e := range b.handled {
			if e.typ == "func()" {
				fmt.Fprintf(&s, "\tc.%s()\n", e.name)
			}
		}
	}
	s.WriteString("\t// Call the methods like the view does, and check the states and what was sent to other controllers.\n\tif sent := c.Sent(); len(sent) != 0 {\n\t\tt.Errorf(\"sent %v\", sent)\n\t}\n}\n")
	return render("make/widget.go", struct {
		Package string
		Imports [][]string
		Code    string
	}{b.Package, [][]string{{"testing"}}, s.String()})
}

// makeController adds a controller to an existing component.
func (c *cli) makeController(args []string) error {
	f := c.flags()
	dir, force, test := f.String("dir", "", ""), f.Bool("force", false, ""), f.Bool("test", false, "")
	args, err := parse(f, args)
	if err != nil {
		return err
	}
	if len(args) == 0 && interactive() {
		name, err := c.prompter().input("For which component?", "LoginForm")
		if err != nil {
			return err
		}
		args = strings.Fields(name)
	}
	if len(args) != 1 {
		return c.usagef("Name one component.")
	}
	usual := "components"
	if first, _, ok := strings.Cut(filepath.ToSlash(args[0]), "/"); ok && *dir == "" {
		if there, err := filepath.Glob(filepath.Join(c.path(first), "*.go")); err == nil && len(there) > 0 {
			usual = first // pages/Reports is in pages, not in components/pages
		}
	}
	t, err := c.target(strings.TrimSuffix(args[0], "Controller"), usual, *dir)
	if err != nil {
		return err
	}
	g, err := t.generated()
	if err != nil {
		return err
	}
	b := &blueprint{generated: g, controller: true, widget: &widget{name: g.Name}, handled: []event{{"Click", "func()", "on a click"}}}
	files := map[string][]byte{}
	file := filepath.Join(t.folder, snake(g.Name)+"_controller.go")
	if files[file], err = b.controllerSource(); err != nil {
		return err
	}
	if *test {
		if files[filepath.Join(t.folder, snake(g.Name)+"_controller_test.go")], err = b.controllerTest(); err != nil {
			return err
		}
	}
	if err := collisions(t.folder, files); err != nil {
		return err
	}
	if err := c.write(files, *force); err != nil {
		return err
	}
	where := ""
	if all, err := scan("."); err == nil {
		if i := slices.IndexFunc(all, func(f found) bool { return f.name == g.Name }); i >= 0 {
			where = fmt.Sprintf(" (%s:%d)", all[i].file, all[i].line)
		}
	}
	code := func(text string) { fmt.Fprintf(c.out, "%s\n", c.paint(c.out, green, indent(text, "    "))) }
	fmt.Fprintf(c.out, "\n%s Connect it. In %s%s, get the controller at the beginning:\n\n", c.paint(c.out, bold, "1."), g.Name, where)
	code(fmt.Sprintf("c := ui.UseController(ctx, New%sController)", g.Name))
	fmt.Fprintf(c.out, "\n%s Move the logic there: a field for each state, and a method for each event.\n\n", c.paint(c.out, bold, "2."))
	code("name := ui.UseState(ctx, \"name\", \"\")    becomes    Name ui.State[string]\nOnClick: func() { … }                    becomes    OnClick: c.Click")
	fmt.Fprintf(c.out, "\n%s See what happens while you use it:\n\n", c.paint(c.out, bold, "3."))
	code("greg dev -trace")
	c.note("\nAll about controllers: %s", controllerGuide)
	return nil
}

const controllerGuide = "https://github.com/mcisback/go-react-gui/blob/main/docs/controllers.md"
