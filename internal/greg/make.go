package greg

import (
	"bytes"
	"embed"
	"errors"
	"fmt"
	"go/ast"
	"go/format"
	"go/parser"
	"go/token"
	"go/types"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"text/template"

	"github.com/mcisback/go-react-gui/internal/stylecompiler"
)

//go:embed templates
var templates embed.FS

// render fills in a template. Go code is formatted.
func render(name string, data any) ([]byte, error) {
	text, err := templates.ReadFile("templates/" + name + ".tmpl")
	if err != nil {
		return nil, err
	}
	t, err := template.New(name).Option("missingkey=error").Parse(string(text))
	if err != nil {
		return nil, err
	}
	var b bytes.Buffer
	if err := t.Execute(&b, data); err != nil {
		return nil, err
	}
	if !strings.HasSuffix(name, ".go") {
		return b.Bytes(), nil
	}
	code, err := format.Source(b.Bytes())
	if err != nil {
		return nil, fmt.Errorf("template %s: %w\n%s", name, err, b.Bytes())
	}
	return spread(code)
}

// kind is something that "greg make" generates.
type kind struct {
	name    string
	folder  string
	about   string
	suffix  string // that names end with, such as Dialog
	prefix  string
	example string // arguments
	details string
	fields  bool // takes a list of fields
	// use explains how to use the result, and steps does so for components.
	use   func(g *generated) string
	steps func(g *generated) steps
}

// generated is what templates can refer to.
type generated struct {
	Name, Title, Kebab, Private string // PriceTag, "Price Tag", price-tag, priceTag
	Article, Article2           string // for Name and Data
	Data                        string // a form for a Contact is a ContactForm
	Package, Import             string
	Imports                     []string
	Groups                      [][]string // imports of the test
	Fields                      []field
	Style                       bool
	Controller                  bool
	Sheet                       string // the variable with the styles
	Call                        string // code that renders it
	Base, Accent, Radius        string // of themes
	Failure                     string // an example of an error of a form
}

type field struct {
	Name, Private, Key, Type string
	Show                     string // code
	Check, Problem           string // code of a condition that is not allowed, and a message
}

func article(s string) string {
	if strings.ContainsAny(s[:1], "AEIOUaeiou") {
		return "an"
	}
	return "a"
}

const fieldHelp = `
Properties are given as name:type. Types: string, int, float, bool, time, func, node`

const formHelp = `
Fields are given as name:type. Types: text, email, password, longtext, number, bool, date

It generates a type for the values, the form, and a function that checks the values.`

