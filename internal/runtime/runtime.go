package runtime

import (
	"fmt"
	"runtime/debug"
	"slices"
	"strings"
	"sync"

	"github.com/mcisback/go-react-gui/internal/trace"
)

// HostNode is a retained primitive owned by the Host.
type HostNode any

// Host maintains the retained tree of primitives.
type Host interface {
	// Create makes a node. context is the value of the nearest HostContext.
	Create(kind string, props, context any) HostNode
	// SetContext is called when that value changes.
	SetContext(n HostNode, context any)
	Update(n HostNode, props any)
	SetChildren(n HostNode, children []HostNode)
	Remove(n HostNode)
}

// ComponentError is a panic that happened in a component, effect or dispatched
// function.
type ComponentError struct {
	Path  string // component path, outermost first
	Phase string // what was running
	Value any    // the recovered value
	Stack []byte
}

func (e *ComponentError) Error() string {
	if e.Path == "" {
		return fmt.Sprintf("panic in %s: %v", e.Phase, e.Value)
	}
	return fmt.Sprintf("panic in %s %s: %v", e.Phase, e.Path, e.Value)
}

// Unwrap returns the recovered value if it was an error.
func (e *ComponentError) Unwrap() error {
	err, _ := e.Value.(error)
	return err
}

// Instance is the retained counterpart of a Node.
type Instance struct {
	rt       *Runtime
	parent   *Instance
	elem     Node // never a *keyedElem
	key      any
	slot     int // position among the siblings, counting nil nodes
	depth    int
	children []*Instance

	host         HostNode // primitives only
	context      any      // for the host nodes below
	childrenDirt bool     // the host children need to be collected again

	// Components only.
	hooks      []*hook
	gen        uint64
	evaluating bool
	sources    []*Instance // providers this component is subscribed to
	single     [1]Node

	subs map[*Instance]struct{} // providers only

	matched     bool // scratch flag of reconcileChildren
	keyReported bool // a duplicate key was already reported

	// Guarded by Runtime.mu.
	dirty   bool
	mounted bool
}

const (
	// maxPasses bounds the work of one Flush. Remaining updates are left for
	// the next frame, so an update loop never freezes the window.
	maxPasses = 10
	// maxBusyFlushes is how many consecutive Flushes may hit maxPasses before
	// the update loop is reported.
	maxBusyFlushes = 30
)

// Runtime owns a tree of instances.
type Runtime struct {
	host      Host
	report    func(error)
	errorNode func(error) Node
	wake      func()
	root      *Instance

	rootContext any
	tracer      *trace.Tracer

	mu    sync.Mutex
	dirty []*Instance
	queue []func()

	hostDirty []*Instance
	cleanups  []pendingCleanup
	effects   []*effect
	byKey     map[any]*Instance // scratch of reconcileChildren
	work      []*Instance
	busy      int
	evals     uint64
}

type pendingCleanup struct {
	path func() string
	fn   func()
}

// Config holds the collaborators of a Runtime.
type Config struct {
	Host Host
	// Report receives errors; it must not be nil.
	Report func(error)
	// ErrorNode is rendered in place of a component that failed.
	ErrorNode func(error) Node
	// Wake is called, from any goroutine, when there is work for Flush.
	Wake func()
	// Context is the host context of the root.
	Context any
	// Within makes the tree a continuation of another one, from which its components get the
	// contexts. Context is then not used.
	Within *Instance
	// Trace reports what happens. It can be nil.
	Trace *trace.Tracer
}

// New mounts root, which must be a primitive.
func New(c Config, root Node) *Runtime {
	r := &Runtime{
		host: c.Host, report: c.Report, errorNode: c.ErrorNode, wake: c.Wake,
		byKey: map[any]*Instance{}, tracer: c.Trace,
	}
	r.rootContext = c.Context
	r.root = r.mount(c.Within, root, nil, 0)
	r.commit()
	return r
}

// Root returns the host node of the root.
func (r *Runtime) Root() HostNode { return r.root.host }

