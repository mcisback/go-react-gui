package greg

import (
	"fmt"
	"strings"
	"unicode/utf8"
)

// listed is an event in the list at the end of generated controllers.
type listed struct {
	method string // with its parameters
	of     string // what reports it, for people
	in     string // the same as types of properties, for the test that compiles them
}

// allEvents contains every event of every ready-made component. A test compares it with the source code.
var allEvents = []struct {
	about  string
	events []listed
}{
	{"Any element, with ui.Listen(ui.Listeners{OnHover: c.OnHover}, element)", []listed{
		{"OnClick()", "", "ui.Listeners"},
		{"OnHover(over bool)", "true when the pointer comes, false when it goes", "ui.Listeners"},
		{"OnFocus()", "", "ui.Listeners ui.TextFieldProps ui.BoxProps"},
		{"OnBlur()", "", "ui.Listeners ui.TextFieldProps ui.BoxProps widgets.InputProps"},
	}},
	{"Buttons and links", []listed{
		{"OnClick()", "Button, ActionButton, IconButton, MenuButton, SplitButton, Chip, Link, Crumb", "ui.ButtonProps widgets.ActionButtonProps widgets.IconButtonProps widgets.MenuButtonProps widgets.ChipProps widgets.Crumb"},
		{"OnChange(on bool)", "ToggleButton", "widgets.ToggleButtonProps"},
		{"OnRemove()", "Chip", "widgets.ChipProps"},
	}},
	{"Inputs", []listed{
		{"OnChange(text string)", "Input, SearchInput, TextField, TextArea, PinInput", "widgets.InputProps ui.TextFieldProps widgets.PinInputProps"},
		{"OnSubmit()", "Enter in Input, SearchInput and TextField", "widgets.InputProps ui.TextFieldProps"},
		{"OnComplete(text string)", "PinInput", "widgets.PinInputProps"},
		{"OnChange(value float64)", "NumberInput", "widgets.NumberInputProps"},
		{"OnChange(tags []string)", "TagInput", "widgets.TagInputProps"},
		{"OnChange(day time.Time)", "DatePicker, Calendar", "widgets.DatePickerProps widgets.CalendarProps"},
		{"OnChange(time time.Duration)", "TimeInput", "widgets.TimeInputProps"},
	}},
	{"Choices", []listed{
		{"OnChange(on bool)", "Checkbox, Switch", "ui.CheckProps"},
		{"OnSelect()", "Radio", "ui.RadioProps"},
		{"OnChange(value string)", "Select, RadioGroup, Segmented; string is the type of the options", "widgets.SelectProps[string] widgets.GroupProps[string]"},
		{"OnChange(values []string)", "MultiSelect, CheckboxGroup", "widgets.MultiSelectProps[string] widgets.CheckboxGroupProps[string]"},
		{"OnChange(value float64)", "Slider, while it moves", "widgets.SliderProps"},
		{"OnCommit(value float64)", "Slider, when it is let go", "widgets.SliderProps"},
		{"OnChange(r widgets.Range)", "RangeSlider", "widgets.RangeSliderProps"},
		{"OnChange(stars int)", "Rating", "widgets.RatingProps"},
		{"OnChange(color ui.Color)", "ColorSwatches", "widgets.SwatchesProps"},
	}},
	{"Lists, tables and trees; string stands for the type of your items and of their keys", []listed{
		{"OnSelect(s widgets.Selection[string])", "List, DataGrid, Tree", "widgets.ListProps[string,string] widgets.DataGridProps[string,string] widgets.TreeProps[string]"},
		{"OnOpen(item string)", "Enter or a double click in List, DataGrid and Tree", "widgets.ListProps[string,string] widgets.DataGridProps[string,string] widgets.TreeProps[string]"},
		{"OnMove(from, to int)", "List, Sortable, DataGrid, Tabs", "widgets.ListProps[string,string] widgets.SortableProps[string,string] widgets.DataGridProps[string,string] widgets.TabsProps"},
		{"OnDrop(e *ui.DropEvent, at int)", "List, Sortable, DataGrid", "widgets.ListProps[string,string] widgets.SortableProps[string,string] widgets.DataGridProps[string,string]"},
		{"OnTaken(items []string)", "List, Sortable, DataGrid, Tree", "widgets.ListProps[string,string] widgets.SortableProps[string,string] widgets.DataGridProps[string,string] widgets.TreeProps[string]"},
		{"OnSort(by widgets.Sorting)", "DataGrid", "widgets.DataGridProps[string,string]"},
		{"OnLayout(l widgets.GridLayout)", "DataGrid", "widgets.DataGridProps[string,string]"},
		{"OnToggle(key string, open bool)", "Tree", "widgets.TreeProps[string]"},
		{"OnMove(keys []string, to widgets.TreePlace[string])", "Tree", "widgets.TreeProps[string]"},
		{"OnDrop(e *ui.DropEvent, to widgets.TreePlace[string])", "Tree", "widgets.TreeProps[string]"},
	}},
	{"Forms, with widgets.UseForm; string stands for the type of the values", []listed{
		{"OnSuccess(values string)", "after Submit has worked", "widgets.FormOptions[string]"},
		{"OnFailure(values string, err error)", "after Submit has returned an error or Problems", "widgets.FormOptions[string]"},
	}},
	{"Navigation, dialogs and messages", []listed{
		{"OnChange(id string)", "Tabs, NavList", "widgets.TabsProps widgets.NavListProps"},
		{"OnClose(id string)", "Tabs", "widgets.TabsProps"},
		{"OnChange(page int)", "Pagination", "widgets.PaginationProps"},
		{"OnChange(open []string)", "Accordion", "widgets.AccordionProps"},
		{"OnChange(open bool)", "Collapsible", "widgets.CollapsibleProps"},
		{"OnChange(size float64)", "SplitView", "widgets.SplitViewProps"},
		{"OnClose()", "Dialog, Drawer, Alert, Menu, CommandPalette, SubWindow", "widgets.DialogProps widgets.DrawerProps widgets.AlertProps widgets.MenuProps widgets.CommandPaletteProps ui.WindowProps"},
		{"OnConfirm()", "ConfirmDialog", "widgets.ConfirmDialogProps"},
		{"OnCancel()", "ConfirmDialog", "widgets.ConfirmDialogProps"},
		{"OnDismiss()", "Popup", "ui.PopupProps"},
		{"OnAction()", "Toast", "widgets.Toast"},
	}},
	{"Files", []listed{
		{"OnFiles(paths []string)", "FileDrop", "widgets.FileDropProps"},
		{"OnSelect(entries []files.Entry)", "Explorer", "files.ExplorerProps"},
		{"OnOpen(entry files.Entry)", "Explorer", "files.ExplorerProps"},
		{"OnFolder(path string)", "Explorer", "files.ExplorerProps"},
		{"OnChange(path string)", "FolderTree", "files.FolderTreeProps"},
		{"OnDrop(d files.Dropped, refresh func())", "Explorer, FolderTree", "files.ExplorerProps files.FolderTreeProps"},
	}},
	{"Charts", []listed{
		{"OnSelect(series, index int)", "Chart", "charts.ChartProps"},
		{"OnSelect(index int)", "Pie", "charts.PieProps"},
		{"OnSelect(row, column int)", "Heatmap", "charts.HeatmapProps"},
	}},
	{"Mouse and keyboard in detail: Box and Canvas", []listed{
		{"OnClick(e *ui.PointerEvent)", "", "ui.BoxProps"},
		{"OnPointerDown(e *ui.PointerEvent)", "", "ui.BoxProps"},
		{"OnPointerMove(e *ui.PointerEvent)", "", "ui.BoxProps"},
		{"OnPointerUp(e *ui.PointerEvent)", "", "ui.BoxProps"},
		{"OnPointerEnter(e *ui.PointerEvent)", "", "ui.BoxProps"},
		{"OnPointerLeave(e *ui.PointerEvent)", "", "ui.BoxProps"},
		{"OnScroll(e *ui.ScrollEvent)", "", "ui.BoxProps"},
		{"OnKeyDown(e *ui.KeyEvent)", "", "ui.BoxProps"},
		{"OnKeyUp(e *ui.KeyEvent)", "", "ui.BoxProps"},
		{"OnText(e *ui.TextEvent)", "", "ui.BoxProps"},
		{"OnCompose(e *ui.ComposeEvent)", "text that an input method is still working on", "ui.BoxProps"},
		{"OnShortcut(e *ui.KeyEvent)", "keys that nothing inside has used", "ui.BoxProps"},
	}},
	{"The component itself; these two are called without connecting them", []listed{
		{"Mounted()", "it is on screen now", ""},
		{"Removed()", "it is gone", ""},
	}},
}

// eventList returns all events as methods of a controller, in comments, to copy from.
func eventList(controller, view string) string {
	var b strings.Builder
	fmt.Fprintf(&b, `// ALL EVENTS, to copy from. For another one, copy its line, remove the // at the beginning, and connect it in
// %s: the property has the same name, such as OnClick: c.OnClick. If you need one twice, choose
// other names: OnSaveClick, OnCancelClick. You can delete this list; it is only a comment.
`, view)
	for _, group := range allEvents {
		fmt.Fprintf(&b, "//\n// %s:\n//\n", group.about)
		width := 0
		for _, e := range group.events {
			if e.of != "" {
				width = max(width, utf8.RuneCountInString(e.method))
			}
		}
		for _, e := range group.events {
			about := ""
			if e.of != "" {
				about = strings.Repeat(" ", max(0, width-utf8.RuneCountInString(e.method))) + " // " + e.of
			}
			fmt.Fprintf(&b, "//\tfunc (c *%s) %s {}%s\n", controller, e.method, about)
		}
	}
	return b.String()
}
