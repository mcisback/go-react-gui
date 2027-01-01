package style

import (
	"cmp"
	"slices"
	"strings"
	"unsafe"

	"github.com/mcisback/go-react-gui/internal/layout"
)

// Priorities of the cascade layers, from low to high. Explicit styles in Go come after
// all of them and are applied by the scene.
const (
	layerTheme = iota + 1
	layerApp
	layerComponent
	layerOverride
	layerInstance
)

// maxCached bounds each cache; a full cache is emptied.
const maxCached = 8192

type rootKey struct {
	media, classes string
}

type computeKey struct {
	hash   uint64
	name   string // for the defaults
	text   Text
	tokens *tokens
}

type cached struct {
	entries []*entry
	style   *Computed
}

// prepare empties the caches after a change of the theme.
func (t *Theme) prepare() {
	v := t.Version()
	if t.cacheVersion == v {
		return
	}
	t.cacheVersion = v
	t.candidates = map[identity]*candidateSet{}
	t.scopes = map[scopeKey]*scopeKey{}
	t.computed = map[computeKey][]*cached{}
	t.roots = map[rootKey]*Computed{}
	t.media, t.seen, t.missing = nil, map[*Sheet]bool{}, map[string]bool{}
}

func (t *Theme) use(s *Sheet) *ruleSet {
	if !t.seen[s] {
		t.seen[s] = true
		t.media = append(t.media, s.Media...)
	}
	return s.rules()
}

func (t *Theme) warn(token string) {
	if !t.missing[token] {
		t.missing[token] = true
		if t.Warn != nil {
			t.Warn("theme " + t.name + ": the token " + token + " is not defined")
		}
	}
}

func (t *Theme) holds(m Media, w Window) bool {
	if m == nil {
		return true
	}
	dark, reduced, contrast := t.isDark(), t.reducedMotion(), t.contrast
	for _, q := range m {
		if !(q.Never ||
			q.MinWidth > 0 && w.Width < float64(q.MinWidth) || q.MaxWidth > 0 && w.Width > float64(q.MaxWidth) ||
			q.MinHeight > 0 && w.Height < float64(q.MinHeight) || q.MaxHeight > 0 && w.Height > float64(q.MaxHeight) ||
			q.Landscape && w.Width <= w.Height || q.Portrait && w.Width > w.Height ||
			q.Dark && !dark || q.Light && dark ||
			q.ReducedMotion && !reduced || q.FullMotion && reduced ||
			q.MoreContrast && !contrast) {
			return true
		}
	}
	return false
}

// mediaKey tells which of the media queries in use hold.
func (t *Theme) mediaKey(w Window) string {
	b := make([]byte, len(t.media))
	for i, m := range t.media {
		if t.holds(m, w) {
			b[i] = 1
		}
	}
	return string(b)
}

// SameMedia reports whether a change of the window leaves all media queries as they are,
// so that no style has to be computed again.
func (t *Theme) SameMedia(a, b Window) bool {
	t.prepare()
	for _, m := range t.media {
		if t.holds(m, a) != t.holds(m, b) {
			return false
		}
	}
	return true
}

func (t *Theme) scopeKey(s *Scope) *scopeKey {
	if s == nil {
		return nil
	}
	k := scopeKey{s.Def, s.ID, strings.Join(s.Classes, " "), s.Override, t.scopeKey(s.Parent)}
	if have := t.scopes[k]; have != nil {
		return have
	}
	t.scopes[k] = &k
	return &k
}

func (t *Theme) candidatesOf(e *Element) *candidateSet {
	id := identity{name: e.Name, id: e.ID, part: e.Part, scope: t.scopeKey(e.Scope)}
	if len(e.Classes) == 1 {
		id.classes = e.Classes[0]
	} else if len(e.Classes) > 1 {
		id.classes = strings.Join(e.Classes, " ")
	}
	for s := e.Scope; s != nil && e.rootOf(s); s = s.Parent {
		id.roots++
	}
	if c := t.candidates[id]; c != nil {
		return c
	}

	var out []candidate
	add := func(s *Sheet, layer uint64, depth int) {
		if s == nil {
			return
		}
		r := t.use(s)
		in := e.scopeAt(depth)
		take := func(list []*entry) {
			for _, en := range list {
				last := &en.selector[len(en.selector)-1]
				if last.Part == "" && !last.matchesNames(e, in) {
					continue
				}
				l := layer
				if layer == layerTheme && en.rule.Layer == LayerApp {
					l = layerApp
				}
				// Within a layer, the stylesheet of an outer component wins.
				out = append(out, candidate{en, depth, l<<60 | uint64(depth+1)<<52 | en.priority})
			}
		}
		if e.Part != "" {
			take(r.byPart[e.Part])
		}
		names, ids, classes := []string{e.Name}, []string{e.ID}, slices.Clone(e.Classes)
		for s := e.Scope; s != nil && e.rootOf(s); s = s.Parent {
			names, ids, classes = append(names, s.Def.Name), append(ids, s.ID), append(classes, s.Classes...)
		}
		for _, n := range unique(names) {
			take(r.byName[n])
		}
		for _, n := range unique(ids) {
			take(r.byID[n])
		}
		for _, n := range unique(classes) {
			take(r.byClass[n])
		}
		take(r.universal)
	}

	t.mu.Lock()
	sheets, overrides := t.sheets, t.overrides
	t.mu.Unlock()
	for i, s := range sheets {
		n := len(out)
		add(s, layerTheme, -1)
		for j := n; j < len(out); j++ {
			out[j].priority += uint64(i) << 16 // later sheets follow in order
		}
	}
	depth := 0
	for s := e.Scope; s != nil; s = s.Parent {
		// Outer components see only the roots of the components inside them, and
		// parts, which are tested later.
		if depth == 0 || e.rootOf(e.scopeAt(depth-1)) || e.Part != "" {
			o := overrides[s.Def.Name]
			if !o.replace {
				add(s.Def.Sheet, layerComponent, depth)
			}
			for _, sheet := range o.sheets {
				add(sheet, layerOverride, depth)
			}
			add(s.Override, layerInstance, depth)
		}
		depth++
	}
	slices.SortStableFunc(out, func(a, b candidate) int { return cmp.Compare(a.priority, b.priority) })
	if len(t.candidates) >= maxCached {
		clear(t.candidates)
	}
	set := &candidateSet{list: out}
	set.own, set.inner = t.depends(e, out)
	t.candidates[id] = set
	return set
}

