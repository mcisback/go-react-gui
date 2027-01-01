//go:build goreactgui_inspector

package ui

import (
	"reflect"
	"strconv"
	"strings"
	"sync"
	"unsafe"

	"github.com/mcisback/go-react-gui/backend"
	"github.com/mcisback/go-react-gui/internal/engine"
	"github.com/mcisback/go-react-gui/internal/fonts"
	"github.com/mcisback/go-react-gui/internal/runtime"
	"github.com/mcisback/go-react-gui/internal/scene"
	"github.com/mcisback/go-react-gui/internal/text"
	"github.com/mcisback/go-react-gui/internal/trace"
)

// This file is only part of applications that are started with the inspector; see package inspector.

// InspectorApplication returns the content of the window of the inspector. It is an application of its own, so that
// nothing of it appears in the inspected one.
func InspectorApplication(o WindowOptions, app func(Context) Node, c Capabilities) (backend.Application, error) {
	loaded, err := text.LoadFonts(fonts.Builtin())
	if err != nil {
		return nil, err
	}
	a := newApplication(o, app, c, loaded)
	a.(*engine.View).NotInspected()
	return a, nil
}

// InspectedValue is something that a component keeps, as text.
type InspectedValue struct{ Kind, Name, Value string }

type inspectable interface {
	inspected() (value any, secret, ok bool)
}

func (c *stateCell[T]) inspected() (value any, secret, ok bool) {
	return *c.value.Load(), c.secret, true
}

func (s State[T]) inspected() (value any, secret, ok bool) {
	if s.cell == nil {
		return nil, false, false
	}
	return s.cell.inspected()
}

func (m *memo[T]) inspected() (value any, secret, ok bool) { return m.value, false, true }

func (r *Ref[T]) inspected() (value any, secret, ok bool) { return r.Current, false, true }

func valueText(name string, v any, secret bool) string {
	if secret {
		return trace.HiddenValue
	}
	return trace.Value(name, v)
}

// InspectHook describes what a component keeps with a hook. A controller consists of several values.
func InspectHook(h runtime.Hook) (out []InspectedValue) {
	kind := strings.ToLower(strings.TrimPrefix(string(h.Kind), "Use"))
	if h.Kind == controllerKind {
		v := reflect.ValueOf(h.Value)
		if v.Kind() != reflect.Pointer || v.Elem().Kind() != reflect.Struct {
			return nil
		}
		v = v.Elem()
		name := v.Type().Name()
		for i := range v.NumField() {
			f := v.Type().Field(i)
			if f.Type == reflect.TypeFor[Controller]() || !f.IsExported() {
				continue
			}
			value := v.Field(i).Interface()
			secret := f.Tag.Get("trace") == "-"
			if s, is := value.(inspectable); is {
				var ok bool
				if value, _, ok = s.inspected(); !ok {
					continue
				}
			} else if f.Type.Kind() == reflect.Func {
				continue
			}
			out = append(out, InspectedValue{name, f.Name, valueText(f.Name, value, secret)})
		}
		return out
	}
	if s, is := h.Value.(inspectable); is {
		if v, secret, ok := s.inspected(); ok {
			return []InspectedValue{{kind, h.ID, valueText(h.ID, v, secret)}}
		}
	}
	return nil
}

// setText writes a value like trace.Value, but leaves out what is not set in structures, such as most fields of a Style.
func setText(name string, v reflect.Value) string {
	if d, ok := v.Interface().(Dimension); ok {
		return d.Text()
	}
	if _, ok := v.Interface().(Node); ok {
		return "elements"
	}
	if v.Kind() == reflect.Bool {
		return strconv.FormatBool(v.Bool())
	}
	_, named := v.Interface().(interface{ String() string })
	if v.Kind() == reflect.Pointer && !named && trace.Framework(v.Type().Elem().PkgPath()+".") {
		return v.Type().String()
	}
	if v.Kind() != reflect.Struct || named || trace.Secret(name) {
		return trace.Value(name, v.Interface())
	}
	var parts []string
	for i := range v.NumField() {
		if f := v.Type().Field(i); f.IsExported() && !v.Field(i).IsZero() {
			parts = append(parts, f.Name+": "+setText(f.Name, v.Field(i)))
		}
	}
	if len(parts) == 0 {
		return trace.Value(name, v.Interface())
	}
	return strings.Join(parts, ", ")
}

// InspectProps lists the properties of a component that are set.
func InspectProps(props any) (out []InspectedValue) {
	v := reflect.ValueOf(props)
	for v.Kind() == reflect.Pointer && !v.IsNil() {
		v = v.Elem()
	}
	if !v.IsValid() {
		return nil
	}
	if v.Kind() != reflect.Struct {
		return []InspectedValue{{"", v.Type().String(), trace.Value("", v.Interface())}}
	}
	hides := false // such as the field for a password
	for _, name := range [...]string{"Password", "Secret"} {
		if f := v.FieldByName(name); f.IsValid() && f.Kind() == reflect.Bool && f.Bool() {
			hides = true
		}
	}
	for i := range v.NumField() {
		f, x := v.Type().Field(i), v.Field(i)
		if x.IsZero() {
			continue
		}
		if f.Anonymous && x.Kind() == reflect.Struct && x.CanInterface() {
			out = append(out, InspectProps(x.Interface())...)
			continue
		}
		var text string
		switch {
		case x.Kind() != reflect.Bool && trace.Secret(f.Name), hides && (f.Name == "Value" || f.Name == "Default"):
			text = trace.HiddenValue
		case x.Kind() == reflect.Func && f.IsExported():
			text = scene.FunctionText(x.Interface())
		case f.IsExported() && x.CanInterface():
			value := x.Interface()
			if s, is := value.(inspectable); is {
				value, _, _ = s.inspected()
			}
			text = setText(f.Name, reflect.ValueOf(value))
		default:
			text = x.Type().String()
		}
		out = append(out, InspectedValue{"", f.Name, text})
	}
	return out
}

// originals holds the functions of the application behind closures of the framework, by the address of the closure. An
// address is used again after its closure is gone, but only closures that are registered here are looked up.
var originals = map[uintptr]func(){}

func addressOf(fn func(*PointerEvent)) uintptr { return **(**uintptr)(unsafe.Pointer(&fn)) }

func closureOf(fn func(*PointerEvent)) uintptr {
	return uintptr(*(*unsafe.Pointer)(unsafe.Pointer(&fn)))
}

// wrapper is the code of the closures that clicked makes.
var (
	wrapper uintptr
	guard   sync.Mutex // tests run several applications at the same time
)

func remember(wrapped func(*PointerEvent), fn func()) func(*PointerEvent) {
	guard.Lock()
	defer guard.Unlock()
	wrapper = addressOf(wrapped)
	if len(originals) > 20000 {
		clear(originals) // those that are still in use come back when their component is evaluated again
	}
	originals[closureOf(wrapped)] = fn
	return wrapped
}

func init() {
	scene.Original = func(fn any) any {
		f, ok := fn.(func(*PointerEvent))
		if !ok {
			return fn
		}
		if reflect.ValueOf(f).Pointer() == reflect.ValueOf(ignored).Pointer() {
			return nil
		}
		guard.Lock()
		defer guard.Unlock()
		if addressOf(f) == wrapper {
			if o := originals[closureOf(f)]; o != nil {
				return o
			}
		}
		return fn
	}
}
