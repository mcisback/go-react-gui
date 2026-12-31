package sdl

import (
	"math"
	"slices"
	"testing"
	"unsafe"

	"github.com/mcisback/go-react-gui/backend"
)

// TestDroppedFiles decodes events with the layout of SDL_DropEvent.
func TestDroppedFiles(t *testing.T) {
	w := &window{id: 7, unit: 2}
	l := &loop{windows: []*window{w}}
	send := func(kind uint32, x, y float32, data string) {
		var e event
		*(*uint32)(unsafe.Pointer(&e[0])) = kind
		*(*uint32)(unsafe.Pointer(&e[16])) = 7
		*(*uint32)(unsafe.Pointer(&e[20])) = math.Float32bits(x)
		*(*uint32)(unsafe.Pointer(&e[24])) = math.Float32bits(y)
		text := cString(data)
		*(**byte)(unsafe.Pointer(&e[40])) = text
		l.handle(&e)
	}
	expect := func(step string, want ...backend.Event) {
		t.Helper()
		if !slices.Equal(w.events, want) {
			t.Errorf("%s: %+v, want %+v", step, w.events, want)
		}
		w.events = nil
	}
	const begin = 0x1002
	send(begin, 0, 0, "")
	send(evDropPosition, 40, 60, "")
	expect("over", backend.Event{Kind: backend.EventDragOver, X: 20, Y: 30})
	send(evDropComplete, 0, 0, "")
	expect("left", backend.Event{Kind: backend.EventDragLeave})
	send(evDropPosition, 2, 4, "")
	send(evDropFile, 2, 4, "/a b")
	send(evDropFile, 2, 4, "/ü")
	send(evDropComplete, 0, 0, "")
	expect("dropped", backend.Event{Kind: backend.EventDragOver, X: 1, Y: 2}, backend.Event{Kind: backend.EventDropFile, Text: "/a b"},
		backend.Event{Kind: backend.EventDropFile, Text: "/ü"}, backend.Event{Kind: backend.EventDrop, X: 1, Y: 2})
	send(evDropPosition, 2, 4, "")
	send(evDropComplete, 0, 0, "")
	expect("the files are not dropped again", backend.Event{Kind: backend.EventDragOver, X: 1, Y: 2}, backend.Event{Kind: backend.EventDragLeave})
}
