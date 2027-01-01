package greg

import (
	"debug/macho"
	"errors"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"
)

// TestCatalogIsComplete compares the catalog with the source code and the guide.
func TestCatalogIsComplete(t *testing.T) {
	placed := []string{"Component", "ComponentWithProps", "Keyed", "Fragment", "Memo", "Scoped", "ThemeProvider", "ButtonWithProps"}
	exists := map[string]bool{}
	for _, pkg := range []string{"ui", "widgets", "charts", "files"} {
		files, _ := filepath.Glob("../../" + pkg + "/*.go")
		for _, name := range files {
			if strings.HasSuffix(name, "_test.go") {
				continue
			}
			f, err := parser.ParseFile(token.NewFileSet(), name, nil, parser.ParseComments)
			if err != nil {
				t.Fatal(err)
			}
			for _, d := range f.Decls {
				d, ok := d.(*ast.FuncDecl)
				if !ok || strings.HasSuffix(d.Name.Name, withProps) && d.Name.Name != "TextWithProps" || strings.Contains(d.Doc.Text(), "\nDeprecated: ") || d.Recv != nil || !d.Name.IsExported() || slices.Contains(placed, d.Name.Name) {
					continue
				}
				node := isUI(results(d), "Node")
				if i, ok := results(d).(*ast.Ident); ok && pkg == "ui" && i.Name == "Node" {
					node = true
				}
				if node {
					exists[pkg+"."+d.Name.Name] = true
				}
			}
		}
	}
	seen := map[string]bool{}
	for _, w := range catalog {
		name := w.pkg + "." + w.name
		if seen[key(w.name)] {
			t.Errorf("%s is listed twice", name)
		}
		seen[key(w.name)] = true
		if !exists[name] && w.name != "Form" {
			t.Errorf("%s does not exist", name)
		}
		delete(exists, name)
		if w.about == "" || w.group == "" || w.words == "" || w.code == "" && w.make == "" {
			t.Errorf("%s is not described completely", name)
		}
		page, anchor, _ := strings.Cut(w.page, "#")
		text, err := os.ReadFile("../../docs/widgets/" + page)
		if err != nil {
			t.Errorf("%s: %v", name, err)
		}
		heading := func(line string) string {
			return strings.NewReplacer(" ", "-", ",", "").Replace(strings.ToLower(strings.TrimPrefix(line, "## ")))
		}
		if anchor != "" && !slices.ContainsFunc(strings.Split(string(text), "\n"), func(l string) bool { return strings.HasPrefix(l, "## ") && heading(l) == anchor }) {
			t.Errorf("%s: %s has no heading %s", name, page, anchor)
		}
	}
	for name := range exists {
		t.Errorf("%s is missing in the catalog", name)
	}
}

func TestGuess(t *testing.T) {
	for name, want := range map[string]string{
		"LoginButton":        "button: Button ActionButton",
		"LoginTextArea":      "text area: TextArea",
		"NameInputText":      "input text: Input TextArea",
		"NameTextInput":      "text input: Input TextArea",
		"SaveIconButton":     "icon button: IconButton",
		"UserEmail":          "email: Input",
		"BirthdayDatePicker": "date picker: DatePicker",
		"LoginForm":          "form: Form",
		"DeleteDialog":       "dialog: Dialog ConfirmDialog",
		"SalesBarChart":      "bar chart: Chart",
		"UsersTable":         "table: DataGrid",
		"ProductCard":        "card: Card StatCard",
		"MainSidebar":        "sidebar: NavList",
		"ButtonLabel":        "label: Label",
		"volume_slider":      "slider: Slider RangeSlider",
		"Counter":            "",
		"Something":          "",
	} {
		what, found := guess(name)
		got := ""
		if len(found) > 0 {
			got = what + ":"
			for _, w := range found[:min(2, len(found))] {
				got += " " + w.name
			}
		}
		if got != want && !(len(found) > 1 && strings.HasPrefix(got, want)) {
			t.Errorf("%s: got %q, want %q", name, got, want)
		}
	}
}

