// Package scene keeps the retained tree of primitives: boxes, text and images.
// It tracks separately whether layout and painting are out of date, produces
// drawing commands, and dispatches pointer input.
package scene

import (
	"fmt"
	"image"
	"slices"

	"github.com/mcisback/go-react-gui/backend"
	"github.com/mcisback/go-react-gui/geom"
	"github.com/mcisback/go-react-gui/internal/layout"
	"github.com/mcisback/go-react-gui/internal/runtime"
	"github.com/mcisback/go-react-gui/internal/text"
	"github.com/mcisback/go-react-gui/internal/trace"
	"github.com/mcisback/go-react-gui/style"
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

// Paint is an appearance given in Go. Zero values are not set.
type Paint struct {
	Background  backend.Color
	Gradient    Gradient
	BorderColor backend.Color
	TextColor   backend.Color
	Radius      float64
	Shadow      Shadow
	Outline     Outline
	Opacity     float64
}

// States are appearances given in Go for certain states. They are kept apart from
// BoxProps because most boxes have none.
type States struct {
	Hover, Active Paint
	Focus         Paint // while focused through the keyboard
}

func sameStates(a, b *States) bool {
	return a == b || a != nil && b != nil && *a == *b
}

// Meta is what stylesheets know about a primitive.
type Meta struct {
	Name      string
	ID        string
	Classes   []string
	Part      string
	State     style.State // beyond what the scene finds out itself
	Composite bool
	Slot      bool
}

func (m *Meta) equal(o *Meta) bool {
	return m.Name == o.Name && m.ID == o.ID && m.Part == o.Part && m.State == o.State && m.Composite == o.Composite && m.Slot == o.Slot &&
		slices.Equal(m.Classes, o.Classes)
}

// BoxProps are the props of a box. Styles given here have priority over stylesheets.
type BoxProps struct {
	Meta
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
	OnCompose      func(*ComposeEvent)
	OnFocus        func()
	OnBlur         func()
	OnFocusWithin  func(focused bool) // the box or something inside
	// Contents makes the box invisible for layout and styles: its children belong to the box around it.
	Contents bool
	// Label is the name of a box that shows none, and Value what it is set to.
	Label, Value string
	// Min and Max are the limits of a Value that is a number.
	Min, Max float64
	// Row is the place among the Rows of a list, from 1.
	Row, Rows int
	// Secret keeps what the user types out of traces.
	Secret bool
	// OnShortcut receives keys that no box around the focus wanted.
	OnShortcut func(*KeyEvent)
	Scroller   *Scroller // makes the box scroll
	Follow     *Scroller // the first child moves sideways with this one
	Stick      *Scroller // stays at the left edge of the visible area
	Draw       func(*Painter)
	Handle     *FocusHandle // lets the owner focus the box
	Drag       *DragSource  // lets the user drag the box
	Drop       *DropTarget  // accepts what the user drags
}

// TextProps are the props of a run of text. Zero values are taken from the stylesheets.
type TextProps struct {
	Meta
	Text       string
	Font       text.Font
	LineHeight float64
	Align      layout.Align // Start, Center or End
	Color      backend.Color
	Edit       Edit
	MaxLines   int // 0 means not set
}

// ImageProps are the props of an image.
type ImageProps struct {
	Meta
	Layout  layout.Style
	Bitmap  *Bitmap
	Opacity float64 // 0 means not set
	Label   string  // what it shows, for people who cannot see it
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
	// At a position relative to the anchor, for context menus.
	PlaceAt
	// The following refer to the window instead of the anchor.
	PlaceFill
	PlaceCenter
	PlaceTop
	PlaceBottom
	PlaceTopLeft
	PlaceTopRight
	PlaceBottomLeft
	PlaceBottomRight
)

// PortalProps are the props of a node whose children live in another window or
// popup. The box that contains the node is the anchor of a popup.
type PortalProps struct {
	Mode PortalMode
	// Handle belongs to the owner of the portal.
	Handle  any
	ID      string
	Classes []string

	// Windows only.
	Title                string
	Width, Height        int
	MinWidth, MinHeight  int
	FixedSize, Modal     bool
	BehindCurrentWindows bool // do not activate it

	// Popups only.
	Placement  Placement
	Gap        float64
	MatchWidth bool // at least as wide as the anchor
	Passive    bool
	X, Y       float64 // for PlaceAt
	Inside     bool    // never a window of its own
	// Persistent popups leave the keyboard to the window and stay when the user clicks
	// elsewhere.
	Persistent bool
	// Attached popups stay when the user clicks into the popup or window that contains them.
	Attached bool

	// OnClose is called when the user wants to close the window or popup.
	OnClose func()
}

// Context is what primitives learn from the components around them.
type Context struct {
	Theme *style.Theme
	Scope *style.Scope
}

// Node is a retained primitive.
type Node struct {
	Layout   layout.Node
	parent   *Node
	children []*Node
	portals  []*Node // that have this node as anchor

	box    *BoxProps // exactly one of these is set
	text   *TextProps
	image  *ImageProps
	portal *PortalProps

	inner *Scene // of a portal
	scene *Scene // set only for the root of a scene

	pressed bool
	id      uint64 // of its Element, or 0 if it was never described
	styling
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
func (n *Node) Anchor() *Node {
	if n.parent == nil {
		return nil
	}
	return n.parent.holder()
}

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

	text      *text.Engine
	images    images
	panics    func(phase, path string, v any)
	scrollers []*Node
	wanted    *Node                   // to be focused
	mods      backend.Modifiers       // held during the last key event
	follow    *Node                   // whose caret has to become visible
	themes    map[*style.Theme]uint64 // in use, with the version seen last
	system    style.Mode
	styles    int     // changes when all styles have to be computed again
	edits     edits   // of the inspector, which is not part of normal builds
	targets   []*Node // with a DropTarget
	drag      *Drag   // in progress
	described uint64  // the last id of a node

	// Trace reports what the user does. It can be nil.
	Trace *trace.Tracer
	// Where returns the components around a node.
	Where func(n *Node) string
}

var _ runtime.Host = (*Host)(nil)

// NewHost returns a Host. panics receives panics of event handlers.
func NewHost(f *text.Fonts, panics func(phase, path string, v any)) *Host {
	return &Host{text: text.NewEngine(f), images: images{users: map[*Bitmap]int{}}, panics: panics, themes: map[*style.Theme]uint64{}}
}

// FontsChanged forgets how text was laid out.
func (h *Host) FontsChanged() { h.text.Reset() }

// FontsChanged lays out all text again.
func (s *Scene) FontsChanged() {
	var visit func(n *Node)
	visit = func(n *Node) {
		if n.text != nil {
			n.Layout.MarkDirty()
		}
		for _, c := range n.children {
			visit(c)
		}
	}
	visit(s.Root)
	s.paintDirty = true
}

// Scene is the content of one window or popup.
type Scene struct {
	Root *Node

	host        *Host
	w, h        float64
	paintDirty  bool
	scrollStale bool // a Scroller has to move
	hoverStale  bool // the nodes under the pointer may have changed
	moves       int  // counts the changes of the layout and of what is scrolled
	pointer     pointerState
	focus       focusState
	composition composition
	animator
}

// NewScene returns a scene with the given root, which must be a box.
func (h *Host) NewScene(root *Node) *Scene {
	s := &Scene{Root: root, host: h, paintDirty: true}
	root.scene = s
	return s
}

// Create implements runtime.Host.
func (h *Host) Create(kind string, props, context any) runtime.HostNode {
	n := &Node{}
	n.styleDirty = true
	switch p := props.(type) {
	case *BoxProps:
		n.box = p
		n.setMeta(&p.Meta, "box")
		h.bindBox(n)
		if p.Drop != nil {
			h.bindTarget(n)
		}
	case *TextProps:
		n.text = p
		n.setMeta(&p.Meta, "text")
		h.bindText(n)
		n.Layout.Measure = func(c layout.Constraint) geom.Size {
			l := n.layoutText(h.text, c.W)
			return geom.Size{W: l.W, H: l.H}
		}
	case *ImageProps:
		n.image = p
		n.setMeta(&p.Meta, "image")
		h.images.retain(p.Bitmap)
		n.Layout.Measure = n.measureImage
	case *PortalProps:
		n.portal = p
		root := &Node{box: &BoxProps{}}
		root.styleDirty = true
		n.inner = h.NewScene(root)
		n.setPortalMeta()
		h.Portals = append(h.Portals, n)
	default:
		panic(fmt.Sprintf("scene: unknown primitive %q", kind))
	}
	h.SetContext(n, context)
	return n
}

// SetContext implements runtime.Host.
func (h *Host) SetContext(hn runtime.HostNode, context any) {
	n := hn.(*Node)
	n.ctx = context.(*Context)
	n.el.Scope = n.ctx.Scope
	if n.inner != nil {
		n.inner.Root.ctx, n.inner.Root.el.Scope = n.ctx, n.ctx.Scope
		n.inner.Root.restyleAll()
	}
	if _, known := h.themes[n.ctx.Theme]; !known {
		n.ctx.Theme.SetSystemMode(h.system)
		h.themes[n.ctx.Theme] = n.ctx.Theme.Version()
	}
	n.restyleAll()
}

// SetSystemMode tells all themes whether the system appears light or dark.
func (h *Host) SetSystemMode(m style.Mode) {
	h.system = m
	for t := range h.themes {
		t.SetSystemMode(m)
	}
}

// setPortalMeta names the root of the scene behind a portal.
func (n *Node) setPortalMeta() {
	m := &Meta{Name: "window", ID: n.portal.ID, Classes: n.portal.Classes}
	if n.portal.Mode == PopupPortal {
		m.Name = "popup"
	}
	n.inner.Root.el.Detached = n.portal.Mode == WindowPortal
	n.inner.Root.setMeta(m, "")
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
		h.bindBox(n)
		if (o.Drop == nil) != (p.Drop == nil) {
			h.bindTarget(n)
		}
		n.updateMeta(&o.Meta, &p.Meta, "box")
		if o.Draw != nil || p.Draw != nil {
			n.repaint() // functions cannot be compared
		}
		if o.Layout != p.Layout || o.Paint != p.Paint || !sameStates(o.States, p.States) || o.Clip != p.Clip || o.Cursor != p.Cursor {
			n.restyle()
		}
		if p.Disabled != o.Disabled {
			n.setState(style.Disabled, p.Disabled)
			if s := n.Scene(); s != nil {
				s.hoverStale, s.paintDirty = true, true
			}
		}
	case *TextProps:
		o := n.text
		n.text = p
		h.bindText(n)
		if o.Edit != p.Edit {
			n.repaint()
		}
		n.updateMeta(&o.Meta, &p.Meta, "text")
		if o.Text != p.Text || o.MaxLines != p.MaxLines {
			n.Layout.MarkDirty()
			n.repaint()
		}
		if o.Font != p.Font || o.LineHeight != p.LineHeight || o.Align != p.Align || o.Color != p.Color {
			n.restyle()
		}
	case *ImageProps:
		o := n.image
		n.image = p
		n.updateMeta(&o.Meta, &p.Meta, "image")
		if o.Bitmap != p.Bitmap {
			h.images.retain(p.Bitmap)
			h.images.release(o.Bitmap)
			n.Layout.MarkDirty()
			n.repaint()
		}
		if o.Layout != p.Layout || o.Opacity != p.Opacity {
			n.restyle()
		}
	case *PortalProps:
		o := n.portal
		n.portal = p
		if o.ID != p.ID || !slices.Equal(o.Classes, p.Classes) {
			n.setPortalMeta()
			n.inner.Root.restyleAll()
		}
	}
}

