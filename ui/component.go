package ui

import "github.com/mcisback/go-react-gui/internal/runtime"

// Node describes a part of the interface. A nil Node renders nothing, which
// makes conditional rendering a plain if statement:
//
//	var details ui.Node
//	if open.Get() {
//		details = ui.Text("…")
//	}
//	return ui.Column(header, details)
//
// A nil Node keeps its place, so siblings do not lose their state when it comes
// and goes. Nodes are immutable and may be passed around and reused freely.
type Node = runtime.Node

// Context identifies the component instance being evaluated. Hooks need it. It
// must not be kept beyond the call.
type Context = runtime.Context

// Component places an instance of a component without props.
//
// An instance is recognized across evaluations by its function and by its key
// or position among its siblings, and keeps its state for as long as those
// match.
func Component(fn func(Context) Node) Node {
	return runtime.Component(fn, (*struct{})(nil), fn, nil, nil)
}

// ComponentWithProps places an instance of a component with props.
//
//	type GreetingProps struct{ Name string }
//
//	func Greeting(ctx ui.Context, p GreetingProps) ui.Node {
//		return ui.Text("Hello, " + p.Name)
//	}
//
//	ui.ComponentWithProps(Greeting, GreetingProps{Name: "Ada"})
//
// Children and slots are ordinary props of type []Node and Node.
func ComponentWithProps[P any](fn func(Context, P) Node, props P) Node {
	return runtime.Component(fn, (*P)(nil), func(ctx Context) Node { return fn(ctx, adjusted(ctx, props)) }, props, nil)
}

// ComponentWith is the former name of ComponentWithProps, and does the same.
//
// Deprecated: Use ComponentWithProps. "greg upgrade" changes it in your code.
func ComponentWith[P any](fn func(Context, P) Node, props P) Node {
	return ComponentWithProps(fn, props)
}

// Memo is like ComponentWithProps, but does not evaluate the component again when
// its parent is evaluated with equal props. State and context changes still
// reach it. The component must depend on nothing but props, state and context.
func Memo[P comparable](fn func(Context, P) Node, props P) Node {
	return runtime.Component(fn, (*P)(nil), func(ctx Context) Node { return fn(ctx, adjusted(ctx, props)) }, props,
		func(prev any) bool { p, ok := prev.(P); return ok && p == props })
}

// Keyed gives a node an identity that does not depend on its position. Use it
// for the items of lists that can be reordered, inserted into or filtered. Keys
// must be unique among siblings.
func Keyed[K comparable](key K, n Node) Node { return runtime.Keyed(key, n) }

// Fragment groups nodes without adding a box around them. The usual way to
// render a list is to build a slice in a loop and pass it to a container or to
// Fragment.
func Fragment(children ...Node) Node { return runtime.Fragment(children) }

// Dispatch runs fn on the UI thread before the next frame. Unlike other uses of
// a Context, it is allowed at any time and from any goroutine. Updates made
// inside fn appear together.
func Dispatch(ctx Context, fn func()) { runtime.InstanceOf(ctx).Dispatch(fn) }
