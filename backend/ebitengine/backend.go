// Package ebitengine is a backend with a single window, written entirely in Go. It draws on the GPU through
// Ebitengine: OpenGL on Linux, DirectX on Windows, Metal on macOS. It is the only
// package of the framework that depends on Ebitengine.
package ebitengine

import (
	"cmp"
	"errors"
	"image"
	"log"
	"sync/atomic"
	"time"

	"github.com/hajimehoshi/ebiten/v2"

	"github.com/mcisback/go-react-gui/backend"
)

// maxTextureSize is supported by practically every GPU with the required
// features. Ebitengine does not report the actual limit.
const maxTextureSize = 8192

// Backend is a backend.Backend.
type Backend struct{}

// ran is global because Ebitengine's state is.
var ran atomic.Bool

var (
	_ backend.Backend   = (*Backend)(nil)
	_ backend.Host      = (*host)(nil)
	_ backend.Capturer  = (*host)(nil)
	_ backend.Clipboard = (*host)(nil)
)

// New returns the backend.
func New() *Backend { return &Backend{} }

// Name implements backend.Backend.
func (b *Backend) Name() string { return "ebitengine" }

// Capabilities implements backend.Backend.
func (b *Backend) Capabilities() backend.Capabilities {
	return backend.Capabilities{
		GPUAcceleration:    true,
		HighDPI:            true,
		VSync:              true,
		OffscreenRender:    true,
		Layers:             true,
		WindowTransparency: true,
		SystemAppearance:   true,
		Clipboard:          true,
		FileDrop:           true,
		MaxTextureSize:     maxTextureSize,
	}
}

// Run implements backend.Backend. Ebitengine supports only one run per process.
func (b *Backend) Run(o backend.WindowOptions, app backend.Application) error {
	if ran.Swap(true) {
		return errors.New("ebitengine: only one window can be opened per process")
	}
	h := &host{app: app, drawer: newDrawer(), scale: 1, icon: o.Icon}
	defer h.stop()

	ebiten.SetWindowTitle(o.Title)
	ebiten.SetWindowSize(o.Width, o.Height)
	if !o.FixedSize {
		ebiten.SetWindowResizingMode(ebiten.WindowResizingModeEnabled)
	}
	limit := func(v int) int {
		if v <= 0 {
			return -1
		}
		return v
	}
	ebiten.SetWindowSizeLimits(limit(o.MinWidth), limit(o.MinHeight), -1, -1)
	// The previous frame stays on screen until something changes. Ebitengine
	// then skips all GPU work, including the buffer swap.
	ebiten.SetScreenClearedEveryFrame(false)
	// One update per displayed frame, whatever the refresh rate.
	ebiten.SetTPS(ebiten.SyncWithFPS)
	// Background goroutines may update the interface at any time.
	ebiten.SetRunnableOnUnfocused(true)
	// Closing the window is the decision of the application.
	ebiten.SetWindowClosingHandled(true)
	return ebiten.RunGameWithOptions(game{h}, &ebiten.RunGameOptions{
		ApplePressAndHoldEnabled: true,
		X11ClassName:             cmp.Or(o.ID, o.Title),
		X11InstanceName:          o.Title,
		ScreenTransparent:        o.Transparent,
		InitUnfocused:            o.BehindCurrentWindows,
	})
}

// host is the running window.
type host struct {
	*drawer
	app     backend.Application
	icon    func(sizes ...int) []*image.NRGBA
	started bool
	closing bool
	in      backend.Input
	input   input
	output  backend.Output

	w, h, scale float64
	redraw      bool
	warned      bool

	quiet    int  // consecutive frames in which nothing happened
	sleeping bool // frames are produced only for events
	awake    atomic.Bool
	running  atomic.Bool
}

func (h *host) stop() {
	h.running.Store(false)
	if h.started {
		h.app.Stop()
	}
	h.drawer.close()
}

// Wake implements backend.Host.
func (h *host) Wake() {
	// The flag has to be set before the event is posted; see pace.
	h.awake.Store(true)
	if h.running.Load() {
		ebiten.ScheduleFrame()
	}
}

// SetTitle implements backend.Window.
func (h *host) SetTitle(s string) { ebiten.SetWindowTitle(s) }

// SetSize implements backend.Window.
func (h *host) SetSize(w, ht int) { ebiten.SetWindowSize(w, ht) }

// Position implements backend.Window.
func (h *host) Position() (x, y int) { return ebiten.WindowPosition() }

// SetPosition implements backend.Window.
func (h *host) SetPosition(x, y int) { ebiten.SetWindowPosition(x, y) }

// Fullscreen implements backend.Window.
func (h *host) Fullscreen() bool { return ebiten.IsFullscreen() }

// SetFullscreen implements backend.Window.
func (h *host) SetFullscreen(on bool) { ebiten.SetFullscreen(on) }

