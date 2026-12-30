// Package scene keeps the retained tree of primitives: boxes, text and images.
// It tracks separately whether layout and painting are out of date, produces
// drawing commands, and dispatches pointer input.
package scene

import (
	"fmt"
	"image"
	"math"
	"slices"

	"github.com/mcisback/go-react-gui/backend"
	"github.com/mcisback/go-react-gui/geom"
	"github.com/mcisback/go-react-gui/internal/layout"
	"github.com/mcisback/go-react-gui/internal/runtime"
	"github.com/mcisback/go-react-gui/internal/text"
)

// Names of the primitives.
const (
	BoxKind   = "box"
	TextKind  = "text"
	ImageKind = "image"
	// PortalKind leads to a scene of its own.
	PortalKind = "portal"
)

// Bitmap is an image together with the identity under which its texture is
// shared by all nodes that show it.
type Bitmap struct{ Img image.Image }

// Gradient is a linear gradient over a box. The zero Gradient means "not set".
type Gradient struct {
	From, To   backend.Color
	Horizontal bool // left to right instead of top to bottom
}

// Shadow is a soft shadow behind a box. The zero Shadow means "not set".
type Shadow struct {
	Color            backend.Color
	OffsetX, OffsetY float64
	Blur             float64
}

// Outline is a line around a box that takes up no space. The zero Outline
// means "not set".
type Outline struct {
	Color  backend.Color
	Width  float64
	Offset float64 // distance from the box
}

// Paint is the part of a box's appearance that does not influence layout.
type Paint struct {
	Background  backend.Color
	Gradient    Gradient
	BorderColor backend.Color
	TextColor   backend.Color // inherited by the text inside
	Radius      float64
	Shadow      Shadow
	Outline     Outline
	Opacity     float64 // 0 means not set
}

// merge returns p with the values that are set in o.
func (p Paint) merge(o Paint) Paint {
	if o.Background.IsSet() {
		p.Background, p.Gradient = o.Background, Gradient{}
	}
	if o.Gradient != (Gradient{}) {
		p.Gradient = o.Gradient
	}
	if o.BorderColor.IsSet() {
		p.BorderColor = o.BorderColor
	}
	if o.TextColor.IsSet() {
		p.TextColor = o.TextColor
	}
	if o.Radius != 0 {
		p.Radius = o.Radius
	}
	if o.Shadow != (Shadow{}) {
		p.Shadow = o.Shadow
	}
	if o.Outline != (Outline{}) {
		p.Outline = o.Outline
	}
	if o.Opacity != 0 {
		p.Opacity = o.Opacity
	}
	return p
}

// States holds the changes to the paint of a box in certain states. It is kept
// apart from BoxProps because most boxes have none.
type States struct {
	Hover, Active Paint
	Focus         Paint // while focused through the keyboard
}

func sameStates(a, b *States) bool {
	return a == b || a != nil && b != nil && *a == *b
}

// BoxProps are the props of a box.
type BoxProps struct {
	Layout         layout.Style
	Paint          Paint
	States         *States // nil if the box always looks the same
	Clip           bool
	Cursor         backend.Cursor
	Focusable      bool
	Disabled       bool // the box and its contents ignore pointer input
	OnClick        func(*PointerEvent)
	OnPointerDown  func(*PointerEvent)
	OnPointerUp    func(*PointerEvent)
	OnPointerMove  func(*PointerEvent)
	OnPointerEnter func(*PointerEvent)
	OnPointerLeave func(*PointerEvent)
	OnScroll       func(*ScrollEvent)
	OnKeyDown      func(*KeyEvent)
	OnKeyUp        func(*KeyEvent)
	OnText         func(*TextEvent)
	OnFocus        func()
	OnBlur         func()
}

// TextProps are the props of a run of text.
type TextProps struct {
	Layout     layout.Style
	Text       string
	Font       text.Font
	LineHeight float64
	Align      layout.Align  // Start, Center or End
	Color      backend.Color // wins over an inherited color
	Fallback   backend.Color // used if no color is inherited
}

// ImageProps are the props of an image.
type ImageProps struct {
	Layout  layout.Style
	Bitmap  *Bitmap
	Opacity float64 // 0 means not set
}

// PortalMode selects what a portal opens.
type PortalMode uint8

const (
	WindowPortal PortalMode = iota
	PopupPortal
)

// Placement is where a popup goes relative to its anchor.
type Placement uint8

const (
	PlaceBelow Placement = iota
	PlaceAbove
	PlaceRight
	PlaceLeft
)

