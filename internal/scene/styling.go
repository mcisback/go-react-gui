package scene

import (
	"math"
	"slices"
	"time"

	"github.com/mcisback/go-react-gui/backend"
	"github.com/mcisback/go-react-gui/internal/layout"
	"github.com/mcisback/go-react-gui/internal/text"
	"github.com/mcisback/go-react-gui/style"
)

// styling is the part of a Node that concerns its style.
//
// A node is restyled only if something changed that its style depends on: its own
// names or states, those of an ancestor that a selector mentions, inherited
// properties, the theme, or a media query.
type styling struct {
	ctx *Context
	el  style.Element

	look  *style.Computed // from stylesheets and Go
	shown *style.Computed // look, or what an animation currently makes of it
	// States on which the style of this node, and of nodes inside, depends.
	own, inner style.State

	styleDirty bool
	allDirty   bool // and so are all nodes inside
	innerDirty bool // some node inside is dirty

	motion *motion
}

func (n *Node) setMeta(m *Meta, name string) {
	n.el.Name, n.el.ID, n.el.Classes, n.el.Part, n.el.Composite, n.el.Slot = m.Name, m.ID, m.Classes, m.Part, m.Composite, m.Slot
	if n.el.Name == "" {
		n.el.Name = name
	}
	const own = style.Hover | style.Active | style.Focus | style.FocusVisible | style.FocusWithin | style.Disabled | style.Dragging | style.DropReady | style.DropOver
	n.el.State = n.el.State&own | m.State&^own
	if n.box != nil && n.box.Disabled {
		n.el.State |= style.Disabled
	}
}

func (n *Node) updateMeta(old, new *Meta, name string) {
	if old.equal(new) {
		return
	}
	before := n.el.State
	named := old.Name != new.Name || old.ID != new.ID || old.Part != new.Part || old.Composite != new.Composite || old.Slot != new.Slot || !slices.Equal(old.Classes, new.Classes)
	n.setMeta(new, name)
	if named {
		n.restyleAll()
	} else {
		n.stateChanged(before ^ n.el.State)
	}
}

// restyle marks the node to get its style computed again.
func (n *Node) restyle() {
	if !n.styleDirty {
		n.styleDirty = true
		n.markOuter(false)
	}
}

// restyleAll also marks everything inside.
func (n *Node) restyleAll() {
	n.styleDirty, n.allDirty = true, true
	n.markOuter(false)
}

// markOuter tells the ancestors that there is something to do inside.
func (n *Node) markOuter(self bool) {
	if self {
		if n.innerDirty {
			return
		}
		n.innerDirty = true
	}
	for p := n.parent; p != nil && !p.innerDirty; p = p.parent {
		p.innerDirty = true
	}
}

func (n *Node) setState(st style.State, on bool) {
	before := n.el.State
	if on {
		n.el.State |= st
	} else {
		n.el.State &^= st
	}
	if changed := before ^ n.el.State; changed != 0 {
		n.stateChanged(changed)
	}
}

func (n *Node) stateChanged(changed style.State) {
	if n.styling.inner&changed != 0 {
		n.restyleAll()
	} else if n.own&changed != 0 || n.box != nil && n.box.States != nil && changed&(style.Hover|style.Active|style.FocusVisible|style.Disabled) != 0 {
		n.restyle()
	}
}

// displayed reports whether neither the node nor one around it is hidden.
func (n *Node) displayed() bool {
	for ; n != nil; n = n.parent {
		if n.shown != nil && n.shown.Hidden {
			return false
		}
	}
	return true
}

// updateStyles computes the styles of all marked nodes.
func (s *Scene) updateStyles() {
	h := s.host
	for t, v := range h.themes {
		if now := t.Version(); now != v {
			h.themes[t] = now
			h.styles++
		}
	}
	if s.styles != h.styles {
		s.styles = h.styles
		s.Root.restyleAll()
	}
	if s.window != s.styledFor {
		for t := range h.themes {
			if !t.SameMedia(s.window, s.styledFor) {
				s.Root.restyleAll()
				break
			}
		}
		s.styledFor = s.window
	}
	if !s.Root.styleDirty && !s.Root.innerDirty {
		return
	}
	var parent *style.Computed
	var theme *style.Theme
	if a := s.Root.el.Parent; a != nil && s.anchor != nil && s.anchor.look != nil {
		parent, theme = s.anchor.look, s.anchor.ctx.Theme
	}
	s.applyStyles(s.Root, parent, theme, false)
}

