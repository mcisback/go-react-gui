//go:build goreactgui_inspector

package ui

import (
	"errors"
	"fmt"
	"maps"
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
	"github.com/mcisback/go-react-gui/style"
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
type InspectedValue struct {
	Kind, Name, Value string

	// Edit changes the value in the running application. It is nil if that is not possible.
	Edit func(text string) error
	Text string // what Edit gets for the current value
	Bool bool   // there is only true and false
	// Reset takes a change back. It is nil if there is none.
	Reset func()
}

type inspectable interface {
	inspected() (value any, secret, ok bool)
}

// editable is a state.
type editable interface {
	edit(text string) error
}

func (c *stateCell[T]) edit(text string) error {
	v := *c.value.Load()
	if err := parseInto(reflect.ValueOf(&v).Elem(), text); err != nil {
		return err
	}
	State[T]{c}.Set(v)
	return nil
}

func (s State[T]) edit(text string) error { return s.cell.edit(text) }

// plainText returns a value as somebody would enter it, if it is simple enough for that.
func plainText(v reflect.Value) (text string, ok bool) {
	if !v.IsValid() || !v.CanInterface() {
		return "", false
	}
	if c, is := v.Interface().(Color); is {
		if !c.IsSet() {
			return "", true
		}
		return style.ColorText(c), true
	}
	switch v.Kind() {
	case reflect.String:
		return v.String(), true
	case reflect.Bool, reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64,
		reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64, reflect.Float32, reflect.Float64:
		return fmt.Sprintf("%v", reflect.Indirect(v).Convert(plainType(v.Kind()))), true
	}
	return "", false
}

// plainType is the type without methods, such as String of a time.Duration.
func plainType(k reflect.Kind) reflect.Type {
	switch {
	case k == reflect.Bool:
		return reflect.TypeFor[bool]()
	case k == reflect.Float32 || k == reflect.Float64:
		return reflect.TypeFor[float64]()
	case k >= reflect.Uint && k <= reflect.Uint64:
		return reflect.TypeFor[uint64]()
	}
	return reflect.TypeFor[int64]()
}

// parseInto sets a variable to what somebody entered.
func parseInto(v reflect.Value, text string) error {
	trimmed := strings.TrimSpace(text)
	if v.Type() == reflect.TypeFor[Color]() {
		c, err := parseColor(trimmed)
		if err != nil {
			return err
		}
		v.Set(reflect.ValueOf(c))
		return nil
	}
	switch v.Kind() {
	case reflect.String:
		v.SetString(text)
	case reflect.Bool:
		b, err := strconv.ParseBool(trimmed)
		if err != nil {
			return errors.New("write true or false")
		}
		v.SetBool(b)
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		n, err := strconv.ParseInt(trimmed, 10, v.Type().Bits())
		if err != nil {
			return errors.New("write a whole number")
		}
		v.SetInt(n)
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		n, err := strconv.ParseUint(trimmed, 10, v.Type().Bits())
		if err != nil {
			return errors.New("write a whole number that is not negative")
		}
		v.SetUint(n)
	case reflect.Float32, reflect.Float64:
		n, err := strconv.ParseFloat(trimmed, v.Type().Bits())
		if err != nil {
			return errors.New("write a number")
		}
		v.SetFloat(n)
	default:
		return errors.New("this cannot be changed here")
	}
	return nil
}

// ParseColor is set by the inspector, which contains the parser for stylesheets.
var ParseColor func(string) (Color, error)

func parseColor(s string) (Color, error) {
	if ParseColor == nil {
		return Color{}, errors.New("this cannot be changed here")
	}
	return ParseColor(s)
}

// propEdits are the changed properties of components, by instance and name.
var propEdits = map[*runtime.Instance]map[string]string{}

// adjusted returns the properties of a component with the changes of the inspector.
func adjusted[P any](ctx Context, props P) P {
	guard.Lock()
	edits := propEdits[runtime.InstanceOf(ctx)]
	guard.Unlock()
	if len(edits) == 0 {
		return props
	}
	return adjustAny(props, edits).(P)
}

// fieldOf returns a field by its name, or the value itself if it is no structure.
func fieldOf(v reflect.Value, name string) reflect.Value {
	if v.Kind() != reflect.Struct {
		return v
	}
	return v.FieldByName(name)
}

// EditedProps returns the changed properties of a component by their names. The application does not know about them.
func EditedProps(i *runtime.Instance) map[string]string {
	guard.Lock()
	defer guard.Unlock()
	return maps.Clone(propEdits[i])
}

// EditProp changes a property of a component, or takes that back.
func EditProp(i *runtime.Instance, name string, text *string) {
	guard.Lock()
	edits := maps.Clone(propEdits[i])
	if text == nil {
		delete(edits, name)
	} else {
		if edits == nil {
			edits = map[string]string{}
		}
		edits[name] = *text
	}
	if len(edits) == 0 {
		delete(propEdits, i)
	} else {
		propEdits[i] = edits
	}
	guard.Unlock()
	i.Invalidate()
}

// editState lets a value be changed if it is a simple one.
func (v *InspectedValue) editState(x any, secret bool) {
	e, is := x.(editable)
	s, ok := x.(inspectable)
	if !is || !ok || secret || trace.Secret(v.Name) {
		return
	}
	if value, _, ok := s.inspected(); ok {
		r := reflect.ValueOf(value)
		if text, ok := plainText(r); ok {
			v.Text, v.Edit, v.Bool = text, e.edit, r.Kind() == reflect.Bool
		}
	}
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
			x := InspectedValue{Kind: name, Name: f.Name, Value: valueText(f.Name, value, secret)}
			x.editState(v.Field(i).Interface(), secret)
			out = append(out, x)
		}
		return out
	}
	if s, is := h.Value.(inspectable); is {
		if v, secret, ok := s.inspected(); ok {
			x := InspectedValue{Kind: kind, Name: h.ID, Value: valueText(h.ID, v, secret)}
			x.editState(h.Value, secret)
			return []InspectedValue{x}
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
		if v.IsZero() || v.NumField() == 0 {
			return "{}"
		}
		return v.Type().String() // its fields are private
	}
	return strings.Join(parts, ", ")
}

