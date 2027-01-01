package ui

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/mcisback/go-react-gui/backend/headless"
)

func TestErrorReports(t *testing.T) {
	folder := filepath.Join(t.TempDir(), "new", "reports")
	r, err := OpenErrorReports(folder)
	if err != nil {
		t.Fatal(err)
	}
	all := func(want int) []ErrorReport {
		t.Helper()
		list, err := r.All()
		if err != nil || len(list) != want {
			t.Fatalf("%d reports, want %d; error %v", len(list), want, err)
		}
		return list
	}
	all(0)
	app := func(ctx Context) Node { return Button("Save", func() { panic("broken") }) }
	script := func(w *headless.Window) { w.Click("Save"); w.Click("Save") }
	if err := Run(WindowOptions{Backend: headless.New(script), OnError: r.Save}, app); err != nil {
		t.Fatal(err)
	}
	e := all(1)[0] // the same one only once
	if e.Crash || e.Time.IsZero() {
		t.Errorf("%+v", e)
	}
	for _, want := range []string{"broken", `button "Save"`, "reports_test.go", "go1."} {
		if !strings.Contains(e.Text, want) {
			t.Errorf("the report does not contain %q:\n%s", want, e.Text)
		}
	}
	r.Save(errors.New("another one"))
	r.Save(nil)
	all(2)
	other := filepath.Join(folder, "notes.txt")
	if err := os.WriteFile(other, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := r.Clear(); err != nil {
		t.Error(err)
	}
	all(0)
	r.Save(errors.New("another one"))
	all(1)
	r.Close()
	r.Close()
	if files, _ := os.ReadDir(folder); len(files) != 2 {
		t.Errorf("%d files are left, want the report and the one that is not ours", len(files))
	}
}

// A panic in a goroutine of the application ends it. The next start finds the report.
func TestErrorReportOfACrash(t *testing.T) {
	const variable = "GOREACTGUI_TEST_CRASH"
	if folder := os.Getenv(variable); folder != "" {
		if _, err := OpenErrorReports(folder); err != nil {
			t.Fatal(err)
		}
		go func() { panic("the end") }()
		select {}
	}
	folder := t.TempDir()
	c := exec.Command(os.Args[0], "-test.run=^TestErrorReportOfACrash$")
	c.Env = append(os.Environ(), variable+"="+folder)
	if out, err := c.CombinedOutput(); err == nil {
		t.Fatalf("it did not crash: %s", out)
	}
	r, err := OpenErrorReports(folder)
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	list, err := r.All()
	if err != nil || len(list) != 1 || !list[0].Crash || !strings.Contains(list[0].Text, "panic: the end") || !strings.Contains(list[0].Text, "reports_test.go") {
		t.Errorf("error %v, reports %+v", err, list)
	}
}

func TestErrorReportsWithoutAFolder(t *testing.T) {
	file := filepath.Join(t.TempDir(), "file")
	if err := os.WriteFile(file, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	if r, err := OpenErrorReports(filepath.Join(file, "reports")); err == nil || r != nil {
		t.Errorf("a file is no folder: %v, %v", r, err)
	}
}
