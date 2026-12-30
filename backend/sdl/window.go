package sdl

import (
	"errors"
	"fmt"
	"image"
	"math"
	"slices"
	"sync/atomic"
	"time"
	"unsafe"

	"github.com/mcisback/go-react-gui/backend"
	"github.com/mcisback/go-react-gui/backend/mesh"
	"github.com/mcisback/go-react-gui/geom"
)

// window is one open window. It implements backend.Host.
type window struct {
	loop    *loop
	parent  *window // nil for the main window
	app     backend.Application
	options backend.WindowOptions

	ptr      windowPtr
	id       uint32
	renderer rendererPtr
	shown    bool
	closing  bool
	err      error

	due    atomic.Bool // needs a frame
	redraw bool        // the window has to be drawn even if nothing changed
	lost   bool        // the renderer has to be created again
	in     backend.Input
	events []backend.Event
	output backend.Output
	x, y   float64 // pointer
	held   uint8   // mouse buttons

	pixelW, pixelH int32
	scale          float64 // physical pixels per logical unit
	unit           float64 // SDL's window coordinates per logical unit

	textures map[backend.Texture]*texture
	next     backend.Texture
	builder  mesh.Builder
	vertices []vertex
	indices  []int32
	typing   bool
}

type texture struct {
	ptr    texturePtr
	w, h   int
	linear bool
}

var (
	_ backend.Host         = (*window)(nil)
	_ backend.WindowOpener = (*window)(nil)
	_ backend.Dialogs      = (*window)(nil)
	_ backend.Clipboard    = (*window)(nil)
	_ backend.TextInput    = (*window)(nil)
	_ backend.Capturer     = (*window)(nil)
)

// create creates the native window, which is shown after its first frame.
func (w *window) create() error {
	o := &w.options
	var flags uint64 = windowHighDensity | windowHidden
	if o.Popup {
		unit := w.parent.unit
		flags |= windowTransparent
		if o.Passive {
			flags |= windowTooltip
		} else {
			flags |= windowPopupMenu
		}
		w.ptr = api.CreatePopupWindow(w.parent.ptr, roundInt(float64(o.X)*unit), roundInt(float64(o.Y)*unit),
			roundInt(float64(o.Width)*unit), roundInt(float64(o.Height)*unit), flags)
	} else {
		// On some systems, SDL measures windows in physical pixels.
		unit := float64(api.GetDisplayContentScale(api.GetPrimaryDisplay()))
		if w.parent != nil {
			unit = w.parent.unit
		}
		if unit <= 0 {
			unit = 1
		}
		if !o.FixedSize {
			flags |= windowResizable
		}
		w.ptr = api.CreateWindow(o.Title, roundInt(float64(o.Width)*unit), roundInt(float64(o.Height)*unit), flags)
		if w.ptr != 0 && (o.MinWidth > 0 || o.MinHeight > 0) {
			api.SetWindowMinimumSize(w.ptr, roundInt(float64(o.MinWidth)*unit), roundInt(float64(o.MinHeight)*unit))
		}
	}
	if w.ptr == 0 {
		return sdlError("open window")
	}
	if o.Modal && w.parent != nil {
		if api.SetWindowParent(w.ptr, w.parent.ptr) {
			api.SetWindowModal(w.ptr, true)
		}
	}
	w.id = api.GetWindowID(w.ptr)
	w.textures = map[backend.Texture]*texture{}
	if err := w.createRenderer(); err != nil {
		api.DestroyWindow(w.ptr)
		return err
	}
	w.x, w.y = -1, -1
	w.measure()
	return nil
}

func (w *window) start() {
	w.loop.windows = append(w.loop.windows, w)
	w.redraw = true
	w.due.Store(true)
	w.app.Start(w)
}

func (w *window) createRenderer() error {
	w.renderer = api.CreateRenderer(w.ptr, nil)
	if w.renderer == 0 {
		return sdlError("create renderer")
	}
	if w.parent == nil {
		api.SetRenderVSync(w.renderer, 1)
	}
	api.SetRenderDrawBlendMode(w.renderer, blendPremultiplied)
	return nil
}