func TestQuestionTexts(t *testing.T) {
	for name, want := range map[string]string{
		"LoginButton":  "LoginButton sounds like a button. Do you want to create a button?",
		"NoteTextArea": "NoteTextArea sounds like a text area. Do you want to create a text area?",
		"UserEmail":    `UserEmail has to do with "email". Do you want to create an Input, a field for a text, with a label?`,
		"BirthdayDate": `BirthdayDate has to do with "date". Do you want to start from a ready-made component, such as DatePicker?`,
	} {
		what, found := guess(name)
		if got := question(name, what, found); got != want {
			t.Errorf("%s", got)
		}
	}
	// Words that describe a content have to belong to a widget.
	for _, w := range contents {
		if _, found := guess(w); len(found) == 0 {
			t.Errorf("nothing is recognized by %q", w)
		}
	}
}

func TestHandover(t *testing.T) {
	const between, later = "v0.4.1-0.20261231173956-093ca8a66d30", "v0.4.1-0.20270102000000-000000000000"
	order := []string{"v0.3.0", "v0.4.0", between, later, "v0.4.1", "v0.10.0", "v1.0.0"}
	for i, a := range order {
		for j, b := range order {
			if newer(a, b) != (i > j) {
				t.Errorf("newer(%s, %s) is %v", a, b, i <= j)
			}
		}
	}
	if newer("", "v0.4.0") || newer("v0.4.0", "") || newer("(devel)", "v0.4.0") {
		t.Error("an unknown version is newer")
	}
	if s := handover(&project{framework: "v0.4.0"}, between); !strings.Contains(s, "uses greg v0.4.0") || !strings.Contains(s, "greg upgrade "+between) {
		t.Error(s)
	}
	for _, p := range []*project{{framework: between}, {framework: "v0.5.0"}, {framework: "v0.4.0", replaced: true}} {
		if s := handover(p, between); s != "" {
			t.Errorf("%+v: %s", p, s)
		}
	}
}

// An installed greg that is older than the project says so, and shows what the one of the project can do.
func TestOlderInstallation(t *testing.T) {
	if s := outdated(&project{framework: "v0.7.0"}, "v0.5.0"); !strings.Contains(s, "greg is v0.5.0") || !strings.Contains(s, "uses v0.7.0") || !strings.Contains(s, "go install "+toolPath+"@v0.7.0") {
		t.Error(s)
	}
	for _, p := range []*project{{framework: "v0.5.0"}, {framework: "v0.4.0"}, {framework: "v0.7.0", replaced: true}} {
		if s := outdated(p, "v0.5.0"); s != "" {
			t.Errorf("%+v: %s", p, s)
		}
	}
	if s := outdated(&project{framework: "v0.7.0"}, ""); s != "" {
		t.Errorf("for a development version: %s", s)
	}
	bin, other := t.TempDir(), t.TempDir()
	if s := elsewhere(filepath.Join(bin, "greg"), bin); s != "" {
		t.Error(s)
	}
	if s := elsewhere(filepath.Join(other, "greg"), bin); !strings.Contains(s, "PATH") {
		t.Error(s)
	}
	if testing.Short() {
		t.Skip("compiles the tool")
	}
	t.Parallel()
	dir := create(t, "older", "-template", "blank")
	old := filepath.Join(t.TempDir(), "greg.exe")
	if out, err := exec.Command("go", "build", "-ldflags", "-X "+framework+"/internal/greg.release=v0.0.1", "-o", old, toolPath).CombinedOutput(); err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	for _, args := range [][]string{{}, {"help"}, {"--help"}, {"version"}} {
		for _, in := range []string{dir, other} {
			out, err := program(in, old, args...).CombinedOutput()
			// Only version tells about the installed one. The others tell about what runs the commands here.
			own := in != dir || slices.Contains(args, "version")
			if err != nil || strings.HasPrefix(string(out), "greg v0.0.1 ") != own {
				t.Errorf("greg %v in %s: %v\n%s", args, in, err, out)
			}
		}
	}
	// This version does not know the command, but the one of the project might. Here, it does not either.
	if out, err := program(dir, old, "make:unknown").CombinedOutput(); err == nil || strings.Count(string(out), "has no command") != 1 {
		t.Errorf("%v\n%s", err, out)
	}
}

func TestUpgradeInTheWrongFolder(t *testing.T) {
	if testing.Short() {
		t.Skip("needs the compiled tool")
	}
	other := t.TempDir()
	write(t, other, "go.mod", "module example.com/other\n\ngo 1.25.0\n")
	for dir, want := range map[string]string{"../..": "the folder of GoReactGUI itself", other: "example.com/other in "} {
		if out, code := fast(t, dir, "", "upgrade", "dev"); code != 1 || !strings.Contains(out, want) {
			t.Errorf("%s: exit code %d: %s", dir, code, out)
		}
	}
}

