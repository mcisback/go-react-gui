package greg

import (
	"bytes"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"image"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/mcisback/go-react-gui/internal/appicon"
	"github.com/mcisback/go-react-gui/themes"
)

// tool is the compiled greg, which the tests use like a user does.
var tool string

func TestMain(m *testing.M) {
	flag.Parse()
	code := func() int {
		if testing.Short() {
			return m.Run()
		}
		dir, err := os.MkdirTemp("", "greg-test-")
		if err != nil {
			panic(err)
		}
		defer os.RemoveAll(dir)
		tool = filepath.Join(dir, "greg.exe")
		if out, err := exec.Command("go", "build", "-o", tool, "../../greg").CombinedOutput(); err != nil {
			panic(fmt.Sprintf("%v: %s", err, out))
		}
		return m.Run()
	}()
	os.Exit(code)
}

func program(dir, name string, args ...string) *exec.Cmd {
	cmd := exec.Command(name, args...)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "NO_COLOR=1")
	return cmd
}

// greg runs the tool and expects the exit code.
func greg(t *testing.T, code int, dir string, args ...string) string {
	t.Helper()
	out, err := program(dir, tool, args...).CombinedOutput()
	got := 0
	var exit *exec.ExitError
	if errors.As(err, &exit) {
		got = exit.ExitCode()
	} else if err != nil {
		t.Fatal(err)
	}
	if got != code {
		t.Fatalf("greg %s: exit code %d\n%s", strings.Join(args, " "), got, out)
	}
	return string(out)
}

// create makes a project that uses the framework in this repository.
func create(t *testing.T, name string, args ...string) string {
	t.Helper()
	if testing.Short() {
		t.Skip("creates a project")
	}
	repo, err := filepath.Abs("../..")
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	out := greg(t, 0, dir, append([]string{"new", name, "-framework", repo, "-no-git"}, args...)...)
	if !strings.Contains(out, "cd "+name) {
		t.Errorf("does not say how to go on:\n%s", out)
	}
	return filepath.Join(dir, name)
}

func write(t *testing.T, dir, name, text string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(dir, filepath.FromSlash(name)), []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
}

func replace(t *testing.T, dir, name, old, new string) {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(dir, filepath.FromSlash(name)))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(data), old) {
		t.Fatalf("%s does not contain %q", name, old)
	}
	write(t, dir, name, strings.Replace(string(data), old, new, 1))
}

// healthy checks that everything in a project compiles, works and is formatted.
func healthy(t *testing.T, dir string) {
	t.Helper()
	if out, err := program(dir, "gofmt", "-l", ".").CombinedOutput(); err != nil || len(out) > 0 {
		t.Errorf("not formatted: %v %s", err, out)
	}
	for _, tags := range []string{"", "dev"} {
		if out, err := program(dir, "go", "vet", "-tags", tags, "./...").CombinedOutput(); err != nil {
			t.Errorf("tags %q: %v\n%s", tags, err, out)
		}
	}
	greg(t, 0, dir, "styles", "build", "-check")
	greg(t, 0, dir, "test")
}

func TestTemplates(t *testing.T) {
	for i, kind := range projectTemplates {
		t.Run(kind, func(t *testing.T) {
			t.Parallel()
			theme := []string{"macos", "shadcn-slate", "default"}[i]
			dir := create(t, "DesktopTODOListApp", "-template", kind, "-theme", theme, "-module", "example.com/me/todo")
			healthy(t, dir)
			var c config
			data, err := os.ReadFile(filepath.Join(dir, configName))
			if err != nil {
				t.Fatal(err)
			}
			if err := json.Unmarshal(data, &c); err != nil || c != (config{Name: "Desktop TODO List App", ID: "com.example.me.todo", Version: "0.1.0"}) {
				t.Errorf("%+v %v", c, err)
			}
			for _, f := range templateFiles(kind) {
				if _, err := os.Stat(filepath.Join(dir, f)); err != nil {
					t.Error(err)
				}
			}
			if out := greg(t, 0, dir, "doctor"); strings.Contains(out, "problem") {
				t.Error(out)
			}
		})
	}
}

