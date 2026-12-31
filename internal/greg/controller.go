package greg

import (
	"fmt"
	"path"
	"path/filepath"
	"slices"
	"strings"
)

const makeControllerHelp = `
  greg make:controller LoginForm          for the component LoginForm, wherever it is
  greg make:controller pages/Reports      for something in another folder

A controller holds the state of a component and has a method for each event, in a file of its
own. The component is then only the view. For a new component, "greg make:component LoginForm
-controller" creates both and connects them.

At the end of the file is a list of all events of all elements, as methods to copy from.

flags:
  -test          with a test of the logic, which needs no window
  -dir folder    where the component is, if there are several with this name
  -force         replace existing files`

// controllerFiles adds the file with the logic of a component, and perhaps its test. view is the name of the file
// with the component, without the ending.
func (b *blueprint) controllerFiles(files map[string][]byte, folder, view string, test bool) error {
	code, err := b.controllerSource(view + ".go")
	if err != nil {
		return err
	}
	name := filepath.Join(folder, snake(b.Name)+"_controller")
	files[name+".go"] = code
	if test {
		files[name+"_test.go"], err = b.controllerTest()
	}
	return err
}

// controllers does the same for what the other generators create.
func (g *generated) controllers(files map[string][]byte, folder, view, kind string, test bool) error {
	b := &blueprint{generated: g, controller: true, kind: kind}
	return b.controllerFiles(files, folder, view, test)
}

// methodsOf returns the methods of the controllers that do not belong to a widget.
func methodsOf(kind string) []event {
	switch kind {
	case "form":
		return []event{
			{"Validate", "", "after every change, and says what is wrong with the values"},
			{"OnSubmit", "", "when the values are right and the user saves them; stores them, in the background"},
			{"OnSuccess", "", "after OnSubmit has returned without an error"},
			{"OnFailure", "", "after OnSubmit has returned an error, which the form shows already"},
		}
	case "dialog":
		return []event{{"OnConfirm", "", "when the user agrees with OK"}}
	}
	return []event{{"OnClick", "", "on a click on the button, which is only an example"}}
}

// asMethods returns the events with the names of their methods.
func asMethods(events []event) []event {
	out := slices.Clone(events)
	for i := range out {
		out[i].name = "On" + out[i].name
	}
	return out
}

// controllerSource returns the file with the logic of a component.
func (b *blueprint) controllerSource(view string) ([]byte, error) {
	name := b.Name + "Controller"
	var s strings.Builder
	if b.kind == "form" {
		body, err := render("make/form_controller.body", b.generated)
		if err != nil {
			return nil, err
		}
		s.Write(body)
	} else {
		example := b.widget == nil && b.kind != "dialog" // a button that counts
		if b.kind == "dialog" {
			b.handled = []event{{"Confirm", "func()", "when the user agrees with OK"}}
		}
		fmt.Fprintf(&s, "// %s is the logic of %s: its state, and a method for each event.\ntype %[1]s struct {\n\tui.Controller\n", name, b.Name)
		if b.widget != nil && b.widget.value != "" {
			fmt.Fprintf(&s, "\tValue ui.State[%s] // what the user has entered\n", b.widget.value)
		}
		if example {
			s.WriteString("\tCount ui.State[int] // an example\n")
		}
		fmt.Fprintf(&s, "}\n\n// New%s creates it. States that should not begin empty are set here: Name: ui.StateOf(\"Ada\").\nfunc New%[1]s() *%[1]s {\n\treturn ui.NewController(&%[1]s{})\n}\n", name)
		if example {
			fmt.Fprintf(&s, "\n// OnClick runs on a click on the button.\nfunc (c *%s) OnClick() {\n\tc.Count.Set(c.Count.Get() + 1)\n}\n", name)
		}
		for _, e := range b.handled {
			typ, _ := e.signature()
			about := "runs " + e.about
			if e.name == "Change" {
				about = "runs after every change. c.Value has the new value already"
			}
			_, body, _ := strings.Cut(e.handler(b.Name), "\n")
			fmt.Fprintf(&s, "\n// On%s %s.\nfunc (c *%s) On%[1]s%[4]s {\n%[5]s\n", e.name, about, name, strings.TrimPrefix(typ, "func"), body)
		}
	}
	code := s.String()
	imports := importsOf(code, "ui")
	return render("make/widget.go", struct {
		Package string
		Imports [][]string
		Code    string
	}{b.Package, imports, code + "\n" + eventList(name, view)})
}