// Find returns the instance of a host node, or nil. It searches the whole tree.
func (r *Runtime) Find(n HostNode) *Instance {
	var visit func(i *Instance) *Instance
	visit = func(i *Instance) *Instance {
		if i.host == n {
			return i
		}
		for _, c := range i.children {
			if found := visit(c); found != nil {
				return found
			}
		}
		return nil
	}
	return visit(r.root)
}

// Evaluations returns how many times components were evaluated so far.
func (r *Runtime) Evaluations() uint64 { return r.evals }

// Dispatch runs fn on the UI thread during the next Flush.
func (r *Runtime) Dispatch(fn func()) {
	r.mu.Lock()
	r.queue = append(r.queue, fn)
	r.mu.Unlock()
	r.wake()
}

// Dispatch runs fn on the UI thread during the next Flush.
func (i *Instance) Dispatch(fn func()) { i.rt.Dispatch(fn) }

// Invalidate schedules the component for evaluation. It does nothing after the
// component was removed.
func (i *Instance) Invalidate() {
	r := i.rt
	r.mu.Lock()
	schedule := i.mounted && !i.dirty
	if schedule {
		i.dirty = true
		r.dirty = append(r.dirty, i)
	}
	r.mu.Unlock()
	if schedule {
		r.wake()
	}
}

// Pending reports whether Flush has work to do.
func (r *Runtime) Pending() bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	return len(r.dirty) > 0 || len(r.queue) > 0
}

// Flush runs dispatched functions and evaluates invalidated components until
// there is nothing left to do. All updates made since the last Flush are
// therefore handled together.
func (r *Runtime) Flush() {
	for range maxPasses {
		r.mu.Lock()
		queue := r.queue
		r.queue = nil
		r.mu.Unlock()
		for _, fn := range queue {
			r.guard("dispatched function", nil, fn)
		}

		r.mu.Lock()
		r.work = append(r.work[:0], r.dirty...)
		clear(r.dirty)
		r.dirty = r.dirty[:0]
		r.mu.Unlock()
		if len(r.work) == 0 && len(queue) == 0 {
			r.busy = 0
			r.tracer.Flushed()
			return
		}
		// Parents first: evaluating a parent often covers its children.
		slices.SortStableFunc(r.work, func(a, b *Instance) int { return a.depth - b.depth })
		for _, inst := range r.work {
			r.mu.Lock()
			run := inst.mounted && inst.dirty
			r.mu.Unlock()
			if run {
				r.evaluate(inst)
			}
		}
		clear(r.work) // do not keep removed instances alive
		r.commit()
	}
	if r.busy++; r.busy == maxBusyFlushes {
		var names []string
		r.mu.Lock()
		for _, inst := range r.dirty {
			names = append(names, inst.path())
		}
		r.mu.Unlock()
		r.report(fmt.Errorf("update loop: state keeps changing during evaluation or in effects of %s; "+
			"make the update conditional or give the effect dependencies", strings.Join(names, ", ")))
	}
}

// Close removes the whole tree and runs the remaining cleanups.
func (r *Runtime) Close() {
	r.unmount(r.root)
	r.hostDirty = nil
	r.commit()
}

// evaluate calls the component function and reconciles its output.
func (r *Runtime) evaluate(inst *Instance) {
	e := inst.elem.(*componentElem)
	r.mu.Lock()
	// Cleared first, so that an update made from now on is not lost.
	inst.dirty = false
	r.mu.Unlock()
	inst.gen++
	r.evals++
	if r.tracer != nil {
		r.tracer.Rendered(e.typ.function())
	}

	inst.evaluating = true
	var out Node
	ok := r.guard("component", inst.path, func() { out = e.render(Context{inst, inst.gen}) })
	inst.evaluating = false
	if !ok.succeeded() {
		out = r.errorNode(ok.err)
	}
	inst.single[0] = out
	r.reconcileChildren(inst, inst.single[:])
	inst.single[0] = nil

	for i := 0; i < len(inst.hooks); i++ {
		h := inst.hooks[i]
		eff, isEffect := h.value.(*effect)
		if !isEffect || h.kind != effectKind {
			continue
		}
		switch {
		case !ok.succeeded():
			eff.next = nil
		case h.gen != inst.gen:
			// The effect was skipped by a condition, so it ends here.
			r.endEffect(eff)
			inst.hooks = slices.Delete(inst.hooks, i, i+1)
			i--
		case eff.next != nil:
			r.effects = append(r.effects, eff)
		}
	}
}

