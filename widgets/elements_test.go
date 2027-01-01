package widgets

import (
	"fmt"
	"strings"
	"testing"

	"github.com/mcisback/go-react-gui/backend"
	"github.com/mcisback/go-react-gui/icons"
	"github.com/mcisback/go-react-gui/ui"
)

func TestElements(t *testing.T) {
	run(t, func(ctx ui.Context) ui.Node {
		return page(
			Input(InputProps{Label: "Name", Default: "Ada"}),
			Input(InputProps{Label: "Password", Password: true, Default: "abc"}),
			ui.Button("Save", nil),
			IconButton(IconButtonProps{Icon: icons.Trash, Label: "Delete", Disabled: true}),
			ui.ButtonWithProps(ui.ButtonProps{Label: "Quiet"}, ui.Icon(ui.IconProps{Icon: icons.Plus})),
			ui.Checkbox(ui.CheckProps{Label: "Agree", Checked: true}),
			Field(FieldProps{Label: "Volume"}, Slider(SliderProps{Default: 30})),
			ProgressBar(ProgressBarProps{Value: 0.25}),
			ui.BoxWithProps(ui.BoxProps{Label: "Knob", Value: "7", Focusable: true}),
			ui.BoxWithProps(ui.BoxProps{Label: "Results"}, ui.Text("three")),
		)
	}, func(w window) {
		var out []string
		var visit func(list []backend.Element, in string)
		visit = func(list []backend.Element, in string) {
			for _, e := range list {
				if e.Role != "text" || in != "" {
					out = append(out, strings.TrimSpace(fmt.Sprintf("%s%s %q %s %s", in, e.Role, e.Name, e.Value, strings.Join(e.States, ","))))
				}
				if e.Rect.W < 0 || e.Rect.H < 0 {
					t.Errorf("%+v", e)
				}
				visit(e.Inside, e.Role+" > ")
			}
		}
		visit(w.Elements(), "")
		want := []string{
			`text field "Name" Ada`, `text field "Password" •••`, `text field > button "Show the password"`, `button "Save"`, `button "Delete"  disabled`, `button "Quiet"`, `checkbox "Agree"  checked`,
			`slider "Volume" 30`, `progress "" 25 %`, `control "Knob" 7`, `group "Results"`, `group > text "three"`,
		}
		if got := strings.Join(out, "\n"); got != strings.Join(want, "\n") {
			t.Errorf("got\n%s\nwant\n%s", got, strings.Join(want, "\n"))
		}
		if s := w.Outline(); !strings.Contains(s, `button "Delete" (disabled)`) {
			t.Errorf("the outline does not know the button without text:\n%s", s)
		}
	})
}
