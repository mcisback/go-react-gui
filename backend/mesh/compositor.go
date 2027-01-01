package mesh

import (
	"image"
	"math"
	"slices"

	"github.com/mcisback/go-react-gui/backend"
)

// Target is a texture that a Device can draw to. The zero Target is the window.
type Target uint32

// Draw describes a draw call for a Device.
type Draw struct {
	To       Target
	Vertices []Vertex
	Indices  []uint32 // the vertex i is Vertices[i-Base]
	Base     uint32
	// Offset is to be added to the positions of the vertices.
	Offset image.Point
	Clip   image.Rectangle // in pixels of To
	// The source is From if that is set, otherwise Texture, or plain white.
	Texture backend.Texture
	From    Target
	Filter  bool // interpolate between the pixels of the source
	Add     bool // add to what is there instead of covering it, including alpha
}

// Device carries out draw calls. It is all that a backend has to provide to show every
// effect.
type Device interface {
	NewTarget(width, height int) (Target, error)
	FreeTarget(Target)
	// Clear makes a target transparent.
	Clear(Target)
	Draw(Draw)
}

type target struct {
	id   Target
	w, h int
	used uint64 // the last frame that needed it
	busy bool
}

// targetLifetime is how many frames a target is kept without being used.
const targetLifetime = 60

// Compositor draws command lists, including layers and blur. Targets are reused.
type Compositor struct {
	Builder
	device Device
	pool   []*target
	frame  uint64
	tmp    Mesh

	// Blurred backdrops are kept while everything below them stays the same, which
	// is common: something moves somewhere else in the window.
	backdrops []*backdropCache
	below     uint64 // hash of what was drawn so far in this frame
	textures  uint64 // changes with the content of any texture
	Blurs     int    // how many were computed, for tests and measurements
}

type backdropCache struct {
	key    backdropKey
	target *target
	f      float32
	used   uint64
}

type backdropKey struct {
	below uint64
	area  image.Rectangle
	blur  float64
}

// TextureChanged must be called when the content of a texture was updated.
func (c *Compositor) TextureChanged() { c.textures++ }

// include adds a draw call to the hash of what is below later elements.
func (c *Compositor) include(b *Batch) {
	h := c.below
	add := func(v uint64) { h = (h ^ v) * 1099511628211 }
	add(uint64(b.Step)<<32 | uint64(b.Texture))
	add(uint64(b.Clip.Min.X)<<32 ^ uint64(b.Clip.Min.Y))
	add(uint64(b.Clip.Max.X)<<32 ^ uint64(b.Clip.Max.Y))
	add(math.Float64bits(b.Blur))
	add(math.Float64bits(b.Opacity))
	for _, i := range c.Indices[b.First:b.Last] {
		v := &c.Vertices[i]
		add(uint64(math.Float32bits(v.X))<<32 | uint64(math.Float32bits(v.Y)))
		add(uint64(math.Float32bits(v.R))<<32 | uint64(math.Float32bits(v.G)))
		add(uint64(math.Float32bits(v.B))<<32 | uint64(math.Float32bits(v.A)))
		add(uint64(math.Float32bits(v.U))<<32 | uint64(math.Float32bits(v.V)))
	}
	c.below = h
}

// NewCompositor returns a Compositor that draws with the given Device.
func NewCompositor(d Device) *Compositor { return &Compositor{device: d} }

// Close frees all targets.
func (c *Compositor) Close() {
	for _, t := range c.pool {
		c.device.FreeTarget(t.id)
	}
	c.pool, c.backdrops = nil, nil
}

// Lost forgets all targets, because they do not exist anymore.
func (c *Compositor) Lost() { c.pool, c.backdrops = nil, nil }

func (c *Compositor) acquire(w, h int) (*target, error) {
	w, h = max(1, w), max(1, h)
	var best *target
	for _, t := range c.pool {
		if !t.busy && t.w >= w && t.h >= h && t.w <= 2*w+64 && t.h <= 2*h+64 && (best == nil || t.w*t.h < best.w*best.h) {
			best = t
		}
	}
	if best == nil {
		// Rounded up, so that a window that is being resized or a growing element
		// does not need a new target in every frame.
		rw, rh := (w+63)&^63, (h+63)&^63
		id, err := c.device.NewTarget(rw, rh)
		if err != nil {
			return nil, err
		}
		best = &target{id: id, w: rw, h: rh}
		c.pool = append(c.pool, best)
	}
	best.busy, best.used = true, c.frame
	c.device.Clear(best.id)
	return best, nil
}