// PortalProps are the props of a node whose children live in another window or
// popup. The box that contains the node is the anchor of a popup.
type PortalProps struct {
	Mode PortalMode
	// Handle belongs to the owner of the portal.
	Handle any

	// Windows only.
	Title               string
	Width, Height       int
	MinWidth, MinHeight int
	FixedSize, Modal    bool

	// Popups only.
	Placement  Placement
	Gap        float64
	MatchWidth bool // at least as wide as the anchor
	Passive    bool

	// OnClose is called when the user wants to close the window or popup.
	OnClose func()
}

// Node is a retained primitive.
type Node struct {
	Layout   layout.Node
	parent   *Node
	children []*Node

	box    *BoxProps // exactly one of these is set
	text   *TextProps
	image  *ImageProps
	portal *PortalProps

	inner *Scene // of a portal
	scene *Scene // set only for the root of a scene

	hovered, pressed bool
}

// Portal returns the props and the content of a portal node.
func (n *Node) Portal() (*PortalProps, *Scene) { return n.portal, n.inner }

// Scene returns the scene that contains the node, or nil.
func (n *Node) Scene() *Scene {
	for n.parent != nil {
		n = n.parent
	}
	return n.scene
}

// Bounds returns the position of the node in its scene.
func (n *Node) Bounds() geom.Rect {
	r := n.Layout.Rect
	for p := n.parent; p != nil; p = p.parent {
		r.X += p.Layout.Rect.X
		r.Y += p.Layout.Rect.Y
	}
	return r
}

// Anchor returns the box around a portal.
func (n *Node) Anchor() *Node { return n.parent }

func (n *Node) repaint() {
	if s := n.Scene(); s != nil {
		s.paintDirty = true
	}
}

// Host creates nodes for the component runtime. The nodes of one runtime can be
// spread over several scenes.
type Host struct {
	// Portals are the existing portals in the order of their creation.
	Portals []*Node

	text   *text.Engine
	images images
	panics func(phase string, v any)
}

var _ runtime.Host = (*Host)(nil)

// NewHost returns a Host. panics receives panics of event handlers.
func NewHost(f *text.Fonts, panics func(phase string, v any)) *Host {
	return &Host{text: text.NewEngine(f), images: images{users: map[*Bitmap]int{}}, panics: panics}
}

// Scene is the content of one window or popup.
type Scene struct {
	Root *Node

	host       *Host
	w, h       float64
	paintDirty bool
	hoverStale bool // the nodes under the pointer may have changed
	pointer    pointerState
	focus      focusState
}

// NewScene returns a scene with the given root, which must be a box.
func (h *Host) NewScene(root *Node) *Scene {
	s := &Scene{Root: root, host: h, paintDirty: true}
	root.scene = s
	return s
}

// Create implements runtime.Host.
func (h *Host) Create(kind string, props any) runtime.HostNode {
	n := &Node{}
	switch p := props.(type) {
	case *BoxProps:
		n.box, n.Layout.Style = p, p.Layout
	case *TextProps:
		n.text, n.Layout.Style = p, p.Layout
		n.Layout.Measure = func(c layout.Constraint) geom.Size {
			l := h.text.Layout(n.text.Text, n.text.Font, n.text.LineHeight, c.W)
			return geom.Size{W: l.W, H: l.H}
		}
	case *ImageProps:
		n.image, n.Layout.Style = p, p.Layout
		h.images.retain(p.Bitmap)
		n.Layout.Measure = n.measureImage
	case *PortalProps:
		n.portal = p
		n.inner = h.NewScene(&Node{box: &BoxProps{}})
		h.Portals = append(h.Portals, n)
	default:
		panic(fmt.Sprintf("scene: unknown primitive %q", kind))
	}
	return n
}

// measureImage keeps the aspect ratio when one side is given.
func (n *Node) measureImage(c layout.Constraint) geom.Size {
	if n.image.Bitmap == nil || n.image.Bitmap.Img == nil {
		return geom.Size{}
	}
	b := n.image.Bitmap.Img.Bounds()
	w, h := float64(b.Dx()), float64(b.Dy())
	if w == 0 || h == 0 {
		return geom.Size{}
	}
	switch {
	case c.ExactW:
		return geom.Size{W: c.W, H: c.W * h / w}
	case c.ExactH:
		return geom.Size{W: c.H * w / h, H: c.H}
	case w > c.W:
		return geom.Size{W: c.W, H: c.W * h / w}
	}
	return geom.Size{W: w, H: h}
}