// SetWindow sets the size of the window that media queries refer to.
func (s *Scene) SetWindow(w, h float64) { s.window = style.Window{Width: w, Height: h} }

func (s *Scene) applyStyles(n *Node, parent *style.Computed, theme *style.Theme, all bool) {
	all = all || n.allDirty
	children := all
	if n.styleDirty || all {
		s.Restyled++
		n.styleDirty, n.allDirty = false, false
		boundary := n.ctx.Theme != theme
		if boundary {
			theme = n.ctx.Theme
			parent = theme.Root(s.window)
		}
		var c *style.Computed
		c, n.own, n.styling.inner = theme.Compute(&n.el, s.window, parent)
		look := s.host.edits.apply(n, n.withExplicit(c, parent), c, parent)
		if boundary && !look.ColorSet {
			// Text takes its color from the box around it when it is painted, but
			// that box has another theme.
			x := *look
			x.ColorSet = true
			look = &x
		}
		if n.look == nil || !style.SameInherited(n.look, look) {
			children = true
		}
		s.setLook(n, look)
	}
	if !children && !n.innerDirty {
		return
	}
	n.innerDirty = false
	for _, c := range n.children {
		if children && !c.styleDirty {
			c.styleDirty = true
		}
		s.applyStyles(c, n.look, n.ctx.Theme, all)
	}
	for _, p := range n.portals {
		p.styleDirty, p.allDirty = false, false
		if children && p.portal.Mode == PopupPortal {
			p.inner.anchor = n
			p.inner.Root.restyle()
			if all {
				p.inner.Root.restyleAll()
			}
		}
		p.inner.anchor = n
	}
}

// withExplicit applies the styles given in Go, which have the highest priority.
func (n *Node) withExplicit(c, parent *style.Computed) *style.Computed {
	switch {
	case n.box != nil:
		b := n.box
		// accent-color colors the indicator of a checked control.
		accent := backend.Color{}
		if n.el.Part == "indicator" && n.el.State&(style.Checked|style.Indeterminate) != 0 {
			accent = parent.AccentColor
		}
		if b.Layout == (layout.Style{}) && b.Paint == (Paint{}) && b.States == nil && !b.Clip && b.Cursor == backend.CursorAuto && !accent.IsSet() {
			return c
		}
		x := *c
		if accent.IsSet() {
			x.Background, x.BorderColor, x.Gradient, x.BorderImage = accent, accent, nil, nil
		}
		x.Layout = mergeLayout(c.Layout, b.Layout)
		x.Clip = c.Clip || b.Clip
		if b.Cursor != backend.CursorAuto {
			x.Cursor = b.Cursor
		}
		b.Paint.apply(&x)
		if st := n.el.State; b.States != nil && st&style.Disabled == 0 {
			if st&style.Hover != 0 {
				b.States.Hover.apply(&x)
			}
			if st&style.Active != 0 {
				b.States.Active.apply(&x)
			}
			if st&style.FocusVisible != 0 {
				b.States.Focus.apply(&x)
			}
		}
		return &x
	case n.text != nil:
		t := n.text
		if t.Font == (text.Font{}) && t.LineHeight == 0 && t.Align == layout.AlignAuto && !t.Color.IsSet() {
			return c
		}
		x := *c
		if t.Font.Family != "" {
			x.Text.Family = t.Font.Family
		}
		if t.Font.Size != 0 {
			x.Text.Size = t.Font.Size
		}
		if t.Font.Weight != 0 {
			x.Text.Weight = t.Font.Weight
		}
		if t.Font.Italic {
			x.Text.Italic = true
		}
		if t.LineHeight != 0 {
			x.Text.LineHeight = t.LineHeight
		}
		if t.Align != layout.AlignAuto {
			x.Text.Align = t.Align
		}
		if t.Color.IsSet() {
			x.Text.Color, x.ColorSet = t.Color, true
		}
		return &x
	case n.image != nil:
		if n.image.Layout == (layout.Style{}) && n.image.Opacity == 0 {
			return c
		}
		x := *c
		x.Layout = mergeLayout(c.Layout, n.image.Layout)
		if n.image.Opacity != 0 {
			x.Opacity = n.image.Opacity
		}
		return &x
	}
	return c
}