func (r *Runtime) endEffect(e *effect) {
	if e.cleanup != nil {
		r.cleanups = append(r.cleanups, pendingCleanup{e.inst.path, e.cleanup})
		e.cleanup = nil
	}
}

type outcome struct{ err error }

func (o outcome) succeeded() bool { return o.err == nil }

// guard runs fn and reports a panic instead of letting it end the program.
func (r *Runtime) guard(phase string, path func() string, fn func()) (o outcome) {
	defer func() {
		if v := recover(); v != nil {
			e := &ComponentError{Phase: phase, Value: v, Stack: debug.Stack()}
			if path != nil {
				e.Path = path()
			}
			o.err = e
			r.report(e)
			if r.tracer != nil {
				r.tracer.Add(trace.Record{Kind: trace.Problem, Name: fmt.Sprint(v), Path: e.Path, Note: "panic in " + phase})
			}
		}
	}()
	fn()
	return outcome{}
}

// commit publishes structural changes to the host and then runs effects.
func (r *Runtime) commit() {
	for _, inst := range r.hostDirty {
		inst.childrenDirt = false
		if inst.isMounted() {
			r.host.SetChildren(inst.host, collectHosts(inst.children, nil))
		}
	}
	clear(r.hostDirty)
	r.hostDirty = r.hostDirty[:0]

	effects := r.effects
	r.effects = nil
	for _, e := range effects {
		if e.inst.isMounted() {
			r.endEffect(e)
		}
	}
	cleanups := r.cleanups
	r.cleanups = nil
	for _, c := range cleanups {
		r.guard("effect cleanup of", c.path, c.fn)
	}
	for _, e := range effects {
		if !e.inst.isMounted() || e.next == nil {
			continue
		}
		fn := e.next
		e.next = nil
		e.deps, e.hasDeps, e.ran = e.nextDeps, e.nextHas, true
		r.guard(fmt.Sprintf("effect %q of", e.id), e.inst.path, func() { e.cleanup = fn() })
	}
}

func (i *Instance) isMounted() bool {
	i.rt.mu.Lock()
	defer i.rt.mu.Unlock()
	return i.mounted
}

func collectHosts(children []*Instance, out []HostNode) []HostNode {
	for _, c := range children {
		if c.host != nil {
			out = append(out, c.host)
		} else {
			out = collectHosts(c.children, out)
		}
	}
	return out
}

// markHostChildren notes that the primitives below inst changed.
func (r *Runtime) markHostChildren(inst *Instance) {
	for inst != nil && inst.host == nil {
		inst = inst.parent
	}
	if inst != nil && !inst.childrenDirt {
		inst.childrenDirt = true
		r.hostDirty = append(r.hostDirty, inst)
	}
}

func (r *Runtime) mount(parent *Instance, elem Node, key any, slot int) *Instance {
	inst := &Instance{rt: r, parent: parent, elem: elem, key: key, slot: slot, mounted: true}
	if parent != nil {
		inst.depth = parent.depth + 1
		inst.context = parent.context
	} else {
		inst.context = r.rootContext
	}
	switch e := elem.(type) {
	case *hostElem:
		inst.host = r.host.Create(e.kind, e.props, inst.context)
		r.reconcileChildren(inst, e.children)
	case *componentElem:
		r.evaluate(inst)
	case *fragmentElem:
		r.reconcileChildren(inst, e.children)
	case *providerElem:
		r.reconcileChildren(inst, e.children)
	case *contextElem:
		inst.context = e.derive(inst.context)
		r.reconcileChildren(inst, e.children)
	}
	return inst
}