// uses is a test inside of a project that uses generated code, as the hints describe it.
const uses = `package main

import (
	"strings"
	"testing"
	"time"

	"github.com/mcisback/go-react-gui/backend/headless"
	"github.com/mcisback/go-react-gui/ui"

	"use/components/contactform"
	"use/components/plain"
	"use/components/preferenceswindow"
	"use/components/pricetag"
	"use/components/renamedialog"
	"use/hooks"
	"use/pages"
	"use/stores"
	"use/styles"
)

func show(t *testing.T, app func(ui.Context) ui.Node, script func(w *headless.Window)) {
	t.Helper()
	theme := ui.NewTheme("midnight", styles.MidnightStyles).Extend(styles.AppStyles).Extend(styles.BigTablesStyles)
	if err := ui.Run(ui.WindowOptions{Backend: headless.New(script), Height: 1400, Theme: theme, OnError: func(err error) { t.Error(err) }}, app); err != nil {
		t.Fatal(err)
	}
}

func has(t *testing.T, w *headless.Window, want string, visible bool) {
	t.Helper()
	w.Frame()
	if strings.Contains(w.Text(), want) != visible {
		t.Errorf("%q visible should be %v: %q", want, visible, w.Text())
	}
}

func TestComponents(t *testing.T) {
	bought := 0
	show(t, func(ctx ui.Context) ui.Node {
		return ui.Column(ui.StackProps{},
			ui.ComponentWithProps(pricetag.PriceTag, pricetag.PriceTagProps{
				Amount: 1.5, Currency: "EUR", Count: 3, Since: time.Date(2026, 1, 2, 0, 0, 0, 0, time.UTC),
				OnBuy: func() { bought++ }, Extra: ui.Text("extra"),
			}),
			ui.Component(plain.Plain), ui.Component(pages.Reports))
	}, func(w *headless.Window) {
		for _, s := range []string{"1.5", "EUR", "3", "2026-01-02", "extra", "Plain", "Reports"} {
			has(t, w, s, true)
		}
		w.Click("Buy")
		if bought != 1 {
			t.Error("the button does nothing")
		}
	})
}

func TestDialogAndWindow(t *testing.T) {
	renamed := false
	show(t, func(ctx ui.Context) ui.Node {
		open := ui.UseState(ctx, "dialog", false)
		var dialog ui.Node
		if open.Get() {
			dialog = ui.ComponentWithProps(renamedialog.RenameDialog, renamedialog.RenameDialogProps{
				OnConfirm: func() { renamed = true }, OnClose: func() { open.Set(false) }})
		}
		other := ui.UseState(ctx, "window", false)
		var window ui.Node
		if other.Get() {
			window = ui.ComponentWithProps(preferenceswindow.PreferencesWindow, preferenceswindow.PreferencesWindowProps{OnClose: func() { other.Set(false) }})
		}
		return ui.Column(ui.StackProps{}, ui.Button("Open", func() { open.Set(true) }), ui.Button("More", func() { other.Set(true) }), dialog, window)
	}, func(w *headless.Window) {
		w.Click("Open")
		has(t, w, "Open", true)
		all := func() []*headless.Window { return append([]*headless.Window{w}, w.Windows...) }
		for _, x := range all() {
			if strings.Contains(x.Text(), "The content of the dialog") {
				x.Click("OK")
			}
		}
		w.Frame()
		if !renamed {
			t.Errorf("the dialog was not confirmed: %q", w.Text())
		}
		w.Click("More")
		w.Frame()
		if len(w.Windows) != 1 || w.Windows[0].Title != "Preferences" {
			t.Fatalf("windows: %d", len(w.Windows))
		}
		w.Windows[0].Click("Close")
		w.Frame()
		w.Frame()
		if len(w.Windows) != 0 {
			t.Error("the window stays open")
		}
	})
}

func TestForm(t *testing.T) {
	saved := make(chan contactform.Contact, 1)
	show(t, func(ctx ui.Context) ui.Node {
		return ui.ScrollView(ui.ScrollProps{}, ui.ComponentWithProps(contactform.ContactForm, contactform.ContactFormProps{
			Initial: contactform.Contact{Email: "ada@example.com", Secret: "x", Note: "y", Born: time.Now()},
			Save:    func(c contactform.Contact) error { saved <- c; return nil },
		}))
	}, func(w *headless.Window) {
		w.Click("Save")
		has(t, w, "Fill in this field", true)
		w.Click("Name")
		w.Press(ui.KeyTab, 0)
		w.Type("Ada")
		has(t, w, "Fill in this field", false)
		w.Click("Agreed")
		w.Frame()
		w.Click("Save")
		select {
		case c := <-saved:
			if c.Name != "Ada" || !c.Agreed || c.Email != "ada@example.com" {
				t.Errorf("saved %+v", c)
			}
		case <-time.After(5 * time.Second):
			t.Errorf("not saved: %q", w.Text())
		}
	})
}

func TestStoreAndHook(t *testing.T) {
	button := func(ctx ui.Context) ui.Node {
		cart := stores.UseCart(ctx)
		return ui.Button("Put in", func() {
			cart.Update(func(c stores.Cart) stores.Cart { c.Count++; return c })
		})
	}
	number := func(ctx ui.Context) ui.Node {
		on, toggle := hooks.UseToggle(ctx, "open", false)
		label := "closed"
		if on {
			label = "opened"
		}
		return ui.Column(ui.StackProps{}, ui.Text(strings.Repeat("#", stores.UseCart(ctx).Get().Count)), ui.Button(label, toggle))
	}
	show(t, func(ctx ui.Context) ui.Node {
		return stores.ProvideCart(ctx, ui.Component(button), ui.Component(number))
	}, func(w *headless.Window) {
		w.Click("Put in")
		w.Click("Put in")
		has(t, w, "##", true)
		w.Click("closed")
		has(t, w, "opened", true)
	})
}
`