// layer is a place to draw to.
type layer struct {
	target  *target // nil for the final destination
	area    image.Rectangle
	blur    float64
	opacity float64
}

// Render draws the commands to a target of the given size, which has been cleared. The
// first error is returned; what depends on it is drawn without the effect.
func (c *Compositor) Render(to Target, commands []backend.Command, scale float64, width, height int) (err error) {
	c.frame++
	c.Build(commands, scale, width, height)
	window := image.Rect(0, 0, width, height)
	final := layer{area: window, opacity: 1}
	stack := []layer{final}
	note := func(e error) {
		if err == nil {
			err = e
		}
	}
	if c.Backdrop {
		// The window itself cannot be read, so the picture is made elsewhere.
		if t, e := c.acquire(width, height); e != nil {
			note(e)
		} else {
			stack[0].target = t
		}
	}
	c.below = 14695981039346656037 ^ c.textures
	for i := range c.Batches {
		b := &c.Batches[i]
		top := &stack[len(stack)-1]
		switch b.Step {
		case StepDraw:
			c.device.Draw(c.into(to, top, Draw{
				Vertices: c.Vertices[b.FirstVertex:b.LastVertex], Base: uint32(b.FirstVertex),
				Indices: c.Indices[b.First:b.Last], Clip: b.Clip, Texture: b.Texture, Filter: b.Scaled,
			}))
		case StepLayer:
			// Blur needs what lies a little further out.
			margin := int(math.Ceil(3 * b.Blur))
			l := layer{area: b.Clip.Inset(-margin).Intersect(window), blur: b.Blur, opacity: b.Opacity}
			if !l.area.Empty() {
				if t, e := c.acquire(l.area.Dx(), l.area.Dy()); e != nil {
					note(e)
				} else {
					l.target = t
				}
			}
			if l.target == nil { // draw without the effect
				l = *top
				l.blur, l.opacity = -1, 1
			}
			stack = append(stack, l)
		case StepLayerEnd:
			if len(stack) == 1 {
				continue
			}
			l := *top
			stack = stack[:len(stack)-1]
			if l.blur < 0 {
				continue
			}
			from, f, e := c.blurred(l.target, image.Rect(0, 0, l.area.Dx(), l.area.Dy()), l.blur)
			if e != nil {
				note(e)
			}
			a := float32(l.opacity)
			c.tmp.Reset()
			c.tmp.quadUV(float32(l.area.Min.X), float32(l.area.Min.Y), float32(l.area.Max.X), float32(l.area.Max.Y),
				0, 0, float32(l.area.Dx())/f, float32(l.area.Dy())/f, a, a, a, a)
			c.device.Draw(c.into(to, &stack[len(stack)-1], Draw{
				Vertices: c.tmp.Vertices, Indices: c.tmp.Indices, Clip: b.Clip, From: from.id, Filter: f > 1,
			}))
			from.busy, l.target.busy = false, false
		case StepBackdrop:
			if top.target != nil {
				if e := c.backdrop(to, top, b, len(stack) == 1); e != nil {
					note(e)
				}
			}
		}
		if c.Backdrop {
			c.include(b)
		}
	}
	if t := stack[0].target; t != nil {
		c.tmp.Reset()
		c.tmp.quadUV(0, 0, float32(width), float32(height), 0, 0, float32(width), float32(height), 1, 1, 1, 1)
		c.device.Draw(Draw{To: to, Vertices: c.tmp.Vertices, Indices: c.tmp.Indices, Clip: window, From: t.id})
		t.busy = false
	}
	backdrops := c.backdrops[:0]
	for _, x := range c.backdrops {
		if x.used == c.frame {
			x.target.used = c.frame
			backdrops = append(backdrops, x)
		}
	}
	clear(c.backdrops[len(backdrops):])
	c.backdrops = backdrops
	kept := c.pool[:0]
	for _, t := range c.pool {
		t.busy = slices.ContainsFunc(c.backdrops, func(x *backdropCache) bool { return x.target == t })
		if c.frame-t.used > targetLifetime {
			c.device.FreeTarget(t.id)
		} else {
			kept = append(kept, t)
		}
	}
	c.pool = kept
	return err
}

