package greg

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"
)

// login copies the example with controllers into a project.
func login(t *testing.T, dir string) {
	t.Helper()
	const form = "components/loginform"
	if err := os.MkdirAll(filepath.Join(dir, filepath.FromSlash(form)), 0o755); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"app.go", "app_controller.go", form + "/login_form.go", form + "/login_form_controller.go", form + "/server.go"} {
		data, err := os.ReadFile("../../examples/login/" + name)
		if err != nil {
			t.Fatal(err)
		}
		write(t, dir, name, strings.ReplaceAll(string(data), framework+"/examples/login/", "members/"))
	}
	if err := os.Remove(filepath.Join(dir, "app_test.go")); err != nil {
		t.Fatal(err)
	}
}

func TestEvents(t *testing.T) {
	t.Parallel()
	dir := create(t, "Members", "-template", "blank")
	if out, code := fast(t, dir, "", "events"); code != 0 || !strings.Contains(out, "greg make:component LoginForm -controller") {
		t.Error(out)
	}
	login(t, dir)
	out, code := fast(t, dir, "", "events")
	for _, want := range []string{"LoginFormController for LoginForm", "OnSubmit of widgets.Input", "OnClick of widgets.ActionButton", "→ LoggedIn", "caught by AppController.OnLoggedIn", "catches LoggedIn", "login_form_controller.go:"} {
		if code != 0 || !strings.Contains(out, want) {
			t.Errorf("%q is missing:\n%s", want, out)
		}
	}
	if strings.Contains(out, "Problems") {
		t.Error(out)
	}
	if out, code := fast(t, dir, "", "events", "-check"); code != 0 || !strings.Contains(out, "no problems") {
		t.Error(out)
	}

	write(t, dir, "lost_controller.go", `package main

import "github.com/mcisback/go-react-gui/ui"

type Lost struct{}

type LostController struct{ ui.Controller }

func (c *LostController) OnClick()          { c.Emit(Lost{}) }
func (c *LostController) Events() ui.Events { return ui.Events{ui.Catch(c.OnFound)} }
func (c *LostController) OnFound(e Found)   {}

type Found struct{}
`)
	out, code = fast(t, dir, "", "events", "-check")
	for _, want := range []string{"LostController.OnClick sends Lost, but no controller catches it", "LostController catches Found, but nobody sends it", "LostController.OnClick is not used", "no component uses LostController", "lost_controller.go:9:"} {
		if code != 1 || !strings.Contains(out, want) {
			t.Errorf("exit code %d, %q is missing:\n%s", code, want, out)
		}
	}
	out, _ = fast(t, dir, "", "events", "-json", "loginform")
	var found struct {
		Controllers []controllerInfo
		Problems    []problemInfo
	}
	if err := json.Unmarshal([]byte(out), &found); err != nil || len(found.Controllers) != 1 || found.Controllers[0].Views[0].Name != "LoginForm" || len(found.Problems) != 0 {
		t.Errorf("%v\n%s", err, out)
	}
}

func TestDrive(t *testing.T) {
	t.Parallel()
	dir := create(t, "Members", "-template", "blank")
	os.Remove(filepath.Join(dir, "dev.go")) // it works without
	login(t, dir)
	out, code := fast(t, dir, "", "drive", `fill "Email" "ada@example.com"`, `fill Password nope`, `click "Log in"`, `wait "The password is wrong"`, `fill Password secret`, `key Enter`, `wait Hello`)
	for _, want := range []string{"> fill \"Email\"", "click button \"Log in\"", "LoginFormController.OnSubmit (OnClick)", "LoginFormController.Busy false → true", "login_form_controller.go:", "caught by AppController.OnLoggedIn", "window \"Members\"\n  \"Hello ada\"\n  button \"Log out\""} {
		if code != 0 || !strings.Contains(out, want) {
			t.Errorf("exit code %d, %q is missing:\n%s", code, want, out)
		}
	}
	if strings.Contains(out, "secret") && strings.Contains(strings.ReplaceAll(strings.ReplaceAll(out, "> fill Password secret", ""), "It is \\\"secret\\\".", ""), "secret") {
		t.Errorf("the password is in the trace:\n%s", out)
	}
	if left, _ := filepath.Glob(filepath.Join(dir, "greg_drive*")); len(left) > 0 {
		t.Error(left)
	}

	// Lines of JSON.
	out, code = fast(t, dir, "", "drive", "-json", `click "Log in"`)
	var kinds []string
	for line := range strings.Lines(out) {
		var r struct{ Kind, Value string }
		if err := json.Unmarshal([]byte(line), &r); err != nil {
			t.Fatalf("%v: %s", err, line)
		}
		kinds = append(kinds, r.Kind)
	}
	for _, k := range []string{"mounted", "command", "input", "call", "state", "render", "screen"} {
		if !slices.Contains(kinds, k) {
			t.Errorf("no %s in %v", k, kinds)
		}
	}
	if code != 0 {
		t.Errorf("exit code %d", code)
	}

	// Mistakes are explained.
	for command, want := range map[string]string{
		`click Nothing`: `"Nothing" is not on screen. There is: Email|Password|`, `press X`: "unknown command", `key Foo`: "there is no key", `click "Log in`: "is missing at the end",
		`wait Later 0.1`: "waited 0.1 seconds", `drag One`: "write it like this",
	} {
		if out, code := fast(t, dir, "", "drive", command); code != 1 || !strings.Contains(out, want) {
			t.Errorf("%s: exit code %d, want %q:\n%s", command, code, want, out)
		}
	}
	// Commands from the standard input, and no color.
	cmd := program(dir, tool, "drive", "-")
	cmd.Env = append(cmd.Env, delegated+"=1")
	cmd.Stdin = strings.NewReader("click Nothing\nfill Email x\nscreen\nquit\nclick Email\n")
	text, err := cmd.CombinedOutput()
	if err != nil || !strings.Contains(string(text), `input "Email" = "x" (focused)`) || strings.Contains(string(text), "\x1b") {
		t.Errorf("%v\n%s", err, text)
	}
}

