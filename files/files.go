// Package files contains components for looking at folders: an Explorer with a list that can be
// sorted and searched, a FolderTree, and a Preview of a file.
//
// They read folders on other goroutines, so slow disks and networks do not block the window. They
// never change anything: deleting, moving and renaming are up to the application, which offers
// them in Menu.
package files

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"time"

	"github.com/mcisback/go-react-gui/icons"
	"github.com/mcisback/go-react-gui/internal/trace"
	"github.com/mcisback/go-react-gui/ui"
	"github.com/mcisback/go-react-gui/widgets"
)

// Entry is a file or folder.
type Entry struct {
	Path     string
	Name     string
	Folder   bool
	Link     bool // a symbolic link
	Size     int64
	Modified time.Time
}

// Hidden reports whether the name begins with a dot. Other marks for hidden files are not
// considered.
func (e Entry) Hidden() bool { return strings.HasPrefix(e.Name, ".") }

// Reader returns what is in a folder. It is called on other goroutines.
type Reader func(folder string) ([]Entry, error)

// ReadFolder reads a folder of the disk. Entries that cannot be examined, for example because
// they have just been deleted, are left out.
func ReadFolder(folder string) ([]Entry, error) {
	list, err := os.ReadDir(folder)
	if err != nil {
		return nil, err
	}
	out := make([]Entry, 0, len(list))
	for _, d := range list {
		e := Entry{Path: filepath.Join(folder, d.Name()), Name: d.Name(), Folder: d.IsDir()}
		info, err := d.Info()
		if err != nil {
			continue
		}
		if e.Link = info.Mode()&fs.ModeSymlink != 0; e.Link {
			// Broken links are shown like files.
			if target, err := os.Stat(e.Path); err == nil {
				info, e.Folder = target, target.IsDir()
			}
		}
		e.Size, e.Modified = info.Size(), info.ModTime()
		out = append(out, e)
	}
	return out, nil
}

// FormatSize writes a number of bytes, such as "1.5 MB".
func FormatSize(n int64) string {
	if n < 1000 {
		return fmt.Sprint(n, " B")
	}
	v := float64(n)
	for _, unit := range []string{"kB", "MB", "GB", "TB", "PB"} {
		if v /= 1000; v < 999.5 || unit == "PB" {
			if v < 9.95 {
				return fmt.Sprintf("%.1f %s", v, unit)
			}
			return fmt.Sprintf("%.0f %s", v, unit)
		}
	}
	return ""
}

// IconFor returns the icon of an entry.
func IconFor(e Entry) *icons.Icon {
	if e.Folder {
		return icons.Folder
	}
	switch strings.ToLower(filepath.Ext(e.Name)) {
	case ".png", ".jpg", ".jpeg", ".gif", ".svg", ".webp", ".bmp":
		return icons.Image
	case ".txt", ".md", ".pdf", ".doc", ".docx", ".odt", ".rtf", ".csv":
		return icons.FileText
	case ".go", ".js", ".ts", ".py", ".rs", ".c", ".h", ".cpp", ".java", ".html", ".css", ".scss", ".json", ".xml", ".yaml", ".yml", ".toml":
		return icons.Code
	case ".zip", ".gz", ".tar", ".xz", ".7z", ".rar":
		return icons.Archive
	case ".sh", ".bat", ".ps1", ".exe":
		return icons.Terminal
	}
	return icons.File
}

func kindOf(e Entry) string {
	if e.Folder {
		return "Folder"
	}
	if x := strings.TrimPrefix(filepath.Ext(e.Name), "."); x != "" && !strings.HasPrefix(e.Name, "."+x) {
		return strings.ToUpper(x)
	}
	return "File"
}

// message explains an error about a "file" or "folder" without the technical details.
func message(err error, what string) string {
	switch {
	case errors.Is(err, fs.ErrPermission):
		return "You are not allowed to see this " + what + "."
	case errors.Is(err, fs.ErrNotExist):
		return "This " + what + " does not exist anymore."
	}
	return err.Error()
}

// reading is the content of a folder, or why there is none.
type reading struct {
	folder  string
	entries []Entry
	err     error
	done    bool
}

// useFolder reads a folder in the background. While it is being read again, the previous
// content remains.
func useFolder(ctx ui.Context, read Reader, folder string, version int) reading {
	state := ui.UseState(ctx, "reading", reading{})
	ui.UseEffect(ctx, "read", func() func() {
		wanted := make(chan struct{})
		state.Update(func(r reading) reading {
			if r.folder != folder {
				return reading{folder: folder}
			}
			return r
		})
		go func() {
			entries, err := read(folder)
			slices.SortFunc(entries, byName)
			select {
			case <-wanted: // not anymore
			default:
				state.Set(reading{folder, entries, err, true})
			}
		}()
		return func() { close(wanted) }
	}, ui.On(folder, version))
	r := state.Get()
	if r.folder != folder {
		return reading{folder: folder}
	}
	return r
}