func (p *Paint) apply(c *style.Computed) {
	if p.Background.IsSet() {
		c.Background, c.Gradient = p.Background, nil
	}
	if p.Gradient != (Gradient{}) {
		g := &backend.Gradient{Angle: 180, Stops: []backend.GradientStop{{Color: p.Gradient.From}, {Color: p.Gradient.To, At: 1}}}
		if p.Gradient.Horizontal {
			g.Angle = 90
		}
		c.Gradient = g
	}
	if p.BorderColor.IsSet() {
		c.BorderColor, c.BorderImage = p.BorderColor, nil
	}
	if p.TextColor.IsSet() {
		c.Text.Color, c.ColorSet = p.TextColor, true
	}
	if p.Radius != 0 {
		c.Radius = p.Radius
	}
	if s := p.Shadow; s != (Shadow{}) {
		c.Shadows = []style.BoxShadow{{X: s.OffsetX, Y: s.OffsetY, Blur: s.Blur, Color: s.Color}}
	}
	if o := p.Outline; o != (Outline{}) {
		c.OutlineColor, c.OutlineWidth, c.OutlineOffset = o.Color, o.Width, o.Offset
	}
	if p.Opacity != 0 {
		c.Opacity = p.Opacity
	}
}

// mergeLayout returns a with the values that are set in b.
func mergeLayout(a, b layout.Style) layout.Style {
	set(&a.Direction, b.Direction)
	set(&a.Justify, b.Justify)
	set(&a.Align, b.Align)
	set(&a.AlignSelf, b.AlignSelf)
	set(&a.Gap, b.Gap)
	set(&a.Padding, b.Padding)
	set(&a.Margin, b.Margin)
	set(&a.Border, b.Border)
	set(&a.Sides, b.Sides)
	set(&a.Width, b.Width)
	set(&a.Height, b.Height)
	set(&a.MinWidth, b.MinWidth)
	set(&a.MinHeight, b.MinHeight)
	set(&a.MaxWidth, b.MaxWidth)
	set(&a.MaxHeight, b.MaxHeight)
	set(&a.Basis, b.Basis)
	set(&a.Grow, b.Grow)
	set(&a.Shrink, b.Shrink)
	set(&a.Wrap, b.Wrap)
	set(&a.Fit, b.Fit)
	set(&a.Columns, b.Columns)
	set(&a.MinColumn, b.MinColumn)
	set(&a.Span, b.Span)
	set(&a.Aspect, b.Aspect)
	set(&a.Absolute, b.Absolute)
	set(&a.Top, b.Top)
	set(&a.Right, b.Right)
	set(&a.Bottom, b.Bottom)
	set(&a.Left, b.Left)
	set(&a.ScrollX, b.ScrollX)
	var none layout.Dimension
	a.Set.Width, a.Set.Height = b.Width != none, b.Height != none
	a.Set.Basis, a.Set.Grow = b.Basis != none, b.Grow != 0
	return a
}

func set[T comparable](dst *T, v T) {
	var zero T
	if v != zero {
		*dst = v
	}
}

// show makes c visible and invalidates what depends on it.
func (s *Scene) show(n *Node, c *style.Computed) {
	old := n.shown
	n.shown = c
	s.paintDirty = true
	if n.Layout.Style != c.Layout {
		n.Layout.Style = c.Layout
		n.Layout.MarkDirty()
	}
	if (old != nil && old.Hidden) != c.Hidden {
		if n.parent != nil {
			n.parent.relink()
		}
		s.hoverStale = true
	}
	if n.text != nil && old != nil {
		a, b := old.Text, c.Text
		a.Color, a.Align, b.Color, b.Align = backend.Color{}, 0, backend.Color{}, 0
		if a != b {
			n.Layout.MarkDirty()
		}
	}
}

func (n *Node) font() (f text.Font, lineHeight float64) {
	if n.shown == nil {
		return text.Font{Size: 14}, 0
	}
	t := &n.shown.Text
	return text.Font{Family: t.Family, Size: t.Size, Weight: t.Weight, Italic: t.Italic}, t.LineHeight
}

func (n *Node) maxLines() int {
	if n.text.MaxLines != 0 || n.shown == nil {
		return n.text.MaxLines
	}
	return n.shown.LineClamp
}