// Update implements runtime.Host. It invalidates only what the change affects.
func (h *Host) Update(hn runtime.HostNode, props any) {
	n := hn.(*Node)
	switch p := props.(type) {
	case *BoxProps:
		o := n.box
		n.box = p
		if o.Paint != p.Paint || !sameStates(o.States, p.States) || o.Clip != p.Clip {
			n.repaint()
		}
		if p.Disabled != o.Disabled {
			if s := n.Scene(); s != nil {
				s.hoverStale, s.paintDirty = true, true
			}
		}
		n.setStyle(p.Layout)
	case *TextProps:
		o := n.text
		if *o == *p {
			return
		}
		n.text = p
		if o.Text != p.Text || o.Font != p.Font || o.LineHeight != p.LineHeight {
			n.Layout.MarkDirty()
		}
		n.setStyle(p.Layout)
		n.repaint()
	case *ImageProps:
		o := n.image
		if *o == *p {
			return
		}
		n.image = p
		if o.Bitmap != p.Bitmap {
			h.images.retain(p.Bitmap)
			h.images.release(o.Bitmap)
			n.Layout.MarkDirty()
		}
		n.setStyle(p.Layout)
		n.repaint()
	case *PortalProps:
		n.portal = p
	}
}

func (n *Node) setStyle(st layout.Style) {
	if n.Layout.Style == st {
		return
	}
	n.Layout.Style = st
	n.Layout.MarkDirty()
	// Margin, size and alignment are read by the parent, which MarkDirty
	// has invalidated as an ancestor.
}

// SetChildren implements runtime.Host.
func (h *Host) SetChildren(hn runtime.HostNode, children []runtime.HostNode) {
	n := hn.(*Node)
	if n.inner != nil {
		n = n.inner.Root
	}
	n.children = make([]*Node, 0, len(children))
	boxes := make([]*layout.Node, 0, len(children))
	for _, c := range children {
		cn := c.(*Node)
		cn.parent = n
		if cn.portal == nil { // the content of a portal is elsewhere
			n.children, boxes = append(n.children, cn), append(boxes, &cn.Layout)
		}
	}
	n.Layout.SetChildren(boxes)
	n.repaint()
}

// Remove implements runtime.Host.
func (h *Host) Remove(hn runtime.HostNode) {
	n := hn.(*Node)
	if s := n.Scene(); s != nil {
		s.forget(n)
		s.paintDirty = true
	}
	if n.image != nil {
		h.images.release(n.image.Bitmap)
	}
	if n.portal != nil {
		h.Portals = slices.DeleteFunc(h.Portals, func(o *Node) bool { return o == n })
	}
	n.parent = nil
}

// Resize sets the size of the window.
func (s *Scene) Resize(w, h float64) {
	if s.w != w || s.h != h {
		s.w, s.h = w, h
		s.Root.Layout.MarkDirty()
	}
}

// Natural returns the size that the content takes if it may be up to maxW wide.
func (s *Scene) Natural(maxW float64) geom.Size { return layout.Natural(&s.Root.Layout, maxW) }

// Repaint requests to paint the scene again.
func (s *Scene) Repaint() { s.paintDirty = true }

// Dirty reports whether the scene has to be laid out or painted.
func (s *Scene) Dirty() bool { return s.paintDirty || s.hoverStale || s.Root.Layout.Dirty() }

// UpdateLayout brings the layout up to date and reports whether the scene has to be
// painted again.
func (s *Scene) UpdateLayout() (repaint bool) {
	if s.Root.Layout.Dirty() {
		layout.Compute(&s.Root.Layout, s.w, s.h)
		s.paintDirty = true
		s.hoverStale = true // content may have moved under a resting pointer
	}
	if s.hoverStale {
		s.hoverStale = false
		s.refreshHover()
	}
	return s.paintDirty
}

type inherited struct {
	clip    geom.Rect
	opacity float64
	color   backend.Color
}

type painter struct {
	scene  *Scene
	canvas *Canvas
}

func (p *painter) node(n *Node, x, y float64, in inherited) {
	r := n.Layout.Rect
	r.X += x
	r.Y += y
	switch {
	case n.box != nil:
		p.box(n, r, in)
	case n.text != nil:
		p.text(n, r, in)
	case n.image != nil:
		if n.image.Opacity != 0 {
			in.opacity *= n.image.Opacity
		}
		if !visible(r, in.clip) {
			return
		}
		if t, source := p.canvas.texture(n.image.Bitmap); t != 0 {
			p.canvas.add(backend.Command{
				Kind: backend.KindImage, Rect: contentRect(n, r), Texture: t, Source: source,
				Color: backend.Color{R: 255, G: 255, B: 255, A: 255}.Fade(in.opacity),
			})
		}
	}
}

func visible(r, clip geom.Rect) bool { return !r.Intersect(clip).Empty() }