// byName puts folders first, and does not distinguish between small and capital letters.
func byName(a, b Entry) int {
	if a.Folder != b.Folder {
		if a.Folder {
			return -1
		}
		return 1
	}
	if c := strings.Compare(strings.ToLower(a.Name), strings.ToLower(b.Name)); c != 0 {
		return c
	}
	return strings.Compare(a.Name, b.Name)
}

// ExplorerProps configures an Explorer.
type ExplorerProps struct {
	ID         string
	CSSClasses []string
	// Folder is the visible folder. Without it, the explorer begins with Default, or the
	// home folder of the user.
	Folder   ui.Binding[string]
	Default  string
	OnFolder func(string)
	// Root is a folder that the user cannot leave.
	Root string
	// Filter says which entries are shown, for example only pictures.
	Filter     func(Entry) bool
	ShowHidden bool

	Mode     widgets.SelectionMode // by default one entry
	OnSelect func([]Entry)
	OnOpen   func(Entry) // a file was opened with Enter or a double click
	// Menu returns the context menu for the selected entries. Actions that change files are
	// yours; call refresh afterwards.
	Menu func(selected []Entry, refresh func()) []widgets.MenuItem
	// Drag lets the user drag entries to other places. What arrives there is an []Entry.
	Drag bool
	// OnDrop is called when the user drops files on a folder of the list, or elsewhere for the visible
	// folder. They come from an Explorer with Drag, or from another application. Moving or copying
	// them is yours, depending on e.Copy; call refresh afterwards. Files that are already in the
	// folder, and folders on themselves, are not accepted.
	OnDrop func(d Dropped, refresh func())
	// Tools are shown next to the search field.
	Tools []ui.Node
	// Read replaces ReadFolder, for archives, servers and tests.
	Read  Reader
	Style ui.Style
}

// Dropped are files that the user dropped on a folder.
type Dropped struct {
	Paths  []string // of files and folders
	Folder string   // into which they should go
	// Copy tells to keep the originals. It is always set for files of other applications.
	Copy bool
}

// dropInto accepts files for a folder.
func dropInto(folder string, onDrop func(Dropped)) *ui.DropTarget {
	if onDrop == nil {
		return nil
	}
	return &ui.DropTarget{
		Accept: func(e *ui.DropEvent) bool {
			entries, ok := e.Data.([]Entry)
			for _, x := range entries {
				if filepath.Dir(x.Path) == folder || x.Folder && inside(folder, x.Path) {
					return false
				}
			}
			return ok || e.External
		},
		OnDrop: func(e *ui.DropEvent) {
			paths := e.Files
			if entries, ok := e.Data.([]Entry); ok {
				for _, x := range entries {
					paths = append(paths, x.Path)
				}
			}
			onDrop(Dropped{Paths: paths, Folder: folder, Copy: e.Copy})
		},
	}
}

// Explorer shows the content of a folder, with the way to it, buttons for going back and up, and
// a search in this folder. Backspace goes up, and F5 reads the folder again. Its name in
// stylesheets is "explorer"; its parts are bar and status. The list is a "datagrid".
func Explorer(p ExplorerProps) ui.Node { return ui.ComponentWithProps(explorer, p) }

