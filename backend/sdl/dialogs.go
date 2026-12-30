package sdl

import (
	"runtime"
	"strings"
	"sync"
	"unsafe"

	"github.com/ebitengine/purego"

	"github.com/mcisback/go-react-gui/backend"
)

// ShowMessage implements backend.Dialogs. The box blocks all windows, so it is shown
// when they are up to date.
func (w *window) ShowMessage(m backend.MessageDialog, done func(int, error)) {
	w.loop.afterSettling(func() {
		if w.closing {
			done(-1, nil)
			return
		}
		labels := m.Buttons
		if len(labels) == 0 {
			labels = []string{"OK"}
		}
		buttons := make([]messageButton, len(labels))
		for i, label := range labels {
			buttons[i] = messageButton{id: int32(i), text: cString(label)}
			if i == 0 {
				buttons[i].flags |= messageButtonDefault
			}
			if i == len(labels)-1 {
				buttons[i].flags |= messageButtonEscape
			}
		}
		empty := new(byte)
		text := func(s string) *byte {
			if p := cString(s); p != nil {
				return p
			}
			return empty
		}
		box := messageBox{
			flags:  [...]uint32{messageInfo, messageWarning, messageError}[m.Kind],
			window: w.ptr, title: text(m.Title), message: text(m.Text),
			count: int32(len(buttons)), buttons: &buttons[0],
		}
		chosen := int32(-1)
		ok := api.ShowMessageBox(&box, &chosen)
		runtime.KeepAlive(buttons)
		if !ok {
			done(-1, sdlError("show message"))
			return
		}
		done(int(chosen), nil)
	})
}

// fileDialog is a dialog that waits for an answer.
type fileDialog struct {
	done func([]string, error)
	// SDL reads these until the dialog is closed.
	filters []fileFilter
	path    *byte
}

var (
	fileMu      sync.Mutex
	fileDialogs = map[uintptr]*fileDialog{}
	lastDialog  uintptr
	// The callback may run on any thread. There is only one, because callbacks
	// are never released.
	fileCallback = sync.OnceValue(func() uintptr {
		return purego.NewCallback(func(id uintptr, list **byte, _ uintptr) uintptr {
			fileMu.Lock()
			d := fileDialogs[id]
			delete(fileDialogs, id)
			fileMu.Unlock()
			if d == nil {
				return 0
			}
			if list == nil {
				d.done(nil, sdlError("show file dialog"))
				return 0
			}
			var paths []string
			for ; *list != nil; list = (**byte)(unsafe.Add(unsafe.Pointer(list), unsafe.Sizeof(*list))) {
				paths = append(paths, goString(*list))
			}
			d.done(paths, nil)
			return 0
		})
	})
)

// ShowFileDialog implements backend.Dialogs.
func (w *window) ShowFileDialog(f backend.FileDialog, done func([]string, error)) {
	d := &fileDialog{done: done, path: cString(f.Path)}
	for _, x := range f.Filters {
		pattern := strings.Join(x.Extensions, ";")
		if pattern == "" {
			pattern = "*"
		}
		name := x.Name
		if name == "" {
			name = pattern
		}
		d.filters = append(d.filters, fileFilter{cString(name), cString(pattern)})
	}
	fileMu.Lock()
	lastDialog++
	id := lastDialog
	fileDialogs[id] = d
	fileMu.Unlock()

	switch f.Mode {
	case backend.FileSave:
		api.ShowSaveFileDialog(fileCallback(), id, w.ptr, pointer(d.filters), int32(len(d.filters)), d.path)
	case backend.FolderOpen:
		api.ShowOpenFolderDialog(fileCallback(), id, w.ptr, d.path, f.Multiple)
	default:
		api.ShowOpenFileDialog(fileCallback(), id, w.ptr, pointer(d.filters), int32(len(d.filters)), d.path, f.Multiple)
	}
}