var kinds = []*kind{
	{name: "page", folder: "pages", about: "a page", example: "Reports",
		steps: func(g *generated) steps {
			s := g.steps("ui.Component("+g.place()+")", "README.md")
			s.custom = true
			s.extra = "In a project with a sidebar, add it to navigation in app.go instead:\n\n" + fmt.Sprintf("    {%q, icons.File, %s},", g.Title, g.place())
			return s
		}},
	{name: "dialog", folder: "components", about: "a dialog", suffix: "Dialog", example: "Rename",
		steps: func(g *generated) steps {
			if g.Controller {
				return g.whileOpen("overlays.md#dialog")
			}
			return g.whileOpen("overlays.md#dialog", event{"Confirm", "func()", "when the user agrees with OK"})
		}},
	{name: "window", folder: "components", about: "a second window", suffix: "Window", example: "Preferences",
		steps: func(g *generated) steps { return g.whileOpen("overlays.md#subwindow") }},
	{name: "form", folder: "components", about: "a form with validation", suffix: "Form", example: "Contact name:text email:email born:date", fields: true,
		details: formHelp,
		steps: func(g *generated) steps {
			if g.Controller {
				return g.steps("ui.Component("+g.place()+")", "forms.md")
			}
			s := g.steps("ui.ComponentWithProps("+g.place()+", "+g.place()+"Props{})", "forms.md")
			data := strings.TrimSuffix(g.place(), g.Name) + g.Data
			s.handled = fmt.Sprintf(`ui.ComponentWithProps(%s, %[1]sProps{
	Initial: %s{}, // what is in the fields at the beginning
	Save: func(v %[2]s) error { log.Print("save"); return nil },
	OnSaved: func(v %[2]s) { log.Print("saved") },
	OnFailed: func(v %[2]s, err error) { log.Print("not saved: ", err) },
})`, g.place(), data)
			s.reports = []event{{"Saved", "", "after Save has returned without an error, for example to close a dialog"}, {"Failed", "", "after Save has returned an error, which the form shows already"}}
			s.extra = "Save stores the values, in a file or on a server. It may take its time.\nWhat it returns as an error is shown in the form."
			return s
		}},
	{name: "store", folder: "stores", about: "data that several components share", example: "Cart",
		use: func(g *generated) string {
			return importLine(g) + fmt.Sprintf("return %[1]s.Provide%[2]s(ctx, children...)   // in App\n\n%[3]s := %[1]s.Use%[2]s(ctx)   // in components below", g.Package, g.Name, g.Private)
		}},
	{name: "hook", folder: "hooks", about: "a hook of your own", prefix: "Use", example: "Toggle",
		use: func(g *generated) string {
			return importLine(g) + fmt.Sprintf("on, toggle := %s.%s(ctx, \"open\", false)", g.Package, g.Name)
		}},
	{name: "style", folder: "styles", about: "a stylesheet for the application", example: "Tables",
		use: func(g *generated) string {
			return fmt.Sprintf("Add it to the theme in styles/theme.go:\n\n    .Extend(%s)\n\nand to dev.go, so that changes appear at once:\n\n    \"%s/%s.scss\": %s.%s,", g.Sheet, g.Import, g.Kebab, g.Package, g.Sheet)
		}},
	{name: "theme", folder: "styles", about: "a theme, based on a built-in one", example: "Midnight",
		details: "\n  -base name     the theme that it changes; see \"greg themes\". The default is shadcn",
		use: func(g *generated) string {
			return fmt.Sprintf("Use it in styles/theme.go:\n\n    var Theme = ui.NewTheme(%q, %s).Extend(AppStyles)", g.Kebab, g.Sheet)
		}},
	{name: "test", folder: ".", about: "a test for the whole application", example: "Startup",
		use: func(g *generated) string { return "greg test -run Test" + g.Name }},
}

func importLine(g *generated) string { return fmt.Sprintf("import %q\n\n", g.Import) }

// place returns the name of a component as it is written in another package.
func (g *generated) place() string {
	if g.Package == "main" {
		return g.Name
	}
	return g.Package + "." + g.Name
}

func (g *generated) steps(node, page string) steps {
	s := steps{name: g.Name, node: node, more: "How to go on: " + guide + page}
	if g.Package != "main" {
		s.imports = fmt.Sprintf("import %q", g.Import)
	}
	return s
}

// whileOpen returns the instructions for a dialog or window.
func (g *generated) whileOpen(page string, events ...event) steps {
	s := g.steps(g.local(), page)
	s.open = true
	lines := ""
	for _, e := range events {
		lines += "On" + e.name + ": " + strings.Join(strings.Fields(e.handler(g.Name)), " ") + ", "
	}
	s.node = g.local()
	s.setup = whileOpen(g.Kebab, g.local(), "ui.ComponentWithProps("+g.place()+", "+g.place()+"Props{OnClose: func() { open.Set(false) }})")
	s.handled = "ui.ComponentWithProps(" + g.place() + ", " + g.place() + "Props{" + lines + "OnClose: func() { open.Set(false) }})"
	s.reports = append(events, event{"Close", "func()", "when the user wants to close it; stop rendering it then"})
	return s
}

func makeCommands() []*command {
	out := []*command{{name: "make:component", args: "[dir/]<Name> [name:type ...] [flags]", about: "create a component, from any ready-made one or empty", details: componentHelp, run: (*cli).makeComponent},
		{name: "make:controller", args: "[dir/]<Component> [flags]", about: "generate the logic for a component, in a file of its own", details: makeControllerHelp, run: (*cli).makeController}}
	for _, k := range kinds {
		args := "[dir/]<Name> [flags]"
		if k.fields {
			args = "[dir/]<Name> [name:type ...] [flags]"
		}
		details := fmt.Sprintf("  greg make:%s %s\n%s\n", k.name, k.example, k.details)
		if k.component() {
			details += "\nIn a terminal, greg asks whether you want a controller and a stylesheet; -yes prevents questions.\n" + extrasHelp + "\n"
			if k.folder == "components" {
				details += strings.TrimPrefix(flatHelp, "\n") + "\n"
			}
		} else if !strings.Contains(k.details, "  -") {
			details += "\n"
		}
		details += fmt.Sprintf("  -dir folder    where to put it; the default is %s\n  -force         replace existing files", k.folder)
		out = append(out, &command{name: "make:" + k.name, args: args, about: "generate " + k.about, details: details,
			run: func(c *cli, args []string) error { return c.make(k, args) }})
	}
	return out
}

