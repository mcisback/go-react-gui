package greg

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// The inspector is there with -inspector, and in no way at all in everything else.
func TestInspector(t *testing.T) {
	t.Parallel()
	dir := create(t, "looked", "-template", "blank")
	write(t, dir, "main.go", `package main

import (
	"fmt"

	"github.com/mcisback/go-react-gui/backend/headless"
	"github.com/mcisback/go-react-gui/ui"
)

func main() {
	ui.Run(ui.WindowOptions{Backend: headless.New(func(w *headless.Window) {
		w.Frame()
		fmt.Print("other windows:")
		for _, o := range w.Windows {
			fmt.Print(" ", o.Title)
		}
		fmt.Println(".")
	})}, func(ui.Context) ui.Node { return ui.Text("Hello") })
}
`)
	for _, args := range []string{"run -inspector", "run --inspector", "dev -inspector", "dev --inspector -- -x"} {
		if out := greg(t, 0, dir, strings.Fields(args)...); !strings.Contains(out, "other windows: Inspector.") {
			t.Errorf("greg %s:\n%s", args, out)
		}
	}
	for _, args := range []string{"run", "dev", "run -inspector=false"} {
		if out := greg(t, 0, dir, strings.Fields(args)...); !strings.Contains(out, "other windows:.") {
			t.Errorf("greg %s:\n%s", args, out)
		}
	}
	if files, _ := filepath.Glob(filepath.Join(dir, "*inspector*")); len(files) > 0 {
		t.Errorf("the project was changed: %v", files)
	}

	// Nobody can put it into a release, not even on purpose.
	for _, args := range []string{"build -tags goreactgui_inspector", "build -tags x,goreactgui_inspector", "package -tags goreactgui_inspector", "run -tags goreactgui_inspector"} {
		if out := greg(t, 1, dir, strings.Fields(args)...); !strings.Contains(out, "only for development") {
			t.Errorf("greg %s:\n%s", args, out)
		}
	}
	for name, env := range map[string]string{"plain": "X=1", "flags": "GOFLAGS=-tags=goreactgui_inspector", "variable": "GOREACTGUI_INSPECTOR=" + filepath.Join(dir, "state.json")} {
		file := filepath.Join(dir, name+".exe")
		build := program(dir, tool, "build", "-o", file)
		build.Env = append(build.Env, env)
		if out, err := build.CombinedOutput(); err != nil {
			t.Fatalf("%v\n%s", err, out)
		}
		data, err := os.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}
		for _, trace := range []string{"react-gui/inspector", "inspectorlook", "InspectorApplication", "PaintHighlight", "InspectAt", "Point at something", "engine.(*Inspection)", "EditRule", "propEdits", "EditedDecl", "Copy as CSS"} {
			if bytes.Contains(data, []byte(trace)) {
				t.Errorf("%s: the application contains %q", name, trace)
			}
		}
		start := program(dir, file)
		start.Env = append(start.Env, "GOREACTGUI_INSPECTOR="+filepath.Join(dir, "state.json"))
		if out, err := start.CombinedOutput(); err != nil || !strings.Contains(string(out), "other windows:.") {
			t.Errorf("%s: %v\n%s", name, err, out)
		}
	}

	// An import that was forgotten in the code does not compile without the tag.
	write(t, dir, "look.go", "package main\n\nimport _ \"github.com/mcisback/go-react-gui/inspector\"\n")
	if out := greg(t, 1, dir, "build"); !strings.Contains(out, "build constraints exclude all Go files") {
		t.Errorf("build with the import:\n%s", out)
	}
	// With the tag, that is the way without greg.
	write(t, dir, "look.go", "//go:build goreactgui_inspector\n\npackage main\n\nimport _ \"github.com/mcisback/go-react-gui/inspector\"\n")
	if out, err := program(dir, "go", "run", "-tags", "goreactgui_inspector", ".").CombinedOutput(); err != nil || !strings.Contains(string(out), "other windows: Inspector.") {
		t.Errorf("go run: %v\n%s", err, out)
	}
	// Even a program that was built like that does not show it to anybody else.
	file := filepath.Join(dir, "given.exe")
	if out, err := program(dir, "go", "build", "-tags", "goreactgui_inspector", "-o", file, ".").CombinedOutput(); err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	if out, err := program(dir, file).CombinedOutput(); err != nil || !strings.Contains(string(out), "other windows:.") {
		t.Errorf("a program that was built by hand: %v\n%s", err, out)
	}
	healthy(t, dir)
}
