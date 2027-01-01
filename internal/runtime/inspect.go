//go:build goreactgui_inspector

package runtime

import (
	goruntime "runtime"
	"slices"

	"github.com/mcisback/go-react-gui/internal/trace"
)

// This file gives the inspector access to the tree of components. See package inspector.

// Hook is something that a component keeps.
type Hook struct {
	ID    string
	Kind  HookKind
	Value any
}

// Tree returns the outermost instance.
func (r *Runtime) Tree() *Instance { return r.root }

// Mounted reports whether the instance still exists.
func (i *Instance) Mounted() bool { return i.isMounted() }

// Parent returns the instance around this one.
func (i *Instance) Parent() *Instance { return i.parent }

// Inside returns the instances below, in order.
func (i *Instance) Inside() []*Instance { return slices.Clone(i.children) }

// HostNode returns the primitive, or nil if this is something else.
func (i *Instance) HostNode() HostNode { return i.host }

// Hosts returns the outermost primitives of the instance.
func (i *Instance) Hosts() []HostNode {
	if i.host != nil {
		return []HostNode{i.host}
	}
	return collectHosts(i.children, nil)
}

// Key returns the key among the siblings, or nil.
func (i *Instance) Key() any { return i.key }

// Evaluated returns how often the component was evaluated.
func (i *Instance) Evaluated() uint64 { return i.gen }

// Component describes the component if the instance is one. own tells that it belongs to the application, and at where
// its function is.
func (i *Instance) Component() (name, at string, own bool, props any, ok bool) {
	e, ok := i.elem.(*componentElem)
	if !ok {
		return "", "", false, nil, false
	}
	function := e.typ.function()
	if f := goruntime.FuncForPC(e.typ.code); f != nil {
		file, line := f.FileLine(e.typ.code)
		at = trace.Place(file, line)
	}
	return trace.Short(function), at, !trace.Framework(function), e.props, true
}

// Hooks returns what the component keeps.
func (i *Instance) Hooks() (out []Hook) {
	for _, h := range i.hooks {
		out = append(out, Hook{h.id, h.kind, h.value})
	}
	return out
}