func explorer(ctx ui.Context, p ExplorerProps) ui.Node {
	if p.Default == "" {
		if p.Default = p.Root; p.Default == "" {
			p.Default, _ = os.UserHomeDir()
		}
	}
	if p.Read == nil {
		p.Read = ReadFolder
	}
	if p.Mode == widgets.SelectNone {
		p.Mode = widgets.SelectOne
	}
	folder := ui.UseBinding(ctx, "folder", p.Folder, filepath.Clean(p.Default), p.OnFolder)
	back, forward := ui.UseState(ctx, "back", []string(nil)), ui.UseState(ctx, "forward", []string(nil))
	version, query := ui.UseState(ctx, "version", 0), ui.UseState(ctx, "query", "")
	selection := ui.UseState(ctx, "selection", widgets.Selection[string]{})
	now := folder.Get()
	r := useFolder(ctx, p.Read, now, version.Get())

	// Every folder has a list of its own. The focus goes along when the user changes to one.
	list, moved := ui.UseFocus(ctx, "list"), ui.UseRef(ctx, "moved", false)
	ui.UseEffect(ctx, "focus", func() func() {
		if moved.Current {
			moved.Current = false
			list.Focus()
		}
		return nil
	}, ui.On(now))
	show := func(to string) {
		moved.Current = true
		folder.Set(to)
		query.Set("")
		selection.Set(widgets.Selection[string]{})
	}
	visit := func(to string) {
		if to == now {
			return
		}
		back.Set(append(slices.Clone(back.Get()), now))
		forward.Set(nil)
		show(to)
	}
	step := func(from, to ui.State[[]string]) func() {
		return func() {
			steps := from.Get()
			if len(steps) == 0 {
				return
			}
			to.Set(append(slices.Clone(to.Get()), now))
			from.Set(steps[:len(steps)-1])
			show(steps[len(steps)-1])
		}
	}
	parent := filepath.Dir(now)
	top := parent == now || p.Root != "" && !inside(parent, p.Root)
	up := func() {
		if !top {
			visit(parent)
		}
	}
	refresh := func() { version.Set(version.Get() + 1) }

	// The list is made again only if something changed, so that the grid keeps its order.
	words := strings.ToLower(strings.TrimSpace(query.Get()))
	var first *Entry
	if len(r.entries) > 0 {
		first = &r.entries[0]
	}
	entries := ui.UseMemo(ctx, "entries", func() (out []Entry) {
		for _, e := range r.entries {
			if (p.ShowHidden || !e.Hidden()) && (p.Filter == nil || e.Folder || p.Filter(e)) && strings.Contains(strings.ToLower(e.Name), words) {
				out = append(out, e)
			}
		}
		return out
	}, ui.On(first, len(r.entries), words, p.ShowHidden))
	chosen := func(s widgets.Selection[string]) (out []Entry) {
		for _, e := range entries {
			if s.Has(e.Path) {
				out = append(out, e)
			}
		}
		return out
	}

	button := func(i *icons.Icon, label string, off bool, fn func()) ui.Node {
		return widgets.IconButton(widgets.IconButtonProps{Icon: i, Label: label, Variant: ui.Ghost, Disabled: off, OnClick: fn})
	}
	bar := ui.BoxWithProps(ui.BoxProps{Part: "bar"},
		button(icons.ArrowLeft, "Back", len(back.Get()) == 0, step(back, forward)),
		button(icons.ArrowRight, "Forward", len(forward.Get()) == 0, step(forward, back)),
		button(icons.ArrowUp, "Up", top, up),
		button(icons.Refresh, "Read again", false, refresh),
		ui.ColumnWithProps(ui.StackProps{Style: ui.Style{Grow: 1, Shrink: 1, Basis: ui.Px(0)}}, PathBreadcrumb(now, p.Root, visit)),
		ui.TextField(ui.TextFieldProps{Value: query.Get(), OnChange: query.Set, Placeholder: "Search here", Style: ui.Style{Width: ui.Px(150)}}),
		ui.Fragment(p.Tools...))

	// Folders stay in front, whatever the list is sorted by.
	folders := func(compare func(a, b Entry) int) func(a, b Entry) int {
		return func(a, b Entry) int {
			if a.Folder != b.Folder {
				return byName(a, b)
			}
			return compare(a, b)
		}
	}
	var dropped func(Dropped)
	if p.OnDrop != nil {
		dropped = func(d Dropped) { trace.Called("OnDrop", p.OnDrop)(d, refresh) }
	}
	grid := widgets.DataGridProps[Entry, string]{
		Drag: p.Drag, RowDrop: func(e Entry) *ui.DropTarget {
			if !e.Folder {
				return nil
			}
			return dropInto(e.Path, dropped)
		},
		Rows: entries, Handle: list, Key: func(e Entry) string { return e.Path }, Mode: p.Mode, RowHeight: 30, Loading: !r.done,
		Selection: ui.Bind(selection.Get(), func(s widgets.Selection[string]) {
			selection.Set(s)
			if p.OnSelect != nil {
				trace.Called("OnSelect", p.OnSelect)(chosen(s))
			}
		}),
		OnOpen: func(e Entry) {
			if e.Folder {
				visit(e.Path)
			} else if p.OnOpen != nil {
				trace.Called("OnOpen", p.OnOpen)(e)
			}
		},
		Columns: []widgets.Column[Entry]{
			{Title: "Name", Width: 300, Value: func(e Entry) string { return e.Name }, Compare: byName, Cell: func(e Entry) ui.Node {
				return ui.RowWithProps(ui.StackProps{Gap: 8, Align: ui.AlignCenter, Style: ui.Style{Grow: 1, Shrink: 1, Basis: ui.Px(0)}},
					ui.Icon(ui.IconProps{Icon: IconFor(e), CSSClasses: []string{map[bool]string{true: "folder", false: "file"}[e.Folder]}}), ui.TextWithProps(ui.TextProps{MaxLines: 1}, e.Name))
			}},
			{Title: "Size", Width: 90, Align: ui.AlignEnd, Value: func(e Entry) string {
				if e.Folder {
					return ""
				}
				return FormatSize(e.Size)
			}, Compare: folders(widgets.By(func(e Entry) int64 {
				if e.Folder {
					return 0 // the size that some systems report says nothing about the content
				}
				return e.Size
			}))},
			{Title: "Kind", Width: 90, Value: kindOf, Compare: folders(widgets.By(kindOf))},
			{Title: "Modified", Width: 150, Value: func(e Entry) string { return e.Modified.Format("2006-01-02 15:04") }, Compare: folders(func(a, b Entry) int { return a.Modified.Compare(b.Modified) })},
		},
	}
	if p.Menu != nil {
		grid.Menu = func(e Entry) []widgets.MenuItem {
			if s := selection.Get(); s.Has(e.Path) {
				return p.Menu(chosen(s), refresh)
			}
			return p.Menu([]Entry{e}, refresh)
		}
	}
	empty := widgets.EmptyStateProps{Icon: icons.FolderOpen, Title: "This folder is empty"}
	if words != "" {
		empty = widgets.EmptyStateProps{Icon: icons.Search, Title: "Nothing found", Text: "The search looks only into this folder."}
	}
	grid.Empty = widgets.EmptyState(empty)
	if r.err != nil {
		grid.Rows = nil
		grid.Empty = widgets.EmptyState(widgets.EmptyStateProps{Icon: icons.AlertTriangle, Title: "The folder cannot be shown", Text: message(r.err, "folder"),
			Action: ui.ButtonWithProps(ui.ButtonProps{Variant: ui.Outlined, Text: "Try again", OnClick: refresh})})
	}
	status := fmt.Sprint(len(grid.Rows), " items")
	if len(grid.Rows) == 1 {
		status = "1 item"
	}
	if s := chosen(selection.Get()); len(s) > 0 {
		size := int64(0)
		for _, e := range s {
			if !e.Folder {
				size += e.Size
			}
		}
		status = fmt.Sprintf("%d of %s selected, %s", len(s), status, FormatSize(size))
	}
	if !r.done {
		status = "Reading\u2026"
	}
	return ui.BoxWithProps(ui.BoxProps{Name: "explorer", ID: p.ID, CSSClasses: p.CSSClasses, Composite: true, Style: p.Style, Drop: dropInto(now, dropped), OnKeyDown: func(e *ui.KeyEvent) {
		switch {
		case e.Key == ui.KeyBackspace && e.Mods == 0, e.Key == ui.KeyArrowUp && e.Mods.Has(ui.ModAlt):
			up()
		case e.Key == ui.KeyArrowLeft && e.Mods.Has(ui.ModAlt):
			step(back, forward)()
		case e.Key == ui.KeyArrowRight && e.Mods.Has(ui.ModAlt):
			step(forward, back)()
		case e.Key == ui.KeyF5:
			refresh()
		default:
			return
		}
		e.StopPropagation()
	}}, bar, ui.Keyed(now, widgets.DataGrid(grid)), ui.TextWithProps(ui.TextProps{Part: "status"}, status))
}