func (w *window) destroy() {
	for _, c := range slices.Clone(w.loop.windows) { // native children cannot outlive it
		if c.parent == w {
			c.destroy()
		}
	}
	i := slices.Index(w.loop.windows, w)
	if i < 0 {
		return
	}
	w.closing = true
	w.app.Stop()
	w.loop.windows = slices.Delete(w.loop.windows, i, i+1)
	if w.loop.mouse == w {
		w.loop.mouse = nil
	}
	clear(w.textures)
	api.DestroyRenderer(w.renderer) // and its textures
	api.DestroyWindow(w.ptr)
}

// measure updates the size and the relation between the units of measurement.
func (w *window) measure() {
	var ww, wh int32
	api.GetWindowSize(w.ptr, &ww, &wh)
	api.GetWindowSizeInPixels(w.ptr, &w.pixelW, &w.pixelH)
	w.scale = float64(api.GetWindowDisplayScale(w.ptr))
	if w.scale <= 0 {
		w.scale = 1
	}
	density := 1.0
	if ww > 0 {
		density = float64(w.pixelW) / float64(ww)
	}
	w.unit = w.scale / density
	if w.parent == nil {
		if m := api.GetCurrentDisplayMode(api.GetDisplayForWindow(w.ptr)); m != nil && m.rate >= 20 {
			w.loop.interval = time.Duration(float64(time.Second) / float64(m.rate))
		}
	}
}

func (w *window) add(e backend.Event) {
	w.events = append(w.events, e)
	w.due.Store(true)
}

func (w *window) move(x, y float64) {
	if x != w.x || y != w.y {
		w.x, w.y = x, y
		w.add(backend.Event{Kind: backend.EventPointerMove, X: x, Y: y})
	}
}

func (w *window) frame() {
	l := w.loop
	l.inFrame = true
	defer func() { l.inFrame = false }()
	if w.redraw {
		w.measure()
	}
	if w.lost {
		w.lost = false
		api.DestroyRenderer(w.renderer)
		clear(w.textures)
		if err := w.createRenderer(); err != nil {
			w.err, w.closing = err, true
			return
		}
		w.in.TexturesLost, w.redraw = true, true
	}
	w.in.Width, w.in.Height, w.in.Scale = float64(w.pixelW)/w.scale, float64(w.pixelH)/w.scale, w.scale
	// Events that arrive during the frame belong to the next one.
	w.in.Events, w.events = w.events, w.in.Events[:0]
	w.output = w.app.Frame(&w.in)
	w.in.TexturesLost = false
	if w.closing {
		return
	}
	if w.output.Changed || w.redraw {
		w.redraw = false
		w.draw(w.output.Commands, w.scale, int(w.pixelW), int(w.pixelH))
		api.RenderPresent(w.renderer)
		l.drew = time.Now()
	}
	if !w.shown {
		w.shown = true
		api.ShowWindow(w.ptr)
	}
	if l.mouse == w {
		l.setCursor(w.output.Cursor)
	}
}

// draw renders to the current target.
func (w *window) draw(commands []backend.Command, scale float64, width, height int) {
	api.SetRenderClipRect(w.renderer, nil)
	api.SetRenderDrawColor(w.renderer, 0, 0, 0, 0)
	api.RenderClear(w.renderer)
	b := &w.builder
	b.Build(commands, scale, width, height)
	if len(b.Batches) == 0 {
		return
	}
	w.indices = w.indices[:0]
	for _, i := range b.Indices {
		w.indices = append(w.indices, int32(i))
	}
	w.vertices = slices.Grow(w.vertices[:0], len(b.Vertices))[:len(b.Vertices)]
	clip := image.Rectangle{}
	for _, batch := range b.Batches {
		t := w.textures[batch.Texture]
		var ptr texturePtr
		su, sv := float32(0), float32(0)
		if t != nil {
			ptr, su, sv = t.ptr, 1/float32(t.w), 1/float32(t.h)
			if t.linear != batch.Scaled {
				t.linear = batch.Scaled
				mode := int32(scaleNearest)
				if t.linear {
					mode = scaleLinear
				}
				api.SetTextureScaleMode(t.ptr, mode)
			}
		}
		// The vertices of a batch are contiguous, but its indices count from the
		// beginning of the list.
		part := w.indices[batch.First:batch.Last]
		from, to := slices.Min(part), slices.Max(part)+1
		for i, v := range b.Vertices[from:to] {
			w.vertices[int(from)+i] = vertex{v.X, v.Y, v.R, v.G, v.B, v.A, v.U * su, v.V * sv}
		}
		for i := range part {
			part[i] -= from
		}
		if batch.Clip != clip {
			clip = batch.Clip
			api.SetRenderClipRect(w.renderer, &rect{int32(clip.Min.X), int32(clip.Min.Y), int32(clip.Dx()), int32(clip.Dy())})
		}
		api.RenderGeometry(w.renderer, ptr, pointer(w.vertices[from:to]), to-from, pointer(part), int32(len(part)))
	}
}