func contentRect(n *Node, r geom.Rect) geom.Rect {
	st := &n.Layout.Style
	r = r.Inset(st.Border)
	return geom.Rect{
		X: r.X + st.Padding.Left, Y: r.Y + st.Padding.Top,
		W: r.W - st.Padding.Horizontal(), H: r.H - st.Padding.Vertical(),
	}
}

func (p *painter) box(n *Node, r geom.Rect, in inherited) {
	b := n.box
	paint := b.Paint
	if b.States != nil && !b.Disabled {
		if n.hovered {
			paint = paint.merge(b.States.Hover)
			if n.pressed {
				paint = paint.merge(b.States.Active)
			}
		}
		if p.scene.focus.node == n && p.scene.focus.visible {
			paint = paint.merge(b.States.Focus)
		}
	}
	if paint.Opacity != 0 {
		in.opacity *= paint.Opacity
	}
	if paint.TextColor.IsSet() {
		in.color = paint.TextColor
	}

	if sh := paint.Shadow; sh.Color.A > 0 {
		sr := r
		sr.X += sh.OffsetX
		sr.Y += sh.OffsetY
		if visible(sr.Inset(-sh.Blur), in.clip) {
			p.canvas.add(backend.Command{
				Kind: backend.KindShadow, Rect: sr, Radius: paint.Radius, Width: sh.Blur, Color: sh.Color.Fade(in.opacity),
			})
		}
	}
	if visible(r, in.clip) {
		if g := paint.Gradient; g != (Gradient{}) {
			angle := 180.0
			if g.Horizontal {
				angle = 90
			}
			p.canvas.add(backend.Command{
				Kind: backend.KindFill, Rect: r, Radius: paint.Radius, Color: backend.Color{A: 255},
				Gradient: &backend.Gradient{Angle: angle, Stops: []backend.GradientStop{
					{Color: g.From.Fade(in.opacity)}, {Color: g.To.Fade(in.opacity), At: 1},
				}},
			})
		} else if paint.Background.A > 0 {
			p.canvas.add(backend.Command{
				Kind: backend.KindFill, Rect: r, Radius: paint.Radius, Color: paint.Background.Fade(in.opacity),
			})
		}
		if w := b.Layout.Border; w > 0 && paint.BorderColor.A > 0 {
			p.canvas.add(backend.Command{
				Kind: backend.KindStroke, Rect: r, Radius: paint.Radius, Width: w, Color: paint.BorderColor.Fade(in.opacity),
			})
		}
	}

	if o := paint.Outline; o.Width > 0 && o.Color.A > 0 {
		grow := o.Offset + o.Width
		if or := r.Inset(-grow); visible(or, in.clip) {
			p.canvas.add(backend.Command{
				Kind: backend.KindStroke, Rect: or, Radius: paint.Radius + grow, Width: o.Width, Color: o.Color.Fade(in.opacity),
			})
		}
	}

	outer := in.clip
	if b.Clip {
		in.clip = in.clip.Intersect(r.Inset(b.Layout.Border))
		if in.clip.Empty() {
			return
		}
		p.canvas.add(backend.Command{Kind: backend.KindClip, Rect: in.clip})
	}
	for _, c := range n.children {
		p.node(c, r.X, r.Y, in)
	}
	if b.Clip {
		p.canvas.add(backend.Command{Kind: backend.KindClip, Rect: outer})
	}
}

func (p *painter) text(n *Node, r geom.Rect, in inherited) {
	t := n.text
	color := t.Color
	if !color.IsSet() {
		color = in.color
	}
	if !color.IsSet() {
		color = t.Fallback
	}
	color = color.Fade(in.opacity)
	if color.A == 0 {
		return
	}
	content := contentRect(n, r)
	l := p.scene.host.text.Layout(t.Text, t.Font, t.LineHeight, content.W)
	for i, line := range l.Lines {
		lr := geom.Rect{X: content.X, Y: content.Y + float64(i)*l.LineHeight, W: line.Width, H: l.LineHeight}
		switch t.Align {
		case layout.AlignCenter:
			lr.X += (content.W - line.Width) / 2
		case layout.AlignEnd:
			lr.X += content.W - line.Width
		}
		// Glyphs may reach a little beyond their line.
		if line.Text == "" || !visible(lr.Inset(-math.Ceil(t.Font.Size/2)), in.clip) {
			continue
		}
		baseline := lr.Y + l.Baseline
		lr.Y, lr.H = baseline-l.Ascent, l.Ascent+l.Descent
		p.canvas.text(lr, baseline, line, t.Font.Size, color)
	}
}