// SetChildren implements runtime.Host.
func (h *Host) SetChildren(hn runtime.HostNode, children []runtime.HostNode) {
	n := hn.(*Node)
	if n.inner != nil {
		n = n.inner.Root
	}
	n.children, n.portals = make([]*Node, 0, len(children)), nil
	dirty := false
	for _, c := range children {
		cn := c.(*Node)
		if cn.parent != n {
			cn.parent = n
			cn.adopt()
		}
		dirty = dirty || cn.styleDirty || cn.innerDirty
		if cn.portal == nil {
			n.children = append(n.children, cn)
			continue
		}
		// The content of a portal is elsewhere.
		n.portals = append(n.portals, cn)
		if root := cn.inner.Root; cn.portal.Mode == PopupPortal && root.el.Parent != &n.el {
			root.el.Parent = &n.el
			root.restyleAll()
		}
	}
	if dirty {
		n.markOuter(true)
	}
	n.relink()
	n.repaint()
}

// relink gives the layout the children that are displayed.
func (n *Node) relink() {
	n = n.holder()
	boxes := make([]*layout.Node, 0, len(n.children))
	var add func(children []*Node)
	add = func(children []*Node) {
		for _, c := range children {
			if c.transparent() {
				add(c.children)
			} else if c.shown == nil || !c.shown.Hidden {
				boxes = append(boxes, &c.Layout)
			}
		}
	}
	add(n.children)
	n.Layout.SetChildren(boxes)
}