// inside reports whether a path is a folder or below it.
func inside(path, folder string) bool {
	rel, err := filepath.Rel(folder, path)
	return err == nil && rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator))
}

// PathBreadcrumb shows a path as steps that can be clicked. Those above root, if it is not empty,
// are left out.
func PathBreadcrumb(path, root string, visit func(folder string)) ui.Node {
	var crumbs []widgets.Crumb
	for at := path; ; {
		label := filepath.Base(at)
		parent := filepath.Dir(at)
		last := parent == at || root != "" && at == filepath.Clean(root)
		if parent == at {
			label = at // "/" or "C:\"
		}
		here := at
		crumbs = append(crumbs, widgets.Crumb{Label: label, OnClick: func() { visit(here) }})
		if last || root != "" && !inside(parent, root) {
			break
		}
		at = parent
	}
	slices.Reverse(crumbs)
	return widgets.Breadcrumb(4, crumbs...)
}

// FolderTreeProps configures a FolderTree.
type FolderTreeProps struct {
	ID         string
	CSSClasses []string
	// Roots are the folders at the top; by default those of Roots.
	Roots      []string
	Value      ui.Binding[string] // the selected folder
	Default    string
	OnChange   func(string)
	ShowHidden bool
	// OnDrop is called when the user drops files on a folder; see ExplorerProps.
	OnDrop func(d Dropped, refresh func())
	Read   Reader
	Style  ui.Style
}