// TestHomeOfDrive checks the folders of all systems, wherever it runs.
func TestHomeOfDrive(t *testing.T) {
	for goos, want := range map[string]string{"darwin": "Library/Application Support", "linux": "config", "windows": "config"} {
		dir := t.TempDir()
		env, err := makeHome(dir, goos)
		if err != nil {
			t.Fatal(err)
		}
		if i, err := os.Stat(filepath.Join(dir, filepath.FromSlash(want))); err != nil || !i.IsDir() {
			t.Errorf("%s: %v", goos, err)
		}
		if !slices.Contains(env, "HOME="+dir) {
			t.Errorf("%s: %q", goos, env)
		}
	}
}

func TestDriveKeepsOwnData(t *testing.T) {
	t.Parallel()
	dir := create(t, "Keeper", "-template", "blank")
	write(t, dir, "app.go", `package main

import (
	"os"
	"path/filepath"

	"github.com/mcisback/go-react-gui/ui"
)

func App(ctx ui.Context) ui.Node {
	folder, _ := os.UserConfigDir()
	return ui.Button("save", func() { os.WriteFile(filepath.Join(folder, "data"), nil, 0o600) })
}
`)
	home := t.TempDir()
	if out, code := fast(t, dir, "", "drive", "-home", home, "click save"); code != 0 {
		t.Fatal(out)
	}
	found := ""
	filepath.Walk(home, func(name string, i os.FileInfo, err error) error {
		if err == nil && i.Name() == "data" && !i.IsDir() {
			found = name
		}
		return nil
	})
	if found == "" {
		t.Error("the data is not in the given folder")
	}
	if out, code := fast(t, dir, "", "drive", "-home", home, "-own-data", "click save"); code != 2 {
		t.Error(out)
	}
}

// TestTraceFlag runs an application with a trace into a file.
func TestTraceFlag(t *testing.T) {
	t.Parallel()
	dir := create(t, "Traced", "-template", "blank")
	write(t, dir, "main.go", `package main

import (
	"log"

	"github.com/mcisback/go-react-gui/backend/headless"
	"github.com/mcisback/go-react-gui/ui"
	_ "traced/styles"
)

func main() {
	b := headless.New(func(w *headless.Window) { w.Click("Go") })
	if err := ui.Run(ui.WindowOptions{Backend: b}, func(ctx ui.Context) ui.Node {
		n := ui.UseState(ctx, "n", 0)
		return ui.Column(ui.StackProps{}, ui.Button("Go", func() { n.Set(1) }))
	}); err != nil {
		log.Fatal(err)
	}
}
`)
	os.Remove(filepath.Join(dir, "app.go"))
	os.Remove(filepath.Join(dir, "app_test.go"))
	if out, code := fast(t, dir, "", "run", "-trace"); code != 0 || !strings.Contains(out, "click button \"Go\"") || !strings.Contains(out, "0 → 1") {
		t.Errorf("exit code %d\n%s", code, out)
	}
	if out, code := fast(t, dir, "", "run", "-trace=log.jsonl"); code != 0 || strings.Contains(out, "click") {
		t.Errorf("exit code %d\n%s", code, out)
	}
	data, err := os.ReadFile(filepath.Join(dir, "log.jsonl"))
	if err != nil || !strings.Contains(string(data), `"kind":"state"`) {
		t.Errorf("%v %s", err, data)
	}
	if runtime.GOOS != "windows" {
		cmd := exec.Command("sh", "-c", "GOREACTGUI_TRACE=/missing/file go run .")
		cmd.Dir = dir
		cmd.Env = program(dir, "go").Env
		if out, err := cmd.CombinedOutput(); err == nil || !strings.Contains(string(out), "GOREACTGUI_TRACE") {
			t.Errorf("%v %s", err, out)
		}
	}
}