func TestGenerators(t *testing.T) {
	t.Parallel()
	dir := create(t, "use")
	for _, args := range []string{
		"make:component PriceTag amount:float currency:string count:int new:bool since:time onBuy:func extra:node -style -test",
		"make component plain",
		"make:page Reports -test",
		"make:dialog Rename",
		"make:window PreferencesWindow",
		"make:form Contact name:text email:email secret:password note:longtext age:number born:date agreed:bool form:text type:text",
		"make:store Cart",
		"make:hook toggle",
		"make:hook UseDarkMode",
		"make:style BigTables",
		"make:theme Midnight -base macos",
		"make:test Startup",
	} {
		out := greg(t, 0, filepath.Join(dir, "components"), strings.Fields(args)...) // from any folder
		if !strings.Contains(out, "created") || !strings.Contains(out, "Use it:") && !strings.Contains(out, "1. Import the package") {
			t.Errorf("greg %s:\n%s", args, out)
		}
	}
	// Fields that the test does not fill in must not be required there.
	replace(t, dir, "components/contactform/contact_form.go", `strings.TrimSpace(v.Form) == ""`, `v.Form == "never"`)
	replace(t, dir, "components/contactform/contact_form.go", `strings.TrimSpace(v.Type) == ""`, `v.Type == "never"`)
	write(t, dir, "uses_test.go", uses)
	healthy(t, dir)

	// All built-in themes that can be a base compile, and names with a meaning for Go work.
	for _, b := range builtinThemes {
		if b.accent != "" {
			greg(t, 0, dir, "make:theme", "My-"+b.name, "-base", b.name)
		}
	}
	greg(t, 0, dir, "make:component", "UnitTest", "-dir", "widgets/more", "-flat")
	greg(t, 0, dir, "make:hook", "Test", "-dir", "widgets/more")
	greg(t, 0, dir, "make:test", "Again", "-dir", "widgets/more", "-force")
	if err := os.Remove(filepath.Join(dir, "widgets", "more", "again_test.go")); err != nil { // there is no App
		t.Error(err)
	}
	if out, err := program(dir, "go", "vet", "./...").CombinedOutput(); err != nil {
		t.Errorf("%v\n%s", err, out)
	}
	if files, _ := filepath.Glob(filepath.Join(dir, "widgets", "more", "*.go")); len(files) != 2 {
		t.Errorf("files: %v", files)
	}

	for want, args := range map[string]string{
		"exists already; -force":     "make:component PriceTag",
		"Contact exists already, in": "make:component components/contactform/Contact -flat",
		"outside of the project":     "make:component X -dir ../..",
		"no theme \"none\"":          "make:theme X -base none",
		"cannot be used as a base":   "make:theme X -base default",
	} {
		if out := greg(t, 1, dir, strings.Fields(args)...); !strings.Contains(out, want) {
			t.Errorf("greg %s: want %q, got %s", args, want, out)
		}
	}
	for want, args := range map[string]string{
		"must look like name:type": "make:component Y name",
		"unknown type":             "make:component Y name:complex",
		"given twice":              "make:component Y name:int Name:int",
		"needs fields":             "make:form Y",
		"Name what is entered":     "make:form Form a:text",
		"cannot be a name":         "make:component 3D",
		"The name is missing":      "make:page",
		"Unknown argument":         "make:page A b:int",
	} {
		if out := greg(t, 2, dir, strings.Fields(args)...); !strings.Contains(out, want) || !strings.Contains(out, "usage:") {
			t.Errorf("greg %s: want %q, got %s", args, want, out)
		}
	}
}