// into directs a draw call to a layer.
func (c *Compositor) into(to Target, l *layer, d Draw) Draw {
	d.To = to
	if l.target != nil {
		d.To = l.target.id
		d.Offset = image.Point{}.Sub(l.area.Min)
		d.Clip = d.Clip.Intersect(l.area).Sub(l.area.Min)
	}
	return d
}

// backdrop blurs the part of a layer behind a shape.
func (c *Compositor) backdrop(to Target, l *layer, b *Batch, cacheable bool) error {
	shape := c.Indices[b.First:b.Last]
	minX, minY, maxX, maxY := math.Inf(1), math.Inf(1), math.Inf(-1), math.Inf(-1)
	for _, i := range shape {
		v := &c.Vertices[i]
		minX, minY = min(minX, float64(v.X)), min(minY, float64(v.Y))
		maxX, maxY = max(maxX, float64(v.X)), max(maxY, float64(v.Y))
	}
	margin := int(math.Ceil(3*b.Blur + b.Bend))
	area := image.Rect(int(math.Floor(minX)), int(math.Floor(minY)), int(math.Ceil(maxX)), int(math.Ceil(maxY)))
	area = area.Intersect(b.Clip).Inset(-margin).Intersect(l.area)
	if area.Empty() || b.Blur <= 0 && b.Bend <= 0 {
		return nil
	}
	key := backdropKey{c.below, area, b.Blur}
	if cacheable {
		for _, x := range c.backdrops {
			if x.key == key {
				x.used = c.frame
				c.drawBackdrop(to, l, b, shape, area, x.target, x.f)
				return nil
			}
		}
	}
	c.Blurs++
	copied, err := c.acquire(area.Dx(), area.Dy())
	if err != nil {
		return err
	}
	at := area.Min.Sub(l.area.Min)
	w, h := float32(area.Dx()), float32(area.Dy())
	c.tmp.Reset()
	c.tmp.quadUV(0, 0, w, h, float32(at.X), float32(at.Y), float32(at.X)+w, float32(at.Y)+h, 1, 1, 1, 1)
	c.device.Draw(Draw{To: copied.id, Vertices: c.tmp.Vertices, Indices: c.tmp.Indices, Clip: image.Rect(0, 0, area.Dx(), area.Dy()), From: l.target.id})
	from, f, err := c.blurred(copied, image.Rect(0, 0, area.Dx(), area.Dy()), b.Blur)
	c.drawBackdrop(to, l, b, shape, area, from, f)
	copied.busy, from.busy = false, false
	if cacheable && err == nil {
		from.busy = true
		c.backdrops = append(c.backdrops, &backdropCache{key, from, f, c.frame})
	}
	return err
}

// drawBackdrop draws the shape, textured with the blurred picture.
func (c *Compositor) drawBackdrop(to Target, l *layer, b *Batch, shape []uint32, area image.Rectangle, from *target, f float32) {
	w, h := float32(area.Dx()), float32(area.Dy())
	for i := b.FirstVertex; i < b.LastVertex; i++ {
		v := &c.Vertices[i]
		if v.U != 0 || v.V != 0 { // bent, but not to where there is no picture
			v.U, v.V = max(0.5, min(w-0.5, v.X+v.U-float32(area.Min.X))), max(0.5, min(h-0.5, v.Y+v.V-float32(area.Min.Y)))
		} else {
			v.U, v.V = v.X-float32(area.Min.X), v.Y-float32(area.Min.Y)
		}
		v.U, v.V = v.U/f, v.V/f
	}
	c.device.Draw(c.into(to, l, Draw{
		Vertices: c.Vertices[b.FirstVertex:b.LastVertex], Base: uint32(b.FirstVertex), Indices: shape, Clip: b.Clip, From: from.id, Filter: true,
	}))
}