func TestTargets(t *testing.T) {
	for name, want := range map[string]string{
		"macos": "darwin/universal", "macos-silicon": "darwin/arm64", "macOS-ARM64": "darwin/arm64", "darwin/amd64": "darwin/amd64", "macos_x86_64": "darwin/amd64",
		"windows": "windows/amd64", "windows-x86_64": "windows/amd64", "windows-x86": "windows/386", "win64": "windows/amd64", "windows-arm64": "windows/arm64",
		"linux": "linux/amd64", "linux-x86_64": "linux/amd64", "linux-aarch64": "linux/arm64", "linux/386": "linux/386", "amiga": "/",
	} {
		if got, _ := findTarget(name); got.goos+"/"+got.arch != want {
			t.Errorf("%s: %s/%s", name, got.goos, got.arch)
		}
	}
	if x, ok := findTarget("x86_64"); !ok || x.goos != runtime.GOOS || x.arch != "amd64" {
		t.Errorf("x86_64 is %+v", x)
	}
	seen := map[string]string{}
	for _, x := range targets {
		for _, n := range append(strings.Fields(x.also), x.name) {
			if seen[n] != "" {
				t.Errorf("%s means %s and %s", n, seen[n], x.name)
			}
			seen[n] = x.name
		}
	}
}

// fast calls greg without looking for the version that the project notes.
func fast(t *testing.T, dir, input string, args ...string) (string, int) {
	t.Helper()
	cmd := program(dir, tool, args...)
	cmd.Env = append(cmd.Env, delegated+"=1")
	if input != "" {
		cmd.Env = append(cmd.Env, promptsName+"=plain")
		cmd.Stdin = strings.NewReader(input)
	}
	out, err := cmd.CombinedOutput()
	var exit *exec.ExitError
	if errors.As(err, &exit) {
		return string(out), exit.ExitCode()
	} else if err != nil {
		t.Fatal(err)
	}
	return string(out), 0
}

