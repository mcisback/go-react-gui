package runtime

import "fmt"

// Context gives a component access to its instance while it is being evaluated.
// It is only valid during the call it was passed to.
type Context struct {
	inst *Instance
	gen  uint64
}

// HookKind names the function that created a hook, for diagnostics.
type HookKind string

const effectKind HookKind = "UseEffect"

type hook struct {
	id    string
	kind  HookKind
	value any
	gen   uint64 // last evaluation that used the hook
}

type effect struct {
	inst    *Instance
	id      string
	deps    []any
	hasDeps bool
	ran     bool
	cleanup func()

	// next is the effect requested by the evaluation in progress.
	next     func() func()
	nextDeps []any
	nextHas  bool
}

func (c Context) check(what string) *Instance {
	if c.inst == nil {
		panic(fmt.Sprintf("%s: the Context is empty; use the one passed to the component", what))
	}
	if !c.inst.evaluating || c.inst.gen != c.gen {
		panic(fmt.Sprintf("%s: called outside the evaluation of component %s; "+
			"hooks cannot be used in event handlers, effects or other goroutines", what, c.inst.name()))
	}
	return c.inst
}

// UseHook returns the value stored under id in the component instance, calling
// create to make it on first use. It panics with a diagnostic on misuse.
func UseHook(c Context, kind HookKind, id string, create func(*Instance) any) any {
	inst := c.check(fmt.Sprintf("%s(%q)", kind, id))
	for _, h := range inst.hooks {
		if h.id != id {
			continue
		}
		if h.gen == c.gen {
			panic(fmt.Sprintf("%s(%q): the id is already used by %s in component %s; "+
				"every hook in a component needs its own id", kind, id, h.kind, inst.name()))
		}
		if h.kind != kind {
			panic(fmt.Sprintf("%s(%q): the id belonged to %s in an earlier evaluation of component %s",
				kind, id, h.kind, inst.name()))
		}
		h.gen = c.gen
		return h.value
	}
	h := &hook{id: id, kind: kind, value: create(inst), gen: c.gen}
	inst.hooks = append(inst.hooks, h)
	return h.value
}

// UseEffect requests fn to run after the tree was updated. Without deps it runs
// after every evaluation, otherwise only when deps changed.
func UseEffect(c Context, id string, fn func() func(), deps []any, hasDeps bool) {
	e := UseHook(c, effectKind, id, func(i *Instance) any {
		return &effect{inst: i, id: id}
	}).(*effect)
	if e.ran && hasDeps && e.hasDeps && SameDeps(e.deps, deps, id) {
		return
	}
	e.next, e.nextDeps, e.nextHas = fn, deps, hasDeps
}

// SameDeps compares dependency lists, panicking with a diagnostic if a value
// cannot be compared.
func SameDeps(a, b []any, id string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if !equalDep(a[i], b[i], id, i) {
			return false
		}
	}
	return true
}

func equalDep(a, b any, id string, i int) bool {
	defer func() {
		if recover() != nil {
			panic(fmt.Sprintf("hook %q: dependency %d has type %T, which cannot be compared; "+
				"depend on a comparable value such as a length, version or pointer", id, i, b))
		}
	}()
	return a == b
}

// UseContext returns the value of the nearest provider for key and subscribes
// the component to it.
func UseContext(c Context, key any, name string) (value any, ok bool) {
	inst := c.check(fmt.Sprintf("UseContext(%s)", name))
	for p := inst.parent; p != nil; p = p.parent {
		if e, isProvider := p.elem.(*providerElem); isProvider && e.key == key {
			if _, subscribed := p.subs[inst]; !subscribed {
				if p.subs == nil {
					p.subs = map[*Instance]struct{}{}
				}
				p.subs[inst] = struct{}{}
				inst.sources = append(inst.sources, p)
			}
			return e.value, true
		}
	}
	return nil, false
}

// InstanceOf returns the instance behind a context, for hooks that need to
// schedule updates later.
func InstanceOf(c Context) *Instance {
	if c.inst == nil {
		panic("the Context is empty; use the one passed to the component")
	}
	return c.inst
}

// WrongHookType panics because a hook was used with a different type before.
func WrongHookType(c Context, kind HookKind, id string, have, want any) {
	panic(fmt.Sprintf("%s(%q): in component %s this id holds a %T, not a %T; "+
		"use a different id for a value of a different type", kind, id, c.inst.name(), have, want))
}

// Lookup returns the value of the nearest provider for key without subscribing to it.
func (i *Instance) Lookup(key any) (value any, ok bool) {
	for p := i; p != nil; p = p.parent {
		if e, isProvider := p.elem.(*providerElem); isProvider && e.key == key {
			return e.value, true
		}
	}
	return nil, false
}

// Around calls visit for the values of all hooks of a kind in the instance and those around it, from the
// inside to the outside, until it returns true. It reports whether that happened.
func (i *Instance) Around(kind HookKind, visit func(value any, at *Instance) bool) bool {
	for ; i != nil; i = i.parent {
		for _, h := range i.hooks {
			if h.kind == kind && visit(h.value, i) {
				return true
			}
		}
	}
	return false
}