// blurred returns a target with the blurred content of src, which is smaller by the
// factor f. It may be src itself.
//
// The gaussian is separated into a horizontal and a vertical pass, each of which adds up
// shifted copies. Larger ones work on a reduced picture, so that the effort hardly
// depends on the radius.
func (c *Compositor) blurred(src *target, area image.Rectangle, sigma float64) (out *target, f float32, err error) {
	f = 1
	if sigma < 0.3 {
		return src, f, nil
	}
	cur, w, h := src, area.Dx(), area.Dy()
	step := func(nw, nh int, fill func(m *Mesh), add bool) error {
		t, err := c.acquire(nw, nh)
		if err != nil {
			return err
		}
		c.tmp.Reset()
		fill(&c.tmp)
		c.device.Draw(Draw{
			To: t.id, Vertices: c.tmp.Vertices, Indices: c.tmp.Indices, Clip: image.Rect(0, 0, nw, nh), From: cur.id, Filter: true, Add: add,
		})
		if cur != src {
			cur.busy = false
		}
		cur, w, h = t, nw, nh
		return nil
	}
	for sigma > 4 && w > 8 && h > 8 {
		nw, nh := (w+1)/2, (h+1)/2
		// Each new pixel is the average of exactly four.
		err := step(nw, nh, func(m *Mesh) {
			m.shifted(nw, nh, w, h, 2, 0, 0, 1)
		}, false)
		if err != nil {
			return cur, f, err
		}
		sigma, f = sigma/2, f*2
	}
	offsets, weights := kernel(sigma)
	for _, vertical := range []bool{false, true} {
		err := step(w, h, func(m *Mesh) {
			for i, o := range offsets {
				dx, dy := o, float32(0)
				if vertical {
					dx, dy = 0, o
				}
				m.shifted(w, h, w, h, 1, dx, dy, weights[i])
			}
		}, true)
		if err != nil {
			return cur, f, err
		}
	}
	return cur, f, nil
}

// shifted adds a copy of the source, which covers w by h pixels, to a picture of dw by
// dh. A pixel x comes from x*f + dx. What would come from outside is left out, since
// systems differ in what they find there.
func (m *Mesh) shifted(dw, dh, w, h int, f, dx, dy, k float32) {
	x0, y0 := max(0, -dx/f), max(0, -dy/f)
	x1, y1 := min(float32(dw), (float32(w)-dx)/f), min(float32(dh), (float32(h)-dy)/f)
	if x0 < x1 && y0 < y1 {
		m.quadUV(x0, y0, x1, y1, x0*f+dx, y0*f+dy, x1*f+dx, y1*f+dy, k, k, k, k)
	}
}

// kernel returns where to sample and with which weights. Two neighboring pixels are read
// at once by sampling between them. The weights are multiples of 1/255 with the sum 1,
// so that rounding does not make a plain color darker.
func kernel(sigma float64) (offsets, weights []float32) {
	// More is left only if the picture cannot be reduced further, since it has just a few pixels. The weights would be too
	// small for 1/255, and their number has no limit.
	sigma = min(sigma, 64)
	n := int(math.Ceil(2.5 * sigma))
	g := func(i int) float64 { return math.Exp(-float64(i*i) / (2 * sigma * sigma)) }
	var at, w []float64
	at, w = append(at, 0), append(w, g(0))
	for i := 1; i <= n; i += 2 {
		a, b := g(i), g(i+1)
		pos := (float64(i)*a + float64(i+1)*b) / (a + b)
		at, w = append(at, pos, -pos), append(w, a+b, a+b)
	}
	sum := 0.0
	for _, v := range w {
		sum += v
	}
	rest := 255
	for i := len(w) - 1; i >= 0; i-- {
		k := int(math.Round(w[i] / sum * 255))
		if i == 0 {
			k = rest
		}
		rest -= k
		if k > 0 {
			offsets, weights = append(offsets, float32(at[i])), append(weights, float32(k)/255)
		}
	}
	return offsets, weights
}