// TestEveryWidget creates a component from each widget, once with events inside and once with everything as
// properties, and uses it like the instructions say.
func TestEveryWidget(t *testing.T) {
	t.Parallel()
	dir := create(t, "every", "-template", "blank")
	var code strings.Builder
	count := 0
	imports := []string{"every/components/inside", "every/components/outside"}
	for _, w := range catalog {
		if w.inline || w.make != "" {
			continue
		}
		for _, variant := range []string{"inside", "outside", "split"} {
			outside, controller := variant == "outside", variant == "split"
			name, folder, path := "My"+w.name, "inside", ""
			args := []string{"make:component", "inside/" + name, "--" + kebab(w.name), "-test"}
			if outside {
				name, folder = "Other"+w.name, "outside"
				args = []string{"make:component", "-props", "-style", "-test", "--" + key(w.name), "outside/" + name, "extra:int"}
			}
			if controller {
				if len(w.events) == 0 && w.value == "" {
					continue
				}
				name, folder = "Split"+w.name, "split"
				args = []string{"make:component", "split/" + name, "--" + kebab(w.name), "-controller", "-test"}
			}
			if controller {
				folder = home(name) // like people get it
				path = "split/" + folder
				imports = append(imports, "every/components/"+path)
			} else {
				args = append(args, "-flat")
				path = folder
			}
			out, exit := fast(t, dir, "", args...)
			if exit != 0 || !strings.Contains(out, "All about "+w.name) || !strings.Contains(out, "import \"every/components/"+path+"\"") {
				t.Fatalf("%s: exit code %d\n%s", strings.Join(args, " "), exit, out)
			}
			g := &generated{Name: name, Title: title(name), Kebab: kebab(name), Private: private(name), Package: folder, Import: "every/components/" + path}
			if outside {
				g.Fields = []field{{Name: "Extra", Type: "int"}}
			}
			b := &blueprint{generated: g, widget: w, outside: outside, controller: controller}
			if err := b.complete(); err != nil {
				t.Fatal(err)
			}
			// What was printed is what is tested here.
			s := b.steps()
			for _, part := range []string{s.setup, s.node, s.handled, s.hover} {
				if !strings.Contains(strings.Join(strings.Fields(out), " "), strings.Join(strings.Fields(part), " ")) {
					t.Errorf("%s: the instructions do not contain:\n%s", name, part)
				}
			}
			count++
			fmt.Fprintf(&code, "func use%d(ctx ui.Context) ui.Node {\n%s\nreturn ui.ColumnWithProps(ui.StackProps{Gap: 12},\nui.Text(%q),\n%s,\n", count, s.setup, name, s.node)
			for _, more := range []string{s.handled, s.hover} {
				if more != "" && !w.open {
					code.WriteString(more + ",\n")
				}
			}
			code.WriteString(")\n}\n\n")
		}
	}
	for args, name := range map[string]string{"page Extra": "Extra", "dialog Ask": "AskDialog", "window Second": "SecondWindow", "form Entry text:text day:date": "EntryForm"} {
		kind, _, _ := strings.Cut(args, " ")
		out, exit := fast(t, dir, "", append(strings.Fields("make:"+args), "-dir", "components/inside", "-flat")...)
		if exit != 0 {
			t.Fatal(out)
		}
		for _, k := range kinds {
			if k.name != kind {
				continue
			}
			g := &generated{Name: name, Title: title(name), Kebab: kebab(name), Private: private(name), Package: "inside", Import: "every/components/inside", Data: strings.TrimSuffix(name, k.suffix)}
			s := k.steps(g)
			for _, part := range []string{s.setup, s.node, s.handled} {
				if !strings.Contains(strings.Join(strings.Fields(out), " "), strings.Join(strings.Fields(part), " ")) {
					t.Errorf("%s: the instructions do not contain:\n%s", args, part)
				}
			}
			count++
			fmt.Fprintf(&code, "func use%d(ctx ui.Context) ui.Node {\n%s\nreturn ui.ColumnWithProps(ui.StackProps{Gap: 12},\n%s,\n", count, s.setup, s.node)
			if s.handled != "" {
				code.WriteString(s.handled + ",\n")
			}
			code.WriteString(")\n}\n\n")
		}
	}
	fmt.Fprintf(&code, "var picture *ui.Bitmap\n\nvar all = []func(ui.Context) ui.Node{")
	for i := range count {
		fmt.Fprintf(&code, "use%d, ", i+1)
	}
	code.WriteString("}\n")
	write(t, dir, "use.go", "package main\n\nimport (\n"+importLines(importsOf(code.String(), "ui"))+"\n"+importLines([][]string{imports})+")\n\n"+code.String())
	write(t, dir, "use_test.go", `package main

import (
	"fmt"
	"testing"

	"github.com/mcisback/go-react-gui/backend/headless"
	"github.com/mcisback/go-react-gui/ui"
)

func TestUse(t *testing.T) {
	for i, use := range all {
		t.Run(fmt.Sprint(i+1), func(t *testing.T) {
			b := headless.New(func(w *headless.Window) { w.Frame(); w.Frame() })
			if err := ui.Run(ui.WindowOptions{Backend: b, OnError: func(err error) { t.Error(err) }}, use); err != nil {
				t.Fatal(err)
			}
		})
	}
}
`)
	// An empty component with a controller, and a controller for one that exists.
	for _, args := range []string{"make:component split/Plain -custom -controller -style -test title:string", "make:controller inside/Extra -test",
		"make:form Login name:text password:password -controller -style -test", "make:dialog Sure -controller -style -test", "make:window Notes -controller -style -test",
		"make:page Board -controller -style -test", "make:dialog Simple -style -test", "make:window Plain -style -test", "make:form Contact born:date -style -test", "make:page Empty -style -test",
		"make:component Select -custom -controller", "make:component Time -custom -controller", "make:component --drawer Settings"} {
		if out, exit := fast(t, dir, "", strings.Fields(args)...); exit != 0 || strings.Contains(args, "controller") != strings.Contains(out, "_controller.go") {
			t.Errorf("%s: %s", args, out)
		}
	}
	if out, err := program(dir, "gofmt", "-l", "components").CombinedOutput(); err != nil || len(out) > 0 {
		t.Errorf("not formatted: %v %s", err, out)
	}
	if out, err := program(dir, "go", "vet", "./...").CombinedOutput(); err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	if out, exit := fast(t, dir, "", "test"); exit != 0 {
		t.Error(out)
	}
	if count < 220 {
		t.Errorf("only %d components", count)
	}
}