// Capture implements backend.Capturer.
func (w *window) Capture(commands []backend.Command, width, height int, scale float64) (*image.RGBA, error) {
	if width <= 0 || height <= 0 || max(width, height) > maxTextureSize {
		return nil, errors.New("invalid size")
	}
	target := api.CreateTexture(w.renderer, pixelFormatRGBA32, textureTarget, int32(width), int32(height))
	if target == 0 {
		return nil, sdlError("create render target")
	}
	defer api.DestroyTexture(target)
	if !api.SetRenderTarget(w.renderer, target) {
		return nil, sdlError("set render target")
	}
	defer api.SetRenderTarget(w.renderer, 0)
	w.draw(commands, scale, width, height)
	raw := api.RenderReadPixels(w.renderer, nil)
	if raw == nil {
		return nil, sdlError("read pixels")
	}
	defer api.DestroySurface(raw)
	s := api.ConvertSurface(raw, pixelFormatRGBA32)
	if s == nil {
		return nil, sdlError("convert pixels")
	}
	defer api.DestroySurface(s)
	if int(s.w) != width || int(s.h) != height {
		return nil, fmt.Errorf("sdl: read %d by %d pixels instead of %d by %d", s.w, s.h, width, height)
	}
	out := image.NewRGBA(image.Rect(0, 0, width, height))
	src := unsafe.Slice((*byte)(s.pixels), int(s.pitch)*height)
	for y := range height {
		copy(out.Pix[y*out.Stride:][:4*width], src[y*int(s.pitch):])
	}
	return out, nil
}

// CreateTexture implements backend.Textures.
func (w *window) CreateTexture(img *image.RGBA) (backend.Texture, error) {
	if img == nil || img.Rect.Empty() {
		return 0, errors.New("empty image")
	}
	size := img.Rect.Size()
	ptr := api.CreateTexture(w.renderer, pixelFormatRGBA32, textureStatic, int32(size.X), int32(size.Y))
	if ptr == 0 {
		return 0, sdlError("create texture")
	}
	api.SetTextureBlendMode(ptr, blendPremultiplied)
	api.SetTextureScaleMode(ptr, scaleNearest)
	w.next++
	w.textures[w.next] = &texture{ptr: ptr, w: size.X, h: size.Y}
	if err := w.UpdateTexture(w.next, 0, 0, img); err != nil {
		w.DestroyTexture(w.next)
		return 0, err
	}
	return w.next, nil
}

// UpdateTexture implements backend.Textures.
func (w *window) UpdateTexture(t backend.Texture, x, y int, img *image.RGBA) error {
	dst := w.textures[t]
	size := img.Rect.Size()
	if dst == nil || x < 0 || y < 0 || x+size.X > dst.w || y+size.Y > dst.h {
		return fmt.Errorf("sdl: no texture %d with the area %d, %d, %v", t, x, y, size)
	}
	area := rect{int32(x), int32(y), int32(size.X), int32(size.Y)}
	if !api.UpdateTexture(dst.ptr, &area, &img.Pix[img.PixOffset(img.Rect.Min.X, img.Rect.Min.Y)], int32(img.Stride)) {
		return sdlError("update texture")
	}
	return nil
}