// output collects what a running program prints.
type output struct {
	mu   sync.Mutex
	text bytes.Buffer
	seen int
}

func (o *output) Write(p []byte) (int, error) {
	o.mu.Lock()
	defer o.mu.Unlock()
	return o.text.Write(p)
}

// next waits for a text after the last one, and returns what was printed until then.
func (o *output) next(t *testing.T, want string) string {
	t.Helper()
	for end := time.Now().Add(60 * time.Second); time.Now().Before(end); time.Sleep(20 * time.Millisecond) {
		o.mu.Lock()
		rest := o.text.String()[o.seen:]
		i := strings.Index(rest, want)
		if i >= 0 {
			o.seen += i + len(want)
			o.mu.Unlock()
			return rest[:i]
		}
		o.mu.Unlock()
	}
	o.mu.Lock()
	defer o.mu.Unlock()
	t.Fatalf("waited for %q after:\n%s", want, o.text.String())
	return ""
}

func TestDev(t *testing.T) {
	t.Parallel()
	dir := create(t, "dev", "-template", "blank")
	// The application prints instead of opening a window, and ends when a file appears.
	write(t, dir, "main.go", `package main

import (
	_ "embed"
	"fmt"
	"os"
	"time"

	"dev/styles"
)

//go:embed text.txt
var text string

func main() {
	fmt.Println("version 1", text, os.Args[1:], len(styles.AppStyles.Rules), os.Getenv("GREG_RESTARTED"))
	for {
		if _, err := os.Stat("stop"); err == nil {
			os.Remove("stop")
			return
		}
		if _, err := os.Stat("crash"); err == nil {
			os.Remove("crash")
			os.Exit(3)
		}
		time.Sleep(20 * time.Millisecond)
	}
}
`)
	write(t, dir, "text.txt", "one")
	cmd := program(dir, tool, "dev", "--", "-x", "y")
	out := &output{}
	cmd.Stdout, cmd.Stderr = out, out
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	ended := make(chan error, 1)
	go func() { ended <- cmd.Wait() }()
	t.Cleanup(func() { cmd.Process.Kill() })

	out.next(t, "version 1 one [-x y] 1 \n")
	replace(t, dir, "main.go", "version 1", "version 2")
	out.next(t, "version 2 one [-x y] 1 1\n")

	// Stylesheets that dev.go mentions do not start the application again.
	replace(t, dir, "styles/app.scss", "gap: 12px", "gap: 13px")
	if s := out.next(t, "styles applied"); strings.Contains(s, "version") {
		t.Errorf("started again: %s", s)
	}
	// Others do.
	write(t, dir, "styles/more.scss", ".more { gap: 1px; }")
	out.next(t, "version 2")

	replace(t, dir, "styles/app.scss", "gap: 13px", "gap: wrong")
	out.next(t, "mistakes in stylesheets")
	replace(t, dir, "main.go", "version 2", "version 3") // is not forgotten
	out.next(t, "mistakes in stylesheets")
	replace(t, dir, "styles/app.scss", "gap: wrong", "gap: 14px")
	out.next(t, "version 3")

	replace(t, dir, "main.go", "func main() {", "func main() { nonsense")
	out.next(t, "does not compile")
	replace(t, dir, "main.go", "nonsense", "")
	out.next(t, "version 3")
	write(t, dir, "text.txt", "two")
	out.next(t, "version 3 two")

	// What the application writes itself is no change.
	write(t, dir, "data.json", "{}")
	write(t, dir, "app_test.go", "package main\n")
	time.Sleep(time.Second)
	write(t, dir, "crash", "")
	if s := out.next(t, "the application ended: exit status 3"); strings.Contains(s, "version") {
		t.Errorf("started again without a reason: %s", s)
	}
	replace(t, dir, "main.go", "version 3", "version 4")
	out.next(t, "version 4")
	write(t, dir, "stop", "")
	select {
	case err := <-ended:
		if err != nil {
			t.Errorf("ended with %v", err)
		}
	case <-time.After(10 * time.Second):
		t.Error("does not end with the application")
	}
}