// InspectProps lists the properties of a component that are set, with the changes of the inspector.
func InspectProps(i *runtime.Instance) (out []InspectedValue) {
	_, _, own, props, ok := i.Component()
	if !ok || props == nil {
		return nil
	}
	edits := EditedProps(i)
	v := reflect.ValueOf(adjustAny(props, edits))
	for v.Kind() == reflect.Pointer && !v.IsNil() {
		v = v.Elem()
	}
	return listProps(i, v, edits, own)
}

// adjustAny is adjust for a type that is only known at run time.
func adjustAny(props any, edits map[string]string) any {
	if len(edits) == 0 {
		return props
	}
	v := reflect.New(reflect.TypeOf(props)).Elem()
	v.Set(reflect.ValueOf(props))
	target := v
	if v.Kind() == reflect.Pointer && !v.IsNil() && v.Elem().Kind() == reflect.Struct {
		own := reflect.New(v.Type().Elem())
		own.Elem().Set(v.Elem())
		v.Set(own)
		target = own.Elem()
	}
	for name, text := range edits {
		if f := fieldOf(target, name); f.IsValid() && f.CanSet() {
			parseInto(f, text)
		}
	}
	return v.Interface()
}

// listProps lists the fields of properties. all includes simple ones that are not set.
func listProps(i *runtime.Instance, v reflect.Value, edits map[string]string, all bool) (out []InspectedValue) {
	if !v.IsValid() {
		return nil
	}
	add := func(name, text string, x reflect.Value, secret bool) {
		p := InspectedValue{Name: name, Value: text}
		if plain, ok := plainText(x); ok && !secret {
			p.Text, p.Bool = plain, x.Kind() == reflect.Bool
			p.Edit = func(text string) error {
				if err := parseInto(reflect.New(x.Type()).Elem(), text); err != nil {
					return err
				}
				EditProp(i, name, &text)
				return nil
			}
		}
		if _, changed := edits[name]; changed {
			p.Reset = func() { EditProp(i, name, nil) }
		}
		out = append(out, p)
	}
	if v.Kind() != reflect.Struct {
		add(v.Type().String(), trace.Value("", v.Interface()), v, false)
		return out
	}
	hides := false // such as the field for a password
	for _, name := range [...]string{"Password", "Secret"} {
		if f := v.FieldByName(name); f.IsValid() && f.Kind() == reflect.Bool && f.Bool() {
			hides = true
		}
	}
	for n := range v.NumField() {
		f, x := v.Type().Field(n), v.Field(n)
		_, changed := edits[f.Name]
		if x.IsZero() && !changed {
			// An empty text or a switch that is off is also something to change. The components of the framework have
			// too many of them.
			if _, simple := plainText(x); !simple && x.Type() != reflect.TypeFor[Color]() || !all || !f.IsExported() {
				continue
			}
		}
		if f.Anonymous && x.Kind() == reflect.Struct && x.CanInterface() {
			out = append(out, listProps(i, x, edits, all)...)
			continue
		}
		switch {
		case x.Kind() != reflect.Bool && trace.Secret(f.Name), hides && (f.Name == "Value" || f.Name == "Default"):
			add(f.Name, trace.HiddenValue, reflect.Value{}, true)
		case x.Kind() == reflect.Func && f.IsExported():
			add(f.Name, scene.FunctionText(x.Interface()), reflect.Value{}, true)
		case f.IsExported() && x.CanInterface():
			value := x.Interface()
			if s, is := value.(inspectable); is {
				value, _, _ = s.inspected()
			}
			add(f.Name, setText(f.Name, reflect.ValueOf(value)), x, false)
		default:
			add(f.Name, x.Type().String(), reflect.Value{}, true)
		}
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