// DestroyTexture implements backend.Textures.
func (w *window) DestroyTexture(t backend.Texture) {
	if x := w.textures[t]; x != nil {
		api.DestroyTexture(x.ptr)
		delete(w.textures, t)
	}
}

// Wake implements backend.Host.
func (w *window) Wake() {
	if w.due.Swap(true) {
		return // the loop knows
	}
	w.loop.mu.Lock()
	defer w.loop.mu.Unlock()
	if !w.loop.closed {
		var e event
		*(*uint32)(unsafe.Pointer(&e[0])) = evUser
		api.PushEvent(&e)
	}
}

// SetTitle implements backend.Window.
func (w *window) SetTitle(s string) { api.SetWindowTitle(w.ptr, s) }

// SetSize implements backend.Window.
func (w *window) SetSize(width, height int) {
	api.SetWindowSize(w.ptr, roundInt(float64(width)*w.unit), roundInt(float64(height)*w.unit))
	w.redraw = true
	w.Wake()
}

// origin is what positions are relative to, in SDL's coordinates.
func (w *window) origin() (x, y int32) {
	if w.options.Popup {
		return 0, 0
	}
	var r rect
	api.GetDisplayBounds(api.GetDisplayForWindow(w.ptr), &r)
	return r.x, r.y
}

// Position implements backend.Window.
func (w *window) Position() (int, int) {
	var x, y int32
	api.GetWindowPosition(w.ptr, &x, &y)
	ox, oy := w.origin()
	return int(math.Round(float64(x-ox) / w.unit)), int(math.Round(float64(y-oy) / w.unit))
}

// SetPosition implements backend.Window.
func (w *window) SetPosition(x, y int) {
	ox, oy := w.origin()
	api.SetWindowPosition(w.ptr, ox+roundInt(float64(x)*w.unit), oy+roundInt(float64(y)*w.unit))
}

// Fullscreen implements backend.Window.
func (w *window) Fullscreen() bool { return api.GetWindowFlags(w.ptr)&windowFullscreen != 0 }

// SetFullscreen implements backend.Window.
func (w *window) SetFullscreen(on bool) { api.SetWindowFullscreen(w.ptr, on) }

// Display implements backend.Window.
func (w *window) Display() backend.Display {
	id := api.GetDisplayForWindow(w.ptr)
	var r rect
	api.GetDisplayBounds(id, &r)
	return backend.Display{
		Name:  api.GetDisplayName(id),
		Width: int(float64(r.w) / w.unit), Height: int(float64(r.h) / w.unit), Scale: w.scale,
	}
}

// CloseWindow implements backend.Window.
func (w *window) CloseWindow() {
	w.closing = true
	w.Wake()
}

// OpenWindow implements backend.WindowOpener.
func (w *window) OpenWindow(o backend.WindowOptions, app backend.Application) error {
	child := &window{loop: w.loop, parent: w, app: app, options: o}
	if err := child.create(); err != nil {
		return err
	}
	w.loop.pending = append(w.loop.pending, child)
	return nil
}

// SetTextInput implements backend.TextInput.
func (w *window) SetTextInput(active bool, area geom.Rect) {
	if active {
		api.SetTextInputArea(w.ptr, &rect{
			roundInt(area.X * w.unit), roundInt(area.Y * w.unit), roundInt(area.W * w.unit), roundInt(area.H * w.unit),
		}, 0)
	}
	if active != w.typing {
		w.typing = active
		if active {
			api.StartTextInput(w.ptr)
		} else {
			api.StopTextInput(w.ptr)
		}
	}
}

// ReadClipboard implements backend.Clipboard.
func (w *window) ReadClipboard() (string, error) {
	p := api.GetClipboardText()
	if p == nil {
		return "", sdlError("read clipboard")
	}
	defer api.Free(uintptr(unsafe.Pointer(p)))
	return goString(p), nil
}

// WriteClipboard implements backend.Clipboard.
func (w *window) WriteClipboard(s string) error {
	if !api.SetClipboardText(s) {
		return sdlError("write clipboard")
	}
	return nil
}