func TestBuildAndPackage(t *testing.T) {
	t.Parallel()
	dir := create(t, "MyNotes", "-template", "blank")
	write(t, dir, "main.go", "package main\n\nimport (\n\t\"os\"\n\n\t_ \"my-notes/styles\"\n)\n\nfunc main() {\n\tprintln(len(os.Args))\n\tos.Exit(len(os.Args) - 1)\n}\n")
	greg(t, 0, dir, "run")
	greg(t, 2, dir, "run", "--", "a", "b")
	greg(t, 2, dir, "run", "a")
	if out := greg(t, 0, dir, "build"); !strings.Contains(out, "my-notes") {
		t.Error(out)
	}
	if files, _ := filepath.Glob(filepath.Join(dir, "bin", "my-notes*")); len(files) != 1 {
		t.Errorf("built %v", files)
	}

	replace(t, dir, configName, `"0.1.0"`, `"2.1.0"`)
	picture := image.NewNRGBA(image.Rect(0, 0, 600, 300))
	write(t, dir, "wide.png", string(appicon.PNG(picture)))
	if out := greg(t, 0, dir, "icon", "wide.png"); !strings.Contains(out, "600 x 600") || !strings.Contains(out, "main.go") {
		t.Error(out)
	}
	for goos, want := range map[string]string{"darwin": "My Notes.app", "windows": "My Notes.exe", "linux": "my-notes-linux-amd64"} {
		if out := greg(t, 0, filepath.Join(dir, "styles"), "package", "-os", goos, "-arch", "amd64"); !strings.Contains(out, filepath.Join("dist", want)) {
			t.Error(out)
		}
		if goos == runtime.GOOS {
			continue
		}
		// A C compiler for this system is of no use for another one.
		for _, what := range []string{"package", "build"} {
			cmd := program(dir, tool, what, "-os", goos, "-arch", "amd64")
			cmd.Env = append(cmd.Env, "CGO_ENABLED=1", "CC=")
			if out, err := cmd.CombinedOutput(); err != nil {
				t.Errorf("%s for %s with cgo: %v\n%s", what, goos, err, out)
			}
		}
	}
	info, err := os.ReadFile(filepath.Join(dir, "dist", "My Notes.app", "Contents", "Info.plist"))
	if err != nil || !bytes.Contains(info, []byte("2.1.0")) || !bytes.Contains(info, []byte("local.my-notes")) {
		t.Errorf("%v %s", err, info)
	}

	write(t, dir, configName, `{"titel": "x"}`)
	if out := greg(t, 1, dir, "build"); !strings.Contains(out, "titel") {
		t.Error(out)
	}
}

