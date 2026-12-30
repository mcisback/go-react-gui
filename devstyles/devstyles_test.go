package devstyles

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/mcisback/go-react-gui/internal/stylecompiler"
	"github.com/mcisback/go-react-gui/style"
)

func TestWatch(t *testing.T) {
	file := filepath.Join(t.TempDir(), "theme.scss")
	write := func(s string, age time.Duration) {
		t.Helper()
		if err := os.WriteFile(file, []byte(s), 0o644); err != nil {
			t.Fatal(err)
		}
		at := time.Now().Add(-age)
		os.Chtimes(file, at, at)
	}
	write(":root { --radius: 1px }", time.Hour)
	sheet, err := stylecompiler.CompileFile(file, stylecompiler.Options{})
	if err != nil {
		t.Fatal(err)
	}
	theme := style.NewTheme("test", sheet)
	changed := make(chan struct{}, 10)
	theme.Subscribe(func() { changed <- struct{}{} })
	problems := make(chan error, 10)
	defer Watch(theme, map[string]*style.Sheet{file: sheet}, func(err error) { problems <- err })()

	wait := func(name string, c <-chan struct{}) {
		t.Helper()
		select {
		case <-c:
		case <-time.After(5 * time.Second):
			t.Fatalf("no reaction to %s", name)
		}
	}
	write(":root { --radius: 2px }", time.Minute)
	wait("a change", changed)
	if _, r, _ := theme.Token("radius"); r != 2 {
		t.Errorf("radius %v", r)
	}
	write(":root { --radius: ", 30*time.Second)
	select {
	case <-problems:
	case <-time.After(5 * time.Second):
		t.Fatal("the mistake was not reported")
	}
	if _, r, _ := theme.Token("radius"); r != 2 {
		t.Errorf("the last working version is not in use: %v", r)
	}
	write(":root { --radius: 3px }", time.Second)
	wait("the correction", changed)
}
