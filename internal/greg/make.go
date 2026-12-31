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
	"io/fs"
	"os"
	"path"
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
	return code, nil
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
	// use explains how to use the result.
	use func(g *generated) string
}

// generated is what templates can refer to.
type generated struct {
	Name, Title, Kebab, Private string // PriceTag, "Price Tag", price-tag, priceTag
	Article, Article2           string // for Name and Data
	Data                        string // a form for a Contact is a ContactForm
	Package, Import             string
	Imports                     []string
	Fields                      []field
	Style                       bool
	Sheet                       string // the variable with the styles
	Call                        string // code that renders it
	Base, Accent, Radius        string // of themes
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
	{name: "component", folder: "components", about: "a component", example: "PriceTag amount:float currency:string", fields: true,
		details: fieldHelp + "\n\n  -style         with a stylesheet of its own\n  -test          with a test",
		use:     func(g *generated) string { return importLine(g) + g.Call }},
	{name: "page", folder: "pages", about: "a page", example: "Reports",
		details: "\n  -test          with a test",
		use: func(g *generated) string {
			return importLine(g) + g.Call + "\n\nIn a project with a sidebar, add it to navigation in app.go:\n\n" +
				fmt.Sprintf("{%q, icons.File, %s.%s},", g.Title, g.Package, g.Name)
		}},
	{name: "dialog", folder: "components", about: "a dialog", suffix: "Dialog", example: "Rename",
		use: func(g *generated) string { return importLine(g) + openWhile(g) }},
	{name: "window", folder: "components", about: "a second window", suffix: "Window", example: "Preferences",
		use: func(g *generated) string { return importLine(g) + openWhile(g) }},
	{name: "form", folder: "components", about: "a form with validation", suffix: "Form", example: "Contact name:text email:email born:date", fields: true,
		details: formHelp, use: func(g *generated) string { return importLine(g) + g.Call }},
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

func openWhile(g *generated) string {
	return fmt.Sprintf(`open := ui.UseState(ctx, %q, false)
var %s ui.Node
if open.Get() {
	%[2]s = ui.ComponentWith(%s.%[4]s, %[3]s.%[4]sProps{OnClose: func() { open.Set(false) }})
}
// Render %[2]s next to the button that opens it with open.Set(true).`, g.Kebab, g.Private, g.Package, g.Name)
}

func makeCommands() []*command {
	var out []*command
	for _, k := range kinds {
		args := "<Name> [flags]"
		if k.fields {
			args = "<Name> [name:type ...] [flags]"
		}
		details := fmt.Sprintf("  greg make:%s %s\n%s\n", k.name, k.example, k.details)
		if !strings.Contains(k.details, "  -") {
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
	var style, test bool
	base := "shadcn"
	switch k.name {
	case "component":
		f.BoolVar(&style, "style", false, "")
		f.BoolVar(&test, "test", false, "")
	case "page":
		f.BoolVar(&test, "test", false, "")
	case "theme":
		f.StringVar(&base, "base", base, "")
	}
	args, err := parse(f, args)
	if err != nil {
		return err
	}
	if len(args) == 0 {
		return c.usagef("The name is missing.")
	}
	name := args[0]
	if !identifier(name) || strings.ContainsAny(name, `/\.:`) {
		return c.usagef("%q cannot be a name in Go. Use one like PriceTag, and -dir for another folder.", name)
	}
	if len(args) > 1 && !k.fields {
		return c.usagef("Unknown argument %q.", args[1])
	}
	p, err := c.open()
	if err != nil {
		return err
	}
	folder := k.folder
	if k.name == "test" {
		folder = p.Main
	}
	if *dir != "" {
		if folder = c.path(*dir); !filepath.IsLocal(folder) {
			return fmt.Errorf("the folder %s is outside of the project", *dir)
		}
	}
	folder = filepath.Clean(folder)

	g := &generated{Name: exported(name), Title: title(name), Data: exported(name), Style: style}
	if s := strings.TrimSuffix(g.Name, k.suffix); k.suffix != "" && s != "" {
		g.Data, g.Title, g.Name = s, title(s), s+k.suffix
	}
	if s := strings.TrimPrefix(g.Name, k.prefix); k.prefix != "" && s != "" {
		g.Name = k.prefix + s
	}
	if k.name == "form" && g.Data == g.Name {
		return c.usagef("Name what is entered, such as Contact.")
	}
	g.Kebab, g.Private = kebab(g.Name), private(g.Name)
	g.Article, g.Article2 = article(g.Name), article(g.Data)
	if g.Package, err = packageOf(folder); err != nil {
		return err
	}
	g.Import = path.Join(p.module, filepath.ToSlash(folder))
	if k.name == "style" {
		g.Import = filepath.ToSlash(folder)
	}
	if err := g.parseFields(k, args[1:]); err != nil {
		return c.usagef("%v", err)
	}
	g.Call = fmt.Sprintf("ui.Component(%s)", g.Name)
	if k.fields && len(g.Fields) > 0 {
		g.Call = fmt.Sprintf("ui.ComponentWith(%s, %sProps{})", g.Name, g.Name)
	}

	file := snake(g.Name)
	switch path.Base(file) {
	case "test", "main":
		file += "_" // a name with a meaning for Go
	}
	if strings.HasSuffix(file, "_test") {
		file += "_"
	}
	files := map[string][]byte{}
	add := func(template, name string) {
		if err == nil {
			files[filepath.Join(folder, name)], err = render("make/"+template, g)
		}
	}
	var sheet string
	switch k.name {
	case "style", "theme":
		sheet = filepath.Join(folder, g.Kebab+".scss")
		g.Sheet = stylecompiler.TargetOf(sheet).Variable
		if k.name == "theme" {
			if err := g.theme(base); err != nil {
				return err
			}
		}
		add(k.name+".scss", g.Kebab+".scss")
	case "test":
		add("test.go", snake(g.Name)+"_test.go")
	default:
		if style {
			sheet = filepath.Join(folder, g.Kebab+".scss")
			g.Sheet = stylecompiler.TargetOf(sheet).Variable
			add("component.scss", g.Kebab+".scss")
		}
		add(k.name+".go", file+".go")
		if test {
			add("component_test.go", snake(g.Name)+"_test.go")
		}
	}
	if err != nil {
		return err
	}
	if err := collisions(folder, files); err != nil {
		return err
	}
	if err := c.write(files, *force); err != nil {
		return err
	}
	if sheet != "" {
		if _, err := c.compile([]string{sheet}, stylecompiler.Options{}, false, true); err != nil {
			return err
		}
	}
	// From outside, names belong to the package.
	g.Call = strings.ReplaceAll(g.Call, g.Name, g.Package+"."+g.Name)
	fmt.Fprintf(c.out, "\nUse it:\n\n    %s\n", strings.ReplaceAll(k.use(g), "\n", "\n    "))
	return nil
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
			switch f.Private {
			case "p", "ctx", "form", "problem", "ui", "widgets", "strings", "time":
				f.Private += "Field" // names that the generated code uses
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
			return fmt.Errorf("the theme %q cannot be used as a base; choose shadcn, bootstrap4-blue, bulma, macos or windows11", base)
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
	{"windows11", "Windows11()", "in the style of Windows 11", "$accent", "$radius"},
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
