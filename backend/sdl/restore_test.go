package sdl

import (
	"testing"
	"time"

	"github.com/mcisback/go-react-gui/backend"
	"github.com/mcisback/go-react-gui/backend/mesh"
)

// After the graphics device was lost, the window waits for another one, and then does without.
func TestLostDevice(t *testing.T) {
	before := api
	defer func() { api = before }()
	works, software, attempts := false, false, 0
	api.DestroyRenderer = func(rendererPtr) {}
	api.GetError = func() string { return "no device" }
	api.SetRenderVSync = func(rendererPtr, int32) bool { return true }
	api.SetRenderDrawBlendMode = func(rendererPtr, uint32) bool { return true }
	api.PushEvent = func(*event) bool { return true }
	api.CreateRenderer = func(_ windowPtr, name *byte) rendererPtr {
		attempts++
		if works || software && name != nil {
			return 2
		}
		return 0
	}
	lose := func() *window {
		works, software, attempts = false, false, 0
		w := &window{loop: &loop{closed: true}, renderer: 1, lost: true, textures: map[backend.Texture]*texture{1: {}}}
		w.compositor = mesh.NewCompositor(w)
		return w
	}
	begin := time.Now()

	w := lose()
	if w.restore(begin) || w.closing || !w.lost || len(w.textures) > 0 {
		t.Fatalf("first attempt: closing %v, lost %v, %d textures", w.closing, w.lost, len(w.textures))
	}
	if w.restore(begin.Add(pause / 10)); attempts != 1 {
		t.Errorf("%d attempts at once", attempts)
	}
	works = true
	if !w.restore(begin.Add(pause)) || w.lost || !w.in.TexturesLost || !w.redraw || w.renderer == 0 {
		t.Error("it does not go on when the device is back")
	}

	w = lose()
	w.restore(begin)
	software = true
	if !w.restore(begin.Add(patience)) || w.closing {
		t.Error("it does not draw without the graphics card")
	}

	w = lose()
	w.restore(begin)
	if w.restore(begin.Add(patience)) || !w.closing || w.err == nil {
		t.Error("nothing works, but there is no error")
	}
}
