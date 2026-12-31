# Choices

- **Yes or no:** [Checkbox](#checkbox) · [Switch](#switch)
- **One of several:** [RadioGroup](#radiogroup) · [Segmented](#segmented) · [Select](#select) · [Radio](#radio)
- **Any of several:** [CheckboxGroup](#checkboxgroup) · [MultiSelect](#multiselect)
- **A value on a scale:** [Slider](#slider) · [RangeSlider](#rangeslider) · [Rating](#rating) · [ColorSwatches](#colorswatches)

**Which one?** For one of up to five choices, use a `RadioGroup`, or a `Segmented` control if the texts are short. For more, use a
`Select`. A `Switch` takes effect at once, a `Checkbox` is part of a form that is saved later.

## Options

The components for several choices take a list of `widgets.Option`. The value can have any type that Go can compare. For plain texts,
`widgets.Options("Small", "Large")` makes the list.

| `Option` | |
| --- | --- |
| `Value` | what your code receives |
| `Label` | what the user sees; by default the value as text |
| `Icon`, `Hint` | more information |
| `Group` | options with the same group follow each other and get a common title |
| `Disabled` | cannot be chosen |

## Checkbox

<!-- show: checkbox 300x150 -->
<img src="../images/widgets/checkbox.png" width="300" alt="Three checkboxes in different states">

```go
agreed := ui.UseState(ctx, "agreed", true)
return ui.ColumnWithProps(ui.StackProps{Gap: 6},
	ui.Checkbox(ui.CheckProps{
		Label:    "I agree",
		Checked:  agreed.Get(),
		OnChange: agreed.Set,
	}),
	ui.Checkbox(ui.CheckProps{Label: "Some of them", Indeterminate: true}),
	ui.Checkbox(ui.CheckProps{Label: "Not available", Disabled: true}),
)
```

A checkbox shows what you pass as `Checked`. Without `OnChange`, it cannot be changed.

## Switch

The same as a checkbox, with another look.

<!-- show: switch 300x120 -->
<img src="../images/widgets/switch.png" width="300" alt="A switch that is on, and one that is off">

```go
sound := ui.UseState(ctx, "sound", true)
wifi := ui.UseState(ctx, "wifi", false)
return ui.ColumnWithProps(ui.StackProps{Gap: 6},
	ui.Switch(ui.CheckProps{
		Label:    "Sound",
		Checked:  sound.Get(),
		OnChange: sound.Set,
	}),
	ui.Switch(ui.CheckProps{
		Label:    "Only with Wi-Fi",
		Checked:  wifi.Get(),
		OnChange: wifi.Set,
	}),
)
```

## RadioGroup

<!-- show: radiogroup 300x130 -->
<img src="../images/widgets/radiogroup.png" width="300" alt="Three choices, the second one selected">

```go
size := ui.UseState(ctx, "size", "Medium")
return widgets.RadioGroup(widgets.GroupProps[string]{
	Options: widgets.Options("Small", "Medium", "Large"),
	Value:   size.Bind(),
})
```

`Horizontal` puts the choices next to each other. The arrow keys change the choice.

## Radio

A single button of a group that you arrange yourself, for example with pictures between them.

<!-- show: radio 300x70 -->
<img src="../images/widgets/radio.png" width="300" alt="Two choices next to each other">

```go
plan := ui.UseState(ctx, "plan", "Free")
var choices []ui.Node
for _, p := range []string{"Free", "Professional"} {
	choices = append(choices, ui.Radio(ui.RadioProps{
		Label:    p,
		Checked:  plan.Get() == p,
		OnSelect: func() { plan.Set(p) },
	}))
}
return ui.RowWithProps(ui.StackProps{Gap: 20}, choices...)
```

## Segmented

One of a few choices, next to each other.

<!-- show: segmented 320x70 -->
<img src="../images/widgets/segmented.png" width="320" alt="Day, week and month">

```go
view := ui.UseState(ctx, "view", "Week")
return ui.Row(
	widgets.Segmented(widgets.GroupProps[string]{
		Options: widgets.Options("Day", "Week", "Month"),
		Value:   view.Bind(),
	}),
)
```

## Select

A list that opens. This one has numbers as values, groups and hints:

<!-- show: select 320x270 click=100,38 -->
<img src="../images/widgets/select.png" width="320" alt="An open list with two groups">

```go
food := ui.UseState(ctx, "food", 2)
return widgets.Select(widgets.SelectProps[int]{
	Value:       food.Bind(),
	Placeholder: "Choose",
	Options: []widgets.Option[int]{
		{Value: 1, Label: "Apple", Group: "Fruit"},
		{Value: 2, Label: "Plum", Group: "Fruit"},
		{Value: 3, Label: "Leek", Group: "Vegetables", Hint: "in season"},
		{Value: 4, Label: "Kale", Group: "Vegetables", Disabled: true},
	},
})
```

With `Searchable`, the user can type to filter the options. Ten thousand of them are no problem. `Empty` is the text if nothing
matches, and `Loading` shows that the options are still on their way. Even without it, letters jump to the next option that begins
with them.

All options: [`Select`](../reference/widgets.md#select).

## MultiSelect

Several of many choices.

<!-- show: multiselect 320x250 click=240,38 -->
<img src="../images/widgets/multiselect.png" width="320" alt="A list with check marks">

```go
days := ui.UseState(ctx, "days", []string{"Monday", "Friday"})
return widgets.MultiSelect(widgets.MultiSelectProps[string]{
	Options: widgets.Options(
		"Monday",
		"Tuesday",
		"Wednesday",
		"Thursday",
		"Friday",
	),
	Value:       days.Bind(),
	Placeholder: "No day",
})
```

## CheckboxGroup

Like a `MultiSelect`, but always visible. `All` adds a box that changes all of them.

<!-- show: checkboxgroup 300x150 -->
<img src="../images/widgets/checkboxgroup.png" width="300" alt="A box for all days above two others">

```go
days := ui.UseState(ctx, "days", []string{"Sunday"})
return widgets.CheckboxGroup(widgets.CheckboxGroupProps[string]{
	All:     "Every day",
	Options: widgets.Options("Saturday", "Sunday"),
	Value:   days.Bind(),
})
```

## Slider

A number on a scale. By default, it goes from 0 to 100.

<!-- show: slider 360x70 -->
<img src="../images/widgets/slider.png" width="360" alt="A slider with its value">

```go
volume := ui.UseState(ctx, "volume", 40.0)
return widgets.Slider(widgets.SliderProps{
	Value:  volume.Bind(),
	Min:    0,
	Max:    100,
	Step:   5,
	Format: func(v float64) string { return fmt.Sprintf("%.0f %%", v) },
})
```

`OnChange` is called while the user drags, and `OnCommit` once at the end. Use the latter to save something. The arrow keys, Page Up, Page
Down, Home and End work, too.

## RangeSlider

A smallest and a largest value.

<!-- show: rangeslider 360x70 -->
<img src="../images/widgets/rangeslider.png" width="360" alt="A slider with two handles">

```go
price := ui.UseState(ctx, "price", widgets.Range{From: 20, To: 70})
return widgets.RangeSlider(widgets.RangeSliderProps{
	Value:  price.Bind(),
	Max:    100,
	Format: func(v float64) string { return fmt.Sprintf("€%.0f", v) },
})
```

## Rating

<!-- show: rating 260x70 -->
<img src="../images/widgets/rating.png" width="260" alt="Four of five stars">

```go
stars := ui.UseState(ctx, "stars", 4)
return widgets.Rating(widgets.RatingProps{Value: stars.Bind()})
```

`Max` is the number of stars, by default 5. `ReadOnly` only shows them. A click on the current star removes the rating.

## ColorSwatches

One of a few colors, for example for labels.

<!-- show: colorswatches 300x70 -->
<img src="../images/widgets/colorswatches.png" width="300" alt="Five colors, the first one selected">

```go
var colors []ui.Color
for _, c := range []string{"#2563eb", "#7c3aed", "#db2777", "#ea580c", "#16a34a"} {
	colors = append(colors, ui.Hex(c))
}
color := ui.UseState(ctx, "color", colors[0])
return widgets.ColorSwatches(widgets.SwatchesProps{
	Colors: colors,
	Value:  color.Bind(),
})
```