func importLines(groups [][]string) string {
	s := ""
	for _, g := range groups {
		for _, p := range g {
			s += fmt.Sprintf("%q\n", p)
		}
	}
	return s
}

func TestQuestions(t *testing.T) {
	t.Parallel()
	dir := create(t, "asked", "-template", "blank")
	read := func(file string) string {
		data, _ := os.ReadFile(filepath.Join(dir, filepath.FromSlash(file)))
		return string(data)
	}
	for _, c := range []struct {
		input, args string
		code        int
		out         string // in the output
		file, has   string // the result
	}{
		// Yes, and the first of several.
		{"y\n\n\n\n", "make:component LoginButton", 0, "LoginButton sounds like a button. Do you want to create a button?", "components/loginbutton/login_button.go", `ui.ButtonWithProps(ui.ButtonProps{Text: "Login"`},
		{"\n2\nn\nn\n", "make:component SaveButton", 0, "ActionButton", "components/savebutton/save_button.go", "icons.Save"},
		// Custom is the last one of the group, and the first one of all.
		{"y\n9\nn\nn\n", "make:component OwnButton", 0, "9  Custom component", "components/ownbutton/own_button.go", `ui.Text("Own Button")`},
		{"n\n1\nn\nn\n", "make:component NoButton", 0, "What is NoButton?", "components/nobutton/no_button.go", `ui.Text("No Button")`},
		{"n\n3\nn\nn\n", "make:component Wrong/OtherButton", 0, "ActionButton", "components/Wrong/otherbutton/other_button.go", "widgets.ActionButton("},
		// Only one possibility.
		{"y\nn\nn\n", "make:component NoteTextArea", 0, "a text area", "components/notetextarea/note_text_area.go", "ui.TextArea("},
		// A name that says nothing.
		{"1\nn\nn\n", "make:component Thing", 0, "What is Thing?", "components/thing/thing.go", `ui.Text("Thing")`},
		{"y\n1\ny\nn\n", "make:component PlayButton", 0, "a controller? Small components might not need it. (y/N)", "components/playbutton/play_button_controller.go", "func (c *PlayButtonController) OnClick() {"},
		// Without a name.
		{"HelpLink\ny\nn\nn\n", "make:component", 0, "What is the name of the component?", "components/helplink/help_link.go", "widgets.Link("},
		{"Team\nn\nn\n", "make:page", 0, "What is the name of the page?", "pages/team.go", "func Team("},
		// Other generators.
		{"y\nname:text email:email\nn\nn\n", "make:component ContactForm", 0, "Which fields", "components/contactform/contact_form.go", "widgets.UseForm("},
		{"y\n1\nn\nn\n", "make:component RenameDialog", 0, "Which one?", "components/renamedialog/rename_dialog.go", "widgets.Dialog("},
		{"y\nn\nn\n", "make:component PreviewWindow", 0, "a window", "components/previewwindow/preview_window.go", "ui.SubWindow("},
		// Forms, dialogs, windows and pages can have a controller and a stylesheet, too. Enter takes the usual fields.
		{"y\n\ny\ny\n", "make:component LoginForm", 0, "Enter takes these. Types: text, email, password, longtext, number, bool, date (such as email:email password:password)", "components/loginform/login_form_controller.go", "func (c *LoginFormController) OnSubmit(v Login) (widgets.Problems, error) {"},
		{"y\n1\ny\nn\n", "make:component SureDialog", 0, "a controller? Small", "components/suredialog/sure_dialog_controller.go", "func (c *SureDialogController) OnConfirm() {"},
		{"y\ny\n", "make:window Tools", 0, "a stylesheet of its own", "components/toolswindow/tools_window_controller.go", "OnClick() {"},
		{"n\n", "make:component LinkButton --button -controller", 0, "created", "components/linkbutton/link_button_controller.go", "OnClick() {"},
		{"y\nn\n", "make:component Weather degrees:float", 0, "a controller? Small", "components/weather/weather_controller.go", "OnClick() {"},
		// The user has gone.
		{" ", "make:component GoneButton", 130, "nothing was changed", "components/gonebutton/gone_button.go", ""},
		{"maybe\nn\n999\n", "make:component GoneButton", 130, "nothing was changed", "components/gonebutton/gone_button.go", ""},
	} {
		out, code := fast(t, dir, c.input, strings.Fields(c.args)...)
		if code != c.code || !strings.Contains(out, c.out) {
			t.Errorf("%s: exit code %d, want %q:\n%s", c.args, code, c.out, out)
		}
		if got := read(c.file); c.has == "" && got != "" || !strings.Contains(got, c.has) {
			t.Errorf("%s: %s should contain %q:\n%s", c.args, c.file, c.has, got)
		}
	}

	if read("components/loginbutton/login_button_controller.go") != "" || read("components/loginbutton/login_button.scss") != "" {
		t.Error("Enter creates a controller or a stylesheet")
	}
	if s := read("components/loginform/login_form.go"); !strings.Contains(s, "Submit:    c.OnSubmit") || !strings.Contains(s, "LoginFormStyles") || !strings.Contains(read("components/loginform/login_form.scss"), ":host") {
		t.Error(s)
	}

	// Without anybody to ask, nothing is guessed, but there is a hint. -yes accepts the guess.
	if out, _ := fast(t, dir, "", "make:component", "HintButton"); !strings.Contains(out, "greg make:component --button HintButton") || !strings.Contains(read("components/hintbutton/hint_button.go"), "ui.Text(") {
		t.Error(out)
	}
	fast(t, dir, "", "make:component", "-yes", "YesButton")
	if s := read("components/yesbutton/yes_button.go"); !strings.Contains(s, "ui.ButtonWithProps(") {
		t.Error(s)
	}
	// Folders.
	for args, file := range map[string]string{
		"--button forms/SendButton": "components/forms/sendbutton/send_button.go", "--button components/forms/BackButton": "components/forms/backbutton/back_button.go",
		"--button -dir parts DirButton": "parts/dirbutton/dir_button.go", "--button ./here/HereButton": "here/herebutton/here_button.go",
		"--button -flat FlatButton": "components/flat_button.go", "--button twicebutton/TwiceButton": "components/twicebutton/twice_button.go",
	} {
		if out, code := fast(t, dir, "", append([]string{"make:component"}, strings.Fields(args)...)...); code != 0 || read(file) == "" {
			t.Errorf("%s: %s is missing\n%s", args, file, out)
		}
	}
	if out, code := fast(t, dir, "", "make:page", "admin/Users"); code != 0 || !strings.Contains(read("pages/admin/users.go"), "package admin") {
		t.Error(out)
	}
	for args, want := range map[string]string{
		"make:component --button --slider X": "Choose only one kind", "make:component --button -props -controller X": "Choose either", "make:component --button X value:nothing": "unknown type", "make:component --buton X": "buton",
	} {
		if out, code := fast(t, dir, "", strings.Fields(args)...); code != 2 || !strings.Contains(out, want) {
			t.Errorf("%s: exit code %d: %s", args, code, out)
		}
	}
	for args, want := range map[string]string{
		"make:component --widget nothing X": "no widget", "make:component --text-area X value:int": "", "make:component ../../X": "outside of the project",
	} {
		if out, code := fast(t, dir, "", strings.Fields(args)...); code == 0 || !strings.Contains(out, want) {
			t.Errorf("%s: exit code %d: %s", args, code, out)
		}
	}
	if out, _ := fast(t, dir, "", "make:component", "--divider", "Line"); !strings.Contains(out, "ui.Divider()") || read("components/line/line.go") != "" {
		t.Error(out)
	}
	// Components from before stay where they are. A controller finds its component everywhere.
	for args, want := range map[string]string{
		"make:component --button FlatButton": "exists already, in components", "make:controller Nobody": "there is no component Nobody", "make:controller pages/LoginButton": "there is no component LoginButton in pages",
	} {
		if out, code := fast(t, dir, "", strings.Fields(args)...); code != 1 || !strings.Contains(out, want) {
			t.Errorf("%s: exit code %d: %s", args, code, out)
		}
	}
	for name, file := range map[string]string{"FlatButton": "components/flat_button", "SendButton": "components/forms/sendbutton/send_button", "Team": "pages/team", "App": "app"} {
		if out, code := fast(t, dir, "", "make:controller", name); code != 0 || !strings.Contains(read(file+"_controller.go"), ") OnClick() {") || !strings.Contains(out, file+".go:") {
			t.Errorf("%s: %s", name, out)
		}
	}
	// Also those in folders outside of components, with or without one of their own, and from any folder.
	for _, args := range []string{"parts/DirButton", "forms/BackButton", "components/forms/SendButton -force", "DirButton -dir parts -force"} {
		if out, code := fast(t, dir, "", append([]string{"make:controller"}, strings.Fields(args)...)...); code != 0 {
			t.Errorf("%s: %s", args, out)
		}
	}
	// Names of fields that the generated code or Go use.
	if out, code := fast(t, dir, "", strings.Fields("make:form Odd c:text content:text save-button:text resetButton:bool string:text true:bool float64:number len:text -controller -style -test")...); code != 0 {
		t.Error(out)
	}
	healthy(t, dir)

	out, code := fast(t, filepath.Join(dir, "pages"), "", "list:components")
	for _, want := range []string{"App ", "ui.Component(loginbutton.LoginButton)", "components/loginbutton/login_button.go:", "ui.ComponentWithProps(notetextarea.NoteTextArea, …)", "admin.Users", "Lists, trees and tables", "DataGrid"} {
		if code != 0 || !strings.Contains(out, want) {
			t.Errorf("list:components lacks %q:\n%s", want, out)
		}
	}
	if out, _ := fast(t, dir, "", "list", "components", "login"); !strings.Contains(out, "LoginButton") || strings.Contains(out, "SaveButton") {
		t.Error(out)
	}
	if out, code := fast(t, dir, "", "list:widgets", "date"); code != 0 || !strings.Contains(out, "widgets.DatePicker") || strings.Contains(out, "ui.Button ") {
		t.Error(out)
	}
}

