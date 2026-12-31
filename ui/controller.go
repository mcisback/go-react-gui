package ui

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"reflect"
	"runtime/debug"
	"slices"
	"strings"
	"time"
	"unsafe"

	"github.com/mcisback/go-react-gui/internal/runtime"
	"github.com/mcisback/go-react-gui/internal/scene"
	"github.com/mcisback/go-react-gui/internal/trace"
)

// Controller is embedded in the controllers of an application. A controller holds the state of a
// component and has a method for each event, in a file of its own. The component is then only the view:
// it says what is on screen, and which method handles which event.
//
//	type CounterController struct {
//		ui.Controller
//		Count ui.State[int]
//	}
//
//	func NewCounterController() *CounterController { return ui.NewController(&CounterController{}) }
//
//	func (c *CounterController) Increment() { c.Count.Set(c.Count.Get() + 1) }
//
//	func Counter(ctx ui.Context) ui.Node {
//		c := ui.UseController(ctx, NewCounterController)
//		return ui.Button(fmt.Sprint(c.Count.Get()), c.Increment)
//	}
//
// A state with the tag `trace:"-"`, or a name such as Password or Token, does not show its value in traces.
//
// Methods are ordinary functions, so they fit into every property for events. A controller can also have
// these methods:
//
//   - Events() ui.Events returns what it catches from the components inside of its own; see Emit.
//   - Mounted() is called when the component has appeared, and Removed() when it is gone.
type Controller struct{ life *life }

// life is what a controller shares with the framework.
type life struct {
	inst *runtime.Instance // nil without a window, in tests
	name string
	ctx  context.Context
	stop context.CancelFunc
	sent []any
}

func (c *Controller) base() *Controller { return c }

// Based is implemented by everything that embeds Controller.
type Based interface{ base() *Controller }

type binder interface {
	bind(inst *runtime.Instance, owner string, field reflect.StructField)
}

func (c *Controller) bind(inst *runtime.Instance, owner string, _ reflect.StructField) {
	if c.life == nil {
		c.life = &life{}
	}
	l := c.life
	l.inst, l.name = inst, owner
	if l.ctx == nil || l.ctx.Err() != nil {
		l.ctx, l.stop = context.WithCancel(context.Background())
	}
}

func (s *State[T]) bind(inst *runtime.Instance, owner string, field reflect.StructField) {
	if s.cell == nil {
		var zero T
		s.cell = newCell(zero)
	}
	if s.cell.inst != nil {
		return // it belongs to another component, which has passed it on
	}
	s.cell.inst, s.cell.owner, s.cell.id = inst, owner, field.Name
	s.cell.secret = field.Tag.Get("trace") == "-"
}

// StateOf returns a state that begins with a value, for a field of a controller. Fields that begin with the
// zero value do not need it.
func StateOf[T any](v T) State[T] { return State[T]{newCell(v)} }

// NewController completes a controller, so that it can be used: states that are not set begin with the zero
// value. Call it in the function that creates the controller. Without a component, as in tests, everything
// works as usual, but immediately; see Async and Controller.Sent.
func NewController[C any](c *C) *C {
	bindAll(c, nil)
	return c
}

// bindAll connects the fields of a controller that belong to the framework, also those that are not
// exported.
func bindAll(c any, inst *runtime.Instance) {
	if v := reflect.ValueOf(c).Elem(); v.Kind() == reflect.Struct {
		bindFields(v, inst, v.Type().Name())
	}
}

func bindFields(v reflect.Value, inst *runtime.Instance, owner string) {
	for i := range v.NumField() {
		f, t := v.Field(i), v.Type().Field(i)
		if b, ok := reflect.NewAt(f.Type(), unsafe.Pointer(f.UnsafeAddr())).Interface().(binder); ok {
			b.bind(inst, owner, t)
		} else if t.Anonymous && f.Kind() == reflect.Struct {
			bindFields(f, inst, owner) // something that several controllers have in common
		}
	}
}

const controllerKind runtime.HookKind = "UseController"

// UseController returns the controller of the component. create makes it when the component appears. From
// then on, the component always gets the same one.
//
// To give it something from the properties of the component, assign that afterwards:
//
//	c := ui.UseController(ctx, NewCardController)
//	c.Card = p.Card
func UseController[C any](ctx Context, create func() *C) *C {
	name := reflect.TypeFor[C]().Name()
	c := runtime.UseHook(ctx, controllerKind, name, func(inst *runtime.Instance) any {
		c := create()
		if c == nil {
			panic("UseController: the function that creates the " + name + " returned nil")
		}
		bindAll(c, inst)
		return c
	}).(*C)
	UseEffect(ctx, name+" life", func() func() {
		var t *trace.Tracer
		var path string
		b, based := any(c).(Based)
		if based {
			inst := b.base().life.inst
			t, path = inst.Tracer(), inst.Path()
		}
		func() {
			defer t.Begin(trace.Record{Kind: trace.Mounted, Name: name, Path: path})()
			if m, ok := any(c).(interface{ Mounted() }); ok {
				m.Mounted()
			}
		}()
		return func() {
			defer t.Begin(trace.Record{Kind: trace.Removed, Name: name, Path: path})()
			if based {
				b.base().life.stop()
			}
			if r, ok := any(c).(interface{ Removed() }); ok {
				r.Removed()
			}
		}
	}, Once())
	return c
}

