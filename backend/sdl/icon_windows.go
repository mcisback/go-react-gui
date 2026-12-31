package sdl

import (
	"image"
	"math"
	"syscall"
	"unsafe"

	"github.com/mcisback/go-react-gui/internal/appicon"
)

var (
	user32         = syscall.NewLazyDLL("user32.dll")
	createIcon     = user32.NewProc("CreateIconFromResourceEx")
	destroyIcon    = user32.NewProc("DestroyIcon")
	sendMessage    = user32.NewProc("SendMessageW")
	windowHandle   = "SDL.window.win32.hwnd"
	setIconMessage = uintptr(0x80) // WM_SETICON
)

// iconSizes returns the sizes for the title bar and for the task bar.
func iconSizes(scale float64) []int {
	if scale <= 0 {
		scale = 1
	}
	return []int{int(math.Round(16 * scale)), int(math.Round(32 * scale))}
}

// nativeIcon holds handles for the small and the big icon. SDL would use one image for both,
// which the system then scales badly.
type nativeIcon struct{ handles [2]uintptr }

func (n *nativeIcon) set(w windowPtr, images []*image.NRGBA) {
	hwnd := api.GetPointerProperty(api.GetWindowProperties(w), windowHandle, 0)
	if hwnd == 0 {
		return
	}
	for i := range n.handles {
		if n.handles[i] == 0 {
			data, size := appicon.Resource(images[i]), uintptr(images[i].Rect.Dx())
			n.handles[i], _, _ = createIcon.Call(uintptr(unsafe.Pointer(&data[0])), uintptr(len(data)), 1, 0x30000, size, size, 0)
		}
		if n.handles[i] != 0 {
			sendMessage.Call(hwnd, setIconMessage, uintptr(i), n.handles[i]) // 0 is small, 1 is big
		}
	}
}

// free may only be called when all windows are closed.
func (n *nativeIcon) free() {
	for _, h := range n.handles {
		if h != 0 {
			destroyIcon.Call(h)
		}
	}
}
