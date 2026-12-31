// Package runtime turns descriptions of an interface into a retained tree of
// component instances and keeps that tree up to date. It decides which
// components to evaluate and which instances survive; it knows nothing about
// layout or painting, which it reaches through the Host interface.
//
// Everything runs on the UI thread, except Instance.Invalidate and
// Runtime.Dispatch, which are safe to call from any goroutine.
package runtime

import (
	"reflect"
	goruntime "runtime"
	"strings"
)

// Node describes a part of the interface. Nodes are immutable and cheap; a nil
// Node renders nothing but still occupies its position among its siblings.
type Node interface{ isNode() }

type hostElem struct {
	kind     string
	props    any
	children []Node
}

type componentType struct {
	code  uintptr // entry point of the component function
	props any     // typed nil pointer that tells generic instantiations apart
}

type componentElem struct {
	typ    componentType
	render func(Context) Node
	props  any
	same   func(prevProps any) bool // nil unless memoized
}

type fragmentElem struct{ children []Node }

type providerElem struct {
	key      any // identity of the typed context
	value    any
	same     func(prev any) bool
	children []Node
}

// contextElem changes what the host learns about the place of the primitives below.
type contextElem struct {
	derive   func(outer any) any
	children []Node
	token    any
}

type keyedElem struct {
	key  any
	node Node
}

func (*hostElem) isNode()      {}
func (*componentElem) isNode() {}
func (*fragmentElem) isNode()  {}
func (*providerElem) isNode()  {}
func (*keyedElem) isNode()     {}
func (*contextElem) isNode()   {}

// Primitive describes an element that is implemented by the Host.
func Primitive(kind string, props any, children []Node) Node {
	return &hostElem{kind, props, children}
}

// Component describes an instance of a component. fn is the user's function and
// serves as the identity of the component; typ separates instantiations of
// generic components and must be a typed nil pointer. If same is not nil, it
// reports whether evaluation can be skipped for unchanged props.
func Component(fn, typ any, render func(Context) Node, props any, same func(prev any) bool) Node {
	return &componentElem{
		typ:    componentType{reflect.ValueOf(fn).Pointer(), typ},
		render: render,
		props:  props,
		same:   same,
	}
}

// Fragment groups nodes without adding a box.
func Fragment(children []Node) Node { return &fragmentElem{children} }

// Provider makes a value available to descendants through UseContext.
func Provider(key, value any, same func(prev any) bool, children []Node) Node {
	return &providerElem{key, value, same, children}
}

// HostContext passes a value to the Host along with all primitives below. derive
// computes it from the value further out. It is called again only if token changes,
// which must be comparable.
func HostContext(token any, derive func(outer any) any, children []Node) Node {
	return &contextElem{derive: derive, children: children, token: token}
}

// Keyed gives a node an identity among its siblings.
func Keyed(key any, n Node) Node { return &keyedElem{key, n} }

// name returns a readable component name such as "main.Counter".
func (t componentType) name() string {
	f := goruntime.FuncForPC(t.code)
	if f == nil {
		return "component"
	}
	n := f.Name()
	n = n[strings.LastIndexByte(n, '/')+1:]
	return strings.TrimSuffix(n, "-fm")
}

// function returns the complete name of the function.
func (t componentType) function() string {
	if f := goruntime.FuncForPC(t.code); f != nil {
		return f.Name()
	}
	return "component"
}