// transparent reports whether the children of a box belong to the box around it.
func (n *Node) transparent() bool { return n.box != nil && n.box.Contents }

// holder returns the node to which the children of n belong for layout and styles.
func (n *Node) holder() *Node {
	for n.transparent() && n.parent != nil {
		n = n.parent
	}
	return n
}

// adopt tells the styles of a node which element is around it. Ancestors matter for selectors.
func (n *Node) adopt() {
	n.el.Parent = &n.parent.holder().el
	n.restyleAll()
	if n.transparent() {
		for _, c := range n.children {
			c.adopt()
		}
	}
}

// Remove implements runtime.Host.
func (h *Host) Remove(hn runtime.HostNode) {
	n := hn.(*Node)
	if s := n.Scene(); s != nil {
		s.forget(n)
		s.stop(n)
		s.paintDirty = true
	}
	if n.box != nil && n.box.Scroller != nil {
		h.scrollers = slices.DeleteFunc(h.scrollers, func(o *Node) bool { return o == n })
	}
	if n.box != nil && n.box.Follow != nil {
		s := n.box.Follow
		s.followers = slices.DeleteFunc(s.followers, func(o *Node) bool { return o == n })
	}
	if n.box != nil && n.box.Stick != nil {
		s := n.box.Stick
		s.stuck = slices.DeleteFunc(s.stuck, func(o *Node) bool { return o == n })
	}
	if n.box != nil && n.box.Drop != nil {
		h.targets = slices.DeleteFunc(h.targets, func(o *Node) bool { return o == n })
	}
	if n.image != nil {
		h.images.release(n.image.Bitmap)
	}
	if n.portal != nil {
		h.Portals = slices.DeleteFunc(h.Portals, func(o *Node) bool { return o == n })
	}
	h.edits.forget(n)
	n.parent, n.el.Parent = nil, nil
}