func (n *Node) layoutText(e *text.Engine, maxW float64) *text.Layout {
	f, lh := n.font()
	if ed := &n.text.Edit; ed.Editor != nil {
		if !ed.Multi {
			return n.layoutLine(e, n.text.Text)
		}
		maxW -= 2 // room for the caret at the end
	}
	return e.Layout(n.text.Text, f, lh, maxW, n.maxLines())
}

// animator runs all transitions and animations of a scene. There is no goroutine or
// timer per animation: every frame advances all of them, and frames are requested only
// while something moves.
type animator struct {
	// Restyled counts computed styles, for tests and measurements.
	Restyled int

	styles            int // of Host, when the styles were computed
	window, styledFor style.Window
	anchor            *Node // around a popup
	now               time.Time
	moving            []*Node
}

// motion are the animations of a node.
type motion struct {
	transitions []transition
	animations  []playing
	buffer      style.Computed // shown while moving
}

type transition struct {
	prop     style.Prop
	from, to *style.Computed
	start    time.Time // after the delay
	duration time.Duration
	easing   style.Easing
}

type playing struct {
	style.Animation
	start  time.Time
	frames []frame
	props  []style.Prop
}

type frame struct {
	at    float64
	style *style.Computed
	props []style.Prop
}

func ms(v float32) time.Duration { return time.Duration(float64(v) * float64(time.Millisecond)) }

// setLook changes the style of a node, gradually if it has transitions.
func (s *Scene) setLook(n *Node, look *style.Computed) {
	old, before := n.look, n.shown
	n.look = look
	if old == look && n.motion == nil {
		return
	}
	still := s.now.IsZero() || n.ctx.Theme.ReducedMotion()
	if old != nil && old != look && !still && !old.Hidden && !look.Hidden {
		for _, t := range look.Transitions {
			if t.Prop != style.PropNone {
				s.transition(n, t, t.Prop, old, before)
				continue
			}
			for _, p := range style.Animatable {
				s.transition(n, t, p, old, before)
			}
		}
	}
	if n.motion != nil {
		// Transitions whose property has another target now are over.
		n.motion.transitions = slices.DeleteFunc(n.motion.transitions, func(t transition) bool { return !style.Same(t.to, look, t.prop) })
	}
	s.setAnimations(n, old, still)
	if n.motion == nil {
		s.show(n, look)
	} else {
		s.advance(n)
	}
}

func (s *Scene) transition(n *Node, t style.Transition, p style.Prop, old, before *style.Computed) {
	if t.Duration+t.Delay <= 0 || style.Same(old, n.look, p) {
		return
	}
	m := s.move(n)
	// Interrupted transitions continue from where they are.
	from := *before
	m.transitions = slices.DeleteFunc(m.transitions, func(x transition) bool { return x.prop == p })
	m.transitions = append(m.transitions, transition{p, &from, n.look, s.now.Add(ms(t.Delay)), ms(t.Duration), t.Easing})
}

func (s *Scene) move(n *Node) *motion {
	if n.motion == nil {
		n.motion = &motion{}
		s.moving = append(s.moving, n)
	}
	return n.motion
}

// setAnimations starts new animations and keeps those that are already running.
func (s *Scene) setAnimations(n *Node, old *style.Computed, still bool) {
	if len(n.look.Animations) == 0 {
		if n.motion != nil {
			n.motion.animations = nil
		}
		return
	}
	var running []playing
	if n.motion != nil {
		running = n.motion.animations
	}
	// Animations that are over do not start again, but some keep their last state.
	over := old != nil && slices.Equal(old.Animations, n.look.Animations) && len(running) == 0
	if over && !slices.ContainsFunc(n.look.Animations, func(a style.Animation) bool { return a.Forwards }) {
		return
	}
	var list []playing
	for _, a := range n.look.Animations {
		if still {
			// Without motion, only the final state counts.
			a.Delay, a.Duration = 0, 0
			if a.Iterations < 0 {
				continue
			}
		}
		k := n.ctx.Theme.Keyframes(a.Name, n.ctx.Scope)
		if k == nil {
			continue
		}
		p := playing{Animation: a, start: s.now.Add(ms(a.Delay))}
		if i := slices.IndexFunc(running, func(r playing) bool { return r.Name == a.Name }); i >= 0 {
			p.start = running[i].start
		} else if over {
			p.start = time.Time{}
		}
		for i := range k.Frames {
			c, props := n.ctx.Theme.FrameStyle(n.look, &k.Frames[i])
			p.frames = append(p.frames, frame{float64(k.Frames[i].At), c, props})
			for _, prop := range props {
				if !slices.Contains(p.props, prop) {
					p.props = append(p.props, prop)
				}
			}
		}
		list = append(list, p)
	}
	if len(list) > 0 || n.motion != nil {
		s.move(n).animations = list
	}
}