// candidateSet is what elements with the same identity have in common.
type candidateSet struct {
	list []candidate
	// States that influence the element itself, and elements inside of it.
	own, inner State
}

func unique(list []string) []string {
	slices.Sort(list)
	list = slices.Compact(list)
	return slices.DeleteFunc(list, func(s string) bool { return s == "" })
}

// Root returns the style that the outermost element inherits: the defaults and the
// tokens of :root.
func (t *Theme) Root(w Window) *Computed {
	t.prepare()
	t.mu.Lock()
	sheets, density, explicit := t.sheets, t.density, t.tokens
	t.mu.Unlock()
	for _, s := range sheets {
		t.use(s)
	}
	k := rootKey{t.mediaKey(w), density}
	if c := t.roots[k]; c != nil {
		return c
	}
	root := &Element{Classes: strings.Fields(density)}
	type found struct {
		*entry
		sheet int
	}
	var list []found
	for i, s := range sheets {
		for _, en := range s.rules().root {
			if t.holds(en.media, w) && en.selector.matches(root, nil) {
				list = append(list, found{en, i})
			}
		}
	}
	slices.SortStableFunc(list, func(a, b found) int {
		return cmp.Or(cmp.Compare(a.rule.Layer, b.rule.Layer), cmp.Compare(a.priority>>24, b.priority>>24),
			cmp.Compare(a.sheet, b.sheet), cmp.Compare(a.priority, b.priority))
	})
	values := map[string]Value{}
	c := &Computed{Opacity: 1, Text: Text{Color: Color{A: 255}, Size: 14, LineHeight: 1.45, Align: layout.AlignStart}}
	c.tokens = &tokens{values: values}
	for _, f := range list {
		for _, d := range t.edits.decls(f.rule) {
			if d.Token != "" {
				values[d.Token] = d.Value
			}
		}
	}
	for name, v := range explicit {
		values[name] = v
	}
	c.deriveShades(explicit)
	t.edits.tokens(c)
	for _, f := range list {
		for _, d := range t.edits.decls(f.rule) {
			if d.Token == "" {
				c.apply(d.Prop, d.Value, c, t.warn)
			}
		}
	}
	// Only inherited properties have an effect here.
	c = &Computed{Opacity: 1, Text: c.Text, tokens: c.tokens}
	if len(t.roots) > 256 {
		clear(t.roots)
	}
	t.roots[k] = c
	return c
}

// Compute returns the style of an element. parent is the style of the element around it,
// or that of Root.
//
// It also tells which states of the element influence its own style, and which influence
// that of elements inside it.
func (t *Theme) Compute(e *Element, w Window, parent *Computed) (c *Computed, own, inner State) {
	t.prepare()
	set := t.candidatesOf(e)
	var buf [32]*entry
	matched := buf[:0]
	hash := uint64(14695981039346656037)
	hasTokens := false
	for _, c := range set.list {
		if t.holds(c.media, w) && c.selector.matches(e, e.scopeAt(c.depth)) {
			matched = append(matched, c.entry)
			hash = (hash ^ uint64(uintptr(unsafe.Pointer(c.entry)))) * 1099511628211
			hasTokens = hasTokens || slices.ContainsFunc(t.edits.decls(c.rule), func(d Decl) bool { return d.Token != "" })
		}
	}
	name := e.Name
	if e.Part != "" {
		name = "::" + e.Part
	}
	key := computeKey{hash, name, parent.Text, parent.tokens}
	for _, c := range t.computed[key] {
		if slices.Equal(c.entries, matched) {
			return c.style, set.own, set.inner
		}
	}

	c = &Computed{Opacity: 1, Text: parent.Text, tokens: parent.tokens}
	c.setDefaults(e)
	if hasTokens {
		c.tokens = &tokens{values: map[string]Value{}, parent: parent.tokens}
		for _, en := range matched {
			for _, d := range t.edits.decls(en.rule) {
				if d.Token != "" {
					c.tokens.values[d.Token] = d.Value
				}
			}
		}
	}
	// Other properties can depend on the font size and the text color.
	for _, first := range []bool{true, false} {
		for _, en := range matched {
			for _, d := range t.edits.decls(en.rule) {
				if d.Token == "" && (d.Prop == FontSize || d.Prop == TextColor) == first {
					c.apply(d.Prop, d.Value, parent, t.warn)
				}
			}
		}
	}
	if len(t.computed) >= maxCached {
		clear(t.computed)
	}
	t.computed[key] = append(t.computed[key], &cached{slices.Clone(matched), c})
	return c, set.own, set.inner
}

