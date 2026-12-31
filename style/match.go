package style

import (
	"slices"
)

// Element is what selectors are matched against. The scene embeds one in each node.
type Element struct {
	Name    string // such as "button"
	ID      string
	Classes []string
	Part    string
	State   State
	Parent  *Element
	Scope   *Scope // innermost component with a stylesheet, or nil
	// Composite elements own the parts inside them.
	Composite bool
	// Slot elements contain what the user of a composite element put into it. Parts in there
	// belong to whoever is around the composite element.
	Slot bool
	// Detached elements start a new window; they are not the root of a component.
	Detached bool
}

// ScopeDef describes a component with its own stylesheet. All instances share it.
type ScopeDef struct {
	Name  string
	Sheet *Sheet // may be nil
}

// Scope is an instance of such a component.
type Scope struct {
	Def      *ScopeDef
	ID       string // given by the user of the component
	Classes  []string
	Override *Sheet // for this instance only
	Parent   *Scope
}

func (s *Scope) within(o *Scope) bool {
	for ; s != nil; s = s.Parent {
		if s == o {
			return true
		}
	}
	return false
}

// rootOf reports whether e is an outermost element of the scope.
func (e *Element) rootOf(s *Scope) bool {
	return e.Scope.within(s) && !e.Detached && (e.Parent == nil || !e.Parent.Scope.within(s))
}

// matches tests a compound without its part. in is the scope of the stylesheet, or nil
// for a theme, which reaches all elements.
func (c *Compound) matches(e *Element, in *Scope) bool {
	if e.State&c.States != c.States {
		return false
	}
	if c.Root && e.Parent != nil {
		return false
	}
	if c.Host && (in == nil || !e.rootOf(in)) {
		return false
	}
	for i := range c.Not {
		if c.Not[i].matches(e, in) {
			return false
		}
	}
	return c.matchesNames(e, in)
}

// matchesNames tests what does not change while the element exists.
func (c *Compound) matchesNames(e *Element, in *Scope) bool {
	if c.Name == "" && c.ID == "" && len(c.Classes) == 0 {
		return true
	}
	// Inside its own component, or for a theme, the element itself counts.
	if in == nil || e.Scope == in {
		if c.fits(e.Name, e.ID, e.Classes, nil) {
			return true
		}
	}
	// The root of a component also has the name of the component, for a theme
	// and for the component around it. A theme sees both identities as one.
	for s := e.Scope; s != nil && s != in; s = s.Parent {
		if e.rootOf(s) && (in == nil || s.Parent == in) {
			if in == nil && c.fits(s.Def.Name, s.ID, s.Classes, e) || in != nil && c.fits(s.Def.Name, s.ID, s.Classes, nil) {
				return true
			}
		}
	}
	return false
}

func (c *Compound) fits(name, id string, classes []string, also *Element) bool {
	if c.Name != "" && c.Name != name && (also == nil || c.Name != also.Name) {
		return false
	}
	if c.ID != "" && c.ID != id && (also == nil || c.ID != also.ID) {
		return false
	}
	for _, want := range c.Classes {
		if !slices.Contains(classes, want) && (also == nil || !slices.Contains(also.Classes, want)) {
			return false
		}
	}
	return true
}

// visible reports whether a component's stylesheet may see an element: those of the
// component itself and the roots of components directly inside it.
func visible(e *Element, in *Scope) bool {
	if in == nil || e.Scope == in {
		return true
	}
	for s := e.Scope; s != nil; s = s.Parent {
		if s.Parent == in {
			return e.rootOf(s)
		}
	}
	return false
}

// owner returns the element that a part belongs to.
func (e *Element) owner() *Element {
	for p := e.Parent; p != nil; p = p.Parent {
		if p.Slot {
			if p = p.owner(); p == nil {
				return nil
			}
			continue
		}
		if p.Composite || (p.Scope != nil && p.rootOf(p.Scope)) {
			return p
		}
	}
	return nil
}

// matches tests a selector.
func (s Selector) matches(e *Element, in *Scope) bool {
	last := &s[len(s)-1]
	if last.Part != "" {
		if e.Part != last.Part || e.State&last.PartStates != last.PartStates {
			return false
		}
		for _, c := range last.PartClasses {
			if !slices.Contains(e.Classes, c) {
				return false
			}
		}
		if e = e.owner(); e == nil || (in != nil && !e.Scope.within(in)) {
			return false
		}
	}
	if !last.matches(e, in) {
		return false
	}
	return matchOuter(s, len(s)-1, e, in)
}

