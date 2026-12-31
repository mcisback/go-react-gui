# Forms

A form collects values, checks them, and saves them. `widgets.UseForm` takes care of the details: when to show a message, what happens
while saving, and what the server says.

- [A complete form](#a-complete-form) · [How it works](#how-it-works) · [Fields of other types](#fields-of-other-types) ·
  [Checking](#checking) · [Saving](#saving)

**The quick way:** let greg write the form.

```sh
greg make:form Contact name:text email:email born:date
```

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
	email := widgets.FormField(
		form,
		"email",
		func(a *Account) *string { return &a.Email },
	)
	news := widgets.FormField(form, "news", func(a *Account) *bool { return &a.News })

	return ui.Column(ui.StackProps{Gap: 12},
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
		ui.Row(ui.StackProps{Gap: 8},
			widgets.ActionButton(widgets.ActionButtonProps{
				Text:    "Register",
				Loading: form.Sending(),
				OnClick: form.Submit,
			}),
			ui.ButtonWith(ui.ButtonProps{
				Variant:  ui.Ghost,
				Text:     "Reset",
				Disabled: !form.Dirty(),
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
| `Reset()` | back to `Initial` |
| `Dirty()` | something differs from `Initial` |
| `Valid()` | nothing is wrong |
| `Sending()` | `Submit` is running |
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
return ui.Column(ui.StackProps{Gap: 12},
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
- `OnSuccess` runs on the UI thread afterwards, so it can change states, close a dialog or show a message.

A form in a dialog, with a table and a file, is in the [tutorial about contacts](../tutorials/04-contacts.md). All options:
[`FormOptions`](../reference/widgets.md#formoptions), [`Form`](../reference/widgets.md#form).