func (c *cli) make(k *kind, args []string) error {
	f := c.flags()
	dir, force := f.String("dir", "", ""), f.Bool("force", false, "")
	base := "shadcn"
	var with extras
	if k.component() {
		with.register(f)
	} else if k.name == "theme" {
		f.StringVar(&base, "base", base, "")
	}
	args, err := parse(f, args)
	if err != nil {
		return err
	}
	if len(args) == 0 {
		if !interactive() {
			return c.usagef("The name is missing.")
		}
		example, _, _ := strings.Cut(k.example, " ")
		name, err := c.prompter().input("What is the name of the "+k.name+"?", example)
		if err != nil {
			return err
		}
		if args = strings.Fields(name); len(args) == 0 {
			return errCanceled
		}
	}
	if len(args) > 1 && !k.fields {
		return c.usagef("Unknown argument %q.", args[1])
	}
	t, err := c.target(args[0], k.folder, *dir)
	if err != nil {
		return err
	}
	fields := args[1:]
	if len(fields) == 0 && k.name == "form" {
		if fields, err = c.askFields(t.name, with.yes); err != nil {
			return err
		}
	}
	if k.component() {
		if err := with.ask(c, f); err != nil {
			return err
		}
	}
	return c.generate(k, t, fields, with, base, *force)
}

// askFields asks for the fields of a form.
func (c *cli) askFields(name string, yes bool) ([]string, error) {
	usual := usualFields(name)
	if yes {
		return strings.Fields(usual), nil
	}
	if !interactive() {
		return nil, nil
	}
	answer, err := c.prompter().input("Which fields does it have? Enter takes these. Types: text, email, password, longtext, number, bool, date", usual)
	if answer == "" {
		answer = usual
	}
	return strings.Fields(answer), err
}

// generate creates what the user has described.
func (c *cli) generate(k *kind, t *place, fields []string, with extras, base string, force bool) error {
	name, data := exported(t.name), exported(t.name)
	if s := strings.TrimSuffix(name, k.suffix); k.suffix != "" && s != "" {
		name, data = s+k.suffix, s
	}
	if s := strings.TrimPrefix(name, k.prefix); k.prefix != "" && s != "" {
		name = k.prefix + s
	}
	if k.name == "form" && data == name {
		return c.usagef("Name what is entered, such as Contact.")
	}
	if k.folder == "components" {
		if err := t.settle(name, with.flat); err != nil {
			return err
		}
	}
	t.name = name
	g, err := t.generated()
	if err != nil {
		return err
	}
	g.Style, g.Controller = with.style, with.controller
	if k.suffix != "" {
		g.Data, g.Title, g.Article2 = data, title(data), article(data)
	}
	if g.Failure = "Saving failed"; strings.Contains(usualFields(name), "password") {
		g.Failure = data + " failed" // Login failed
	}
	if k.name == "style" {
		g.Import = filepath.ToSlash(t.folder)
	}
	if err := g.parseFields(k, fields); err != nil {
		return c.usagef("%v", err)
	}

	file := goFile(g.Name)
	files := map[string][]byte{}
	add := func(template, name string) {
		if err == nil {
			files[filepath.Join(t.folder, name)], err = render("make/"+template, g)
		}
	}
	var sheet string
	switch {
	case k.name == "style" || k.name == "theme":
		sheet = filepath.Join(t.folder, g.Kebab+".scss")
		g.Sheet = stylecompiler.TargetOf(sheet).Variable
		if k.name == "theme" {
			if err := g.theme(base); err != nil {
				return err
			}
		}
		add(k.name+".scss", g.Kebab+".scss")
	case k.name == "test":
		add("test.go", snake(g.Name)+"_test.go")
	default:
		if g.Style {
			sheet = filepath.Join(t.folder, snake(g.Name)+".scss")
			g.Sheet = stylecompiler.TargetOf(sheet).Variable
			add("part.scss", snake(g.Name)+".scss")
		}
		if g.Controller && err == nil {
			err = g.controllers(files, t.folder, file, k.name, with.test)
			g.Imports = slices.DeleteFunc(g.Imports, func(p string) bool { return p == "strings" }) // to check the values
		}
		add(k.name+".go", file+".go")
		if with.test {
			call := g.Name + ")"
			g.Call = "ui.Component(" + call
			if props := g.properties(k.name); props != "" {
				g.Call = "ui.ComponentWithProps(" + g.Name + ", " + props + ")"
			}
			g.Groups = [][]string{{"testing"}, {framework + "/backend/headless", framework + "/ui"}}
			add("component_test.go", snake(g.Name)+"_test.go")
		}
	}
	if err != nil {
		return err
	}
	if err := collisions(t.folder, files); err != nil {
		return err
	}
	if err := c.write(files, force); err != nil {
		return err
	}
	if sheet != "" {
		if _, err := c.compile([]string{sheet}, stylecompiler.Options{}, false, true); err != nil {
			return err
		}
	}
	if k.steps != nil {
		s := k.steps(g)
		s.file = filepath.ToSlash(filepath.Join(t.folder, file+".go"))
		if g.Controller {
			s.controller, s.file = true, filepath.ToSlash(filepath.Join(t.folder, snake(g.Name)+"_controller.go"))
			s.methods, s.reports, s.custom = methodsOf(k.name), nil, false
			s.more += "\nAll about controllers: " + controllerGuide
		}
		c.explain(s)
		return nil
	}
	fmt.Fprintf(c.out, "\nUse it:\n\n    %s\n", strings.ReplaceAll(k.use(g), "\n", "\n    "))
	return nil
}