// setContext passes a changed host context down the tree.
func (r *Runtime) setContext(inst *Instance, context any) {
	if e, ok := inst.elem.(*contextElem); ok {
		context = e.derive(context)
	}
	inst.context = context
	if inst.host != nil {
		r.host.SetContext(inst.host, context)
	}
	for _, c := range inst.children {
		r.setContext(c, context)
	}
}

// update moves inst to a new description of the same type.
func (r *Runtime) update(inst *Instance, elem Node) {
	if inst.elem == elem {
		return // the very same node was reused, so nothing below changed
	}
	prev := inst.elem
	inst.elem = elem
	switch e := elem.(type) {
	case *hostElem:
		r.host.Update(inst.host, e.props)
		r.reconcileChildren(inst, e.children)
	case *componentElem:
		// A pending update of a skipped component stays scheduled.
		if e.same != nil && e.same(prev.(*componentElem).props) {
			return
		}
		r.evaluate(inst)
	case *fragmentElem:
		r.reconcileChildren(inst, e.children)
	case *providerElem:
		if !e.same(prev.(*providerElem).value) {
			for sub := range inst.subs {
				sub.Invalidate()
			}
		}
		r.reconcileChildren(inst, e.children)
	case *contextElem:
		if e.token != prev.(*contextElem).token {
			r.setContext(inst, inst.parent.context)
		}
		r.reconcileChildren(inst, e.children)
	}
}

func (r *Runtime) unmount(inst *Instance) {
	for i := len(inst.children) - 1; i >= 0; i-- {
		r.unmount(inst.children[i])
	}
	r.mu.Lock()
	inst.mounted, inst.dirty = false, false
	r.mu.Unlock()
	for i := len(inst.hooks) - 1; i >= 0; i-- {
		if e, ok := inst.hooks[i].value.(*effect); ok && inst.hooks[i].kind == effectKind {
			r.endEffect(e)
		}
	}
	for _, p := range inst.sources {
		delete(p.subs, inst)
	}
	if inst.host != nil {
		r.host.Remove(inst.host)
	}
}

// sameType reports whether an instance of a can be updated to b.
func sameType(a, b Node) bool {
	switch b := b.(type) {
	case *hostElem:
		a, ok := a.(*hostElem)
		return ok && a.kind == b.kind
	case *componentElem:
		a, ok := a.(*componentElem)
		return ok && a.typ == b.typ
	case *fragmentElem:
		_, ok := a.(*fragmentElem)
		return ok
	case *providerElem:
		a, ok := a.(*providerElem)
		return ok && a.key == b.key
	case *contextElem:
		_, ok := a.(*contextElem)
		return ok
	}
	return false
}

// unwrap strips keys from a node; the outermost key counts.
func unwrap(n Node) (elem Node, key any) {
	for {
		k, ok := n.(*keyedElem)
		if !ok {
			return n, key
		}
		if key == nil {
			key = k.key
		}
		n = k.node
	}
}

type match struct {
	inst *Instance // nil if a new instance is needed
	elem Node
	key  any
	slot int
}

