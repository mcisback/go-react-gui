# Text and number inputs

- [Input](#input) · [SearchInput](#searchinput) · [Field](#field)
- [NumberInput](#numberinput) · [TagInput](#taginput) · [PinInput](#pininput)
- [TextField and TextArea](#textfield-and-textarea)
- [Keys](#keys)

<!-- given: func save() {} -->

## Input

A field for text, with a label, help and messages. It is what you usually need.

<!-- show: input 520x250 -->
<img src="../images/widgets/input.png" width="520" alt="Inputs with labels, icons, units and a message">

```go
name := ui.UseState(ctx, "name", "")
email := ui.UseState(ctx, "email", "ada@")
problem := ""
if !strings.Contains(email.Get(), ".") {
	problem = "This is not a complete address"
}
return ui.GridWithProps(ui.GridProps{Columns: 2, Gap: 16},
	widgets.Input(widgets.InputProps{
		Label:       "Name",
		Value:       name.Bind(),
		Placeholder: "Ada Lovelace",
		Icon:        icons.User,
		Required:    true,
	}),
	widgets.Input(widgets.InputProps{
		Label:     "Email",
		Value:     email.Bind(),
		Icon:      icons.Mail,
		Error:     problem,
		Clearable: true,
	}),
	widgets.Input(widgets.InputProps{
		Label:    "Password",
		Password: true,
		Default:  "secret",
		Help:     "At least 8 characters",
	}),
	widgets.Input(widgets.InputProps{
		Label:   "Price",
		Prefix:  "€",
		Suffix:  "per month",
		Default: "12.50",
	}),
)
```

| Property | |
| --- | --- |
| `Value`, or `Default` | the text; see [how values work](README.md#how-values-work) |
| `OnChange`, `OnSubmit` | after every change; on Enter |
| `Label`, `Help`, `Error` | above and below the field. `Error` replaces `Help` and marks the field |
| `Required` | shows an asterisk. Checking is up to you, or to a [form](forms.md) |
| `Icon`, `Prefix`, `Suffix` | inside of the field |
| `Clearable` | a button that empties it |
| `Password` | shows dots, and a button that reveals the text |
| `MaxLength`, `Counter` | limits the length, and shows it |
| `Rows` | more than 1 makes it a text area |
| `ReadOnly`, `Disabled` | can still be copied; cannot be used at all |
| `AutoFocus`, `Handle` | gets the keyboard at once, or later from code |

**Several lines** with a counter:

<!-- show: input-rows 420x180 -->
<img src="../images/widgets/input-rows.png" width="420" alt="A text area with a counter">

```go
return widgets.Input(widgets.InputProps{
	Label:     "Message",
	Rows:      4,
	MaxLength: 200,
	Counter:   true,
	Default:   "Hello,\nthis is a message with several lines.",
})
```

**Only certain characters.** `OnChange` is the place to filter. With `ui.Bind`, you decide what the field shows:

```go
digits := ui.UseState(ctx, "digits", "")
return widgets.Input(widgets.InputProps{
	Label: "Digits",
	Value: ui.Bind(digits.Get(), func(s string) {
		if strings.Trim(s, "0123456789") == "" {
			digits.Set(s)
		}
	}),
})
```

All options: [`Input`](../reference/widgets.md#input).

## SearchInput

An `Input` with a magnifying glass and a button that empties it.

<!-- show: searchinput 320x80 -->
<img src="../images/widgets/searchinput.png" width="320" alt="A search field">

```go
query := ui.UseState(ctx, "query", "")
return widgets.SearchInput(widgets.InputProps{
	Placeholder: "Search",
	Value:       query.Bind(),
})
```

## Field

Puts a label, help or a message around any control. `Input` has this built in, others do not.

<!-- show: field 320x120 -->
<img src="../images/widgets/field.png" width="320" alt="A slider with a label and help">

```go
return widgets.Field(widgets.FieldProps{
	Label:    "Volume",
	Help:     "For all sounds of the application",
	Required: true,
},
	widgets.Slider(widgets.SliderProps{Default: 60}),
)
```

## NumberInput

A number with buttons. The arrow keys change it by `Step`, and text that is not a number is refused.

<!-- show: numberinput 460x90 -->
<img src="../images/widgets/numberinput.png" width="460" alt="Two inputs for numbers">

```go
count := ui.UseState(ctx, "count", 2.0)
return ui.GridWithProps(ui.GridProps{Columns: 2, Gap: 16},
	widgets.NumberInput(widgets.NumberInputProps{
		Value: count.Bind(),
		Min:   0,
		Max:   100,
	}),
	widgets.NumberInput(widgets.NumberInputProps{
		Default:  1.25,
		Step:     0.05,
		Decimals: 2,
		Suffix:   "kg",
	}),
)
```

The value is a `float64`. `Min` and `Max` of 0 mean that there are no limits.

## TagInput

A list of short texts. Enter or a comma adds one, Backspace removes the last one.

<!-- show: taginput 360x80 -->
<img src="../images/widgets/taginput.png" width="360" alt="A field with two tags">

```go
return widgets.TagInput(widgets.TagInputProps{
	Default:     []string{"go", "desktop"},
	Placeholder: "Add a tag",
	Max:         8,
})
```

## PinInput

A code with a fixed number of digits, such as one from a text message. Pasting fills all places at once.

<!-- show: pininput 340x90 -->
<img src="../images/widgets/pininput.png" width="340" alt="Six places, three of them filled">

```go
code := ui.UseState(ctx, "code", "471")
return widgets.PinInput(widgets.PinInputProps{
	Length:     6,
	Value:      code.Bind(),
	OnComplete: func(code string) { save() },
})
```

`Secret` shows dots instead of the digits. Everything that is not a digit is ignored.

## TextField and TextArea

The bare fields of package `ui`, on which the others are built. They have no label, and always show the `Value` that you pass:
if `OnChange` does not store the new text, the field does not change.

<!-- show: textfield 360x170 -->
<img src="../images/widgets/textfield.png" width="360" alt="A field for one line and one for several">

```go
title, text := ui.UseState(ctx, "title", "Shopping"), ui.UseState(ctx, "text", "")
return ui.ColumnWithProps(ui.StackProps{Gap: 10},
	ui.TextField(ui.TextFieldProps{
		Value:     title.Get(),
		OnChange:  title.Set,
		OnSubmit:  save,
		MaxLength: 40,
	}),
	ui.TextArea(ui.TextAreaProps{
		TextFieldProps: ui.TextFieldProps{
			Value:       text.Get(),
			OnChange:    text.Set,
			Placeholder: "Notes",
		},
		Rows: 3,
	}),
)
```

A `TextArea` with `AutoGrow` becomes higher with its text. If the application replaces the text, for example with an empty one after
Enter, the undo history of the field ends.

All options: [`TextField`](../reference/ui.md#textfield), [`TextArea`](../reference/ui.md#textarea).

## Keys

In all fields. On macOS, it is ⌘ instead of Ctrl:

| | |
| --- | --- |
| ← → Home End, with Shift | move the caret, select |
| Ctrl or Alt with ← → | by words |
| Ctrl or Alt with Backspace, Delete | delete a word |
| Ctrl+A, C, X, V | select all, copy, cut, paste |
| Ctrl+Z, Ctrl+Shift+Z or Ctrl+Y | undo, redo |
| double and triple click | select a word, everything |