// Animate advances all animations to the given time.
func (s *Scene) Animate(now time.Time) {
	s.now = now
	for i := 0; i < len(s.moving); {
		n := s.moving[i]
		s.advance(n)
		if n.motion != nil {
			i++
		}
	}
}

// Moving reports whether another frame is needed soon.
func (s *Scene) Moving() bool { return len(s.moving) > 0 }

func (s *Scene) stop(n *Node) {
	if n.motion != nil {
		n.motion = nil
		s.moving = slices.DeleteFunc(s.moving, func(o *Node) bool { return o == n })
	}
}

// advance computes what a moving node looks like now.
func (s *Scene) advance(n *Node) {
	m := n.motion
	next := *n.look
	m.transitions = slices.DeleteFunc(m.transitions, func(t transition) bool {
		p := float64(s.now.Sub(t.start)) / float64(max(1, t.duration))
		if p >= 1 {
			return true
		}
		style.Mix(&next, t.from, t.to, t.prop, t.easing.At(max(0, p)))
		return false
	})
	over := len(m.transitions) == 0
	for i := range m.animations {
		if !m.animations[i].apply(&next, n.look, s.now) {
			over = false
		}
	}
	if over {
		held := slices.ContainsFunc(m.animations, func(p playing) bool { return p.Forwards })
		s.stop(n)
		if held {
			s.show(n, &next)
		} else {
			s.show(n, n.look)
		}
		return
	}
	layoutBefore := n.Layout.Style
	m.buffer = next
	if n.shown == &m.buffer {
		s.paintDirty = true
		if layoutBefore != next.Layout {
			n.Layout.Style = next.Layout
			n.Layout.MarkDirty()
		}
		return
	}
	s.show(n, &m.buffer)
}

// apply sets the animated properties for the given time and reports whether the
// animation is over.
func (p *playing) apply(dst, look *style.Computed, now time.Time) (over bool) {
	elapsed := now.Sub(p.start)
	if elapsed < 0 {
		if p.Backwards {
			p.at(dst, look, p.directed(0, 0))
		}
		return false
	}
	progress := math.Inf(1)
	if p.Duration > 0 {
		progress = float64(elapsed) / float64(ms(p.Duration))
	}
	if p.Iterations >= 0 && progress >= float64(p.Iterations) {
		if p.Forwards {
			last := float64(p.Iterations)
			round := math.Max(0, math.Ceil(last)-1)
			p.at(dst, look, p.directed(round, last-round))
		}
		return true
	}
	round := math.Floor(progress)
	p.at(dst, look, p.directed(round, progress-round))
	return false
}

// directed returns the position in the keyframes for a position in a round.
func (p *playing) directed(round, at float64) float64 {
	odd := math.Mod(round, 2) == 1
	switch p.Direction {
	case style.PlayReverse:
		return 1 - at
	case style.PlayAlternate:
		if odd {
			return 1 - at
		}
	case style.PlayAlternateReverse:
		if !odd {
			return 1 - at
		}
	}
	return at
}

func (p *playing) at(dst, look *style.Computed, at float64) {
	for _, prop := range p.props {
		// Between the closest frames that mention the property, or the normal
		// style at the ends.
		from, to := frame{0, look, nil}, frame{1, look, nil}
		for _, f := range p.frames {
			if !slices.Contains(f.props, prop) {
				continue
			}
			if f.at <= at {
				from = f
			} else {
				to = f
				break
			}
			if f.at == 1 {
				to = f
			}
		}
		t := 1.0
		if to.at > from.at {
			t = p.Easing.At((at - from.at) / (to.at - from.at))
		}
		style.Mix(dst, from.style, to.style, prop, t)
	}
}
