package widgets

import (
	"slices"

	"github.com/mcisback/go-react-gui/ui"
)

// Problems are the mistakes in a form, by the names of the fields. The name "" is for the form
// as a whole.
type Problems map[string]string

// FormOptions configures UseForm.
type FormOptions[T any] struct {
	Initial T
	// Validate returns what is wrong with the values, or nil. It can compare fields with each
	// other, and is called often, so it must be fast.
	Validate func(T) Problems
	// Submit saves the values. It runs on a goroutine of its own, so it may take its time and
	// also check what only a server knows. Its problems are shown like those of Validate.
	Submit func(T) (Problems, error)
	// OnSuccess is called on the UI thread after Submit returned without problems.
	OnSuccess func(T)
}

type formState[T any] struct {
	values   T
	touched  []string // fields that the user has left
	changed  bool
	tried    bool // to submit
	sending  bool
	problems Problems // from Submit
}

// Form manages the values of a form: which fields were touched, what is wrong, and whether it
// is being submitted. The values have your own type; there are no maps and no reflection.
type Form[T any] struct {
	state   ui.State[formState[T]]
	options FormOptions[T]
	alive   *ui.Ref[bool]
	ctx     ui.Context
}

// UseForm returns the form of a component.
//
//	form := widgets.UseForm(ctx, "login", widgets.FormOptions[Login]{Validate: check, Submit: login})
//	name := widgets.FormField(form, "name", func(l *Login) *string { return &l.Name })
//
//	widgets.Input(widgets.InputProps{Label: "Name", Value: name.Value, Error: name.Error, OnBlur: name.Touch})
//	widgets.ActionButton(widgets.ActionButtonProps{Text: "Log in", Loading: form.Sending(), OnClick: form.Submit})
func UseForm[T any](ctx ui.Context, id string, o FormOptions[T]) Form[T] {
	f := Form[T]{state: ui.UseState(ctx, id, formState[T]{values: o.Initial}), options: o, alive: ui.UseRef(ctx, id+"/alive", true), ctx: ctx}
	ui.UseEffect(ctx, id+"/life", func() func() {
		f.alive.Current = true
		return func() { f.alive.Current = false }
	}, ui.Once())
	return f
}

// Values returns the current values.
func (f Form[T]) Values() T { return f.state.Get().values }

// Set changes the values from outside, for example after loading them.
func (f Form[T]) Set(v T) {
	f.state.Update(func(s formState[T]) formState[T] { s.values = v; return s })
}

// Reset returns to the initial values and forgets all problems.
func (f Form[T]) Reset() { f.state.Set(formState[T]{values: f.options.Initial}) }

// Dirty reports whether the user has changed anything since the last Reset.
func (f Form[T]) Dirty() bool { return f.state.Get().changed }

// Sending reports whether Submit is running.
func (f Form[T]) Sending() bool { return f.state.Get().sending }

func (f Form[T]) check() Problems {
	if f.options.Validate == nil {
		return nil
	}
	return f.options.Validate(f.Values())
}

// Valid reports whether Validate finds nothing wrong.
func (f Form[T]) Valid() bool { return len(f.check()) == 0 }

// Problem returns what to show for the form as a whole.
func (f Form[T]) Problem() string {
	s := f.state.Get()
	if p := s.problems[""]; p != "" {
		return p
	}
	if s.tried {
		return f.check()[""]
	}
	return ""
}

// Problems returns everything that is wrong, for a summary. It is empty before the first
// attempt to submit.
func (f Form[T]) Problems() (names []string, all Problems) {
	s := f.state.Get()
	all = Problems{}
	if s.tried {
		for n, p := range f.check() {
			all[n] = p
		}
	}
	for n, p := range s.problems {
		all[n] = p
	}
	for n := range all {
		names = append(names, n)
	}
	slices.Sort(names)
	return names, all
}

// Submit checks the values and, if nothing is wrong, calls FormOptions.Submit. It does nothing
// while that is still running.
func (f Form[T]) Submit() {
	s := f.state.Get()
	if s.sending {
		return
	}
	bad := len(f.check()) > 0
	f.state.Update(func(s formState[T]) formState[T] { s.tried, s.sending, s.problems = true, !bad, nil; return s })
	if bad {
		return
	}
	done := func(p Problems, err error) {
		if err != nil {
			p = Problems{"": err.Error()}
		}
		f.state.Update(func(s formState[T]) formState[T] { s.sending, s.problems = false, p; return s })
		if len(p) == 0 && f.alive.Current && f.options.OnSuccess != nil {
			f.options.OnSuccess(s.values)
		}
	}
	if f.options.Submit == nil {
		done(nil, nil)
		return
	}
	go func() {
		p, err := f.options.Submit(s.values)
		ui.Dispatch(f.ctx, func() { done(p, err) })
	}()
}

// FieldState connects a control with a field of a form.
type FieldState[V any] struct {
	Value ui.Binding[V]
	// Error is what is wrong. It is empty until the user has left the field or tried to
	// submit the form, so that nobody is reproached for what they have not finished yet.
	Error string
	// Touch notes that the user has left the field; pass it as OnBlur.
	Touch func()
}

// FormField returns a field of a form. at returns the place of its value; name is that in
// Problems.
func FormField[T, V any](f Form[T], name string, at func(*T) *V) FieldState[V] {
	s := f.state.Get()
	values := s.values
	touch := func(s formState[T]) formState[T] {
		if !slices.Contains(s.touched, name) {
			s.touched = append(slices.Clone(s.touched), name)
		}
		return s
	}
	out := FieldState[V]{
		Value: ui.Bind(*at(&values), func(v V) {
			f.state.Update(func(s formState[T]) formState[T] {
				*at(&s.values) = v
				s.changed = true
				if s.problems[name] != "" {
					// What the server said was about the old value.
					rest := Problems{}
					for n, p := range s.problems {
						if n != name {
							rest[n] = p
						}
					}
					s.problems = rest
				}
				return s
			})
		}),
		Touch: func() { f.state.Update(touch) },
	}
	if out.Error = s.problems[name]; out.Error == "" && (s.tried || slices.Contains(s.touched, name)) {
		out.Error = f.check()[name]
	}
	return out
}
