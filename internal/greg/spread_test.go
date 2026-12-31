package greg

import "testing"

func TestSpread(t *testing.T) {
	const before = `package x

func Volume(ctx ui.Context) ui.Node {
	c := ui.UseController(ctx, NewVolumeController)

	return widgets.Field(widgets.FieldProps{Label: "Volume"}, widgets.Slider(widgets.SliderProps{Value: c.Value.Bind(), OnChange: c.Change, OnCommit: c.Commit, Min: 0, Max: 100}))
}

var short = ui.RowWithProps(ui.StackProps{Gap: 8}, ui.Text("one"), ui.Text("two"))
var mixed = ui.RowWithProps(ui.StackProps{Gap: 8},
	ui.Text("one"),
	ui.BoxWithProps(ui.BoxProps{
		Name: "x", ID: "y",
		OnClick: func(*ui.PointerEvent) {
			log.Print("click")
		}}, ui.Text("two")),
	ui.Text("three"))
var behind = ui.RowWithProps(ui.StackProps{
	Gap: 8,
}, label, ui.Spacer(),
	button)
var list = []ui.Command{
	{Label: "one"}, {Label: "two"},
	{Label: "three"},
}
var points = [][2]float64{
	{0, 1}, {2, 3},
	{4, 5},
}
var single = ui.TextWithProps(ui.TextProps{CSSClasses: []string{"a-long-name"}}, fmt.Sprint(glasses.Get()))
var content = ui.Column(widgets.Heading(1, "A title that is quite long"), widgets.Paragraph("And a text"), ui.Row(cancelButton, okButton))
var numbers = []float64{100000, 200000, 300000, 400000, 500000, 600000, 700000, 800000, 900000, 1000000}
`
	const after = `package x

func Volume(ctx ui.Context) ui.Node {
	c := ui.UseController(ctx, NewVolumeController)

	return widgets.Field(widgets.FieldProps{Label: "Volume"},
		widgets.Slider(widgets.SliderProps{
			Value:    c.Value.Bind(),
			OnChange: c.Change,
			OnCommit: c.Commit,
			Min:      0,
			Max:      100,
		}),
	)
}

var short = ui.RowWithProps(ui.StackProps{Gap: 8}, ui.Text("one"), ui.Text("two"))
var mixed = ui.RowWithProps(ui.StackProps{Gap: 8},
	ui.Text("one"),
	ui.BoxWithProps(ui.BoxProps{
		Name: "x",
		ID:   "y",
		OnClick: func(*ui.PointerEvent) {
			log.Print("click")
		},
	}, ui.Text("two")),
	ui.Text("three"),
)
var behind = ui.RowWithProps(ui.StackProps{
	Gap: 8,
},
	label,
	ui.Spacer(),
	button,
)
var list = []ui.Command{
	{Label: "one"},
	{Label: "two"},
	{Label: "three"},
}
var points = [][2]float64{
	{0, 1}, {2, 3},
	{4, 5},
}
var single = ui.TextWithProps(ui.TextProps{CSSClasses: []string{"a-long-name"}}, fmt.Sprint(glasses.Get()))
var content = ui.Column(
	widgets.Heading(1, "A title that is quite long"),
	widgets.Paragraph("And a text"),
	ui.Row(cancelButton, okButton),
)
var numbers = []float64{100000, 200000, 300000, 400000, 500000, 600000, 700000, 800000, 900000, 1000000}
`
	got, err := spread([]byte(before))
	if err != nil || string(got) != after {
		t.Errorf("%v\n%s", err, got)
	}
	if again, err := spread(got); err != nil || string(again) != after {
		t.Errorf("not stable: %v\n%s", err, again)
	}
}