func TestNewAsks(t *testing.T) {
	if testing.Short() {
		t.Skip("creates a project")
	}
	t.Parallel()
	repo, err := filepath.Abs("../..")
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	out, code := fast(t, dir, "MyNotes\n2\n8\n", "new", "-framework", repo, "-no-git")
	if code != 0 {
		t.Fatal(out)
	}
	theme, _ := os.ReadFile(filepath.Join(dir, "MyNotes", "styles", "theme.go"))
	if _, err := os.Stat(filepath.Join(dir, "MyNotes", "pages", "home.go")); err != nil || !strings.Contains(string(theme), "themes.MacOS()") {
		t.Errorf("%v\n%s", err, theme)
	}
}

func TestBuildForTargets(t *testing.T) {
	t.Parallel()
	dir := create(t, "Everywhere", "-template", "blank")
	write(t, dir, "main.go", "package main\n\nimport (\n\t\"os\"\n\n\t_ \"everywhere/styles\"\n)\n\nfunc main() { println(len(os.Args)) }\n")
	if out, code := fast(t, dir, "", "build", "-target", "macos,windows-x86,linux-arm"); code != 0 {
		t.Fatal(out)
	}
	fat, err := macho.OpenFat(filepath.Join(dir, "bin", "macos", "everywhere"))
	if err != nil {
		t.Fatal(err)
	}
	if len(fat.Arches) != 2 || fat.Arches[0].Cpu != macho.CpuAmd64 || fat.Arches[1].Cpu != macho.CpuArm64 {
		t.Errorf("%+v", fat.Arches)
	}
	fat.Close()
	if runtime.GOOS == "darwin" {
		if out, err := exec.Command(filepath.Join(dir, "bin", "macos", "everywhere")).CombinedOutput(); err != nil {
			t.Errorf("the universal program does not start: %v %s", err, out)
		}
	}
	for _, file := range []string{"bin/windows-x86/everywhere.exe", "bin/linux-arm/everywhere"} {
		if _, err := os.Stat(filepath.Join(dir, filepath.FromSlash(file))); err != nil {
			t.Error(err)
		}
	}
	// The user chooses the first and the fourth.
	out, code := fast(t, dir, "1 4\n", "package", "-target", "choose")
	if code != 0 || !strings.Contains(out, filepath.Join("dist", "macos", "Everywhere.app")) || !strings.Contains(out, filepath.Join("dist", "windows", "Everywhere.exe")) {
		t.Errorf("exit code %d\n%s", code, out)
	}
	if out, code := fast(t, dir, "", "package", "-target", "windows-x86"); code != 0 {
		t.Error(out)
	}
	for args, want := range map[string]string{"build -target amiga": "there is no target", "build -target choose": "nobody is here", "build -target windows -os linux": "either -target", "package -target ,": "no target", "package -keep": "only for -installer"} {
		if out, code := fast(t, dir, "", strings.Fields(args)...); code == 0 || !strings.Contains(out, want) {
			t.Errorf("%s: %s", args, out)
		}
	}
}