// Roots returns the home folder and the roots of the file system.
func Roots() (out []string) {
	if home, err := os.UserHomeDir(); err == nil {
		out = append(out, home)
	}
	if runtime.GOOS != "windows" {
		return append(out, "/")
	}
	for d := 'A'; d <= 'Z'; d++ {
		if root := string(d) + `:\`; exists(root) {
			out = append(out, root)
		}
	}
	return out
}

func exists(path string) bool { _, err := os.Stat(path); return err == nil }

// FolderTree shows folders as a tree. Each is read when it is opened, in the background. In
// stylesheets it is a "tree".
func FolderTree(p FolderTreeProps) ui.Node { return ui.ComponentWithProps(folderTree, p) }

type branch struct {
	folders []string
	err     error
	done    bool
}

func folderTree(ctx ui.Context, p FolderTreeProps) ui.Node {
	if p.Read == nil {
		p.Read = ReadFolder
	}
	roots := ui.UseMemo(ctx, "roots", func() []string {
		if p.Roots != nil {
			return p.Roots
		}
		return Roots()
	}, ui.On(strings.Join(p.Roots, "\x00")))
	v := ui.UseBinding(ctx, "value", p.Value, p.Default, p.OnChange)
	known := ui.UseState(ctx, "known", map[string]branch{})
	open := ui.UseState(ctx, "open", widgets.Selection[string]{})
	load := func(folder string) {
		go func() {
			entries, err := p.Read(folder)
			slices.SortFunc(entries, byName)
			b := branch{err: err, done: true}
			for _, e := range entries {
				if e.Folder && (p.ShowHidden || !e.Hidden()) {
					b.folders = append(b.folders, e.Path)
				}
			}
			known.Update(func(old map[string]branch) map[string]branch {
				next := make(map[string]branch, len(old)+1)
				for k, o := range old {
					next[k] = o
				}
				next[folder] = b
				return next
			})
		}()
	}
	var accept func(*ui.DropEvent, widgets.TreePlace[string]) bool
	var drop func(*ui.DropEvent, widgets.TreePlace[string])
	if p.OnDrop != nil {
		into := func(folder string) *ui.DropTarget {
			return dropInto(folder, func(d Dropped) {
				trace.Called("OnDrop", p.OnDrop)(d, func() { // they may have been moved from any of them
					load(folder)
					for f := range known.Get() {
						if f != folder {
							load(f)
						}
					}
				})
			})
		}
		accept = func(e *ui.DropEvent, to widgets.TreePlace[string]) bool { return to.Into && into(to.Parent).Accept(e) }
		drop = func(e *ui.DropEvent, to widgets.TreePlace[string]) { into(to.Parent).OnDrop(e) }
	}
	return widgets.Tree(widgets.TreeProps[string]{
		ID: p.ID, CSSClasses: p.CSSClasses, Style: p.Style, Roots: roots, Open: open.Bind(), Mode: widgets.SelectOne,
		Children: func(f string) []string { return known.Get()[f].folders },
		// Until a folder was read, it may contain something.
		Branch: func(f string) bool { b := known.Get()[f]; return !b.done || len(b.folders) > 0 },
		OnToggle: func(f string, on bool) {
			if on {
				load(f) // again, because it may have changed
			}
		},
		Accept: accept, OnDrop: drop,
		Row: func(f string, open bool) ui.Node {
			i, note := icons.Folder, ui.Node(nil)
			b := known.Get()[f]
			switch {
			case b.err != nil:
				i, note = icons.Lock, ui.TextWithProps(ui.TextProps{CSSClasses: []string{"small", "muted"}}, "no access")
			case open && !b.done:
				note = widgets.Spinner(12)
			case open:
				i = icons.FolderOpen
			}
			name := filepath.Base(f)
			if name == string(filepath.Separator) || name == "." || filepath.Dir(f) == f {
				name = f
			}
			return ui.Fragment(ui.Icon(ui.IconProps{Icon: i, CSSClasses: []string{"folder"}}), ui.TextWithProps(ui.TextProps{MaxLines: 1}, name), note)
		},
		Selection: ui.Bind(widgets.NewSelection(v.Get()), func(s widgets.Selection[string]) {
			if k := s.Keys(); len(k) == 1 && k[0] != v.Get() {
				v.Set(k[0])
			}
		}),
	})
}
