// Package backendtest checks whether a backend fulfills the contract of package
// backend. It has no dependency on package testing, because many backends have to
// run on the main goroutine, which tests do not. The usual setup is to call Check
// from TestMain and to report the results in a test; package ebitengine shows how.
package backendtest

import (
	"errors"
	"fmt"
	"image"
	"image/color"
	"math"
	"strings"
	"time"

	"github.com/mcisback/go-react-gui/backend"
	"github.com/mcisback/go-react-gui/geom"
)

// Result is the outcome of one check.
type Result struct {
	Name string
	Err  error // nil if the check passed
}

// Timeout is how long the backend may take to call Frame again. If it takes
// longer, Check panics, since there is no way to continue.
const Timeout = 20 * time.Second

// Check runs a backend once and returns the results of all checks. Drawing is
// verified by pixels only if the backend is a backend.Capturer.
func Check(b backend.Backend) []Result {
	p := &probe{caps: b.Capabilities()}
	p.steps = []step{
		{"capabilities", p.capabilities},
		{"textures", p.textures},
		{"window", p.window},
		{"draw every kind", p.drawAll},
		{"wake while idle", p.wake},
	}
	if p.caps.MultiWindow {
		p.steps = append(p.steps, step{"second window", p.otherWindow(backend.WindowOptions{Title: "Second", Width: 200, Height: 100})})
	}
	if p.caps.Popups {
		p.steps = append(p.steps, step{"popup", p.otherWindow(backend.WindowOptions{Popup: true, X: 10, Y: 20, Width: 80, Height: 60})})
	}
	if p.caps.Clipboard {
		p.steps = append(p.steps, step{"clipboard", p.clipboard})
	}
	if p.caps.OffscreenRender {
		p.steps = append(p.steps, p.pixelSteps()...)
	}
	watchdog := time.AfterFunc(Timeout, func() {
		panic("backendtest: the backend stopped calling Frame during " + p.current())
	})
	defer watchdog.Stop()
	p.alive = func() { watchdog.Reset(Timeout) }

	var name error
	if b.Name() == "" {
		name = errors.New("the name is empty")
	}
	p.record("name", name)
	p.record("run", b.Run(backend.WindowOptions{
		Title: "Conformance", Width: 320, Height: 240,
	}, p))
	p.record("lifecycle", p.lifecycle())
	return p.results
}

type step struct {
	name string
	// run reports whether the step is complete; otherwise it runs again.
	run func() (done bool, err error)
}

type probe struct {
	caps    backend.Capabilities
	host    backend.Host
	steps   []step
	results []Result
	alive   func()

	starts, stops int
	misuse        error
	output        backend.Output
	idleSince     time.Time
	woken         chan time.Time
}

func (p *probe) record(name string, err error) { p.results = append(p.results, Result{name, err}) }

func (p *probe) current() string {
	if len(p.steps) == 0 {
		return "closing"
	}
	return p.steps[0].name
}

func (p *probe) Start(h backend.Host) {
	p.starts++
	p.host = h
}

func (p *probe) Frame(in *backend.Input) backend.Output {
	p.alive()
	p.output.Changed = false
	if p.starts != 1 || p.stops != 0 {
		p.misuse = errors.New("Frame was called before Start or after Stop")
		return p.output
	}
	if in.Width <= 0 || in.Height <= 0 || in.Scale <= 0 {
		p.misuse = fmt.Errorf("the window is reported as %v by %v at scale %v", in.Width, in.Height, in.Scale)
	}
	if len(p.steps) == 0 {
		p.host.CloseWindow()
		return p.output
	}
	done, err := p.steps[0].run()
	if err != nil || done {
		p.record(p.steps[0].name, err)
		p.steps = p.steps[1:]
		p.host.Wake() // the next step should not wait for input
	}
	return p.output
}

func (p *probe) Stop() { p.stops++ }

func (p *probe) lifecycle() error {
	if p.misuse != nil {
		return p.misuse
	}
	if p.starts != 1 || p.stops != 1 {
		return fmt.Errorf("Start was called %d times and Stop %d times", p.starts, p.stops)
	}
	p.host.Wake() // must be harmless
	return nil
}

