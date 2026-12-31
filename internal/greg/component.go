package greg

import (
	"fmt"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"text/template"

	"github.com/mcisback/go-react-gui/icons"
	"github.com/mcisback/go-react-gui/internal/stylecompiler"
)

const componentHelp = `
  greg make:component LoginButton             recognizes the button, and asks you
  greg make:component --button LoginButton    a button, without questions
  greg make:component forms/NameInput         in the folder components/forms
  greg make:component PriceTag amount:float   your own component with properties

greg guesses from the name which ready-made component you want: LoginButton is a button,
NoteTextArea a text area. It always asks first. If you say no, you can choose from all of them,
or begin with an empty component. "greg list:widgets" shows what there is.

Properties are given as name:type. Types: string, int, float, bool, time, func, node

flags:
  --button, --text-area, --data-grid …   start from this one, without questions; all names of
                 "greg list:widgets" work, with or without hyphens
  -widget name   the same, for scripts
  -custom        an empty component, without questions
  -controller    with a controller: the logic is in a file of its own, with a method for each event
  -props         text and events become properties, so that the page decides about them
  -style         with a stylesheet of its own
  -test          with a test
  -yes           accept the guess without asking
  -dir folder    where to put it; the default is components
  -force         replace existing files`

// key is the form in which names of widgets are compared: "Text Area", text-area and TextArea are the same.
func key(s string) string { return strings.ToLower(strings.Join(words(s), "")) }

// recognizes returns the words by which a widget is recognized, in the form of key.
func (w *widget) recognizes() []string {
	all := []string{key(w.name)}
	for _, s := range strings.Split(w.words, ",") {
		all = append(all, key(s))
	}
	return all
}

// guess finds the widgets that a name could mean. The longest group of words decides, and among
// those the last one: a LoginButtonLabel is a label. what is the group in the name.
func guess(name string) (what string, found []*widget) {
	parts := words(name)
	for length := len(parts); length > 0; length-- {
		for i := len(parts) - length; i >= 0; i-- {
			group := strings.ToLower(strings.Join(parts[i:i+length], " "))
			found = nil
			for _, w := range catalog {
				if !w.inline && slices.Contains(w.recognizes(), key(group)) {
					found = append(found, w)
				}
			}
			if len(found) == 0 {
				continue
			}
			// The one with exactly this name comes first.
			slices.SortStableFunc(found, func(a, b *widget) int {
				if (key(a.name) == key(group)) == (key(b.name) == key(group)) {
					return 0
				} else if key(a.name) == key(group) {
					return -1
				}
				return 1
			})
			return group, found
		}
	}
	return "", nil
}

// lookup returns the widget with a name, in any notation.
func lookup(name string) *widget {
	for _, w := range catalog {
		if key(w.name) == key(name) {
			return w
		}
	}
	return nil
}

// customOption is always one of the choices.
const customOption = "Custom component: an empty one, which you fill yourself"

func (w *widget) option() string { return w.name + ": " + w.about }

// contents are words that say what something is for, but not what it is: an email is entered into
// an input.
var contents = strings.Fields("name address email mail phone url username password message comment comments notes description search number amount quantity price tag tags keywords pin otp " +
	"check agreement consent options volume range brightness stars score review multi color colors palette accent date birthday deadline month time alarm error problem hint note " +
	"code source keys summary intro cards tiles chips badges stat stats metric kpi details properties info settings nav navigation pages path trail tools actions status hotkeys commands " +
	"confirm confirmation question notifications messages filter empty loading busy items rows files folders buttons layers activity tabs steps")

// question asks whether a name was understood correctly.
func question(name, what string, found []*widget) string {
	if slices.Contains(contents, what) {
		if len(found) > 1 {
			return fmt.Sprintf("%s has to do with %q. Do you want to start from a ready-made component, such as %s?", name, what, found[0].name)
		}
		return fmt.Sprintf("%s has to do with %q. Do you want to create %s %s, %s?", name, what, article(found[0].name), found[0].name, found[0].about)
	}
	if what == "btn" {
		what = "button"
	}
	thing := article(what) + " " + what
	return fmt.Sprintf("%s sounds like %s. Do you want to create %s?", name, thing, thing)
}

