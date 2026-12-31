package files

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/mcisback/go-react-gui/backend"
	"github.com/mcisback/go-react-gui/ui"
	"github.com/mcisback/go-react-gui/widgets"
)

func TestDropInExplorer(t *testing.T) {
	dir := folder(t)
	var log []string
	move := func(d Dropped, refresh func()) {
		var names []string
		for _, p := range d.Paths {
			names = append(names, filepath.Base(p))
			if !d.Copy {
				if err := os.Rename(p, filepath.Join(d.Folder, filepath.Base(p))); err != nil {
					t.Error(err)
				}
			}
		}
		log = append(log, fmt.Sprintf("%s to %s %v", strings.Join(names, "+"), filepath.Base(d.Folder), d.Copy))
		refresh()
	}
	step := func(name string, want ...string) {
		t.Helper()
		if !slices.Equal(log, want) {
			t.Errorf("%s: %q, want %q", name, log, want)
		}
		log = nil
	}
	run(t, func(ctx ui.Context) ui.Node {
		return ui.RowWithProps(ui.StackProps{Grow: 1},
			ui.ColumnWithProps(ui.StackProps{Style: ui.Style{Width: ui.Px(200)}}, FolderTree(FolderTreeProps{Roots: []string{dir}, OnDrop: move})),
			ui.ColumnWithProps(ui.StackProps{Grow: 1}, Explorer(ExplorerProps{Default: dir, Mode: widgets.SelectMany, Drag: true, OnDrop: move})),
			ui.BoxWithProps(ui.BoxProps{Style: ui.Style{Width: ui.Px(60)}, Drop: ui.Drop(func(e []Entry, _ *ui.DropEvent) { log = append(log, "own "+e[0].Name) })}, ui.Text("own")))
	}, func(w window) {
		w.waits("b.txt")
		w.DragTo("b.txt", "sub")
		step("on a folder", "b.txt to sub false")
		for range 100 { // read in the background
			if w.Advance(time.Second); !strings.Contains(w.Text(), "b.txt") {
				break
			}
			time.Sleep(5 * time.Millisecond)
		}
		if s := names(w); s != "sub Zoo A.md" {
			t.Errorf("afterwards: %s", s)
		}
		w.DragTo("A.md", "Zoo")
		w.waits("2 items")
		step("on another one", "A.md to Zoo false")
		w.Drag(w.Find("sub").X, w.Find("sub").Y+5, w.Find("sub").X+80, w.Find("sub").Y+5)
		w.Drag(w.Find("sub").X, w.Find("sub").Y+5, w.Find("sub").X, 500)
		step("where it is")
		w.DragTo("Zoo", "sub")
		step("a folder", "Zoo to sub false")
		w.waits("1 item")
		w.DropFiles(500, 500, "/tmp/x", "/tmp/y")
		step("files, free space", fmt.Sprintf("x+y to %s true", filepath.Base(dir)))
		w.DropFiles(w.Find("sub").X, w.Find("sub").Y+5, "/tmp/x")
		step("files, on a folder", "x to sub true")
		w.DragTo("sub", "own")
		step("elsewhere", "own sub")

		// From the list into the tree, which opens while the user waits.
		root := w.Find(filepath.Base(dir))
		s := w.Find("sub")
		w.Move(s.X, s.Y+5)
		w.Button(true)
		w.Move(root.X, root.Y+root.H/2)
		w.Frame(backend.Event{Kind: backend.EventPointerMove, X: root.X + 1, Y: root.Y + root.H/2})
		w.Button(false)
		step("its own folder")
		w.DropFiles(root.X, root.Y+root.H/2, "/tmp/z")
		step("files, on the tree", fmt.Sprintf("z to %s true", filepath.Base(dir)))
	})
}