// Events are what a controller catches:
//
//	func (c *BoardController) Events() ui.Events {
//		return ui.Events{ui.Catch(c.OnCardMoved), ui.Catch(c.OnCardDeleted)}
//	}
type Events []Catcher

// Catcher handles one type of event. Catch returns it.
type Catcher struct {
	typ  reflect.Type
	fn   any
	call func(any)
}

// Catch handles the events of the type that fn takes.
func Catch[E any](fn func(E)) Catcher {
	return Catcher{reflect.TypeFor[E](), fn, func(e any) { fn(e.(E)) }}
}

// Emit sends an event to the controllers around the component. An event is a value of a type of your own, and
// says what has happened:
//
//	type CardDeleted struct{ ID int }
//
//	c.Emit(CardDeleted{c.Card.ID})
//
// The nearest controller that catches this type handles it, before Emit returns; see Events. If it should go
// further, that one can emit it again. If nobody catches it, that is reported as an error. Emit has to be
// called on the UI thread, as in all handlers.
func (c *Controller) Emit(event any) {
	l := c.life
	if l == nil {
		panic("Emit: the controller is not complete; create it with ui.NewController")
	}
	if l.inst == nil {
		l.sent = append(l.sent, event)
		return
	}
	t := l.inst.Tracer()
	what := reflect.TypeOf(event)
	record := trace.Record{Kind: trace.Emit}
	if t != nil {
		record.Name, record.Value = eventName(what), trace.Value(what.Name(), event)
		record.By, record.At = trace.Caller()
	}
	var around []string // for the message
	hint := ""
	found := l.inst.Around(controllerKind, func(v any, at *runtime.Instance) bool {
		if b, ok := v.(Based); ok && b.base() == c {
			return false
		}
		name := reflect.TypeOf(v).Elem().Name()
		listener, ok := v.(interface{ Events() Events })
		if !ok {
			around = append(around, name+", which has no method Events() ui.Events")
			return false
		}
		var catches []string
		for _, h := range listener.Events() {
			if h.typ == what {
				if t != nil {
					handler, _ := trace.Function(h.fn)
					record.Note = "caught by " + cmp.Or(handler, name)
					record.Path = at.Path()
				}
				defer t.Begin(record)()
				h.call(event)
				return true
			}
			catches = append(catches, eventName(h.typ))
			if h.typ.Kind() == reflect.Pointer && h.typ.Elem() == what || what.Kind() == reflect.Pointer && what.Elem() == h.typ {
				hint = fmt.Sprintf("\n  %s catches %s, which is another type because of the pointer.", name, eventName(h.typ))
			}
		}
		around = append(around, name+", which catches "+cmp.Or(strings.Join(catches, ", "), "nothing"))
		return false
	})
	if found {
		return
	}
	by, at := trace.Caller()
	message := fmt.Sprintf("nobody catches the event %s, which %s sent at %s.", eventName(what), by, at)
	if len(around) == 0 {
		message += "\n  There is no controller around " + cmp.Or(l.inst.Path(), l.name) + "."
	} else {
		message += "\n  Around it, from the inside to the outside: " + strings.Join(around, "; ") + "."
	}
	message += hint + fmt.Sprintf("\n  To handle it, add ui.Catch(c.On%s) to Events() of one of them.", what.Name())
	record.Note = "nobody catches it"
	t.Add(record)
	l.inst.Report(errors.New(message))
}

func eventName(t reflect.Type) string {
	if t.Kind() == reflect.Pointer {
		return "*" + eventName(t.Elem())
	}
	return cmp.Or(t.Name(), t.String())
}

// Sent returns the events that a controller without a component has emitted, for tests:
//
//	c := NewLoginController()
//	c.OnSubmit()
//	if !reflect.DeepEqual(c.Sent(), []any{LoggedIn{"ada"}}) { … }
func (c *Controller) Sent() []any {
	if c.life == nil {
		return nil
	}
	return slices.Clone(c.life.sent)
}