// Resize sets the size of the window.
func (s *Scene) Resize(w, h float64) {
	if s.w != w || s.h != h {
		s.w, s.h = w, h
		s.Root.Layout.MarkDirty()
	}
}

// Natural returns the size that the content takes if it may be up to maxW wide.
func (s *Scene) Natural(maxW float64) geom.Size {
	s.updateStyles()
	return layout.Natural(&s.Root.Layout, maxW)
}

// Repaint requests to paint the scene again.
func (s *Scene) Repaint() { s.paintDirty = true }

// Dirty reports whether the scene has to be laid out or painted.
func (s *Scene) Dirty() bool {
	return s.paintDirty || s.hoverStale || s.Root.Layout.Dirty() || s.Root.styleDirty || s.Root.innerDirty
}

// UpdateLayout brings styles and layout up to date and reports whether the scene has to be
// painted again.
func (s *Scene) UpdateLayout() (repaint bool) {
	s.updateStyles()
	if s.Root.Layout.Dirty() {
		layout.Compute(&s.Root.Layout, s.w, s.h)
		s.placeScrolled()
		s.paintDirty = true
		s.moves++
		s.hoverStale = true // content may have moved under a resting pointer
	}
	if s.scrollStale {
		s.scrollStale, s.hoverStale = false, true
		s.moves++
		s.placeScrolled()
	}
	s.revealCaret()
	if s.hoverStale {
		s.hoverStale = false
		s.refreshHover()
		// Hovering may have changed styles, though rarely the layout.
		s.updateStyles()
		if s.Root.Layout.Dirty() {
			layout.Compute(&s.Root.Layout, s.w, s.h)
			s.placeScrolled()
		}
	}
	return s.paintDirty
}