// component reports whether it can have a controller and a stylesheet.
func (k *kind) component() bool { return k.steps != nil }

// properties returns the properties for a test that only shows the component, or "" if it has none.
func (g *generated) properties(kind string) string {
	switch {
	case kind == "dialog" || kind == "window":
		return g.Name + "Props{OnClose: func() {}}"
	case kind == "form" && !g.Controller:
		return g.Name + "Props{}"
	}
	return ""
}

// declared returns the names that Go code declares for its package.
func declared(file string, code []byte) []string {
	f, err := parser.ParseFile(token.NewFileSet(), file, code, parser.SkipObjectResolution)
	if err != nil {
		return nil // the compiler will tell
	}
	var names []string
	for _, d := range f.Decls {
		switch d := d.(type) {
		case *ast.FuncDecl:
			if d.Recv == nil {
				names = append(names, d.Name.Name)
			}
		case *ast.GenDecl:
			for _, s := range d.Specs {
				switch s := s.(type) {
				case *ast.TypeSpec:
					names = append(names, s.Name.Name)
				case *ast.ValueSpec:
					for _, n := range s.Names {
						names = append(names, n.Name)
					}
				}
			}
		}
	}
	return names
}

// collisions reports names in new code that the package in the folder has already, in other files.
func collisions(folder string, files map[string][]byte) error {
	have := map[string]string{}
	old, _ := filepath.Glob(filepath.Join(folder, "*.go"))
	for _, f := range old {
		if _, replaced := files[f]; replaced {
			continue
		}
		if code, err := os.ReadFile(f); err == nil {
			for _, n := range declared(f, code) {
				have[n] = f
			}
		}
	}
	for f, code := range files {
		if !strings.HasSuffix(f, ".go") {
			continue
		}
		for _, n := range declared(f, code) {
			if where := have[n]; where != "" && n != "_" && n != "init" {
				return fmt.Errorf("%s exists already, in %s; choose another name or, with -dir, another folder", n, where)
			}
		}
	}
	return nil
}

// write creates files, all or none of them.
func (c *cli) write(files map[string][]byte, force bool) error {
	names := slices.Sorted(func(yield func(string) bool) {
		for n := range files {
			if !yield(n) {
				return
			}
		}
	})
	if !force {
		for _, name := range names {
			if _, err := os.Lstat(name); err == nil {
				return fmt.Errorf("%s exists already; -force replaces it", name)
			}
		}
	}
	for _, name := range names {
		if err := os.MkdirAll(filepath.Dir(name), 0o755); err != nil {
			return err
		}
		if err := os.WriteFile(name, files[name], 0o644); err != nil {
			return err
		}
		c.done("created", name)
	}
	return nil
}

var packageClause = regexp.MustCompile(`(?m)^package (\w+)`)

