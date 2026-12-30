package ui

import (
	"reflect"
	"sync/atomic"

	"github.com/mcisback/go-react-gui/internal/runtime"
)

// Hooks are identified by an id that is unique within the component. In
// contrast to React they may be called conditionally and in any order. Misuse,
// such as a repeated id, is reported together with the component's name.

// equality returns a comparison for T. Values that cannot be compared count as
// different.
func equality[T any]() func(a, b T) bool {
	if !reflect.TypeFor[T]().Comparable() {
		return func(a, b T) bool { return false }
	}
	return func(a, b T) (same bool) {
		// An interface may still hold an incomparable value.
		defer func() { _ = recover() }()
		return any(a) == any(b)
	}
}

type stateCell[T any] struct {
	value atomic.Pointer[T]
	inst  *runtime.Instance
	equal func(a, b T) bool
}

// State is a handle on a value that belongs to a component instance. Handles
// are small, stay valid across evaluations, and may be captured by event
// handlers and used from any goroutine.
type State[T any] struct{ cell *stateCell[T] }

// UseState returns the state stored under id, created with the given initial
// value when the component first uses it.
func UseState[T any](ctx Context, id string, initial T) State[T] {
	v := runtime.UseHook(ctx, "UseState", id, func(inst *runtime.Instance) any {
		c := &stateCell[T]{inst: inst, equal: equality[T]()}
		c.value.Store(&initial)
		return c
	})
	return State[T]{typed[*stateCell[T]](ctx, "UseState", id, v)}
}

// Get returns the current value, including updates that are not on screen yet.
func (s State[T]) Get() T { return *s.cell.value.Load() }

// Set replaces the value and schedules the component for evaluation, unless
// the new value equals the old one. Any number of updates before the next frame
// cause a single evaluation. Setting state of a removed component is harmless.
//
// Slices and maps must be replaced rather than modified in place.
func (s State[T]) Set(v T) {
	if old := s.cell.value.Swap(&v); !s.cell.equal(*old, v) {
		s.cell.inst.Invalidate()
	}
}

// Update replaces the value with fn(current). It is atomic: concurrent updates
// are never lost. fn may be called more than once and must have no side effects.
func (s State[T]) Update(fn func(T) T) {
	for {
		old := s.cell.value.Load()
		v := fn(*old)
		if s.cell.value.CompareAndSwap(old, &v) {
			if !s.cell.equal(*old, v) {
				s.cell.inst.Invalidate()
			}
			return
		}
	}
}

// Deps says when an effect runs or a memoized value is computed again.
type Deps struct {
	values []any
	always bool
}

// On depends on the given values, which must be comparable with ==.
func On(values ...any) Deps { return Deps{values: values} }

// Once never changes: an effect runs when the component is mounted and is
// cleaned up when it is removed.
func Once() Deps { return Deps{} }

// Always changes with every evaluation.
func Always() Deps { return Deps{always: true} }

// UseEffect runs fn after the interface was updated: the first time, and again
// whenever deps change. If fn returns a function, that is called to clean up
// before the effect runs again, when the component is removed, and when an
// evaluation no longer reaches the UseEffect call.
func UseEffect(ctx Context, id string, fn func() func(), deps Deps) {
	runtime.UseEffect(ctx, id, fn, deps.values, !deps.always)
}

type memo[T any] struct {
	value T
	deps  []any
	valid bool
}

// UseMemo returns the result of fn, computing it again only when deps change.
func UseMemo[T any](ctx Context, id string, fn func() T, deps Deps) T {
	v := runtime.UseHook(ctx, "UseMemo", id, func(*runtime.Instance) any { return &memo[T]{} })
	m := typed[*memo[T]](ctx, "UseMemo", id, v)
	if deps.always || !m.valid || !runtime.SameDeps(m.deps, deps.values, id) {
		m.value, m.deps, m.valid = fn(), deps.values, true
	}
	return m.value
}

// Ref holds a value that survives evaluations but does not cause them. It must
// only be used on the UI thread.
type Ref[T any] struct{ Current T }

// UseRef returns the Ref stored under id.
func UseRef[T any](ctx Context, id string, initial T) *Ref[T] {
	v := runtime.UseHook(ctx, "UseRef", id, func(*runtime.Instance) any { return &Ref[T]{initial} })
	return typed[*Ref[T]](ctx, "UseRef", id, v)
}

func typed[H any](ctx Context, kind runtime.HookKind, id string, v any) H {
	h, ok := v.(H)
	if !ok {
		runtime.WrongHookType(ctx, kind, id, v, h)
	}
	return h
}

// ContextValue passes a value to all components below a provider without
// handing it through their props. Declare one as a package variable:
//
//	var CurrentUser = ui.NewContext("user", User{})
type ContextValue[T any] struct {
	name     string
	fallback T
	equal    func(a, b T) bool
}

// NewContext declares a context. The fallback is used where there is no
// provider; the name appears in diagnostics.
func NewContext[T any](name string, fallback T) *ContextValue[T] {
	return &ContextValue[T]{name, fallback, equality[T]()}
}

// Provide sets the value for the given children and everything below them.
// Components that use the context are evaluated again when the value changes.
func (c *ContextValue[T]) Provide(value T, children ...Node) Node {
	return runtime.Provider(c, value, func(prev any) bool {
		// A nil interface value does not survive the conversion to any.
		p, _ := prev.(T)
		return c.equal(p, value)
	}, children)
}

// UseContext returns the value from the nearest provider.
func UseContext[T any](ctx Context, c *ContextValue[T]) T {
	v, ok := runtime.UseContext(ctx, c, c.name)
	if !ok {
		return c.fallback
	}
	t, _ := v.(T)
	return t
}
