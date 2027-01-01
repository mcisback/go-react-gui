package widgets

import (
	"fmt"
	"slices"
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
			`text field "Name" Ada`, `password field "Password" •••`, `password field > button "Show the password"`, `button "Save"`, `button "Delete"  disabled`, `button "Quiet"`, `checkbox "Agree"  checked`,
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

// TestScreenReader uses controls in the way of a screen reader: without the mouse, and without looking.
func TestScreenReader(t *testing.T) {
	said, numbers := "", make([]int, 1000)
	for i := range numbers {
		numbers[i] = i
	}
	run(t, func(ctx ui.Context) ui.Node {
		agree, volume := ui.UseState(ctx, "agree", false), ui.UseState(ctx, "volume", 30.0)
		name, fruit := ui.UseState(ctx, "name", "Ada"), ui.UseState(ctx, "fruit", "Apple")
		return page(
			Heading(2, "Settings"),
			ui.Button("Save", func() { said = "saved" }),
			ui.ButtonWithProps(ui.ButtonProps{Text: "Never", Disabled: true, OnClick: func() { said = "never" }}),
			Input(InputProps{Label: "Name", Value: name.Bind()}),
			Input(InputProps{Label: "Fixed", Default: "as it is", ReadOnly: true}),
			ui.Checkbox(ui.CheckProps{Label: "Agree", Checked: agree.Get(), OnChange: agree.Set}),
			Field(FieldProps{Label: "Volume"}, Slider(SliderProps{Value: volume.Bind()})),
			Field(FieldProps{Label: "Fruit"}, Select(SelectProps[string]{
				Options: []Option[string]{{Value: "Apple", Label: "Apple"}, {Value: "Cherry", Label: "Cherry"}},
				Value:   fruit.Bind(),
			})),
			MenuBar([]MenuItem{{Command: Command{Label: "File"}, Items: []MenuItem{{Command: Command{Label: "Open"}}, {Command: Command{Label: "Quit", Run: func() { said = "quit" }}}}}}),
			List(ListProps[int, int]{Items: numbers, Key: func(i int) int { return i }, Mode: SelectOne, Style: ui.Style{Height: ui.Px(100)},
				Row: func(int) ui.Node { return ui.Row(ui.Text("a"), ui.Text("b")) }}),
		)
	}, func(w window) {
		find := func(role, name string) (found backend.Element) {
			t.Helper()
			var visit func([]backend.Element)
			visit = func(list []backend.Element) {
				for _, e := range list {
					if found.ID == 0 && e.Role == role && e.Name == name {
						found = e
					}
					visit(e.Inside)
				}
			}
			if visit(w.Elements()); found.ID == 0 {
				t.Fatalf("no %s %q in %s", role, name, w.Outline())
			}
			return found
		}
		focused := func(want string) {
			t.Helper()
			if e, _ := w.Focused(); e.Name != want {
				t.Errorf("the keyboard is at %s %q, not at %q", e.Role, e.Name, want)
			}
		}
		if h := find("heading", "Settings"); h.Level != 2 {
			t.Errorf("level %d", h.Level)
		}
		if w.Act(find("button", "Save"), backend.ActionClick, ""); said != "saved" {
			t.Error("the button was not clicked")
		}
		focused("Save")
		never := find("button", "Never")
		if w.Act(never, backend.ActionClick, ""); said != "saved" || never.Actions&backend.ActionClick != 0 {
			t.Error("a disabled button was clicked")
		}

		w.Act(find("text field", "Name"), backend.ActionSetValue, "Grace")
		if e := find("text field", "Name"); e.Value != "Grace" || e.Caret != 5 || e.ID == 0 {
			t.Errorf("%+v", e)
		}
		focused("Name")
		w.Press(backend.KeyArrowLeft, backend.ModShift)
		if e := find("text field", "Name"); e.Anchor != 5 || e.Caret != 4 {
			t.Errorf("the selection is from %d to %d", e.Anchor, e.Caret)
		}
		if w.Act(find("text field", "Name"), backend.ActionSetValue, ""); find("text field", "Name").Value != "" {
			t.Error("the field is not empty")
		}
		if w.Act(find("text field", "Fixed"), backend.ActionSetValue, "new"); find("text field", "Fixed").Value != "as it is" {
			t.Error("a read-only field was changed")
		}

		if w.Act(find("checkbox", "Agree"), backend.ActionClick, ""); !slices.Contains(find("checkbox", "Agree").States, "checked") {
			t.Error("the checkbox is still off")
		}
		w.Act(find("slider", "Volume"), backend.ActionMore, "")
		w.Act(find("slider", "Volume"), backend.ActionMore, "")
		w.Act(find("slider", "Volume"), backend.ActionLess, "")
		if e := find("slider", "Volume"); e.Value != "31" || e.Max != 100 {
			t.Errorf("%+v", e)
		}

		if e := find("select", "Fruit"); e.Value != "Apple" || slices.Contains(e.States, "open") {
			t.Errorf("%+v", e)
		}
		w.Act(find("select", "Fruit"), backend.ActionClick, "")
		if !slices.Contains(find("select", "Fruit").States, "open") {
			t.Error("the list is not open")
		}
		focused("Apple")
		w.Act(find("option", "Cherry"), backend.ActionClick, "")
		if e := find("select", "Fruit"); e.Value != "Cherry" {
			t.Errorf("%+v", e)
		}

		w.Act(find("select", "Fruit"), backend.ActionOpen, "")
		if w.Act(find("select", "Fruit"), backend.ActionClose, ""); slices.Contains(find("select", "Fruit").States, "open") {
			t.Error("the list is still open")
		}

		w.Act(find("menu item", "File"), backend.ActionClick, "")
		w.Press(backend.KeyArrowDown, 0)
		focused("Open")
		w.Press(backend.KeyArrowDown, 0)
		focused("Quit")
		if w.Act(find("button", "Save"), backend.ActionClick, ""); said != "saved" || strings.Contains(w.Outline(), "Quit") {
			t.Error("the menu is still open")
		}
		w.Act(find("menu item", "File"), backend.ActionClick, "")
		if w.Act(find("menu item", "Quit"), backend.ActionClick, ""); said != "quit" {
			t.Error("nothing was chosen in the menu")
		}

		w.Act(find("row", "a, b"), backend.ActionClick, "")
		w.Press(backend.KeyArrowDown, 0)
		if e, _ := w.Focused(); e.Role != "row" || e.Row != 2 || e.Rows != 1000 || !slices.Contains(e.States, "selected") {
			t.Errorf("%+v", e)
		}
		w.Act(backend.Element{ID: 1 << 40}, backend.ActionClick, "") // it may have disappeared
	})
}

// TestTablesAndTreesForScreenReaders checks what is said about the current place.
func TestTablesAndTreesForScreenReaders(t *testing.T) {
	type city struct {
		name   string
		people int
	}
	run(t, func(ctx ui.Context) ui.Node {
		return page(
			DataGrid(DataGridProps[city, string]{
				Rows: []city{{"Rome", 3}, {"Oslo", 1}}, Key: func(c city) string { return c.name }, Style: ui.Style{Height: ui.Px(150)},
				Columns: []Column[city]{{Title: "City", Value: func(c city) string { return c.name }}, {Title: "Millions", Value: func(c city) string { return fmt.Sprint(c.people) }}},
			}),
			Tree(TreeProps[string]{
				Roots: []string{"Fruit"}, Label: func(s string) string { return s }, Style: ui.Style{Height: ui.Px(150)},
				Children: func(s string) []string {
					if s == "Fruit" {
						return []string{"Apple"}
					}
					return nil
				},
			}),
		)
	}, func(w window) {
		w.Click("Oslo")
		if e, _ := w.Focused(); e.Role != "cell" || e.Name != "City" || e.Value != "Oslo" {
			t.Errorf("%+v", e)
		}
		w.Press(backend.KeyArrowRight, 0)
		if e, _ := w.Focused(); e.Name != "Millions" || e.Value != "1" {
			t.Errorf("%+v", e)
		}
		w.Click("Fruit")
		if e, _ := w.Focused(); e.Role != "row" || e.Name != "Fruit" || !slices.Contains(e.States, "closed") {
			t.Errorf("%+v", e)
		}
		w.Press(backend.KeyArrowRight, 0)
		if e, _ := w.Focused(); !slices.Contains(e.States, "open") {
			t.Errorf("%+v", e)
		}
		w.Press(backend.KeyArrowRight, 0)
		if e, _ := w.Focused(); e.Name != "Apple" || slices.Contains(e.States, "closed") {
			t.Errorf("%+v", e)
		}
		w.Press(backend.KeyArrowLeft, 0)
		for _, c := range []struct {
			action backend.Action
			state  string
		}{{backend.ActionClose, "closed"}, {backend.ActionOpen, "open"}} {
			e, _ := w.Focused()
			w.Act(e, c.action, "")
			if e, _ := w.Focused(); e.Name != "Fruit" || !slices.Contains(e.States, c.state) {
				t.Errorf("not %s: %+v", c.state, e)
			}
		}
	})
}