// packageOf returns the name of the package in a folder, which may not exist yet.
func packageOf(folder string) (string, error) {
	files, _ := filepath.Glob(filepath.Join(folder, "*.go"))
	for _, f := range files {
		if strings.HasSuffix(f, "_test.go") {
			continue
		}
		data, err := os.ReadFile(f)
		if err != nil {
			return "", err
		}
		if m := packageClause.FindSubmatch(data); m != nil {
			return string(m[1]), nil
		}
	}
	if folder == "." {
		return "main", nil
	}
	name := strings.ReplaceAll(snake(filepath.Base(folder)), "_", "")
	if !identifier(name) || private(name) != name {
		return "", fmt.Errorf("%s cannot be the name of a Go package", folder)
	}
	return name, nil
}

func (g *generated) parseFields(k *kind, args []string) error {
	seen := map[string]bool{}
	imports := map[string]bool{}
	for _, a := range args {
		name, kind, ok := strings.Cut(a, ":")
		if !ok || !identifier(name) {
			return fmt.Errorf("%q must look like name:type", a)
		}
		f := field{Name: exported(name), Private: private(name), Key: kebab(name)}
		if seen[f.Name] {
			return fmt.Errorf("%s is given twice", name)
		}
		seen[f.Name] = true
		var err error
		if k.name == "form" {
			used := []string{"p", "c", "ctx", "form", "problem", "content", "saveButton", "resetButton", "ui", "widgets", "strings", "time"}
			if slices.Contains(used, f.Private) || types.Universe.Lookup(f.Private) != nil {
				f.Private += "Field" // names that the generated code uses, and those of Go such as string and true
			}
			err = f.input(kind, title(name), imports)
		} else {
			err = f.property(kind, title(name), imports)
		}
		if err != nil {
			return err
		}
		g.Fields = append(g.Fields, f)
	}
	if k.name == "form" && len(g.Fields) == 0 {
		return errors.New("a form needs fields, such as: name:text email:email")
	}
	for i := range imports {
		g.Imports = append(g.Imports, i)
	}
	slices.Sort(g.Imports)
	return nil
}

// property sets the type of a property of a component, and code that shows it.
func (f *field) property(kind, label string, imports map[string]bool) error {
	value := "p." + f.Name
	switch strings.ToLower(kind) {
	case "string", "text":
		f.Type, f.Show = "string", "ui.Text("+value+")"
	case "int":
		imports["strconv"] = true
		f.Type, f.Show = "int", "ui.Text(strconv.Itoa("+value+"))"
	case "float", "float64", "number":
		imports["strconv"] = true
		f.Type, f.Show = "float64", "ui.Text(strconv.FormatFloat("+value+", 'f', -1, 64))"
	case "bool":
		f.Type, f.Show = "bool", fmt.Sprintf("ui.Checkbox(ui.CheckProps{Label: %q, Checked: %s})", label, value)
	case "time", "date":
		imports["time"] = true
		f.Type, f.Show = "time.Time", "ui.Text("+value+".Format(time.DateOnly))"
	case "func":
		f.Type, f.Show = "func()", fmt.Sprintf("ui.Button(%q, %s)", strings.TrimPrefix(label, "On "), value)
	case "node":
		f.Type, f.Show = "ui.Node", value
	default:
		return fmt.Errorf("unknown type %q; there are string, int, float, bool, time, func and node", kind)
	}
	return nil
}

// input sets the type of a field of a form, the code for its control, and what to check.
func (f *field) input(kind, label string, imports map[string]bool) error {
	text := func(more string) {
		imports["strings"] = true
		f.Type = "string"
		f.Show = fmt.Sprintf("widgets.Input(widgets.InputProps{Label: %q, Required: true, %sValue: %[3]s.Value, Error: %[3]s.Error, OnBlur: %[3]s.Touch})", label, more, f.Private)
		f.Check, f.Problem = fmt.Sprintf("strings.TrimSpace(v.%s) == \"\"", f.Name), "Fill in this field"
	}
	wrap := func(control string) {
		f.Show = fmt.Sprintf("widgets.Field(widgets.FieldProps{Label: %q, Error: %s.Error}, %s)", label, f.Private, control)
	}
	switch strings.ToLower(kind) {
	case "text", "string":
		text("")
	case "longtext":
		text("Rows: 4, ")
	case "password":
		text("Password: true, ")
	case "email":
		text("")
		f.Check, f.Problem = fmt.Sprintf("!strings.Contains(v.%s, \"@\")", f.Name), "Enter an email address"
	case "number", "int", "float":
		f.Type = "float64"
		wrap(fmt.Sprintf("widgets.NumberInput(widgets.NumberInputProps{Value: %s.Value})", f.Private))
	case "bool":
		f.Type = "bool"
		f.Show = fmt.Sprintf("ui.Checkbox(ui.CheckProps{Label: %q, Checked: %[2]s.Value.Get(), OnChange: %[2]s.Value.Set})", label, f.Private)
	case "date", "time":
		imports["time"] = true
		f.Type = "time.Time"
		wrap(fmt.Sprintf("widgets.DatePicker(widgets.DatePickerProps{Value: %s.Value})", f.Private))
		f.Check, f.Problem = fmt.Sprintf("v.%s.IsZero()", f.Name), "Choose a date"
	default:
		return fmt.Errorf("unknown type %q; there are text, email, password, longtext, number, bool and date", kind)
	}
	return nil
}

