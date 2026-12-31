# Forms

A form collects values, checks them, and saves them. `widgets.UseForm` takes care of the details: when to show a message, what happens
while saving, and what the server says.

- [A complete form](#a-complete-form) · [How it works](#how-it-works) · [Fields of other types](#fields-of-other-types) ·
  [Checking](#checking) · [Saving](#saving) · [When it fails](#when-it-fails)

**The quick way:** let greg write the form.

```sh
greg make:form Contact name:text email:email born:date
greg make:component LoginForm                             # the same with questions
```

The page that shows the form decides what happens, with the properties `Save`, `OnSaved` and `OnFailed`. With `-controller`, that is up to a [controller](../controllers.md) next to it, with the methods `Validate`, `OnSubmit`, `OnSuccess` and
`OnFailure`. [The tutorial about a login](../tutorials/15-login-form.md) shows it step by step.

## A complete form

<!-- show: form 400x330 click=60,226 -->
<img src="../images/widgets/form.png" width="400" alt="A form with two messages">

<!-- given: type Account struct { Name, Email string; News bool } -->
<!-- given: func register(a Account) error { return nil } -->

```go
type Account struct {
	Name, Email string
	News        bool
}

func AccountForm(ctx ui.Context) ui.Node {
	form := widgets.UseForm(ctx, "account", widgets.FormOptions[Account]{
		Validate: func(a Account) widgets.Problems {
			p := widgets.Problems{}
			if a.Name == "" {
				p["name"] = "Enter a name"
			}
			if !strings.Contains(a.Email, "@") {
				p["email"] = "Enter an email address"
			}
			return p
		},
		Submit: func(a Account) (widgets.Problems, error) {
			return nil, register(a)
		},
		OnSuccess: func(a Account) { log.Print("welcome, ", a.Name) },
	})
	name := widgets.FormField(form, "name", func(a *Account) *string { return &a.Name })
	email := widgets.FormField(form, "email", func(a *Account) *string { return &a.Email })
	news := widgets.FormField(form, "news", func(a *Account) *bool { return &a.News })

	return ui.ColumnWithProps(ui.StackProps{Gap: 12},
		widgets.Input(widgets.InputProps{
			Label:  "Name",
			Value:  name.Value,
			Error:  name.Error,
			OnBlur: name.Touch,
		}),
		widgets.Input(widgets.InputProps{
			Label:    "Email",
			Value:    email.Value,
			Error:    email.Error,
			OnBlur:   email.Touch,
			OnSubmit: form.Submit,
		}),
		ui.Checkbox(ui.CheckProps{
			Label:    "Send me news",
			Checked:  news.Value.Get(),
			OnChange: news.Value.Set,
		}),
		widgets.ErrorText(form.Problem()),
		ui.RowWithProps(ui.StackProps{Gap: 8},
			widgets.ActionButton(widgets.ActionButtonProps{
				Text:    "Register",
				Loading: form.Sending(),
				OnClick: form.Submit,
			}),
			ui.ButtonWithProps(ui.ButtonProps{
				Variant:  ui.Ghost,
				Text:     "Reset",
				Disabled: !form.Dirty() || form.Sending(),
				OnClick:  form.Reset,
			}),
		),
	)
}
```

## How it works

1. **A type of your own** holds the values: `Account`. There are no maps and no names of fields as text that could be mistyped.
2. `UseForm` keeps a value of this type, beginning with `Initial`.
3. `FormField` connects a control with one field. The function returns *where* the value is. The result has three parts:

   | | |
   | --- | --- |
   | `Value` | pass it to the control as `Value` |
   | `Error` | what is wrong, or `""`; pass it as `Error` |
   | `Touch` | pass it as `OnBlur`, so that the form knows when the user has left the field |

4. `form.Submit` checks everything, and calls your `Submit` if nothing is wrong.

**When do messages appear?** Only after the user has left a field, or has tried to submit. Nobody is told that a name is missing before
they had a chance to enter it.

| Method of the form | |
| --- | --- |
| `Values()`, `Set(v)` | all values; replaces them |
| `Submit()` | checks, and saves |
| `Reset()` | back to `Initial`. A `Submit` that is still running goes on, but the form does not show its result |
| `Dirty()` | something differs from `Initial` |
| `Valid()` | nothing is wrong |
| `Sending()` | `Submit` is running |
| `Failed()` | the last attempt has failed, until the next one |
| `Succeeded()` | the last attempt has worked, until something changes |
| `Problem()` | the error that your `Submit` returned, as text |
| `Problems()` | everything that is wrong, for example for a list above the form |

## Fields of other types

Everything that has a `Value` can be part of a form. If a control has no `Error`, put a [`Field`](inputs.md#field) around it:

<!-- given: type Event struct { Day time.Time; Seats float64; Kind string } -->
<!-- given: var form widgets.Form[Event] -->

```go
day := widgets.FormField(form, "day", func(e *Event) *time.Time { return &e.Day })
seats := widgets.FormField(form, "seats", func(e *Event) *float64 { return &e.Seats })
kind := widgets.FormField(form, "kind", func(e *Event) *string { return &e.Kind })
return ui.ColumnWithProps(ui.StackProps{Gap: 12},
	widgets.Field(widgets.FieldProps{Label: "Day", Error: day.Error},
		widgets.DatePicker(widgets.DatePickerProps{Value: day.Value}),
	),
	widgets.Field(widgets.FieldProps{Label: "Seats", Error: seats.Error},
		widgets.NumberInput(widgets.NumberInputProps{Value: seats.Value}),
	),
	widgets.Field(widgets.FieldProps{Label: "Kind", Error: kind.Error},
		widgets.Select(widgets.SelectProps[string]{
			Value:   kind.Value,
			Options: widgets.Options("Concert", "Lecture"),
		}),
	),
)
```

## Checking

`Validate` receives all values, so it can compare them: an end before a beginning, or two passwords. It is called after every change, so it
must be fast. The keys of the result are the names given to `FormField`.

## Saving

`Submit` runs on another goroutine. It may take as long as it needs, and the window stays responsive. Meanwhile, `Sending()` is
true, and further attempts are ignored.

- Return an `error` if saving has failed. `Problem()` shows it.
- Return `widgets.Problems` for what only a server knows: `widgets.Problems{"name": "This name is taken"}`. The message appears at the field, and
  disappears when the user changes it.
- `OnSuccess` runs on the UI thread afterwards, so it can change states, close a dialog or show a message. `OnFailure` does the same if it did not work.

## When it fails

**The shortest way** to show "Login failed": return it from `Submit`, and place `widgets.ErrorText(form.Problem())` in the form. Forms that greg writes have that already.

<!-- given: type Login struct { Email, Password string } -->
<!-- given: func logIn(v Login) error { return nil } -->

```go
func submit(v Login) (widgets.Problems, error) {
	if err := logIn(v); err != nil {
		return nil, errors.New("Login failed")
	}
	return nil, nil
}
```

The text appears after the attempt, and disappears with the next one.

**For another look,** ask the form how it went. `Failed` and `Succeeded` are false before the first attempt and while one is running:

<!-- given: var fields, loginButton ui.Node -->
<!-- given: var form widgets.Form[Login] -->

```go
var message ui.Node
switch {
case form.Failed():
	message = widgets.Alert(widgets.AlertProps{
		Tone:  widgets.Danger,
		Title: "Login failed",
		Text:  form.Problem(),
	})
case form.Succeeded():
	message = widgets.Alert(widgets.AlertProps{
		Tone:  widgets.Success,
		Title: "Welcome!",
	})
}

return ui.ColumnWithProps(ui.StackProps{Gap: 12},
	message,
	fields,
	loginButton,
)
```

**To do something,** such as showing a message in the corner or counting the attempts, use `OnFailure`. It gets the values and the error:

```go
func LoginForm(ctx ui.Context) ui.Node {
	toasts := widgets.UseToasts(ctx)

	failed := func(v Login, err error) {
		toasts.Show(widgets.Toast{
			Tone:  widgets.Danger,
			Title: "Login failed",
			Text:  err.Error(),
		})
	}

	form := widgets.UseForm(ctx, "login", widgets.FormOptions[Login]{
		Submit:    func(v Login) (widgets.Problems, error) { return nil, logIn(v) },
		OnFailure: failed,
	})
	return ui.Button("Log in", form.Submit)
}
```

- The error is exactly the one that `Submit` returned, so `errors.Is` can tell "wrong password" and "no connection" apart. If `Submit` returned `Problems`, it is those.
- `OnFailure` is not called if `Validate` finds something. Nothing was submitted then, and the messages are at the fields.
- With a [controller](../controllers.md), `OnSubmit`, `OnSuccess` and `OnFailure` are its methods: `greg make:component LoginForm -controller`. To tell the application, send an event there: `c.Emit(LoginFailed{})`.

A form in a dialog, with a table and a file, is in the [tutorial about contacts](../tutorials/04-contacts.md). All options:
[`FormOptions`](../reference/widgets.md#formoptions), [`Form`](../reference/widgets.md#form).
