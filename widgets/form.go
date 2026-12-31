package widgets

import (
	"errors"
	"maps"
	"slices"
	"strings"

	"github.com/mcisback/go-react-gui/ui"
)

// Problems are the mistakes in a form, by the names of the fields. The name "" is for the form
// as a whole.
type Problems map[string]string

// Error makes Problems an error, for FormOptions.OnFailure. It lists all of them.
func (p Problems) Error() string {
	var all []string
	for _, name := range slices.Sorted(maps.Keys(p)) {
		if name == "" {
			all = append(all, p[name])
		} else {
			all = append(all, name+": "+p[name])
		}
	}
	return strings.Join(all, "; ")
}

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
	// OnFailure is called on the UI thread after Submit returned an error or problems, with exactly that
	// error or with the Problems. The form shows them anyway; this is for everything else, such as a message
	// or emptying a password. It is not called if Validate finds something, because then nothing was submitted.
	OnFailure func(T, error)
}

type formState[T any] struct {
	values   T
	touched  []string // fields that the user has left
	changed  bool
	tried    bool // to submit
	sending  bool
	result   result
	problems Problems // from Submit
	attempt  int      // counts what makes an answer that is still on its way obsolete
	later    []string // fields that were changed while Submit was running
	replaced bool     // or all of them, by Set
}

// result is how the last attempt to submit has ended. It is empty if there was none, or if it is still running.
type result string

const (
	succeeded result = "succeeded"
	failed    result = "failed"
)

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
	f.state.Update(func(s formState[T]) formState[T] {
		s.values, s.replaced = v, s.sending
		if s.result == succeeded {
			s.result = "" // these values are not submitted yet
		}
		return s
	})
}

// Reset returns to the initial values and forgets all problems. If Submit is still running, it goes on, and OnSuccess or
// OnFailure is called at the end, but the form does not show the result anymore.
func (f Form[T]) Reset() {
	f.state.Update(func(s formState[T]) formState[T] {
		return formState[T]{values: f.options.Initial, attempt: s.attempt + 1}
	})
}

// Dirty reports whether the user has changed anything since the last Reset.
func (f Form[T]) Dirty() bool { return f.state.Get().changed }

// Sending reports whether Submit is running.
func (f Form[T]) Sending() bool { return f.state.Get().sending }

// Failed reports whether the last attempt to submit has failed: Submit returned an error or problems. It ends with the
// next attempt, or with Reset.
//
//	if form.Failed() {
//		message = widgets.Alert(widgets.AlertProps{Tone: widgets.Danger, Title: "Login failed", Text: form.Problem()})
//	}
func (f Form[T]) Failed() bool { return f.state.Get().result == failed }

// Succeeded reports whether the last attempt to submit has worked. It ends when something changes, with the next
// attempt, or with Reset.
func (f Form[T]) Succeeded() bool { return f.state.Get().result == succeeded }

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

// answer notes how an attempt has ended.
func (s formState[T]) answer(attempt int, end result, p Problems) formState[T] {
	if s.attempt != attempt {
		return s // Reset was faster
	}
	// What the user has changed in the meantime was not submitted.
	if len(s.later) > 0 || s.replaced {
		if end == succeeded {
			end = ""
		}
		p = maps.Clone(p)
		maps.DeleteFunc(p, func(name, _ string) bool { return name != "" && (s.replaced || slices.Contains(s.later, name)) })
	}
	s.sending, s.result, s.problems, s.later, s.replaced = false, end, p, nil, false
	return s
}

// Submit checks the values and, if nothing is wrong, calls FormOptions.Submit. It does nothing
// while that is still running.
func (f Form[T]) Submit() {
	s := f.state.Get()
	if s.sending {
		return
	}
	bad := len(f.check()) > 0
	attempt := s.attempt + 1
	f.state.Update(func(s formState[T]) formState[T] {
		s.tried, s.sending, s.result, s.problems = true, !bad, "", nil
		s.attempt, s.later, s.replaced = attempt, nil, false
		return s
	})
	if bad {
		return
	}
	done := func(p Problems, err error) {
		if err != nil && !errors.As(err, &p) { // Problems are an error, too
			p = Problems{"": err.Error()}
		}
		end := succeeded
		if len(p) == 0 {
			err = nil // empty Problems are not nil as an error, but nothing is wrong
		} else if end = failed; err == nil {
			err = p
		}
		f.state.Update(func(s formState[T]) formState[T] { return s.answer(attempt, end, p) })
		switch {
		case !f.alive.Current:
		case end == succeeded && f.options.OnSuccess != nil:
			f.options.OnSuccess(s.values)
		case end == failed && f.options.OnFailure != nil:
			f.options.OnFailure(s.values, err)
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
				if s.sending && !slices.Contains(s.later, name) {
					s.later = append(slices.Clone(s.later), name)
				}
				if s.result == succeeded {
					s.result = "" // these values are not submitted yet
				}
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
