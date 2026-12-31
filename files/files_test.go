package files

import (
	"image"
	"image/png"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/mcisback/go-react-gui/backend/headless"
	"github.com/mcisback/go-react-gui/ui"
	"github.com/mcisback/go-react-gui/widgets"
)

type window struct {
	*headless.Window
	t *testing.T
}

func run(t *testing.T, app func(ui.Context) ui.Node, script func(window)) {
	t.Helper()
	b := headless.New(func(w *headless.Window) { script(window{w, t}) })
	err := ui.Run(ui.WindowOptions{Backend: b, Width: 900, Height: 600, OnError: func(err error) { t.Errorf("unexpected: %v", err) }}, func(ctx ui.Context) ui.Node {
		return ui.ColumnWithProps(ui.StackProps{Grow: 1}, app(ctx))
	})
	if err != nil {
		t.Fatal(err)
	}
}

// waits shows frames until something is on screen, because folders are read in the background.
func (w window) waits(want string) {
	w.t.Helper()
	for range 400 {
		w.Advance(time.Second)
		if strings.Contains(w.Text(), want) {
			return
		}
		time.Sleep(5 * time.Millisecond)
	}
	w.t.Fatalf("%q does not appear: %q", want, w.Text())
}

func folder(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	for name, text := range map[string]string{"b.txt": "hello", "A.md": strings.Repeat("x", 2500), "sub/deep/c.go": "package c", "sub/d.txt": "", ".hidden": "", "Zoo/z.txt": ""} {
		p := filepath.Join(dir, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(text), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

func names(w window) string {
	var out []string
	for _, s := range strings.Split(w.Text(), "|") {
		if strings.Contains(s, ".") && !strings.Contains(s, " ") || s == "sub" || s == "Zoo" || s == "deep" {
			out = append(out, s)
		}
	}
	return strings.Join(out, " ")
}

func TestExplorer(t *testing.T) {
	dir := folder(t)
	var opened, menu string
	var again func()
	run(t, func(ctx ui.Context) ui.Node {
		return Explorer(ExplorerProps{Root: dir, OnOpen: func(e Entry) { opened = e.Name }, Menu: func(s []Entry, refresh func()) []widgets.MenuItem {
			again = refresh
			return widgets.Items(widgets.Command{Label: "Delete " + s[0].Name, Run: func() { menu = s[0].Name; os.Remove(s[0].Path); refresh() }})
		}})
	}, func(w window) {
		w.waits("4 items")
		if got := names(w); got != "sub Zoo A.md b.txt" {
			t.Errorf("order %q", got)
		}
		w.Click("Size")
		if got := names(w); got != "sub Zoo b.txt A.md" {
			t.Errorf("by size %q", got)
		}
		w.Press(ui.KeyBackspace, 0) // cannot leave the root
		w.Click("b.txt")
		w.waits("1 of 4 items selected, 5 B")
		w.Press(ui.KeyEnter, 0)
		if opened != "b.txt" {
			t.Errorf("opened %q", opened)
		}
		w.Click("sub")
		w.Press(ui.KeyEnter, 0)
		w.waits("2 items")
		w.Click("deep")
		w.Press(ui.KeyEnter, 0)
		w.waits("c.go")
		w.Press(ui.KeyArrowLeft, ui.ModAlt)
		w.waits("d.txt")
		w.Press(ui.KeyArrowRight, ui.ModAlt)
		w.waits("c.go")
		w.Click("sub") // in the breadcrumb
		w.waits("d.txt")
		w.Click("deep")
		w.Press(ui.KeyBackspace, 0)
		w.waits("4 items")

		w.Click("Search here")
		w.Type("txt")
		w.waits("1 item")
		w.Press(ui.KeyBackspace, 0) // belongs to the field
		w.Type("zzz")
		w.waits("Nothing found")
		for range 5 {
			w.Press(ui.KeyBackspace, 0)
		}
		w.waits("4 items")

		os.WriteFile(filepath.Join(dir, "new.txt"), nil, 0o600)
		w.Press(ui.KeyF5, 0)
		w.waits("new.txt")
		_, _ = menu, again
	})
}

func TestUnreadableFolderAndSlowReader(t *testing.T) {
	gate := make(chan struct{})
	var calls atomic.Int32
	read := func(folder string) ([]Entry, error) {
		calls.Add(1)
		if filepath.Base(folder) == "secret" {
			return nil, &fs.PathError{Op: "open", Path: folder, Err: fs.ErrPermission}
		}
		<-gate
		return []Entry{{Path: filepath.Join(folder, "secret"), Name: "secret", Folder: true}}, nil
	}
	root := filepath.Join(string(filepath.Separator), "data")
	run(t, func(ctx ui.Context) ui.Node { return Explorer(ExplorerProps{Default: root, Read: read}) }, func(w window) {
		w.Frame()
		if !strings.Contains(w.Text(), "Reading") {
			t.Errorf("not reading: %q", w.Text())
		}
		gate <- struct{}{}
		w.waits("1 item")
		w.Click("secret")
		w.Press(ui.KeyEnter, 0)
		w.waits("You are not allowed")
		n := calls.Load()
		w.Click("Try again")
		w.waits("You are not allowed")
		for range 100 {
			if calls.Load() > n {
				return
			}
			time.Sleep(5 * time.Millisecond)
		}
		t.Error("the folder was not read again")
	})
}

func TestFolderTree(t *testing.T) {
	dir := folder(t)
	chosen := ""
	run(t, func(ctx ui.Context) ui.Node {
		return FolderTree(FolderTreeProps{Roots: []string{dir}, OnChange: func(s string) { chosen = s }})
	}, func(w window) {
		w.Press(ui.KeyTab, 0)
		w.Press(ui.KeyArrowRight, 0)
		w.waits("sub|Zoo")
		w.Click("sub")
		if chosen != filepath.Join(dir, "sub") {
			t.Errorf("chosen %q", chosen)
		}
		w.Press(ui.KeyArrowRight, 0)
		w.waits("sub|deep|Zoo")
	})
}

func TestPreview(t *testing.T) {
	dir := t.TempDir()
	write := func(name string, b []byte) Entry {
		p := filepath.Join(dir, name)
		if err := os.WriteFile(p, b, 0o600); err != nil {
			t.Fatal(err)
		}
		return Entry{Path: p, Name: name, Size: int64(len(b))}
	}
	var pic strings.Builder
	if err := png.Encode(&pic, image.NewRGBA(image.Rect(0, 0, 40, 20))); err != nil {
		t.Fatal(err)
	}
	for _, e := range []struct {
		entry Entry
		want  string
	}{
		{write("a.txt", []byte("some text")), "some text"},
		{write("b.txt", []byte(strings.Repeat("\u00e4", 40_000))), "Only the beginning"},
		{write("c.bin", []byte{0, 1, 2, 255}), "4 B"},
		{write("d.png", []byte(pic.String())), "PNG"},
		{Entry{Path: filepath.Join(dir, "gone"), Name: "gone"}, "does not exist"},
		{Entry{}, "No file selected"},
	} {
		run(t, func(ctx ui.Context) ui.Node { return Preview(e.entry) }, func(w window) { w.waits(e.want) })
	}
	if c := readContent(Entry{Path: filepath.Join(dir, "d.png")}); c.picture == nil || c.picture.Img.Bounds().Dx() != 40 {
		t.Error("the picture was not decoded")
	}
}

func TestFormatSize(t *testing.T) {
	for n, want := range map[int64]string{0: "0 B", 999: "999 B", 1000: "1.0 kB", 9960: "10 kB", 999_999: "1.0 MB", 1_530_000: "1.5 MB", 25_000_000_000: "25 GB"} {
		if got := FormatSize(n); got != want {
			t.Errorf("%d is %q, want %q", n, got, want)
		}
	}
}

func TestFoldersAreNotSortedBySize(t *testing.T) {
	// macOS reports different sizes for folders, Linux usually the same.
	read := func(string) ([]Entry, error) {
		return []Entry{{Path: "/a", Name: "a", Folder: true, Size: 300}, {Path: "/b", Name: "b", Folder: true, Size: 100}, {Path: "/c.x", Name: "c.x", Size: 9}, {Path: "/d.x", Name: "d.x", Size: 5}}, nil
	}
	run(t, func(ctx ui.Context) ui.Node { return Explorer(ExplorerProps{Default: "/", Read: read}) }, func(w window) {
		w.waits("4 items")
		w.Click("Size")
		w.Frame()
		if y := []float64{w.Find("a").Y, w.Find("b").Y, w.Find("d.x").Y, w.Find("c.x").Y}; !slices.IsSorted(y) {
			t.Errorf("wrong order: %q", w.Text())
		}
	})
}

func TestPreviewOfMissingFile(t *testing.T) {
	missing := filepath.Join(t.TempDir(), "gone.txt")
	run(t, func(ctx ui.Context) ui.Node { return Preview(Entry{Path: missing, Name: "gone.txt"}) }, func(w window) {
		w.waits("This file does not exist anymore.")
	})
}