func TestMistakes(t *testing.T) {
	if testing.Short() {
		t.Skip("runs the tool")
	}
	t.Parallel()
	dir := t.TempDir()
	write(t, dir, "file", "")
	for _, c := range []struct {
		code       int
		args, want string
	}{
		{0, "", "make:component"},
		{0, "help", "Generating code"},
		{0, "--help", "Generating code"},
		{0, "help dev", "Arguments after --"},
		{0, "dev -h", "Arguments after --"},
		{0, "help make form", "email:email"},
		{0, "version", "greg "},
		{0, "icons arrow left", "icons.ArrowLeft\n"},
		{0, "themes", "windows11"},
		{1, "icons nothing-like-that", "no icon"},
		{2, "nwe X", `Did you mean "new"?`},
		{2, "make:compnent X", `Did you mean "make:component"?`},
		{2, "component X", `Did you mean "make:component"?`},
		{2, "help x-y-z", "no command"},
		{2, "serve", `Did you mean "dev"?`},
		{0, "list", "Generating code"},
		{2, "new", "Give the application a name"},
		{2, "new A B", "Give the application a name"},
		{2, "new A -template none", "no template"},
		{2, "new A -nonsense", "nonsense"},
		{2, "new 你好", "-module"},
		{1, "new A -theme none", "no theme"},
		{1, "new A -module /x/", "malformed"},
		{1, "new .", "is not empty"},
		{1, "dev", "there is no project here"},
		{1, "make:component X", "there is no project here"},
		{1, "upgrade", "there is no project here"},
	} {
		if out := greg(t, c.code, dir, strings.Fields(c.args)...); !strings.Contains(out, c.want) {
			t.Errorf("greg %s: want %q, got:\n%s", c.args, c.want, out)
		}
	}
	for _, args := range []string{"doctor", "new App"} {
		cmd := program(dir, tool, strings.Fields(args)...)
		cmd.Env = append(cmd.Env, "PATH=")
		if out, err := cmd.CombinedOutput(); err == nil || !strings.Contains(string(out), "Go is not installed") {
			t.Errorf("%s without Go: %v %s", args, err, out)
		}
	}
	if left, _ := os.ReadDir(dir); len(left) != 1 {
		t.Errorf("files are left: %v", left)
	}
}

func TestSurroundings(t *testing.T) {
	if testing.Short() {
		t.Skip("creates projects")
	}
	t.Parallel()
	repo, err := filepath.Abs("../..")
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	// A workspace that does not contain the project.
	os.Mkdir(filepath.Join(dir, "other"), 0o755)
	write(t, dir, "other/go.mod", "module other\n\ngo 1.25\n")
	write(t, dir, "go.work", "go 1.25\n\nuse ./other\n")
	out := greg(t, 0, dir, "new", "My Café", "-framework", repo, "-no-git")
	if !strings.Contains(out, `cd "My Café"`) || !strings.Contains(out, `go work use "My Café"`) {
		t.Error(out)
	}
	project := filepath.Join(dir, "My Café")
	greg(t, 0, project, "make:page", "Reports")
	cmd := program(project, tool, "test")
	cmd.Env = append(cmd.Env, "GO111MODULE=off")
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Errorf("%v\n%s", err, out)
	}
	// Once it does, everything works the same.
	if out, err := program(dir, "go", "work", "use", "./My Café").CombinedOutput(); err != nil {
		t.Fatalf("%v %s", err, out)
	}
	greg(t, 0, project, "test")

	// Some editors write a mark at the beginning of files.
	data, _ := os.ReadFile(filepath.Join(project, configName))
	write(t, project, configName, "\ufeff"+string(data))
	if out := greg(t, 0, project, "build"); !strings.Contains(out, "my-café") {
		t.Error(out)
	}

	cmd = program(dir, tool, "new", "Offline", "-no-git", "-framework", "v0.3.0")
	cmd.Env = append(cmd.Env, "GOPROXY=off", "GOMODCACHE="+t.TempDir())
	offline, err := cmd.CombinedOutput()
	if err == nil || !strings.Contains(string(offline), "    cd Offline\n    go get github.com/mcisback/go-react-gui/ui@v0.3.0\n") {
		t.Errorf("%v %s", err, offline)
	}
}

