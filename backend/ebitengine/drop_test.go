package ebitengine

import (
	"io/fs"
	"path"
	"slices"
	"testing"
	"testing/fstest"
)

// droppedFS imitates the file system of Ebitengine. In fstest.MapFS, Sys returns the field of the same
// name, which is nil for folders that are only on the way to a file.
type droppedFS struct{ fstest.MapFS }

type droppedEntry struct {
	fs.DirEntry
	path string
}

func (e droppedEntry) AbsPath() string { return e.path }

func (d droppedFS) ReadDir(name string) (out []fs.DirEntry, err error) {
	list, err := d.MapFS.ReadDir(name)
	for _, e := range list {
		out = append(out, droppedEntry{e, path.Join("/home", name, e.Name())})
	}
	return out, err
}

func TestDroppedFiles(t *testing.T) {
	real := &fstest.MapFile{Mode: fs.ModeDir | 0o755, Sys: 1}
	for _, c := range []struct {
		files fstest.MapFS
		want  []string
	}{
		{fstest.MapFS{"a.txt": {Sys: 1}, "ü b.txt": {Sys: 1}}, []string{"/home/a.txt", "/home/ü b.txt"}},
		{fstest.MapFS{"folder": real, "folder/x": {Sys: 1}, "z": {Sys: 1}}, []string{"/home/folder", "/home/z"}},
		{fstest.MapFS{"one/a": {Sys: 1}, "two/three/b": {Sys: 1}, "two/four": real, "two/four/c": {Sys: 1}}, []string{"/home/one/a", "/home/two/four", "/home/two/three/b"}},
	} {
		if got := droppedFiles(droppedFS{c.files}); !slices.Equal(got, c.want) {
			t.Errorf("%q, want %q", got, c.want)
		}
	}
	if droppedFiles(nil) != nil {
		t.Error("files without a drop")
	}
}