func (p *probe) capabilities() (bool, error) {
	if _, ok := p.host.(backend.Clipboard); ok != p.caps.Clipboard {
		return true, fmt.Errorf("Clipboard is reported as %v but implemented: %v", p.caps.Clipboard, ok)
	}
	if _, ok := p.host.(backend.Capturer); ok != p.caps.OffscreenRender {
		return true, fmt.Errorf("OffscreenRender is reported as %v but Capturer implemented: %v", p.caps.OffscreenRender, ok)
	}
	if _, ok := p.host.(backend.Dialogs); ok != p.caps.Dialogs {
		return true, fmt.Errorf("Dialogs is reported as %v but implemented: %v", p.caps.Dialogs, ok)
	}
	if p.caps.Popups && !p.caps.MultiWindow {
		return true, errors.New("Popups is reported without MultiWindow")
	}
	if p.caps.MaxTextureSize < 0 {
		return true, errors.New("MaxTextureSize is negative")
	}
	return true, nil
}

func solid(w, h int, c color.RGBA) *image.RGBA {
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := range h {
		for x := range w {
			img.SetRGBA(x, y, c)
		}
	}
	return img
}

var opaque = color.RGBA{255, 255, 255, 255}

func (p *probe) textures() (bool, error) { return true, checkTextures(p.host) }

func checkTextures(host backend.Host) error {
	seen := map[backend.Texture]bool{}
	for range 3 {
		t, err := host.CreateTexture(solid(4, 3, opaque))
		if err != nil {
			return err
		}
		if t == 0 || seen[t] {
			return fmt.Errorf("texture handle %d is zero or in use", t)
		}
		seen[t] = true
		if err := host.UpdateTexture(t, 2, 1, solid(2, 2, color.RGBA{A: 255})); err != nil {
			return err
		}
		if host.UpdateTexture(t, 3, 1, solid(2, 2, color.RGBA{A: 255})) == nil {
			return errors.New("an update beyond the edge was accepted")
		}
	}
	for t := range seen {
		host.DestroyTexture(t)
	}
	if _, err := host.CreateTexture(image.NewRGBA(image.Rectangle{})); err == nil {
		return errors.New("an empty image was accepted")
	}
	return nil
}

// child is the application of a further window.
type child struct {
	host          backend.Host
	frames, stops int
	err           error
}

func (c *child) Start(h backend.Host) { c.host = h }

func (c *child) Frame(in *backend.Input) backend.Output {
	c.frames++
	switch {
	case c.host == nil || c.stops > 0:
		c.err = errors.New("Frame of the new window was called before Start or after Stop")
	case in.Width <= 0 || in.Height <= 0 || in.Scale <= 0:
		c.err = fmt.Errorf("the new window is reported as %v by %v at scale %v", in.Width, in.Height, in.Scale)
	case c.frames == 1:
		c.err = checkTextures(c.host)
	}
	return backend.Output{
		Commands: []backend.Command{fill(0, 0, in.Width, in.Height, red)},
		Changed:  c.frames == 1, Cursor: backend.CursorDefault,
	}
}

func (c *child) Stop() { c.stops++ }

// otherWindow opens a window, waits for it, closes it and waits for that.
func (p *probe) otherWindow(o backend.WindowOptions) func() (bool, error) {
	var c *child
	var since time.Time
	closing := false
	return func() (bool, error) {
		if c == nil {
			c, since = &child{}, time.Now()
			opener, ok := p.host.(backend.WindowOpener)
			if !ok {
				return true, errors.New("the Host is not a WindowOpener")
			}
			if err := opener.OpenWindow(o, c); err != nil {
				return true, err
			}
			if c.host != nil {
				return true, errors.New("the window was started before the current frame ended")
			}
		}
		p.host.Wake() // keep the frames of this window coming
		switch {
		case c.err != nil:
			return true, c.err
		case time.Since(since) > 5*time.Second:
			return true, fmt.Errorf("no reaction for 5 seconds: %d frames, closing: %v, stopped %d times", c.frames, closing, c.stops)
		case !closing && c.frames > 0:
			closing = true
			c.host.CloseWindow()
		case c.stops > 0:
			c.host.Wake() // must be harmless
			return true, nil
		}
		return false, nil
	}
}