// gumSource is a program that answers like gum does. It writes down how it was called.
const gumSource = `package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

func main() {
	log, _ := os.OpenFile(os.Getenv("GUM_LOG"), os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	fmt.Fprintf(log, "%q\n", os.Args[1:])
	answer, _ := os.ReadFile(os.Getenv("GUM_LOG") + ".answers")
	first, rest, _ := strings.Cut(string(answer), "\n")
	os.WriteFile(os.Getenv("GUM_LOG")+".answers", []byte(rest), 0o644)
	if code, err := strconv.Atoi(first); err == nil {
		os.Exit(code)
	}
	fmt.Println(strings.ReplaceAll(first, "|", "\n"))
}
`

func TestGum(t *testing.T) {
	if testing.Short() {
		t.Skip("compiles a program")
	}
	dir := t.TempDir()
	write(t, dir, "gum.go", gumSource)
	gum := filepath.Join(dir, "gum.exe")
	if out, err := exec.Command("go", "build", "-o", gum, filepath.Join(dir, "gum.go")).CombinedOutput(); err != nil {
		t.Fatalf("%v %s", err, out)
	}
	t.Setenv("GUM_LOG", filepath.Join(dir, "log"))
	p := &prompter{gum: gum, c: &cli{}}
	answers := func(s ...string) { write(t, dir, "log.answers", strings.Join(s, "\n")+"\n") }

	answers("0", "1", "130")
	for _, want := range []bool{true, false} {
		if got, err := p.confirm("Sure?", true); err != nil || got != want {
			t.Errorf("confirm: %v %v", got, err)
		}
	}
	if _, err := p.confirm("Sure?", true); !errors.Is(err, errCanceled) {
		t.Errorf("interrupted: %v", err)
	}
	many := make([]string, 30)
	for i := range many {
		many[i] = fmt.Sprintf("Option %d: --text", i)
	}
	answers("two", "Option 17: --text", "1", "name:text email:email", "three|one")
	if i, err := p.choose("Which?", []string{"one", "two", "three"}); err != nil || i != 1 {
		t.Errorf("choose: %d %v", i, err)
	}
	if i, err := p.choose("Which?", many); err != nil || i != 17 {
		t.Errorf("filter: %d %v", i, err)
	}
	if _, err := p.choose("Which?", many); !errors.Is(err, errCanceled) {
		t.Errorf("escape: %v", err)
	}
	if s, err := p.input("What?", "x"); err != nil || s != "name:text email:email" {
		t.Errorf("input: %q %v", s, err)
	}
	if s, err := p.several("Which?", []string{"one", "two", "three"}); err != nil || !slices.Equal(s, []int{0, 2}) {
		t.Errorf("several: %v %v", s, err)
	}
	log, _ := os.ReadFile(filepath.Join(dir, "log"))
	answers("1")
	if got, err := p.confirm("Really?", false); err != nil || got {
		t.Errorf("confirm: %v %v", got, err)
	}
	log, _ = os.ReadFile(filepath.Join(dir, "log"))
	for _, want := range []string{`["confirm" "--default=false" "Really?"]`, `["confirm" "Sure?"]`, `["choose" "--header" "Which?"`, `["filter" "--header" "Which?"`, `["input" "--header" "What?"`, `"--no-limit"`} {
		if !strings.Contains(string(log), want) {
			t.Errorf("gum was not called with %s:\n%s", want, log)
		}
	}
}

// TestGumInstallation installs the real gum. It needs a network: GREG_NETWORK=1 go test -run Installation
func TestGumInstallation(t *testing.T) {
	if os.Getenv("GREG_NETWORK") == "" {
		t.Skip("needs a network")
	}
	bin := t.TempDir()
	t.Setenv("GOBIN", bin)
	t.Setenv("GOOS", "plan9") // the user builds for another system at the moment
	goTool, err := exec.LookPath("go")
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", filepath.Dir(goTool))
	c := &cli{errs: os.Stderr}
	gum := c.findGum()
	if filepath.Dir(gum) != bin {
		t.Fatalf("found %q", gum)
	}
	out, err := exec.Command(gum, "--version").CombinedOutput()
	if err != nil || !strings.Contains(string(out), gumVersion) {
		t.Errorf("%v %s", err, out)
	}
	if again := c.findGum(); again != gum {
		t.Errorf("found %q", again)
	}
}