// Context ends when the component is removed. Pass it to what takes long, such as requests to a server. For
// most cases, Async is simpler.
func (c *Controller) Context() context.Context {
	if c.life == nil {
		return context.Background()
	}
	return c.life.ctx
}

// Window returns the window that shows the component. Without a component, its methods do nothing.
func (c *Controller) Window() Window {
	if c.life == nil || c.life.inst == nil {
		return Window{}
	}
	v, _ := c.life.inst.Lookup(windowContext)
	w, _ := v.(Window)
	return w
}

// Async runs work in the background, and then done on the UI thread with what it returned. The window stays
// usable in the meantime.
//
//	c.Busy.Set(true)
//	ui.Async(c, func(ctx context.Context) (string, error) { return login(ctx, email, password) }, c.loggedIn)
//
// Read states before, not in work, because the user may change them in the meantime. If the component disappears,
// or cancel is called, the context ends and done is not called anymore. So keep cancel to replace work that is
// going on, such as a search for an earlier text. A panic in work becomes an error.
//
// Without a component, as in tests, work and done run before Async returns.
func Async[T any](c Based, work func(context.Context) (T, error), done func(T, error)) (cancel func()) {
	l := c.base().life
	if l == nil {
		panic("Async: the controller is not complete; create it with ui.NewController")
	}
	run := func(ctx context.Context) (v T, err error) {
		defer func() {
			if p := recover(); p != nil {
				err = &ComponentError{Phase: "background work of " + l.name, Value: p, Stack: debug.Stack()}
				if l.inst != nil {
					l.inst.Report(err)
				}
			}
		}()
		return work(ctx)
	}
	if l.inst == nil {
		if v, err := run(l.ctx); done != nil {
			done(v, err)
		}
		return func() {}
	}
	t := l.inst.Tracer()
	name := l.name
	record := trace.Record{Kind: trace.Async, Name: name, Note: "started"}
	if t != nil {
		if f, _ := trace.Function(work); f != "" {
			record.Name = f
		}
		record.By, record.At = trace.Caller()
	}
	n := t.Add(record)
	ctx, stop := context.WithCancel(l.ctx)
	begin := time.Now()
	go func() {
		v, err := run(ctx)
		took := float64(time.Since(begin).Microseconds()) / 1000
		l.inst.Dispatch(func() {
			end := trace.Record{Kind: trace.Async, Name: record.Name, Took: took, Cause: n, Note: "done"}
			if ctx.Err() != nil {
				end.Note = "canceled"
				t.Add(end)
				return
			}
			stop()
			if err != nil {
				end.Note = "failed: " + err.Error()
			}
			defer t.Begin(end)()
			if done != nil {
				trace.Called("done", done)(v, err)
			}
		})
	}()
	return stop
}

// With makes a handler that passes a value on, for example in lists:
//
//	ui.Button("Delete", ui.With(c.Delete, task.ID))
func With[A any](fn func(A), value A) func() {
	return func() { trace.Called("With", fn)(value) }
}

// Listeners are for Listen.
type Listeners struct {
	// OnHover is called with true when the pointer comes over one of the elements, and with false when it
	// is over none of them anymore.
	OnHover func(over bool)
	// OnFocus is called when one of the elements gets the keyboard focus, and OnBlur when none has it
	// anymore.
	OnFocus func()
	OnBlur  func()
	// OnClick is called for clicks on elements that do not handle them themselves, such as a button without
	// a function. Enter and Space count, too, if the element has the focus.
	OnClick func()
}

// Listen reports events of any elements, also of those that have no properties for them. It has no influence on
// layout and styles.
//
//	ui.Listen(ui.Listeners{OnHover: c.ShowHint}, ui.Button("Save", c.Save))
//
// It can also connect elements that were made without functions:
//
//	addButton := ui.Button("Add")
//	return ui.Listen(ui.Listeners{OnClick: c.Add}, addButton)
func Listen(l Listeners, children ...Node) Node {
	b := &scene.BoxProps{Meta: scene.Meta{Name: "listen"}, Contents: true}
	if l.OnHover != nil {
		hover := func(over bool) func(*PointerEvent) {
			return func(*PointerEvent) { trace.Called("OnHover", l.OnHover)(over) }
		}
		b.OnPointerEnter, b.OnPointerLeave = hover(true), hover(false)
	}
	if l.OnClick != nil {
		b.OnClick = clicked(l.OnClick)
	}
	if l.OnFocus != nil || l.OnBlur != nil {
		b.OnFocusWithin = func(focused bool) {
			switch {
			case focused && l.OnFocus != nil:
				trace.Called("OnFocus", l.OnFocus)()
			case !focused && l.OnBlur != nil:
				trace.Called("OnBlur", l.OnBlur)()
			}
		}
	}
	return runtime.Primitive(scene.BoxKind, b, children)
}