// matchOuter matches the compounds before s[i], whose element is e.
func matchOuter(s Selector, i int, e *Element, in *Scope) bool {
	if i == 0 {
		return true
	}
	direct := s[i].Child
	for p := e.Parent; p != nil; p = p.Parent {
		if visible(p, in) && s[i-1].matches(p, in) && matchOuter(s, i-1, p, in) {
			return true
		}
		if direct {
			return false
		}
	}
	return false
}

func (c *Compound) specificity() (n int) {
	if c.ID != "" {
		n += 1 << 16
	}
	n += (len(c.Classes) + len(c.PartClasses)) << 8
	for st := c.States | c.PartStates; st != 0; st &= st - 1 {
		n += 1 << 8
	}
	if c.Host || c.Root {
		n += 1 << 8
	}
	if c.Name != "" {
		n++
	}
	if c.Part != "" {
		n++
	}
	for i := range c.Not {
		n += c.Not[i].specificity()
	}
	return n
}

// entry is one selector of a rule, prepared for matching.
type entry struct {
	selector Selector
	rule     *Rule
	media    Media
	priority uint64 // specificity and order; the layer is added later
}

// ruleSet indexes a sheet, so that an element is only compared with rules that may
// apply to it.
type ruleSet struct {
	byID, byClass, byName, byPart map[string][]*entry
	universal                     []*entry
	// outer are the compounds that select ancestors depending on their state.
	outer []*Compound
	root  []*entry // rules for :root
}

func (s *Sheet) rules() *ruleSet {
	if s.set != nil {
		return s.set
	}
	r := &ruleSet{
		byID: map[string][]*entry{}, byClass: map[string][]*entry{},
		byName: map[string][]*entry{}, byPart: map[string][]*entry{},
	}
	order := uint64(0)
	for i := range s.Rules {
		rule := &s.Rules[i]
		for _, sel := range rule.Selectors {
			order++
			spec := 0
			for j := range sel {
				spec += sel[j].specificity()
				if j < len(sel)-1 && sel[j].dependsOnState() {
					r.outer = append(r.outer, &sel[j])
				}
			}
			e := &entry{selector: sel, rule: rule, priority: uint64(spec)<<24 | order}
			if rule.Media > 0 {
				e.media = s.Media[rule.Media-1]
			}
			last := &sel[len(sel)-1]
			switch {
			case last.Part != "":
				r.byPart[last.Part] = append(r.byPart[last.Part], e)
				if last.States != 0 {
					r.outer = append(r.outer, last)
				}
			case last.Root:
				r.root = append(r.root, e)
			case last.ID != "":
				r.byID[last.ID] = append(r.byID[last.ID], e)
			case len(last.Classes) > 0:
				r.byClass[last.Classes[0]] = append(r.byClass[last.Classes[0]], e)
			case last.Name != "":
				r.byName[last.Name] = append(r.byName[last.Name], e)
			default:
				r.universal = append(r.universal, e)
			}
		}
	}
	s.set = r
	return r
}

func (c *Compound) dependsOnState() bool {
	return c.States != 0 || slices.ContainsFunc(c.Not, func(n Compound) bool { return n.States != 0 })
}

func (c *Compound) stateMask() State {
	m := c.States | c.PartStates
	for i := range c.Not {
		m |= c.Not[i].stateMask()
	}
	return m
}

// candidate is an entry whose names fit an element. Whether it applies still depends on
// states, ancestors and the window.
type candidate struct {
	*entry
	depth    int // how many scopes outwards from that of the element; -1 for a theme
	priority uint64
}

func (e *Element) scopeAt(depth int) *Scope {
	if depth < 0 {
		return nil
	}
	s := e.Scope
	for ; depth > 0; depth-- {
		s = s.Parent
	}
	return s
}

// identity contains everything that decides which candidates an element has. Equal
// instances of a component have equal identities.
type identity struct {
	name, id, classes, part string
	scope                   *scopeKey
	roots                   int // of how many scopes the element is a root
}

// scopeKey stands for all scopes that lead to the same rules.
type scopeKey struct {
	def         *ScopeDef
	id, classes string
	override    *Sheet
	parent      *scopeKey
}