// reconcileChildren matches the new children of parent with the existing
// instances: by key where there is one, otherwise by position. An instance is
// kept if the component or primitive type is unchanged as well.
func (r *Runtime) reconcileChildren(parent *Instance, nodes []Node) {
	old := parent.children
	var buf [8]match
	matches := buf[:0]
	indexed := false // whether byKey holds the old keyed children
	at := 0
	reused := 0

	for slot, n := range nodes {
		elem, key := unwrap(n)
		if elem == nil {
			continue
		}
		for at < len(old) && old[at].slot < slot {
			at++
		}
		m := match{elem: elem, key: key, slot: slot}
		var cand *Instance
		if at < len(old) && old[at].slot == slot && old[at].key == key {
			cand = old[at]
		} else if key != nil && len(old) > 0 {
			if !indexed {
				indexed = true
				for _, o := range old {
					if o.key != nil {
						r.byKey[o.key] = o
					}
				}
			}
			cand = r.byKey[key]
		}
		if cand != nil && !cand.matched && sameType(cand.elem, elem) {
			cand.matched = true
			m.inst = cand
			reused++
		}
		matches = append(matches, m)
	}
	if indexed {
		clear(r.byKey)
	}
	r.checkKeys(parent, matches)

	changed := reused != len(old) || len(matches) != len(old)
	for _, o := range old {
		if !o.matched {
			r.unmount(o)
		}
		o.matched = false
	}
	next := old
	if changed || len(matches) > 0 {
		if !changed {
			for i := range matches {
				if matches[i].inst != old[i] {
					changed = true
					break
				}
			}
		}
		if changed {
			next = make([]*Instance, len(matches))
		}
	}
	for i := range matches {
		m := &matches[i]
		if m.inst == nil {
			m.inst = r.mount(parent, m.elem, m.key, m.slot)
		} else {
			m.inst.slot = m.slot
			r.update(m.inst, m.elem)
		}
		next[i] = m.inst
	}
	parent.children = next
	if changed {
		r.markHostChildren(parent)
	}
}

// checkKeys reports keys that occur more than once. The duplicates still
// render, but they cannot keep their state reliably.
func (r *Runtime) checkKeys(parent *Instance, matches []match) {
	keyed := 0
	for i := range matches {
		if matches[i].key != nil {
			keyed++
		}
	}
	if keyed < 2 {
		return
	}
	for i := range matches {
		m := &matches[i]
		if m.key == nil {
			continue
		}
		if _, dup := r.byKey[m.key]; dup {
			if parent.keyReported {
				continue
			}
			parent.keyReported = true
			r.report(fmt.Errorf("duplicate key %v among the children in %s; keys must be unique among siblings",
				m.key, parent.path()))
			continue
		}
		r.byKey[m.key] = nil
	}
	clear(r.byKey)
}

func (i *Instance) name() string {
	for ; i != nil; i = i.parent {
		if e, ok := i.elem.(*componentElem); ok {
			return e.typ.name()
		}
	}
	return "the root"
}

// path lists the enclosing components, outermost first.
func (i *Instance) path() string {
	var names []string
	for p := i; p != nil; p = p.parent {
		if e, ok := p.elem.(*componentElem); ok {
			n := e.typ.name()
			if p.key != nil {
				n = fmt.Sprintf("%s[%v]", n, p.key)
			}
			names = append(names, n)
		}
	}
	slices.Reverse(names)
	return strings.Join(names, " > ")
}

// Tracer returns what the events of the instance are reported to, or nil.
func (i *Instance) Tracer() *trace.Tracer {
	if i == nil {
		return nil
	}
	return i.rt.tracer
}

// Name returns the name of the component that the instance belongs to, and whether that is one of the
// application.
func (i *Instance) Name() (name string, own bool) {
	for p := i; p != nil; p = p.parent {
		if e, ok := p.elem.(*componentElem); ok {
			name = e.typ.function()
			return trace.Short(name), !trace.Framework(name)
		}
	}
	return "", false
}

// Path returns the components of the application around the instance and itself, outermost first.
func (i *Instance) Path() string {
	var names []string
	for p := i; p != nil; p = p.parent {
		if e, ok := p.elem.(*componentElem); ok {
			if n := e.typ.function(); !trace.Framework(n) {
				names = append(names, trace.Short(n))
			}
		}
	}
	slices.Reverse(names)
	return strings.Join(names, " > ")
}

// Report passes an error on.
func (i *Instance) Report(err error) { i.rt.report(err) }

// FullPath returns all components around the instance and itself, outermost first.
func (i *Instance) FullPath() string { return i.path() }