// ask finds out with the user what a new component should be. nil is an empty one.
func (c *cli) ask(name string) (*widget, error) {
	p := c.prompter()
	what, found := guess(name)
	if len(found) > 0 {
		yes, err := p.confirm(question(name, what, found), true)
		if err != nil {
			return nil, err
		}
		if yes {
			if len(found) == 1 {
				return found[0], nil
			}
			options := []string{}
			for _, w := range found {
				options = append(options, w.option())
			}
			i, err := p.choose("Which one?", append(options, customOption))
			if err != nil || i == len(found) {
				return nil, err
			}
			return found[i], nil
		}
	}
	options := []string{customOption}
	var all []*widget
	for _, w := range catalog {
		if !w.inline {
			options = append(options, w.option())
			all = append(all, w)
		}
	}
	i, err := p.choose("What is "+name+"?", options)
	if err != nil || i == 0 {
		return nil, err
	}
	return all[i-1], nil
}

func (c *cli) makeComponent(args []string) error {
	f := c.flags()
	dir, force := f.String("dir", "", ""), f.Bool("force", false, "")
	style, test := f.Bool("style", false, ""), f.Bool("test", false, "")
	outside, custom := f.Bool("props", false, ""), f.Bool("custom", false, "")
	named, controller := f.String("widget", "", ""), f.Bool("controller", false, "")
	var yes bool
	f.BoolVar(&yes, "yes", false, "")
	f.BoolVar(&yes, "y", false, "")
	wanted := map[string]*bool{}
	for _, w := range catalog {
		names := []string{kebab(w.name), key(w.name)}
		for _, n := range slices.Compact(names) {
			wanted[n] = f.Bool(n, false, "")
		}
	}
	args, err := parse(f, args)
	if err != nil {
		return err
	}
	var chosen *widget
	explicit := *custom
	if *named != "" {
		if chosen = lookup(*named); chosen == nil {
			return fmt.Errorf("there is no widget %q; \"greg list:widgets\" shows them", *named)
		}
		explicit = true
	}
	for name, set := range wanted {
		if w := lookup(name); *set && w != chosen {
			if chosen != nil || *custom {
				return c.usagef("Choose only one kind of component.")
			}
			chosen, explicit = w, true
		}
	}
	if len(args) == 0 {
		if !interactive() {
			return c.usagef("The name is missing.")
		}
		name, err := c.prompter().input("What is the name of the component?", "LoginButton")
		if err != nil {
			return err
		}
		args = append(args, strings.Fields(name)...)
		if len(args) == 0 {
			return errCanceled
		}
	}
	t, err := c.target(args[0], "components", *dir)
	if err != nil {
		return err
	}
	fields := args[1:]
	var hint string
	if !explicit {
		what, found := guess(t.name)
		switch {
		case yes:
			if len(found) > 0 {
				chosen = found[0]
			}
		case len(found) == 0 && len(fields) > 0:
			// The user has described it.
		case interactive():
			if chosen, err = c.ask(t.name); err != nil {
				return err
			}
			if !*controller && !*outside && (chosen == nil || chosen.make == "" && !chosen.inline && (len(chosen.events) > 0 || chosen.value != "")) {
				if *controller, err = c.prompter().confirm("Put its logic into a file of its own, a controller? Small components might not need it.", false); err != nil {
					return err
				}
			}
		case len(found) > 0:
			hint = fmt.Sprintf("The name contains %q. To start from the ready-made component: greg make:component --%s %s", what, kebab(found[0].name), args[0])
		}
	}

	switch {
	case chosen != nil && chosen.inline:
		fmt.Fprintf(c.out, "A %s needs no component of its own. Use it directly:\n\n    %s\n\n%s\n", chosen.name, chosen.code, more(chosen))
		return nil
	case chosen != nil && chosen.make != "":
		if chosen.make == "form" && len(fields) == 0 && interactive() {
			answer, err := c.prompter().input("Which fields does it have?", "name:text email:email born:date")
			if err != nil {
				return err
			}
			fields = strings.Fields(answer)
		}
		again := append([]string{t.name}, fields...)
		again = append(again, "-dir", c.absolute(t.folder))
		if *force {
			again = append(again, "-force")
		}
		for _, k := range kinds {
			if k.name == chosen.make {
				return c.make(k, again)
			}
		}
	}
	g, err := t.generated()
	if err != nil {
		return err
	}
	g.Style = *style
	if err := g.parseFields(&kind{name: "component"}, fields); err != nil {
		return c.usagef("%v", err)
	}
	if *controller && *outside {
		return c.usagef("Choose either -controller or -props: the events are handled in the controller, or by the page.")
	}
	b := &blueprint{generated: g, widget: chosen, outside: *outside, controller: *controller}
	g.Controller = *controller
	if err := b.complete(); err != nil {
		return c.usagef("%v", err)
	}

	files := map[string][]byte{}
	file := goFile(g.Name)
	var sheet string
	if *style {
		sheet = filepath.Join(t.folder, g.Kebab+".scss")
		g.Sheet = stylecompiler.TargetOf(sheet).Variable
		name := "component.scss"
		if chosen != nil {
			name = "widget.scss"
		}
		if files[sheet], err = render("make/"+name, g); err != nil {
			return err
		}
	}
	if chosen == nil {
		files[filepath.Join(t.folder, file+".go")], err = render("make/component.go", g)
	} else {
		files[filepath.Join(t.folder, file+".go")], err = b.source()
	}
	if err != nil {
		return err
	}
	if *controller {
		if files[filepath.Join(t.folder, snake(g.Name)+"_controller.go")], err = b.controllerSource(); err != nil {
			return err
		}
		if *test {
			if files[filepath.Join(t.folder, snake(g.Name)+"_controller_test.go")], err = b.controllerTest(); err != nil {
				return err
			}
		}
	}
	if *test {
		g.Call = b.call("", false)
		g.Groups = [][]string{{"testing"}, {framework + "/backend/headless"}}
		for _, group := range importsOf(g.Call, "ui") {
			for _, p := range group {
				i := 0
				if strings.HasPrefix(p, framework) {
					i = 1
				}
				g.Groups[i] = append(g.Groups[i], p)
				slices.Sort(g.Groups[i])
			}
		}
		if files[filepath.Join(t.folder, snake(g.Name)+"_test.go")], err = render("make/component_test.go", g); err != nil {
			return err
		}
	}
	if err := collisions(t.folder, files); err != nil {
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
	s := b.steps()
	s.file = filepath.ToSlash(filepath.Join(t.folder, file+".go"))
	if *controller {
		s.file = filepath.ToSlash(filepath.Join(t.folder, snake(g.Name)+"_controller.go"))
	}
	c.explain(s)
	if hint != "" {
		c.note("\n%s", hint)
	}
	return nil
}

// place is where something new goes.
type place struct {
	name    string
	folder  string // in the project
	project *project
}

// target finds the place for a name such as LoginButton or forms/LoginButton. usual is the folder for things
// of this kind, and dir another one that the user has given.
func (c *cli) target(name, usual, dir string) (*place, error) {
	name = strings.TrimSuffix(filepath.ToSlash(name), ".go")
	sub, base := path.Split(name)
	if !identifier(base) || strings.ContainsAny(base, `\.:`) {
		return nil, c.usagef("%q cannot be a name in Go. Use one like PriceTag, or forms/PriceTag for a folder.", name)
	}
	p, err := c.open()
	if err != nil {
		return nil, err
	}
	folder := usual
	if usual == "." {
		folder = p.Main
	}
	if dir != "" {
		folder = c.path(dir)
	}
	switch sub = strings.TrimSuffix(sub, "/"); {
	case sub == "":
	case strings.HasPrefix(sub, "."):
		folder = c.path(sub) // from where the user is
	case dir == "" && (sub == usual || strings.HasPrefix(sub, usual+"/")):
		folder = sub
	default:
		folder = filepath.Join(folder, filepath.FromSlash(sub))
	}
	if folder = filepath.Clean(folder); !filepath.IsLocal(folder) {
		return nil, fmt.Errorf("the folder %s is outside of the project", folder)
	}
	return &place{base, folder, p}, nil
}

func (c *cli) absolute(folder string) string { return filepath.Join(c.root, folder) }

// generated returns the names for templates.
func (t *place) generated() (*generated, error) {
	g := &generated{Name: exported(t.name), Title: title(t.name), Data: exported(t.name)}
	g.Kebab, g.Private = kebab(g.Name), private(g.Name)
	g.Article, g.Article2 = article(g.Name), article(g.Data)
	var err error
	if g.Package, err = packageOf(t.folder); err != nil {
		return nil, err
	}
	g.Import = path.Join(t.project.module, filepath.ToSlash(t.folder))
	return g, nil
}

// goFile returns the name of the file for a component, without its ending.
func goFile(name string) string {
	file := snake(name)
	last := file[strings.LastIndex(file, "_")+1:]
	if file == "main" || last == "test" || slices.Contains(systems, last) {
		file += "_" // these names have a meaning for Go
	}
	return file
}

// systems are endings of file names with which Go only compiles them for some systems.
var systems = []string{
	"aix", "android", "darwin", "dragonfly", "freebsd", "illumos", "ios", "js", "linux", "netbsd", "openbsd", "plan9", "solaris", "wasip1", "windows",
	"386", "amd64", "arm", "arm64", "loong64", "mips", "mips64", "mips64le", "mipsle", "ppc64", "ppc64le", "riscv64", "s390x", "wasm",
}

// blueprint is a component that is made from a widget, or a custom one if widget is nil.
type blueprint struct {
	*generated
	widget     *widget
	outside    bool // -props
	controller bool
	label      string // the text from the name
	props      []prop
	inside     []event // are handled in the component itself
	reports    []event // are properties
	handled    []event // are methods of the controller
}

// complete finds out the properties and the events.
func (b *blueprint) complete() error {
	b.label = b.Title
	if b.widget == nil {
		for _, f := range b.Fields {
			b.props = append(b.props, prop{f.Name, f.Type, ""})
		}
		return nil
	}
	w := b.widget
	// What remains of LoginButton without the button is the text.
	parts, what := words(b.Name), ""
	if group, _ := guess(b.Name); slices.Contains(w.recognizes(), key(group)) {
		what = group
	}
	for length := len(strings.Fields(what)); what != "" && length > 0; length = 0 {
		for i := len(parts) - length; i >= 0; i-- {
			if strings.EqualFold(strings.Join(parts[i:i+length], " "), what) {
				if rest := slices.Concat(parts[:i:i], parts[i+length:]); len(rest) > 0 {
					b.label = title(strings.Join(rest, " "))
				}
				break
			}
		}
	}

	if b.outside && strings.Contains(w.code+w.setup, "{{label}}") {
		b.props = append(b.props, prop{"Text", "string", "the text"})
	}
	if b.controller {
		if w.value != "" {
			b.handled = append(b.handled, event{"Change", "func(" + w.value + ")", "after every change"})
		}
		b.handled = append(b.handled, w.events...)
	} else if w.value != "" {
		b.props = append(b.props, prop{"Value", "ui.Binding[" + w.value + "]", "connects it with a state: name.Bind(). Without it, the component keeps the value itself"})
		b.reports = append(b.reports, event{"Change", "func(" + w.value + ")", "after every change; receives the new value"})
	}
	b.props = append(b.props, w.props...)
	if b.controller {
		// They are methods.
	} else if b.outside || w.value != "" || w.open || len(w.props) > 0 {
		b.reports = append(b.reports, w.events...)
	} else {
		b.inside = w.events
	}
	if w.open {
		b.reports = append(b.reports, event{"Close", "func()", "when the user wants to close it; stop rendering it then"})
	}
	have := map[string]bool{}
	for _, p := range b.props {
		have[p.name] = true
	}
	for _, e := range b.reports {
		have["On"+e.name] = true
	}
	for _, f := range b.Fields {
		if have[f.Name] {
			return fmt.Errorf("the component has a property %s already", f.Name)
		}
		b.props = append(b.props, prop{f.Name, f.Type, "yours; use it as p." + f.Name})
	}
	return nil
}

// method reports whether an event is handled by the controller. What closes a dialog is up to the page that
// has opened it.
func (b *blueprint) method(event string) bool {
	return b.controller && (event != "Close" || !b.widget.open)
}

func (b *blueprint) hasProps() bool { return len(b.props)+len(b.reports) > 0 }

// signature returns the type of an event with names for its parameters, and the names.
func (e event) signature() (typ string, names []string) {
	inner := strings.TrimSuffix(strings.TrimPrefix(e.typ, "func("), ")")
	if inner == "" {
		return e.typ, nil
	}
	if !regexp.MustCompile(`^\w+(, \w+)* `).MatchString(inner) {
		name := map[string]string{"string": "text", "*ui.PointerEvent": "e", "files.Entry": "entry", "bool": "on", "time.Time": "day"}[inner]
		if name == "" {
			name = "value"
		}
		if e.name == "Select" && inner == "string" {
			name = "label"
		}
		return "func(" + name + " " + inner + ")", []string{name}
	}
	for part := range strings.SplitSeq(inner, ", ") {
		names = append(names, strings.Fields(part)[0])
	}
	return e.typ, names
}

// handler returns code that shows in the log that an event has happened.
func (e event) handler(component string) string {
	typ, names := e.signature()
	args := ""
	for i, n := range names {
		if n == "e" {
			n = `e.X, " ", e.Y`
		}
		if i > 0 {
			args += `, " "`
		}
		args += ", " + n
	}
	space := ""
	if args != "" {
		space = " "
	}
	return fmt.Sprintf("%s {\n\tlog.Print(%q%s)\n}", typ, component+": "+strings.ToLower(e.name)+space, args)
}

// source returns the Go file of a component that is made from a widget.
func (b *blueprint) source() ([]byte, error) {
	w := b.widget
	funcs := template.FuncMap{
		"label": func() string {
			if b.outside {
				return "p.Text"
			}
			return fmt.Sprintf("%q", b.label)
		},
		"title": func() string { return fmt.Sprintf("%q", b.label) },
		"on": func(name string) string {
			if b.method(name) {
				return "c." + name
			}
			if slices.ContainsFunc(b.inside, func(e event) bool { return e.name == name }) {
				return "on" + name
			}
			return "p.On" + name
		},
		"call": func(name string, args ...string) string {
			if b.method(name) {
				return "c." + name + "(" + strings.Join(args, ", ") + ")"
			}
			if slices.ContainsFunc(b.inside, func(e event) bool { return e.name == name }) {
				return "on" + name + "(" + strings.Join(args, ", ") + ")"
			}
			return "if p.On" + name + " != nil {\np.On" + name + "(" + strings.Join(args, ", ") + ")\n}"
		},
		"icon": func(usual string) string { return "icons." + iconFor(b.Name, usual) },
		"has": func(some ...string) bool {
			for _, p := range words(b.Name) {
				if slices.Contains(some, strings.ToLower(p)) {
					return true
				}
			}
			return false
		},
		"open": func() string { return "{{" }, "close": func() string { return "}}" },
	}
	fill := func(text string) (string, error) {
		if b.controller {
			text = regexp.MustCompile(`\bp\.Value\b`).ReplaceAllString(text, "c.Value.Bind()")
			text = regexp.MustCompile(`\bp\.On([A-Z]\w*)`).ReplaceAllStringFunc(text, func(s string) string {
				if name := strings.TrimPrefix(s, "p.On"); b.method(name) {
					return "c." + name
				}
				return s
			})
		}
		t, err := template.New(w.name).Funcs(funcs).Parse(text)
		if err != nil {
			return "", err
		}
		var s strings.Builder
		err = t.Execute(&s, nil)
		return s.String(), err
	}
	setup, err := fill(w.setup)
	if err != nil {
		return nil, err
	}
	result, err := fill(w.code)
	if err != nil {
		return nil, err
	}

	var body strings.Builder
	about := strings.TrimPrefix(w.about, "something")
	if about == w.about {
		fmt.Fprintf(&body, "// %s is %s.\n", b.Name, w.about)
	} else {
		fmt.Fprintf(&body, "// %s shows that something%s.\n", b.Name, about)
	}
	fmt.Fprintf(&body, "func %s(ctx ui.Context", b.Name)
	if b.hasProps() {
		fmt.Fprintf(&body, ", p %sProps", b.Name)
	}
	body.WriteString(") ui.Node {\n")
	if b.controller {
		fmt.Fprintf(&body, "c := ui.UseController(ctx, New%sController)\n\n", b.Name)
	}
	for _, e := range b.inside {
		fmt.Fprintf(&body, "// on%s runs %s.\non%[1]s := %[3]s\n", e.name, e.about, e.handler(b.Name))
	}
	if len(b.inside) > 0 && setup != "" {
		body.WriteString("\n")
	}
	body.WriteString(setup)
	if b.Style {
		result = fmt.Sprintf("ui.Scoped(ui.ScopeProps{Name: %q, Styles: %s},\n%s)", b.Name, b.Sheet, result)
	}
	fmt.Fprintf(&body, "\nreturn %s\n}\n", result)

	var head strings.Builder
	if b.hasProps() {
		fmt.Fprintf(&head, "// %sProps configures %s %[1]s.\ntype %[1]sProps struct {\n", b.Name, b.Article)
		for _, p := range b.props {
			fmt.Fprintf(&head, "\t%s %s // %s\n", p.name, p.typ, p.about)
		}
		for _, e := range b.reports {
			typ, _ := e.signature()
			fmt.Fprintf(&head, "\tOn%s %s // %s\n", e.name, typ, e.about)
		}
		head.WriteString("}\n\n")
	}
	code := head.String() + body.String()
	data := struct {
		Package string
		Imports [][]string
		Code    string
	}{b.Package, importsOf(code, "ui"), code}
	return render("make/widget.go", data)
}

// iconFor finds an icon whose name is one of the words, such as Save for SaveButton.
func iconFor(name, usual string) string {
	synonyms := map[string]string{"delete": "Trash", "remove": "Trash", "add": "Plus", "new": "Plus", "create": "Plus", "close": "X", "cancel": "X", "login": "User", "profile": "User", "account": "User",
		"next": "ArrowRight", "back": "ArrowLeft", "send": "Send", "submit": "Check", "ok": "Check", "favorite": "Star", "like": "Heart", "options": "Settings", "preferences": "Settings", "email": "Mail", "message": "Mail"}
	all := icons.All()
	for _, w := range words(name) {
		w = strings.ToLower(w)
		if s := synonyms[w]; s != "" {
			w = strings.ToLower(s)
		}
		for _, i := range all {
			if strings.ToLower(i.Name) == w {
				return i.Name
			}
		}
	}
	return usual
}

var packages = []string{"fmt", "log", "strings", "time", framework + "/charts", framework + "/files", framework + "/icons", framework + "/ui", framework + "/widgets"}

// importsOf returns the packages that code uses, those of Go first.
func importsOf(code string, always ...string) [][]string {
	groups := make([][]string, 2)
	for _, p := range packages {
		name := path.Base(p)
		if slices.Contains(always, name) || regexp.MustCompile(`(^|[^\w."])`+name+`\.[A-Z]`).MatchString(code) {
			i := 0
			if strings.Contains(p, "/") {
				i = 1
			}
			groups[i] = append(groups[i], p)
		}
	}
	return slices.DeleteFunc(groups, func(g []string) bool { return len(g) == 0 })
}

// examples are values for properties in the instructions.
var examples = map[string]string{
	"string": `"Some text"`, "bool": "true", "int": "3", "float64": "0.6", "[]string": `[]string{"One", "Two", "Three"}`, "[]float64": "[]float64{3, 5, 4}",
	"[]ui.Node": `[]ui.Node{ui.Text("The application")}`, "*ui.Bitmap": "picture", "files.Entry": `files.Entry{Path: "notes.txt", Name: "notes.txt"}`,
	"time.Time": "time.Now()", "func()": `func() { log.Print("clicked") }`, "ui.Node": `ui.Text("Something")`,
}

// starts are the values with which states begin.
var starts = map[string]string{
	"string": `""`, "bool": "false", "int": "0", "float64": "0.0", "[]string": "[]string{}", "time.Time": "time.Time{}", "time.Duration": "time.Duration(0)",
	"widgets.Range": "widgets.Range{From: 20, To: 70}", "ui.Color": `ui.Hex("#2563eb")`,
}

// variable returns the name for a state with the value of the component.
func (b *blueprint) variable() string {
	name := private(b.label)
	if name == b.Private || slices.Contains([]string{"ui", "ctx", "log", "time", "fmt", "widgets", b.Package}, name) || !identifier(name) {
		return "value"
	}
	return name
}

// call returns the code that places the component. in is the package, or "". With events, it also
// shows how to handle them.
func (b *blueprint) call(in string, events bool) string {
	name := b.Name
	if in != "" {
		name = in + "." + name
	}
	if !b.hasProps() {
		return "ui.Component(" + name + ")"
	}
	var lines []string
	for _, p := range b.props {
		switch {
		case p.name == "Value" && b.widget != nil && b.widget.value != "":
			if in == "" { // in a test
				continue
			}
			lines = append(lines, "Value: "+b.variable()+".Bind()")
		case p.name == "Text" && b.outside:
			lines = append(lines, fmt.Sprintf("Text: %q", b.label))
		case p.typ == "*ui.Bitmap" && in == "":
		case examples[p.typ] != "":
			lines = append(lines, p.name+": "+examples[p.typ])
		}
	}
	if events {
		for _, e := range b.reports {
			if e.name != "Close" || !b.widget.open {
				lines = append(lines, "On"+e.name+": "+strings.Join(strings.Fields(e.handler(b.Name)), " "))
			}
		}
	}
	if b.widget != nil && b.widget.open {
		lines = append(lines, "OnClose: func() { open.Set(false) }")
		if in == "" {
			lines[len(lines)-1] = "OnClose: func() {}"
		}
	}
	text := strings.Join(lines, ", ")
	if len(text) > 60 {
		text = "\n\t" + strings.Join(lines, ",\n\t") + ",\n"
	}
	return "ui.ComponentWith(" + name + ", " + name + "Props{" + text + "})"
}

// steps are the instructions for using a component, as code.
type steps struct {
	name    string // of the component
	file    string // in which it is
	imports string // or "" if it is in the same package
	setup   string // before the return
	node    string // what to place
	handled string // the same with functions for all events
	hover   string // reacts to the pointer
	value   string // the name of the state with its value

	controller bool    // it has one
	open       bool    // it is visible as long as a state says so
	custom     bool    // it is still empty
	inside     []event // are handled in the file
	methods    []event // are methods in the file
	reports    []event // are properties
	extra      string  // something special
	more       string  // where to read on
}

// whileOpen returns code that renders something as long as a state is true.
func whileOpen(state, variable, call string) string {
	return fmt.Sprintf("open := ui.UseState(ctx, %q, false)\nvar %s ui.Node // nil shows nothing\nif open.Get() {\n\t%[2]s = %s\n}", state, variable, strings.ReplaceAll(call, "\n", "\n\t"))
}

func (b *blueprint) steps() steps {
	in := b.Package
	s := steps{name: b.Name, imports: fmt.Sprintf("import %q", b.Import), inside: b.inside, reports: b.reports, custom: b.widget == nil, more: more(b.widget), controller: b.controller, methods: b.handled}
	if b.controller && b.widget == nil {
		s.methods = []event{{"Click", "func()", "on a click on the button, which is only an example"}}
	}
	if b.controller {
		s.more += "\nAll about controllers: " + controllerGuide
	}
	if in == "main" {
		in, s.imports = "", ""
	}
	// In package main, only the names are shorter.
	call := func(events bool) string {
		text := b.call(b.Package, events)
		if in == "" {
			text = strings.ReplaceAll(text, "main."+b.Name, b.Name)
		}
		return text
	}
	s.node = call(false)
	if len(b.reports) > 0 {
		s.handled = call(true)
	}
	switch {
	case b.widget != nil && b.widget.open:
		s.open = true
		s.setup = whileOpen(b.Kebab, b.Private, s.node)
		s.node = b.Private
	case b.widget != nil && b.widget.value != "" && !b.controller:
		s.value = b.variable()
		s.setup = fmt.Sprintf("%s := ui.UseState(ctx, %q, %s)", s.value, kebab(s.value), starts[b.widget.value])
	}
	if b.widget == nil || !b.widget.open && !slices.ContainsFunc(b.widget.events, func(e event) bool { return e.name == "Hover" }) {
		s.hover = "ui.Listen(ui.Listeners{\n\tOnHover: func(over bool) { log.Print(\"the pointer is here: \", over) },\n}, " + s.node + ")"
	}
	return s
}

func indent(code, by string) string {
	return by + strings.ReplaceAll(strings.ReplaceAll(code, "\t", "    "), "\n", "\n"+by)
}

const guide = "https://github.com/mcisback/go-react-gui/blob/main/docs/widgets/"

// more returns where to read about a widget.
func more(w *widget) string {
	if w == nil {
		return "How to go on: " + guide + "README.md"
	}
	return "All about " + w.name + ": " + guide + w.page
}

// explain tells how to use something new: the import, the place, and the events.
func (c *cli) explain(s steps) {
	step := 0
	next := func(text string, args ...any) {
		step++
		fmt.Fprintf(c.out, "\n%s %s\n\n", c.paint(c.out, bold, fmt.Sprintf("%d.", step)), fmt.Sprintf(text, args...))
	}
	code := func(text string) { fmt.Fprintf(c.out, "%s\n", c.paint(c.out, green, indent(text, "    "))) }
	list := func(before, between string, events []event) {
		for _, e := range events {
			fmt.Fprintf(c.out, "    %s%s %s\n", c.paint(c.out, green, fmt.Sprintf("%-12s", before+e.name)), between, e.about)
		}
	}

	if s.imports != "" {
		next("Import the package in the file where you want to use it:")
		code(s.imports)
	}
	next("Put it between the other elements of a page, window or dialog%s:", c.placesFor(s.name))
	if s.setup != "" {
		code(s.setup)
		fmt.Fprintln(c.out)
	}
	code("return ui.Column(ui.StackProps{Gap: 12},\n\tui.Text(\"Something above\"),\n\t" + strings.ReplaceAll(s.node, "\n", "\n\t") + ", // here\n)")
	if s.open {
		fmt.Fprintf(c.out, "\n    It is visible as long as open is true. A button opens it:\n\n")
		code("ui.Button(\"Open\", func() { open.Set(true) })")
	}
	if s.value != "" {
		fmt.Fprintf(c.out, "\n    %s.Get() is what the user has entered, and %[1]s.Set(…) changes it.\n", s.value)
	}
	if s.extra != "" {
		fmt.Fprintf(c.out, "\n%s\n", indent(s.extra, "    "))
	}

	switch {
	case s.controller:
		next("Decide what happens. Each event has a method in %s:", s.file)
		list("", " runs", s.methods)
		fmt.Fprintf(c.out, "\n    To tell a component around it, send an event of your own, such as: c.Emit(Saved{})\n")
		fmt.Fprintf(c.out, "    To see what happens while you use it: greg dev -trace\n")
	case len(s.inside) > 0:
		next("Decide what happens. In %s, replace the call of log.Print:", s.file)
		list("on", " runs", s.inside)
		fmt.Fprintf(c.out, "\n    To let the page decide instead, create it with -props.\n")
	case len(s.reports) > 0:
		next("Decide what happens, with a function for each event that you need:")
		code(s.handled)
		fmt.Fprintln(c.out)
		list("On", "", s.reports)
	case s.custom:
		next("To react to the user, add elements with events to %s, such as:", s.file)
		code("ui.Button(\"Click me\", func() { log.Print(\"clicked\") })")
	}
	if step > 2 {
		fmt.Fprintf(c.out, "\n    log.Print writes into the terminal in which greg dev runs. It needs the import \"log\".\n")
	}
	if s.hover != "" {
		next("To react to the pointer, listen to it. (For another look only, use &:hover in a stylesheet.)")
		code(s.hover)
	}
	c.note("\n%s", s.more)
}

// placesFor names components of the project in which the new one could be used.
func (c *cli) placesFor(name string) string {
	found, err := scan(".")
	if err != nil {
		return ""
	}
	var names []string
	for _, f := range found {
		if f.name != name && (f.name == "App" || strings.HasPrefix(f.file, "pages/")) && len(names) < 3 {
			names = append(names, fmt.Sprintf("%s (%s:%d)", f.name, f.file, f.line))
		}
	}
	if len(names) == 0 {
		return ""
	}
	return ", for example in " + strings.Join(names, ", ")
}
