package sdl

import (
	"errors"
	"fmt"
	"image"
	"log"
	"math"
	"slices"
	"strings"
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
	again    atomic.Bool // try to get to the front once more
	closing  bool
	err      error

	due    atomic.Bool // needs a frame
	redraw bool        // the window has to be drawn even if nothing changed
	lost   bool        // the renderer has to be created again
	since  time.Time   // when that was first tried
	tried  time.Time   // and when last
	in     backend.Input
	events []backend.Event
	output backend.Output
	x, y   float64 // pointer
	held   uint8   // mouse buttons

	dropX, dropY float64  // where files of another application are
	dropped      []string // files so far

	pixelW, pixelH int32
	scale          float64 // physical pixels per logical unit
	unit           float64 // SDL's window coordinates per logical unit

	textures   map[backend.Texture]*texture
	next       backend.Texture
	compositor *mesh.Compositor
	targets    map[mesh.Target]*texture
	nextTarget mesh.Target
	final      texturePtr // the destination of the current drawing
	size       image.Point
	warned     bool
	vertices   []vertex
	indices    []int32
	typing     bool
	composing  bool

	reader    *reader // nil for popups, and if screen readers cannot be used
	title     string
	described bool // there was a frame since the last description
	changed   bool // here or in a popup
}

type texture struct {
	ptr    texturePtr
	w, h   int
	linear bool
	add    bool
}