// theme finds out which variables a built-in theme has.
func (g *generated) theme(base string) error {
	for _, t := range builtinThemes {
		if t.name != base {
			continue
		}
		if t.accent == "" {
			var usable []string
			for _, b := range builtinThemes {
				if b.accent != "" {
					usable = append(usable, b.name)
				}
			}
			return fmt.Errorf("the theme %q cannot be used as a base; choose one of these: %s", base, strings.Join(usable, ", "))
		}
		g.Base, g.Accent, g.Radius = t.name, t.accent, t.radius
		return nil
	}
	return fmt.Errorf("there is no theme %q; \"greg themes\" lists them", base)
}

// builtin describes a theme of package themes.
type builtin struct {
	name, call, about string
	accent, radius    string // variables of its stylesheet, for those that can be extended with Sass
}

var builtinThemes = []builtin{
	{"default", "Default()", "Shadcn with a blue accent", "", ""},
	{"shadcn", "Shadcn()", "modern and minimal, inspired by shadcn/ui", "$primary", "$radius"},
	{"shadcn-neutral", "ShadcnPalette(themes.Neutral)", "Shadcn with neutral grays", "", ""},
	{"shadcn-slate", "ShadcnPalette(themes.Slate)", "Shadcn with bluish grays", "", ""},
	{"shadcn-stone", "ShadcnPalette(themes.Stone)", "Shadcn with warm grays", "", ""},
	{"bootstrap4-blue", "Bootstrap4Blue()", "in the spirit of Bootstrap 4", "$primary", "$border-radius"},
	{"bulma", "Bulma()", "in the spirit of Bulma", "$primary", "$radius"},
	{"macos", "MacOS()", "in the style of macOS", "$accent", "$radius"},
	{"macos-tahoe", "MacOSTahoe()", "in the style of macOS 26 and 27, with glass and capsules", "$accent", "$radius"},
	{"liquid-glass", "LiquidGlass()", "panes of glass that bend light, above a colorful background", "$accent", "$radius"},
	{"windows11", "Windows11()", "in the style of Windows 11", "$accent", "$radius"},
	{"material3", "Material3()", "in the style of Material Design 3", "$primary", "$radius"},
	{"material3-expressive", "Material3Expressive()", "in the style of Material Design 3 Expressive: larger, rounder, livelier", "$primary", "$radius"},
	{"adwaita", "Adwaita()", "in the style of GNOME with GTK 4 and libadwaita", "$accent", "$radius"},
	{"breeze", "Breeze()", "in the style of KDE Plasma", "$accent", "$radius"},
	{"carbon", "Carbon()", "in the style of IBM's Carbon Design System", "$interactive", "$radius"},
	{"ant-design", "AntDesign()", "in the style of Ant Design", "$primary", "$radius"},
	{"mantine", "Mantine()", "in the style of Mantine", "$primary", "$radius"},
	{"primer", "Primer()", "in the style of Primer, the design system of GitHub", "$accent", "$radius"},
	{"blank", "Blank()", "without any design, as a starting point", "", ""},
}

// templateFiles lists the files of a project template without the ending .tmpl.
func templateFiles(name string) []string {
	var files []string
	root := "templates/new/" + name
	fs.WalkDir(templates, root, func(p string, d fs.DirEntry, err error) error {
		if err == nil && !d.IsDir() {
			files = append(files, strings.TrimSuffix(strings.TrimPrefix(p, root+"/"), ".tmpl"))
		}
		return err
	})
	return files
}