func (p *probe) window() (bool, error) {
	p.host.SetTitle("Conformance: window")
	x, y := p.host.Position()
	p.host.SetPosition(x, y)
	if p.host.Fullscreen() {
		return true, errors.New("the window starts in fullscreen mode")
	}
	if f, ok := p.host.(backend.WindowFinder); ok {
		// A backend that cannot know this returns nil.
		if h, x, y := f.WindowAt(30, 20); h != nil && (h != p.host || math.Abs(x-30) > 1 || math.Abs(y-20) > 1) {
			return true, fmt.Errorf("30, 20 of the window is said to be %v, %v of %v", x, y, h)
		}
		if h, _, _ := f.WindowAt(1e6, 1e6); h != nil {
			return true, errors.New("a window is found far outside of the screen")
		}
	}
	if d := p.host.Display(); d.Scale <= 0 || d.Width <= 0 || d.Height <= 0 {
		return true, fmt.Errorf("implausible display %+v", d)
	}
	return true, nil
}

// clipboard uses the real clipboard and restores the text on it afterwards.
func (p *probe) clipboard() (bool, error) {
	c, ok := p.host.(backend.Clipboard)
	if !ok {
		return true, errors.New("not implemented")
	}
	before, err := c.ReadClipboard()
	if err != nil {
		return true, err
	}
	defer c.WriteClipboard(before)
	for _, want := range []string{"plain", "two\nlines, ünï, 漢字, 🙂", strings.Repeat("large ", 40_000)} {
		if err := c.WriteClipboard(want); err != nil {
			return true, err
		}
		if got, err := c.ReadClipboard(); err != nil || got != want {
			return true, fmt.Errorf("wrote %.40q (%d bytes), read %.40q (%d bytes), error %v", want, len(want), got, len(got), err)
		}
	}
	return true, nil
}

func (p *probe) drawAll() (bool, error) {
	t, err := p.host.CreateTexture(solid(8, 8, opaque))
	if err != nil {
		return true, err
	}
	black := backend.Color{A: 255}
	r := geom.Rect{X: 10, Y: 10, W: 50, H: 30}
	p.output.Changed = true
	p.output.Cursor = backend.CursorPointer
	p.output.Commands = []backend.Command{
		{Kind: backend.KindShadow, Rect: r, Radius: 5, Width: 8, Color: black},
		{Kind: backend.KindFill, Rect: r, Radius: 5, Color: black},
		{Kind: backend.KindFill, Rect: r, Color: white, Gradient: fade(180, black, red)},
		{Kind: backend.KindClip, Rect: r},
		{Kind: backend.KindStroke, Rect: r, Radius: 5, Width: 1, Color: black},
		{Kind: backend.KindImage, Rect: r, Texture: t, Source: backend.Region{X: 1, Y: 1, W: 4, H: 4}, Color: black},
		{Kind: backend.KindTransform, Matrix: &backend.Matrix{A: 1, B: 0.2, C: -0.2, D: 1, X: 3}},
		{Kind: backend.KindFill, Rect: r, Color: black},
		{Kind: backend.KindTransform},
		{Kind: backend.KindClip}, // everything is hidden
		{Kind: backend.KindText, Texture: t, Text: "x", Glyphs: []backend.Glyph{{X: 5, Y: 5, Source: backend.Region{W: 3, H: 3}}}, Color: black},
	}
	return true, nil
}

// wake goes idle for long enough that a backend may block, and then expects a
// call from another goroutine to end the wait.
func (p *probe) wake() (bool, error) {
	if p.woken == nil {
		p.woken = make(chan time.Time, 1)
		time.AfterFunc(1500*time.Millisecond, func() {
			p.woken <- time.Now()
			p.host.Wake()
		})
	}
	select {
	case at := <-p.woken:
		if d := time.Since(at); d > 500*time.Millisecond {
			return true, fmt.Errorf("the next frame came %v after Wake", d)
		}
		return true, nil
	default:
		return false, nil
	}
}
