# Files and folders

```go
import "github.com/mcisback/go-react-gui/files"
```

- [Explorer](#explorer) · [FolderTree](#foldertree) · [PathBreadcrumb](#pathbreadcrumb) · [Preview](#preview) · [FileDrop](#filedrop)
- [Something else than the disk](#something-else-than-the-disk)

To let the user choose a file once, the dialog of the system is better: see [Native dialogs](../windows.md#native-dialogs).

These components read folders in the background. They **never change files**. Renaming, moving and deleting are up to you.

<!-- given: var demo files.Reader = func(folder string) ([]files.Entry, error) { day := time.Date(2027, 1, 14, 9, 30, 0, 0, time.Local); if folder == "/projects/docs" { return []files.Entry{{Path: folder + "/guide.md", Name: "guide.md", Size: 1200, Modified: day}}, nil }; if folder != "/projects" { return nil, nil }; return []files.Entry{{Path: "/projects/docs", Name: "docs", Folder: true, Modified: day}, {Path: "/projects/src", Name: "src", Folder: true, Modified: day}, {Path: "/projects/icon.png", Name: "icon.png", Size: 70653, Modified: day}, {Path: "/projects/main.go", Name: "main.go", Size: 4210, Modified: day}, {Path: "/projects/README.md", Name: "README.md", Size: 1833, Modified: day}}, nil } -->

In the pictures, `Read: demo` provides an invented folder. Without `Read`, you see the disk.

## Explorer

A folder as a table, with sorting, search, history, and keys as in the program of the system.

<!-- show: explorer 720x310 -->
<img src="../images/widgets/explorer.png" width="720" alt="A folder with two folders and three files">

```go
folder := ui.UseState(ctx, "folder", "/projects")
return files.Explorer(files.ExplorerProps{
	Folder: folder.Bind(),
	Root:   "/projects",
	Read:   demo,
	OnOpen: func(e files.Entry) { log.Print("open ", e.Path) },
	Menu: func(selected []files.Entry, refresh func()) []widgets.MenuItem {
		return widgets.Items(widgets.Command{
			Label: "Delete",
			Icon:  icons.Trash,
			Run: func() {
				for _, e := range selected {
					os.Remove(e.Path)
				}
				refresh() // read the folder again
			},
		})
	},
})
```

| Property | |
| --- | --- |
| `Folder`, or `Default` | the visible folder; without both, the home folder |
| `Root` | the user cannot leave this folder. This is no protection: links can lead out of it |
| `Filter` | which entries are shown, for example only pictures |
| `ShowHidden` | also names that begin with a dot |
| `Mode`, `OnSelect` | how many entries can be selected; which ones are |
| `OnOpen` | a file was opened with Enter or a double click. Folders open by themselves |
| `Menu` | the context menu |
| `Tools` | elements next to the search field |
| `Drag` | entries can be dragged to other places. What arrives there is an `[]files.Entry` |
| `OnDrop` | files were dropped on a folder, or into the visible one; see below |

Changes on the disk are noticed when the folder is read again: with F5, or `refresh`. All options: [`Explorer`](../reference/files.md#explorer).

**Moving and copying with the mouse.** `Drag` and `OnDrop` let the user drag files into folders, also from the Finder, the Explorer or the desktop. The explorer only tells you what the user wants. You do it:

```go
return files.Explorer(files.ExplorerProps{
	Drag: true,
	OnDrop: func(d files.Dropped, refresh func()) {
		for _, path := range d.Paths {
			to := filepath.Join(d.Folder, filepath.Base(path))
			if _, err := os.Stat(to); err == nil {
				log.Print(to, " exists already") // better: ask the user
				continue
			}
			if d.Copy { // the user held Ctrl or Option, or the files come from another application
				log.Print("copy ", path, " to ", to)
			} else if err := os.Rename(path, to); err != nil {
				log.Print(err)
			}
		}
		refresh()
	},
})
```

For many or large files, do that on a [goroutine](../components.md#goroutines). A `FolderTree` has the same `OnDrop`, so files go from the list into the tree.

## FolderTree

Only folders, for the side.

<!-- show: foldertree 280x160 click=36,38 -->
<img src="../images/widgets/foldertree.png" width="280" alt="A folder with two folders inside">

```go
folder := ui.UseState(ctx, "folder", "/projects")
return files.FolderTree(files.FolderTreeProps{
	Roots: []string{"/projects"},
	Value: folder.Bind(),
	Read:  demo,
	Style: ui.Style{Height: ui.Px(120)},
})
```

Connected with an `Explorer` through the same state, both always show the same folder. The
[tutorial about a file manager](../tutorials/11-file-manager.md) does that.

## PathBreadcrumb

The way to a folder. The second argument is where it begins.

<!-- show: pathbreadcrumb 420x60 -->
<img src="../images/widgets/pathbreadcrumb.png" width="420" alt="The parts of a path">

```go
return files.PathBreadcrumb(
	"/projects/src/ui",
	"/projects",
	func(folder string) { log.Print("go to ", folder) },
)
```

## Preview

The content of a text file or a picture (PNG, JPEG, GIF), or information about other files.

<!-- show: preview 460x300 -->
<img src="../images/widgets/preview.png" width="460" alt="The beginning of a text file">

```go
return files.Preview(files.Entry{
	Path:     "go.mod",
	Name:     "go.mod",
	Size:     852,
	Modified: time.Date(2027, 1, 14, 9, 30, 0, 0, time.Local),
})
```

## FileDrop

An area for files from the Finder, the Explorer or another file manager. A click opens a dialog instead. It is in package `widgets`:

<!-- show: filedrop 360x150 -->
<img src="../images/widgets/filedrop.png" width="360" alt="An area with the text: Drop pictures here">

```go
return widgets.FileDrop(widgets.FileDropProps{
	Text:       "Drop pictures here, or click",
	Extensions: []string{"png", "jpg", "jpeg"},
	Multiple:   true,
	OnFiles: func(paths []string) {
		for _, p := range paths {
			log.Print("add ", p)
		}
	},
})
```

| Property | |
| --- | --- |
| `Text`, `Hint`, `Icon` | what the area shows. Without `Hint`, it names the `Extensions` |
| `Extensions` | what is accepted. For everything else, the area says why not. Without it, folders are accepted, too |
| `Multiple` | more than one file at a time |

To accept files in the whole window, or on an element of your own, use [`ui.DropFiles`](../drag-and-drop.md#files-from-other-applications). All options: [`FileDrop`](../reference/widgets.md#filedrop).

## Something else than the disk

`Read` is a function that returns the entries of a folder. So the components can show an archive, a server, or invented folders in a test. It runs
on another goroutine and may take its time.

```go
func readArchive(folder string) ([]files.Entry, error) {
	return []files.Entry{{Path: folder + "/a.txt", Name: "a.txt", Size: 12}}, nil
}
```

There are also `files.ReadFolder` for the disk, `files.FormatSize(1240000)` for `1.2 MB`, `files.IconFor` for the icon of an entry, and `files.Roots` for the home
folder and the disks.