func (t *Theme) depends(e *Element, list []candidate) (own, inner State) {
	for _, c := range list {
		own |= c.selector[len(c.selector)-1].stateMask()
	}
	check := func(s *Sheet, in *Scope) {
		if s == nil {
			return
		}
		for _, c := range t.use(s).outer {
			if mask := c.stateMask(); mask&^inner != 0 && c.matchesNames(e, in) {
				inner |= mask
			}
		}
	}
	t.mu.Lock()
	sheets, overrides := t.sheets, t.overrides
	t.mu.Unlock()
	for _, s := range sheets {
		check(s, nil)
	}
	for s := e.Scope; s != nil; s = s.Parent {
		check(s.Def.Sheet, s)
		for _, o := range overrides[s.Def.Name].sheets {
			check(o, s)
		}
		check(s.Override, s)
	}
	return own, inner
}

// Keyframes returns the animation with the given name. Those of the component come before
// those of the theme.
func (t *Theme) Keyframes(name string, scope *Scope) *Keyframes {
	find := func(s *Sheet) *Keyframes {
		if s != nil {
			for i := len(s.Keyframes) - 1; i >= 0; i-- {
				if s.Keyframes[i].Name == name {
					return &s.Keyframes[i]
				}
			}
		}
		return nil
	}
	t.mu.Lock()
	sheets, overrides := t.sheets, t.overrides
	t.mu.Unlock()
	for s := scope; s != nil; s = s.Parent {
		for _, o := range slices.Backward(overrides[s.Def.Name].sheets) {
			if k := find(o); k != nil {
				return k
			}
		}
		if k := find(s.Override); k != nil {
			return k
		}
		if k := find(s.Def.Sheet); k != nil {
			return k
		}
	}
	for _, s := range slices.Backward(sheets) {
		if k := find(s); k != nil {
			return k
		}
	}
	return nil
}

// FrameStyle returns base with the declarations of a keyframe and the properties they set.
func (t *Theme) FrameStyle(base *Computed, f *Frame) (*Computed, []Prop) {
	c := *base
	var props []Prop
	for _, d := range f.Decls {
		if d.Token == "" {
			c.apply(d.Prop, d.Value, base, t.warn)
			props = append(props, d.Prop)
		}
	}
	return &c, props
}

// deriveShades makes the colors for hovered and pressed controls fit to a color that was set with SetColor. They move
// away from the color of the text above them, as in the built-in themes.
func (c *Computed) deriveShades(explicit map[string]Value) {
	for name, v := range explicit {
		if v.Kind != KindColor {
			continue
		}
		for _, shade := range [...]struct {
			suffix string
			amount float64
		}{{"-hover", 0.12}, {"-active", 0.22}} {
			if _, set := explicit[name+shade.suffix]; set {
				continue
			}
			if _, used := c.tokens.values[name+shade.suffix]; !used {
				continue
			}
			text := name + "-foreground"
			if _, ok := c.tokens.values[text]; !ok {
				text = "--foreground"
			}
			t := c.color(Value{Kind: KindToken, Str: text}, func(string) {})
			to := Color{A: 255}
			if 299*int(t.R)+587*int(t.G)+114*int(t.B) < 128*1000 {
				to = Color{R: 255, G: 255, B: 255, A: 255}
			}
			from := colorOf(v.RGBA)
			to.A = from.A
			m := mixColor(from, to, shade.amount)
			c.tokens.values[name+shade.suffix] = Value{Kind: KindColor, RGBA: uint32(m.R)<<24 | uint32(m.G)<<16 | uint32(m.B)<<8 | uint32(m.A)}
		}
	}
}

// Token returns the value of a color or length token of :root.
func (t *Theme) Token(name string) (c Color, length float64, ok bool) {
	r := t.Root(Window{})
	name = "--" + strings.TrimPrefix(name, "--")
	v, ok := r.tokens.get(name)
	for depth := 0; ok && v.Kind == KindToken && depth < 16; depth++ {
		v, ok = r.tokens.get(v.Str)
	}
	return colorOf(v.RGBA), float64(v.Num), ok
}