// controllerTest returns a test of the logic.
func (b *blueprint) controllerTest() ([]byte, error) {
	name := b.Name + "Controller"
	var s strings.Builder
	fmt.Fprintf(&s, "func Test%s(t *testing.T) {\n\tc := New%[1]s()\n", name)
	switch {
	case b.kind == "form":
		fmt.Fprintf(&s, "\tvar v %s // enter values here, such as: v := %[1]s{…}\n\tt.Log(\"what is wrong with them: \", c.Validate(v))\n\tif _, err := c.OnSubmit(v); err != nil {\n\t\tt.Error(err)\n\t}\n", b.Data)
	case b.widget == nil && len(b.handled) == 0:
		s.WriteString("\tc.OnClick()\n\tif n := c.Count.Get(); n != 1 {\n\t\tt.Errorf(\"counted %d\", n)\n\t}\n")
	default:
		for _, e := range b.handled {
			if e.typ == "func()" {
				fmt.Fprintf(&s, "\tc.On%s()\n", e.name)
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
	named := strings.TrimSuffix(args[0], "Controller")
	t, err := c.target(named, "components", *dir)
	if err != nil {
		return err
	}
	var folders []string // where it can be; empty means anywhere
	if sub := path.Dir(strings.TrimSuffix(filepath.ToSlash(named), ".go")); sub != "." || *dir != "" {
		folders = []string{t.folder}
		if *dir == "" {
			// pages/Reports is in pages, and forms/NameInput in components/forms.
			folders = append(folders, filepath.FromSlash(sub), filepath.Clean(c.path(sub)))
		}
	}
	view, err := c.view(exported(t.name), folders)
	if err != nil {
		return err
	}
	t.folder = filepath.Dir(filepath.FromSlash(view.file))
	g, err := t.generated()
	if err != nil {
		return err
	}
	b := &blueprint{generated: g, controller: true, widget: &widget{name: g.Name}, handled: []event{{"Click", "func()", "on a click"}}}
	files := map[string][]byte{}
	if err := b.controllerFiles(files, t.folder, strings.TrimSuffix(filepath.Base(view.file), ".go"), *test); err != nil {
		return err
	}
	if err := collisions(t.folder, files); err != nil {
		return err
	}
	if err := c.write(files, *force); err != nil {
		return err
	}
	code := func(text string) { fmt.Fprintf(c.out, "%s\n", c.paint(c.out, green, indent(text, "    "))) }
	fmt.Fprintf(c.out, "\n%s Connect it. In %s (%s:%d), get the controller at the beginning:\n\n", c.paint(c.out, bold, "1."), g.Name, view.file, view.line)
	code(fmt.Sprintf("c := ui.UseController(ctx, New%sController)", g.Name))
	fmt.Fprintf(c.out, "\n%s Move the logic there: a field for each state, and a method for each event.\n\n", c.paint(c.out, bold, "2."))
	code("name := ui.UseState(ctx, \"name\", \"\")    becomes    Name ui.State[string]\nOnClick: func() { … }                    becomes    OnClick: c.OnClick")
	fmt.Fprintf(c.out, "\n    At the end of the new file is a list of all events, to copy from.\n")
	fmt.Fprintf(c.out, "\n%s See what happens while you use it:\n\n", c.paint(c.out, bold, "3."))
	code("greg dev -trace")
	c.note("\nAll about controllers: %s", controllerGuide)
	return nil
}

// view finds the component for a controller, in these folders or anywhere.
func (c *cli) view(name string, folders []string) (found, error) {
	all, err := scan(".")
	if err != nil {
		return found{}, err
	}
	all = slices.DeleteFunc(all, func(f found) bool {
		in := filepath.Dir(filepath.FromSlash(f.file))
		return f.name != name || len(folders) > 0 && !slices.ContainsFunc(folders, func(folder string) bool {
			return in == folder || in == filepath.Join(folder, home(name))
		})
	})
	switch len(all) {
	case 0:
		where := "in this project"
		if len(folders) > 0 {
			where = "in " + filepath.ToSlash(folders[min(1, len(folders)-1)])
		}
		return found{}, fmt.Errorf("there is no component %s %s.\nTo create it together with a controller: greg make:component %[1]s -controller", name, where)
	case 1:
		return all[0], nil
	}
	files := []string{}
	for _, f := range all {
		files = append(files, f.file)
	}
	return found{}, fmt.Errorf("there are several components %s, in %s.\nName the folder, too, such as: greg make:controller -dir %s %[1]s", name, strings.Join(files, " and "), filepath.ToSlash(filepath.Dir(files[0])))
}

const controllerGuide = "https://github.com/mcisback/go-react-gui/blob/main/docs/controllers.md"