var (
	_ backend.Host         = (*window)(nil)
	_ backend.WindowOpener = (*window)(nil)
	_ backend.WindowFinder = (*window)(nil)
	_ backend.Dialogs      = (*window)(nil)
	_ backend.Clipboard    = (*window)(nil)
	_ backend.TextInput    = (*window)(nil)
	_ backend.SystemMenu   = (*window)(nil)
	_ backend.Raiser       = (*window)(nil)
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
		if o.Transparent {
			flags |= windowTransparent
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
	if err := w.createRenderer(""); err != nil {
		api.DestroyWindow(w.ptr)
		return err
	}
	w.compositor, w.targets = mesh.NewCompositor(w), map[mesh.Target]*texture{}
	w.x, w.y = -1, -1
	w.measure()
	w.loop.icon.set(w)
	if w.title = o.Title; !o.Popup {
		w.reader = newReader(w)
	}
	return nil
}

func (w *window) start() {
	w.loop.windows = append(w.loop.windows, w)
	w.redraw = true
	w.due.Store(true)
	w.app.Start(w)
}

// While a driver is updated, there may be no graphics device for some seconds.
const (
	patience = 20 * time.Second
	pause    = 250 * time.Millisecond
)

// restore creates the renderer again after the graphics device was lost, and reports whether there is one now. It tries for a
// while, and then draws without the graphics card, since closing the window would lose the work of the user.
func (w *window) restore(now time.Time) bool {
	if w.renderer != 0 {
		api.DestroyRenderer(w.renderer) // and its textures
		w.renderer = 0
		clear(w.textures)
		clear(w.targets)
		w.compositor.Lost()
		w.since, w.tried = now, time.Time{}
	}
	if now.Sub(w.tried) < pause {
		return false // an event; the next attempt is on its way
	}
	w.tried = now
	err := w.createRenderer("")
	if err != nil && now.Sub(w.since) < patience {
		time.AfterFunc(pause, w.Wake)
		return false
	}
	if err != nil {
		log.Printf("the graphics card is not available anymore, so the window is drawn without it: %v", err)
		if err = w.createRenderer("software"); err != nil {
			w.err, w.closing = err, true
			return false
		}
	}
	w.lost, w.in.TexturesLost, w.redraw = false, true, true
	return true
}

// createRenderer uses the best way to draw, or the one with a name.
func (w *window) createRenderer(name string) error {
	w.renderer = api.CreateRenderer(w.ptr, cString(name))
	if w.renderer == 0 {
		return sdlError("create renderer")
	}
	if w.parent == nil {
		api.SetRenderVSync(w.renderer, 1)
	}
	api.SetRenderDrawBlendMode(w.renderer, blendPremultiplied)
	return nil
}

func appearance() backend.Appearance {
	switch api.GetSystemTheme() {
	case 1:
		return backend.AppearanceLight
	case 2:
		return backend.AppearanceDark
	}
	return backend.AppearanceUnknown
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
	w.reader.close()
	if w.options.Popup && w.parent != nil {
		w.parent.described = true
	}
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
	start := time.Now()
	l.inFrame = true
	defer func() { l.inFrame = false }()
	if w.redraw {
		w.measure()
	}
	if w.lost && !w.restore(start) {
		return
	}
	w.in.Appearance = appearance()
	w.in.Width, w.in.Height, w.in.Scale = float64(w.pixelW)/w.scale, float64(w.pixelH)/w.scale, w.scale
	// Events that arrive during the frame belong to the next one.
	w.in.Events, w.events = append(w.events, w.reader.events()...), w.in.Events[:0]
	w.described = true
	w.output = w.app.Frame(&w.in)
	w.in.TexturesLost = false
	if w.closing {
		return
	}
	if w.output.Changed || w.redraw {
		w.redraw = false
		if err := w.draw(0, w.output.Commands, w.scale, int(w.pixelW), int(w.pixelH)); err != nil && !w.warned {
			w.warned = true // the picture is complete, but lacks effects
			log.Print(err)
		}
		api.RenderPresent(w.renderer)
		l.drew = start
	}
	if !w.shown {
		w.shown = true
		w.show()
	} else if w.again.Swap(false) && !l.focused {
		w.raise()
	}
	if l.mouse == w {
		l.setCursor(w.output.Cursor)
	}
}

// show makes the window visible after its first frame.
func (w *window) show() {
	switch {
	case w.options.Popup:
		api.ShowWindow(w.ptr)
	case w.options.BehindCurrentWindows:
		api.SetHint(hintActivateShown, "0")
		api.ShowWindow(w.ptr)
		api.SetHint(hintActivateShown, "1")
	default:
		api.ShowWindow(w.ptr)
		w.raise()
		if w.parent == nil {
			// The system may not be ready yet when an application starts. A second attempt
			// follows only if the window did not get the focus, and never later, because the
			// user may have gone on to something else by then.
			time.AfterFunc(250*time.Millisecond, func() {
				w.again.Store(true)
				w.Wake()
			})
		}
	}
}

// Raise implements backend.Raiser.
func (w *window) Raise() {
	if api.GetWindowFlags(w.ptr)&windowMinimized != 0 {
		api.RestoreWindow(w.ptr)
	}
	w.raise()
}

// raise puts the window in front of all others and gives it the focus. It does not pin it there.
func (w *window) raise() {
	// Windows otherwise only lets the button in the task bar blink in some cases.
	api.SetHint(hintForceRaise, "1")
	api.RaiseWindow(w.ptr)
	api.SetHint(hintForceRaise, "0")
	activate()
}

// draw renders to a texture, or to the window if final is 0.
func (w *window) draw(final texturePtr, commands []backend.Command, scale float64, width, height int) error {
	w.final, w.size = final, image.Pt(width, height)
	w.Clear(0)
	err := w.compositor.Render(0, commands, scale, width, height)
	api.SetRenderTarget(w.renderer, 0)
	api.SetRenderClipRect(w.renderer, nil)
	return err
}

// NewTarget implements mesh.Device.
func (w *window) NewTarget(width, height int) (mesh.Target, error) {
	ptr := api.CreateTexture(w.renderer, pixelFormatRGBA32, textureTarget, int32(width), int32(height))
	if ptr == 0 {
		return 0, sdlError("create layer")
	}
	api.SetTextureBlendMode(ptr, blendPremultiplied)
	api.SetTextureScaleMode(ptr, scaleNearest)
	w.nextTarget++
	w.targets[w.nextTarget] = &texture{ptr: ptr, w: width, h: height}
	return w.nextTarget, nil
}

// FreeTarget implements mesh.Device.
func (w *window) FreeTarget(t mesh.Target) {
	if x := w.targets[t]; x != nil {
		api.DestroyTexture(x.ptr)
		delete(w.targets, t)
	}
}

// use directs drawing to a target.
func (w *window) use(t mesh.Target) {
	ptr := w.final
	if x := w.targets[t]; x != nil {
		ptr = x.ptr
	}
	api.SetRenderTarget(w.renderer, ptr)
}

// Clear implements mesh.Device.
func (w *window) Clear(t mesh.Target) {
	w.use(t)
	api.SetRenderClipRect(w.renderer, nil)
	api.SetRenderDrawColor(w.renderer, 0, 0, 0, 0)
	api.RenderClear(w.renderer)
}

// Draw implements mesh.Device.
func (w *window) Draw(d mesh.Draw) {
	w.use(d.To)
	t := w.targets[d.From]
	if t == nil {
		t = w.textures[d.Texture]
	}
	var ptr texturePtr
	su, sv := float32(0), float32(0)
	if t != nil {
		ptr, su, sv = t.ptr, 1/float32(t.w), 1/float32(t.h)
		if t.linear != d.Filter {
			t.linear = d.Filter
			mode := int32(scaleNearest)
			if d.Filter {
				mode = scaleLinear
			}
			api.SetTextureScaleMode(ptr, mode)
		}
		if t.add != d.Add {
			t.add = d.Add
			mode := uint32(blendPremultiplied)
			if d.Add {
				mode = w.loop.addMode()
			}
			api.SetTextureBlendMode(ptr, mode)
		}
	}
	dx, dy := float32(d.Offset.X), float32(d.Offset.Y)
	w.vertices, w.indices = w.vertices[:0], w.indices[:0]
	for i := range d.Vertices {
		v := &d.Vertices[i]
		w.vertices = append(w.vertices, vertex{v.X + dx, v.Y + dy, v.R, v.G, v.B, v.A, v.U * su, v.V * sv})
	}
	for _, i := range d.Indices {
		w.indices = append(w.indices, int32(i-d.Base))
	}
	api.SetRenderClipRect(w.renderer, &rect{int32(d.Clip.Min.X), int32(d.Clip.Min.Y), int32(d.Clip.Dx()), int32(d.Clip.Dy())})
	api.RenderGeometry(w.renderer, ptr, pointer(w.vertices), int32(len(w.vertices)), pointer(w.indices), int32(len(w.indices)))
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
	defer api.SetRenderTarget(w.renderer, 0)
	if err := w.draw(target, commands, scale, width, height); err != nil {
		return nil, err
	}
	api.SetRenderTarget(w.renderer, target)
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
	w.compositor.TextureChanged()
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
func (w *window) SetTitle(s string) {
	w.title = s
	api.SetWindowTitle(w.ptr, s)
}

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

// place returns the position of the window on the desktop, in SDL's coordinates.
func (w *window) place() (x, y float64) {
	for ; w != nil; w = w.parent {
		var wx, wy int32
		api.GetWindowPosition(w.ptr, &wx, &wy)
		x, y = x+float64(wx), y+float64(wy)
		if !w.options.Popup {
			break
		}
	}
	return x, y
}

// WindowAt implements backend.WindowFinder.
func (w *window) WindowAt(x, y float64) (backend.Host, float64, float64) {
	if w.loop.secret {
		return nil, 0, 0
	}
	ox, oy := w.place()
	at := func(o *window) (float64, float64, bool) {
		if o.closing || o.options.Passive || api.GetWindowFlags(o.ptr)&(windowHidden|windowMinimized) != 0 {
			return 0, 0, false
		}
		px, py := o.place()
		var ww, wh int32
		api.GetWindowSize(o.ptr, &ww, &wh)
		hx, hy := ox+x*w.unit-px, oy+y*w.unit-py
		return hx / o.unit, hy / o.unit, hx >= 0 && hy >= 0 && hx < float64(ww) && hy < float64(wh)
	}
	// Popups are above everything. Of the others, this window has just been clicked, so it is in
	// front. Nothing tells the order of the rest; those opened last are the best guess.
	for _, popup := range []bool{true, false} {
		if !popup {
			if hx, hy, ok := at(w); ok {
				return w, hx, hy
			}
		}
		for _, o := range slices.Backward(w.loop.windows) {
			if o.options.Popup == popup {
				if hx, hy, ok := at(o); ok {
					return o, hx, hy
				}
			}
		}
	}
	return nil, 0, 0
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
	// Windows stores line breaks as "\r\n".
	return strings.ReplaceAll(goString(p), "\r\n", "\n"), nil
}

// WriteClipboard implements backend.Clipboard.
func (w *window) WriteClipboard(s string) error {
	if !api.SetClipboardText(s) {
		return sdlError("write clipboard")
	}
	return nil
}