// CloseWindow implements backend.Window.
func (h *host) CloseWindow() {
	h.closing = true
	h.Wake()
}

// Display implements backend.Window.
func (h *host) Display() backend.Display {
	m := ebiten.Monitor()
	w, ht := m.Size()
	return backend.Display{Name: m.Name(), Width: w, Height: ht, Scale: m.DeviceScaleFactor()}
}

// game keeps the methods that Ebitengine needs off the host.
type game struct{ h *host }

// LayoutF makes one screen pixel correspond to one physical pixel.
func (g game) LayoutF(w, h float64) (float64, float64) {
	scale := ebiten.Monitor().DeviceScaleFactor()
	if w != g.h.w || h != g.h.h || scale != g.h.scale {
		// Ebitengine allocates a new, empty screen.
		g.h.w, g.h.h, g.h.scale, g.h.redraw = w, h, scale, true
		g.h.awake.Store(true)
	}
	return max(1, w*scale), max(1, h*scale)
}

func (g game) Layout(w, h int) (int, int) { return w, h } // superseded by LayoutF

func (g game) Update() error {
	h := g.h
	h.running.Store(true)
	if h.sleeping {
		// The event may mean that a part of the window was uncovered, whose
		// contents some systems do not preserve. Ebitengine does not say.
		h.redraw = true
	}
	active := h.awake.Swap(false)
	if !h.started {
		h.started = true
		if h.icon != nil {
			go setIcon(h.icon)
		}
		h.app.Start(h)
	}
	h.in.Width, h.in.Height, h.in.Scale = h.w, h.h, h.scale
	h.in.Appearance = appearance()
	h.in.Events = h.input.poll(h.scale, time.Now())
	if ebiten.IsWindowBeingClosed() {
		h.in.Events = append(h.in.Events, backend.Event{Kind: backend.EventCloseRequest})
	}
	cursor := h.output.Cursor
	h.output = h.app.Frame(&h.in)
	if h.output.Changed {
		h.redraw, active = true, true
	}
	if h.output.Cursor != cursor {
		ebiten.SetCursorShape(cursors[h.output.Cursor])
	}
	if h.closing {
		return ebiten.Termination
	}
	// A held key has to be repeated.
	h.pace(active || len(h.in.Events) > 0 || len(h.input.held) > 0)
	return nil
}

func (g game) Draw(screen *ebiten.Image) {
	if !g.h.redraw {
		return
	}
	g.h.redraw = false
	screen.Clear()
	if err := g.h.draw(screen, g.h.output.Commands, g.h.scale); err != nil && !g.h.warned {
		g.h.warned = true // the picture is complete, but lacks effects
		log.Printf("ebitengine: %v", err)
	}
}

var cursors = [...]ebiten.CursorShapeType{
	backend.CursorAuto:             ebiten.CursorShapeDefault,
	backend.CursorDefault:          ebiten.CursorShapeDefault,
	backend.CursorPointer:          ebiten.CursorShapePointer,
	backend.CursorText:             ebiten.CursorShapeText,
	backend.CursorCrosshair:        ebiten.CursorShapeCrosshair,
	backend.CursorNotAllowed:       ebiten.CursorShapeNotAllowed,
	backend.CursorResizeHorizontal: ebiten.CursorShapeEWResize,
	backend.CursorResizeVertical:   ebiten.CursorShapeNSResize,
	backend.CursorMove:             ebiten.CursorShapeMove,
}

// quietFrames is how long the window keeps its regular frame rate after the
// last activity.
const quietFrames = 30

// pace selects between two modes. While something is going on, frames follow the
// display's refresh rate. Otherwise the loop blocks until there is an event, so
// that an idle window uses neither CPU nor GPU.
//
// Ebitengine marks the blocking mode as deprecated in favor of skipping draws,
// but that alone keeps polling 60 times a second.
func (h *host) pace(active bool) {
	if active {
		h.quiet = 0
		if h.sleeping {
			h.sleeping = false
			ebiten.SetFPSMode(ebiten.FPSModeVsyncOn)
		}
		return
	}
	if h.quiet++; h.quiet < quietFrames || h.sleeping {
		return
	}
	h.sleeping = true
	h.redraw = true // in case a part was uncovered since the last redraw
	ebiten.SetFPSMode(ebiten.FPSModeVsyncOffMinimum)
	// A Wake just before the switch may have posted its event too early to
	// end the wait. It has set the flag, though. Any later Wake ends the wait.
	if h.awake.Load() {
		h.pace(true)
	}
}

func appearance() backend.Appearance {
	switch ebiten.SystemColorMode() {
	case ebiten.ColorModeLight:
		return backend.AppearanceLight
	case ebiten.ColorModeDark:
		return backend.AppearanceDark
	}
	return backend.AppearanceUnknown
}