func TestModuleNames(t *testing.T) {
	for in, want := range map[string]string{
		"DesktopTODOListApp": "desktop-todo-list-app", "Café": "cafe", "Größe": "grosse", "你好": "",
		"fmt": "fmt-app", "main": "main-app", "Go": "go-app", "test app": "test-app", "log": "log-app",
	} {
		if got := moduleName(in); got != want {
			t.Errorf("%s: %q", in, got)
		}
	}
}

func TestFormerName(t *testing.T) {
	t.Chdir(t.TempDir())
	write(t, ".", "a.scss", ".a { gap: 1px; }")
	write(t, ".", "a.go", "package a\n")
	c := &cli{out: io.Discard, errs: io.Discard, name: "goreactgui", former: true}
	if code := c.main([]string{"styles", "build"}); code != 0 {
		t.Fatalf("code %d", code)
	}
	// Code that the tool generated under its former name is up to date, and tells the name of a
	// package no more than other generated code.
	replace(t, ".", "a_styles.go", "greg styles", "goreactgui styles")
	if code := c.main([]string{"styles", "build", "--check", "."}); code != 0 {
		t.Error("the former name is no difference")
	}
	write(t, ".", "a.scss", ".a { gap: 2px; }")
	if code := c.main([]string{"styles", "build", "--check"}); code != 1 {
		t.Error("a change was not noticed")
	}
	if code := Former([]string{"new", "x"}); code != 2 {
		t.Errorf("code %d", code)
	}
}

func TestNames(t *testing.T) {
	for in, want := range map[string][4]string{
		"DesktopTODOListApp": {"Desktop TODO List App", "desktop-todo-list-app", "desktop_todo_list_app", "DesktopTODOListApp"},
		"price-tag":          {"Price Tag", "price-tag", "price_tag", "PriceTag"},
		"my notes 2":         {"My Notes 2", "my-notes-2", "my_notes_2", "MyNotes2"},
		"HTML5Viewer":        {"HTML5 Viewer", "html5-viewer", "html5_viewer", "HTML5Viewer"},
		"größe":              {"Größe", "größe", "größe", "Größe"},
	} {
		if got := [4]string{title(in), kebab(in), snake(in), exported(in)}; got != want {
			t.Errorf("%s: %q", in, got)
		}
	}
	if private("HTMLView") != "htmlView" || private("Type") != "type_" {
		t.Error(private("HTMLView"), private("Type"))
	}
	for _, bad := range []string{"", "-", "3D", "你好"} {
		if identifier(bad) {
			t.Errorf("%q was accepted", bad)
		}
	}
}

func TestVersions(t *testing.T) {
	for _, c := range []struct {
		version string
		local   bool
		want    string
	}{
		{"v0.4.0", false, "v0.4.0"},
		{"v0.4.0", true, "v0.4.0"},
		{"v0.4.1-0.20270101000000-abcdefabcdef", false, "v0.4.1-0.20270101000000-abcdefabcdef"},
		{"v0.4.1-0.20270101000000-abcdefabcdef", true, ""},
		{"v0.4.0+dirty", true, ""},
		{"(devel)", false, ""},
	} {
		if got := publishedVersion(c.version, c.local); got != c.want {
			t.Errorf("%s: %q", c.version, got)
		}
	}
	if !olderThan("go1.24.3", 25) || olderThan("go1.25.0", 25) || olderThan("devel go1.27", 25) {
		t.Error("wrong comparison")
	}
}

func TestThemesAreListed(t *testing.T) {
	var names, known []string
	for _, theme := range themes.All() {
		names = append(names, theme.New().Name())
	}
	for _, b := range builtinThemes {
		known = append(known, b.name)
	}
	slices.Sort(names)
	slices.Sort(known)
	if !slices.Equal(names, known) {
		t.Errorf("themes: %v\nknown:  %v", names, known)
	}
}

func TestCommandsAreExplained(t *testing.T) {
	seen := map[string]bool{}
	for _, g := range groups() {
		for _, c := range g.commands {
			if c.about == "" || c.run == nil || seen[c.name] {
				t.Errorf("command %q", c.name)
			}
			seen[c.name] = true
			for line := range strings.Lines(c.details) {
				if len(line) > 101 {
					t.Errorf("%s: too long: %s", c.name, line)
				}
			}
		}
	}
}
