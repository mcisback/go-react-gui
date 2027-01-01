package main

import (
	"fmt"
	"math"
	"os"
	"slices"
	"strings"
	"time"

	"github.com/mcisback/go-react-gui/charts"
	"github.com/mcisback/go-react-gui/examples/internal/kit"
	"github.com/mcisback/go-react-gui/files"
	"github.com/mcisback/go-react-gui/icons"
	"github.com/mcisback/go-react-gui/ui"
	"github.com/mcisback/go-react-gui/widgets"
)

var demos = []Demo{
	{"Text", "Heading, Paragraph, Caption, Link", "Typography", "Titles and running text.", Typography},
	{"Text", "Code, CodeBlock, Kbd, Quote", "CodeAndKeys", "Technical text. The block can be selected and copied.", CodeAndKeys},
	{"Buttons", "Button", "Buttons", "The variants come from the theme.", Buttons},
	{"Buttons", "ActionButton, IconButton, CopyButton", "ActionButtons", "With icons, tooltips and progress.", ActionButtons},
	{"Buttons", "ToggleButton, ButtonGroup, SplitButton, MenuButton", "ButtonGroups", "Buttons that belong together.", ButtonGroups},
	{"Inputs", "Input, SearchInput", "Inputs", "Label, help, problems, icons, units, passwords, several lines.", Inputs},
	{"Inputs", "NumberInput, TagInput, PinInput", "SpecialInputs", "Try the arrow keys, commas and Backspace.", SpecialInputs},
	{"Choices", "Select, MultiSelect", "Selects", "With search, groups and 10,000 options.", Selects},
	{"Choices", "Checkbox, Switch, RadioGroup, CheckboxGroup", "Checks", "", Checks},
	{"Choices", "Segmented, Slider, RangeSlider, Rating, ColorSwatches", "Sliders", "All of them work with the arrow keys.", Sliders},
	{"Dates", "Calendar, DatePicker, TimeInput", "Dates", "One date, or a period.", Dates},
	{"Forms", "Form, FormField, Field", "SignUp", "Typed values, validation and a slow server. The name \"admin\" is taken.", SignUp},
	{"Navigation", "Tabs", "TabsDemo", "Drag to reorder, close with the middle button.", TabsDemo},
	{"Navigation", "Breadcrumb, Pagination, Steps, NavList", "Navigation", "", Navigation},
	{"Menus", "MenuBar, ContextMenu, Toolbar, StatusBar", "Menus", "The same commands everywhere. Click into the area with the right button.", Menus},
	{"Containers", "Card, StatCard, GroupBox, DescriptionList, Avatar", "Cards", "", Cards},
	{"Containers", "Accordion, Collapsible, SplitView", "Panels", "", Panels},
	{"Overlays", "Dialog, ConfirmDialog, Drawer, Popover, Tooltip, HoverCard", "Overlays", "Above everything else, with the keyboard inside.", Overlays},
	{"Feedback", "Alert, Toaster", "Messages", "", Messages},
	{"Feedback", "ProgressBar, CircularProgress, Spinner, Skeleton, Badge, Chip, EmptyState", "Progress", "", Progress},
	{"Charts", "Chart: Line, Area", "LineCharts", "Point at the chart, or use the arrow keys. The legend hides series.", LineCharts},
	{"Charts", "Chart: Bars", "BarCharts", "Side by side, stacked, or from left to right.", BarCharts},
	{"Charts", "Chart: Zoom, Points, Candles", "BigCharts", "A million values: zoom with the wheel, drag to move, double click to see everything.", BigCharts},
	{"Charts", "Pie, Heatmap, Gauge", "OtherCharts", "", OtherCharts},
	{"Collections", "DataGrid, ColumnMenu", "Grid", "100,000 rows. Sort, filter, drag titles and the lines between them, edit with F2, copy with Ctrl+C.", Grid},
	{"Collections", "DataGrid: groups and cells", "GroupedGrid", "Groups with subtotals. Select cells by dragging or with Shift, and copy them.", GroupedGrid},
	{"Collections", "List, Tree", "ListAndTree", "Drag the rows of the list, or use Alt and the arrow keys.", ListAndTree},
	{"Collections", "Sortable, Drag and Drop", "DragAndDrop", "Drag cards and rows between the columns, or a file from your computer into the area.", DragAndDrop},
	{"Files", "Explorer, FolderTree, Preview", "Files", "Reads your disk in the background. Nothing can be changed here.", Files},
	{"Drawing", "Canvas, Icon, Sparkline", "Drawing", "Free drawing with lines, curves, areas and text.", Drawing},
}

func line(children ...ui.Node) ui.Node {
	return ui.BoxWithProps(ui.BoxProps{CSSClasses: kit.Class("line")}, children...)
}

func Typography(ctx ui.Context) ui.Node {
	return ui.ColumnWithProps(ui.StackProps{Gap: 8, Align: ui.AlignStart},
		widgets.Heading(1, "Heading 1"),
		widgets.Heading(2, "Heading 2"),
		widgets.Heading(3, "Heading 3"),
		widgets.Heading(4, "Heading 4"),
		widgets.Paragraph("A paragraph has a little more space between its lines, which makes longer texts easier to read. It wraps to the width of what is around it."),
		widgets.Truncated("This text is cut off after one line, however long it is: "+strings.Repeat("and it goes on ", 20), 1),
		widgets.Caption("A caption"),
		widgets.ErrorText("Something is wrong"),
		widgets.Link("A link", nil),
	)
}

func CodeAndKeys(ctx ui.Context) ui.Node {
	return ui.ColumnWithProps(ui.StackProps{Gap: 12},
		line(ui.Text("Run"), widgets.Code("go test ./..."), ui.Text("or press"), widgets.Kbd("Ctrl", "K")),
		widgets.CodeBlock("func main() {\n    fmt.Println(\"Hello\")\n}"),
		widgets.Quote(ui.Text("Simplicity is complicated."), widgets.Caption("Rob Pike")),
	)
}

func Buttons(ctx ui.Context) ui.Node {
	b := func(v ui.Variant, s string) ui.Node { return ui.ButtonWithProps(ui.ButtonProps{Variant: v, Text: s}) }
	return line(b(ui.Primary, "Primary"), b(ui.Secondary, "Secondary"), b(ui.Outlined, "Outline"), b(ui.Ghost, "Ghost"), b(ui.Link, "Link"),
		b(ui.Success, "Success"), b(ui.Warning, "Warning"), b(ui.Danger, "Danger"), ui.ButtonWithProps(ui.ButtonProps{
			Text:     "Disabled",
			Disabled: true,
		}))
}

func ActionButtons(ctx ui.Context) ui.Node {
	loading := ui.UseState(ctx, "loading", false)
	save := func() {
		loading.Set(true)
		time.AfterFunc(2*time.Second, func() { loading.Set(false) })
	}
	return line(
		widgets.ActionButton(widgets.ActionButtonProps{
			Text:    "Save",
			Icon:    icons.Save,
			Loading: loading.Get(),
			OnClick: save,
		}),
		widgets.ActionButton(widgets.ActionButtonProps{
			Text:     "Next",
			Trailing: icons.ArrowRight,
			Variant:  ui.Outlined,
		}),
		widgets.IconButton(widgets.IconButtonProps{
			Icon:    icons.Trash,
			Label:   "Delete",
			Variant: ui.Outlined,
		}),
		widgets.IconButton(widgets.IconButtonProps{
			Icon:     icons.Star,
			Label:    "Remember",
			Variant:  ui.Ghost,
			Selected: true,
		}),
		widgets.CopyButton(widgets.CopyButtonProps{
			Text:  "Copied from the gallery",
			Label: "Copy",
		}))
}

func ButtonGroups(ctx ui.Context) ui.Node {
	items := widgets.Items(widgets.Command{Label: "Run without cache"},
		widgets.Command{Label: "Run in the background"},
		widgets.Command{Label: "Schedule…", Icon: icons.Clock},
	)
	return line(
		widgets.ButtonGroup(widgets.ToggleButton(widgets.ToggleButtonProps{
			Icon:    icons.Bold,
			Label:   "Bold",
			Default: true,
		}),
			widgets.ToggleButton(widgets.ToggleButtonProps{
				Icon:  icons.Italic,
				Label: "Italic",
			}), widgets.ToggleButton(widgets.ToggleButtonProps{Icon: icons.Underline, Label: "Underline"})),
		widgets.SplitButton(widgets.MenuButtonProps{
			Text:  "Run",
			Icon:  icons.Play,
			Items: items,
		}),
		widgets.MenuButton(widgets.MenuButtonProps{
			Text:    "More",
			Variant: ui.Outlined,
			Items:   items,
		}))
}

func Inputs(ctx ui.Context) ui.Node {
	email := ui.UseState(ctx, "email", "ada@")
	problem := ""
	if !strings.Contains(email.Get(), ".") {
		problem = "This is not a complete address"
	}
	return ui.GridWithProps(ui.GridProps{MinColumn: 230, Gap: 16},
		widgets.Input(widgets.InputProps{
			Label:       "Name",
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
		widgets.SearchInput(widgets.InputProps{Label: "Search"}),
		widgets.Input(widgets.InputProps{
			Label:    "Fixed",
			Default:  "Can be copied, but not changed",
			ReadOnly: true,
		}),
		widgets.Input(widgets.InputProps{
			Label:       "Message",
			Rows:        4,
			MaxLength:   200,
			Counter:     true,
			Placeholder: "Several lines",
			CSSClasses:  []string{"span"},
		}),
	)
}

func SpecialInputs(ctx ui.Context) ui.Node {
	code := ui.UseState(ctx, "code", "")
	return ui.ColumnWithProps(ui.StackProps{Gap: 16},
		ui.GridWithProps(ui.GridProps{MinColumn: 230, Gap: 16},
			widgets.Field(widgets.FieldProps{Label: "Amount"},
				widgets.NumberInput(widgets.NumberInputProps{
					Default: 2,
					Min:     0,
					Max:     100,
				}),
			),
			widgets.Field(widgets.FieldProps{Label: "Weight"},
				widgets.NumberInput(widgets.NumberInputProps{
					Default:  1.25,
					Step:     0.05,
					Decimals: 2,
					Suffix:   "kg",
				}),
			),
		),
		widgets.Field(widgets.FieldProps{Label: "Tags"},
			widgets.TagInput(widgets.TagInputProps{
				Default:     []string{"go", "desktop"},
				Placeholder: "Add a tag",
			}),
		),
		widgets.Field(widgets.FieldProps{Label: "Code", Help: "Your code: " + code.Get()},
			widgets.PinInput(widgets.PinInputProps{Value: code.Bind()}),
		),
	)
}

func Selects(ctx ui.Context) ui.Node {
	var cities []widgets.Option[int]
	for i := range 10_000 {
		cities = append(cities, widgets.Option[int]{
			Value: i,
			Label: fmt.Sprintf("City number %d", i+1),
		})
	}
	food := []widgets.Option[string]{
		{
			Value: "apple",
			Label: "Apple",
			Group: "Fruit",
		},
		{
			Value:    "pear",
			Label:    "Pear",
			Group:    "Fruit",
			Disabled: true,
		},
		{Value: "plum", Label: "Plum", Group: "Fruit"},
		{
			Value: "leek",
			Label: "Leek",
			Group: "Vegetables",
			Hint:  "in season",
		},
		{Value: "kale", Label: "Kale", Group: "Vegetables"},
	}
	return ui.GridWithProps(ui.GridProps{MinColumn: 230, Gap: 16},
		widgets.Field(widgets.FieldProps{Label: "Food"},
			widgets.Select(widgets.SelectProps[string]{
				Options:     food,
				Placeholder: "Choose",
			}),
		),
		widgets.Field(widgets.FieldProps{Label: "City"},
			widgets.Select(widgets.SelectProps[int]{
				Options:    cities,
				Default:    41,
				Searchable: true,
			}),
		),
		widgets.Field(widgets.FieldProps{Label: "Several"},
			widgets.MultiSelect(widgets.MultiSelectProps[string]{
				Options: food,
				Default: []string{"plum", "kale"},
			}),
		),
		widgets.Field(widgets.FieldProps{Label: "Disabled"},
			widgets.Select(widgets.SelectProps[string]{
				Options:  food,
				Default:  "leek",
				Disabled: true,
			}),
		),
	)
}

func Checks(ctx ui.Context) ui.Node {
	on, agreed := ui.UseState(ctx, "on", true), ui.UseState(ctx, "agreed", false)
	return ui.GridWithProps(ui.GridProps{MinColumn: 180, Gap: 16},
		ui.Column(
			ui.Checkbox(ui.CheckProps{
				Label:    "I agree",
				Checked:  agreed.Get(),
				OnChange: agreed.Set,
			}),
			ui.Switch(ui.CheckProps{
				Label:    "Notifications",
				Checked:  on.Get(),
				OnChange: on.Set,
			}),
			ui.Switch(ui.CheckProps{Label: "Disabled", Disabled: true}),
		),
		widgets.RadioGroup(widgets.GroupProps[string]{
			Options: widgets.Options("Small", "Medium", "Large"),
			Default: "Medium",
		}),
		widgets.CheckboxGroup(widgets.CheckboxGroupProps[string]{
			All:     "All days",
			Options: widgets.Options("Saturday", "Sunday"),
			Default: []string{"Sunday"},
		}),
	)
}

func Sliders(ctx ui.Context) ui.Node {
	var colors []ui.Color
	for _, c := range []string{"#2563eb", "#7c3aed", "#db2777", "#ea580c", "#16a34a"} {
		colors = append(colors, ui.Hex(c))
	}
	percent := func(v float64) string { return fmt.Sprintf("%.0f %%", v) }
	return ui.ColumnWithProps(ui.StackProps{Gap: 14, Align: ui.AlignStretch},
		widgets.Segmented(widgets.GroupProps[string]{
			Default: "week",
			Options: []widgets.Option[string]{
				{Value: "day", Label: "Day"},
				{Value: "week", Label: "Week"},
				{Value: "month", Label: "Month"},
			},
		}),
		widgets.Slider(widgets.SliderProps{Default: 40, Format: percent}),
		widgets.RangeSlider(widgets.RangeSliderProps{
			Default: widgets.Range{From: 20, To: 70},
			Format:  percent,
		}),
		widgets.Rating(widgets.RatingProps{Default: 4}),
		widgets.ColorSwatches(widgets.SwatchesProps{Colors: colors, Default: colors[0]}),
	)
}

func Dates(ctx ui.Context) ui.Node {
	today := widgets.Day(time.Now())
	period := ui.UseState(ctx, "period", widgets.DateRange{
		From: today,
		To:   today.AddDate(0, 0, 4),
	})
	return ui.WrapWithProps(ui.StackProps{Gap: 24},
		widgets.Calendar(widgets.CalendarProps{Default: today}),
		widgets.Calendar(widgets.CalendarProps{Range: period.Bind()}),
		ui.ColumnWithProps(ui.StackProps{Gap: 14, Style: ui.Style{Width: ui.Px(200)}},
			widgets.Field(widgets.FieldProps{Label: "Not in the past"},
				widgets.DatePicker(widgets.DatePickerProps{Min: today}),
			),
			widgets.Field(widgets.FieldProps{Label: "Time"},
				widgets.TimeInput(widgets.TimeInputProps{Default: 9*time.Hour + 30*time.Minute}),
			),
			widgets.Caption(period.Get().From.Format("2 Jan")+" to "+period.Get().To.Format("2 Jan")),
		),
	)
}

type account struct {
	Name, Email string
	Age         float64
	Agreed      bool
}

func SignUp(ctx ui.Context) ui.Node {
	toasts := widgets.UseToasts(ctx)
	form := widgets.UseForm(ctx, "account", widgets.FormOptions[account]{
		Initial: account{Age: 30},
		Validate: func(a account) widgets.Problems {
			p := widgets.Problems{}
			if a.Name == "" {
				p["name"] = "Enter a name"
			}
			if !strings.Contains(a.Email, "@") {
				p["email"] = "Enter an email address"
			}
			if !a.Agreed {
				p["agreed"] = "This is necessary"
			}
			return p
		},
		Submit: func(a account) (widgets.Problems, error) { // on another goroutine
			time.Sleep(time.Second)
			if a.Name == "admin" {
				return widgets.Problems{"name": "This name is taken"}, nil
			}
			return nil, nil
		},
		OnSuccess: func(a account) {
			toasts.Show(widgets.Toast{
				Tone:  widgets.Success,
				Title: "Welcome, " + a.Name,
			})
		},
	})
	name := widgets.FormField(form, "name", func(a *account) *string { return &a.Name })
	email := widgets.FormField(form, "email", func(a *account) *string { return &a.Email })
	age := widgets.FormField(form, "age", func(a *account) *float64 { return &a.Age })
	agreed := widgets.FormField(form, "agreed", func(a *account) *bool { return &a.Agreed })

	return ui.ColumnWithProps(ui.StackProps{
		Gap:   14,
		Style: ui.Style{MaxWidth: ui.Px(420)},
	},
		widgets.Input(widgets.InputProps{
			Label:    "Name",
			Required: true,
			Value:    name.Value,
			Error:    name.Error,
			OnBlur:   name.Touch,
		}),
		widgets.Input(widgets.InputProps{
			Label:    "Email",
			Required: true,
			Value:    email.Value,
			Error:    email.Error,
			OnBlur:   email.Touch,
		}),
		widgets.Field(widgets.FieldProps{Label: "Age"},
			widgets.NumberInput(widgets.NumberInputProps{
				Value: age.Value,
				Min:   0,
				Max:   150,
			}),
		),
		widgets.Field(widgets.FieldProps{Error: agreed.Error},
			ui.Checkbox(ui.CheckProps{
				Label:    "I accept the terms",
				Checked:  agreed.Value.Get(),
				OnChange: agreed.Value.Set,
			}),
		),
		line(widgets.ActionButton(widgets.ActionButtonProps{
			Text:    "Sign up",
			Loading: form.Sending(),
			OnClick: form.Submit,
		}),
			ui.ButtonWithProps(ui.ButtonProps{
				Variant:  ui.Ghost,
				Text:     "Reset",
				Disabled: !form.Dirty(),
				OnClick:  form.Reset,
			})),
	)
}

func TabsDemo(ctx ui.Context) ui.Node {
	files := ui.UseState(ctx, "files", []string{"main.go", "README.md", "go.mod"})
	var items []widgets.TabItem
	for _, f := range files.Get() {
		items = append(items, widgets.TabItem{
			Label:    f,
			Icon:     icons.File,
			Closable: true,
			Content:  widgets.Paragraph("The content of " + f),
		})
	}
	return ui.BoxWithProps(ui.BoxProps{CSSClasses: kit.Class("tall")}, widgets.Tabs(widgets.TabsProps{
		Items:  items,
		OnMove: func(from, to int) { files.Set(widgets.Move(files.Get(), from, to)) },
		OnClose: func(id string) {
			var rest []string
			for _, f := range files.Get() {
				if f != id {
					rest = append(rest, f)
				}
			}
			files.Set(rest)
		},
	}))
}

func Navigation(ctx ui.Context) ui.Node {
	crumb := func(s string) widgets.Crumb {
		return widgets.Crumb{
			Label:   s,
			OnClick: func() {},
		}
	}
	return ui.ColumnWithProps(ui.StackProps{Gap: 16},
		widgets.Breadcrumb(
			4,
			crumb("Home"),
			crumb("Projects"),
			crumb("2027"),
			crumb("January"),
			crumb("Report"),
		),
		widgets.Pagination(widgets.PaginationProps{Pages: 24}),
		widgets.Steps(1, "Cart", "Address", "Payment"),
		ui.BoxWithProps(ui.BoxProps{
			Style: ui.Style{Width: ui.Px(220)},
		}, widgets.NavList(widgets.NavListProps{
			Default: "Inbox",
			Items: []widgets.NavItem{
				{Label: "Mail", Title: true},
				{
					Label: "Inbox",
					Icon:  icons.Inbox,
					Badge: "12",
				},
				{Label: "Sent", Icon: icons.Send},
				{
					Label: "Folders",
					Icon:  icons.Folder,
					Items: []widgets.NavItem{{Label: "Work"}, {Label: "Private"}},
				},
			},
		})),
	)
}

func Menus(ctx ui.Context) ui.Node {
	toasts := widgets.UseToasts(ctx)
	wrap := ui.UseState(ctx, "wrap", true)
	do := func(label string, i *icons.Icon, s widgets.Shortcut) widgets.Command {
		return widgets.Command{
			Label:    label,
			Icon:     i,
			Shortcut: s,
			Run:      func() { toasts.Show(widgets.Toast{Text: label}) },
		}
	}
	save := do("Save", icons.Save, widgets.Shortcut{Key: ui.KeyS, Primary: true})
	undo := do("Undo", icons.Undo, widgets.Shortcut{Key: ui.KeyZ, Primary: true})
	cut := do("Copy", icons.Copy, widgets.Shortcut{Key: ui.KeyC, Primary: true})
	lines := widgets.Command{
		Label:   "Wrap lines",
		Checked: wrap.Get(),
		Run:     func() { wrap.Set(!wrap.Get()) },
	}
	file := []widgets.MenuItem{
		{Command: save},
		{
			Command: widgets.Command{Label: "Export", Icon: icons.Upload},
			Items: widgets.Items(
				do("As PDF", nil, widgets.Shortcut{}),
				do("As HTML", nil, widgets.Shortcut{}),
			),
		},
		widgets.Separator,
		{
			Command: widgets.Command{Label: "Print", Icon: icons.Printer, Disabled: true},
		},
	}
	return widgets.Shortcuts([]widgets.Command{save, undo}, ui.ColumnWithProps(ui.StackProps{Gap: 0},
		widgets.MenuBar([]widgets.MenuItem{
			{Command: widgets.Command{Label: "File"}, Items: file},
			{Command: widgets.Command{Label: "Edit"}, Items: widgets.Items(undo, cut)},
			{Command: widgets.Command{Label: "View"}, Items: widgets.Items(lines)},
		}),
		widgets.Toolbar([]widgets.Command{save, {}, undo, cut}),
		widgets.ContextMenu(
			widgets.Items(undo, cut, lines),
			ui.BoxWithProps(ui.BoxProps{
				Style: ui.Style{
					Height:  ui.Px(90),
					Align:   ui.AlignCenter,
					Justify: ui.JustifyCenter,
				},
			},
				widgets.Caption("Right click here"),
			),
		),
		widgets.StatusBar(
			ui.Text("Ready"),
			ui.Spacer(),
			ui.Text("Line 1, column 1"),
			ui.Text("UTF-8"),
		),
	))
}

func Cards(ctx ui.Context) ui.Node {
	return ui.ColumnWithProps(ui.StackProps{Gap: 16},
		ui.GridWithProps(ui.GridProps{MinColumn: 200, Gap: 16},
			widgets.StatCard(widgets.StatCardProps{
				Label:  "Revenue",
				Value:  "$48,210",
				Icon:   icons.Chart,
				Change: 12.5,
				Note:   "since last month",
				Trend:  []float64{3, 4, 3.5, 5, 4.8, 6, 7.2, 6.9, 8},
			}),
			widgets.StatCard(widgets.StatCardProps{
				Label:   "Errors",
				Value:   "17",
				Icon:    icons.AlertTriangle,
				Change:  -30,
				Inverse: true,
				Note:    "less is better",
				Trend:   []float64{9, 8, 8.5, 6, 7, 4, 3, 3.5, 2},
			}),
		),
		ui.GridWithProps(ui.GridProps{MinColumn: 260, Gap: 16},
			widgets.CardWithProps(widgets.CardProps{
				Title:       "Ada Lovelace",
				Description: "Mathematician",
				Actions:     []ui.Node{widgets.Avatar("Ada Lovelace", 36)},
				Footer: []ui.Node{
					ui.ButtonWithProps(ui.ButtonProps{
						Variant: ui.Secondary,
						Text:    "Write",
					}),
				},
			},
				widgets.DescriptionList(widgets.Detail{Label: "Born", Value: "1815"},
					widgets.Detail{
						Label: "Status",
						Node:  widgets.Badge("Active", widgets.Success),
					},
				),
			),
			widgets.GroupBox(
				"Export",
				ui.Text("A group box puts a title above related controls."),
				widgets.Slider(widgets.SliderProps{Default: 80}),
			),
		),
	)
}

func Panels(ctx ui.Context) ui.Node {
	return ui.ColumnWithProps(ui.StackProps{Gap: 16},
		widgets.Accordion(widgets.AccordionProps{
			Default: []string{"What is this?"},
			Items: []widgets.AccordionItem{
				{
					Title:   "What is this?",
					Icon:    icons.Help,
					Content: widgets.Paragraph("An accordion. Only one section is open at a time."),
				},
				{
					Title:   "And this?",
					Content: widgets.Paragraph("Another section."),
				},
				{Title: "Not yet", Disabled: true},
			},
		}),
		ui.ColumnWithProps(ui.StackProps{
			CSSClasses: kit.Class("tall surface"),
		}, widgets.SplitViewWithProps(widgets.SplitViewProps{Default: 180, Max: 400},
			widgets.Paragraph("Drag the line."),
			widgets.SplitViewWithProps(widgets.SplitViewProps{
				Vertical: true,
				Default:  90,
			},
				widgets.Paragraph("Top"),
				widgets.Paragraph("Bottom"),
			),
		)),
	)
}

func Overlays(ctx ui.Context) ui.Node {
	open := ui.UseState(ctx, "open", "")
	close := func() { open.Set("") }
	show := func(s string) ui.Node {
		return ui.ButtonWithProps(ui.ButtonProps{
			Variant: ui.Outlined,
			Text:    s,
			OnClick: func() { open.Set(s) },
		})
	}
	var overlay ui.Node
	switch open.Get() {
	case "Dialog":
		overlay = widgets.Dialog(widgets.DialogProps{
			Title:   "Edit profile",
			Text:    "Changes are visible to everybody.",
			OnClose: close,
			Footer:  []ui.Node{ui.Button("Save", close)},
		},
			widgets.Input(widgets.InputProps{
				Label:     "Name",
				Default:   "Ada",
				AutoFocus: true,
			}),
			widgets.Field(widgets.FieldProps{Label: "Role"},
				widgets.Select(widgets.SelectProps[string]{
					Options: widgets.Options("Reader", "Author"),
					Default: "Author",
				}),
			),
		)
	case "Question":
		overlay = widgets.ConfirmDialog(widgets.ConfirmDialogProps{
			Title:       "Delete the project?",
			Text:        "This cannot be undone.",
			Tone:        widgets.Danger,
			Confirm:     "Delete",
			Destructive: true,
			OnConfirm:   close,
			OnCancel:    close,
		})
	case "Drawer":
		overlay = widgets.Drawer(widgets.DrawerProps{Title: "Filters", OnClose: close},
			ui.Checkbox(ui.CheckProps{Label: "Only mine"}),
			widgets.RangeSlider(widgets.RangeSliderProps{}),
		)
	}
	return line(show("Dialog"), show("Question"), show("Drawer"),
		widgets.Popover(widgets.PopoverProps{
			Trigger: func(toggle func()) ui.Node {
				return ui.ButtonWithProps(ui.ButtonProps{
					Variant: ui.Outlined,
					Text:    "Popover",
					OnClick: toggle,
				})
			},
			Content: func(close func()) ui.Node {
				return ui.ColumnWithProps(ui.StackProps{
					Gap:   10,
					Style: ui.Style{Width: ui.Px(220)},
				},
					widgets.Input(widgets.InputProps{
						Label:     "Width",
						Default:   "100",
						AutoFocus: true,
					}),
					ui.Button("Apply", close),
				)
			},
		}),
		widgets.Tooltip("Explains something", ui.Text("Tooltip")),
		widgets.HoverCard(widgets.HoverCardProps{Child: widgets.Avatar("Grace Hopper", 28)},
			widgets.Heading(4, "Grace Hopper"),
			widgets.Caption("Wrote the first compiler"),
		), overlay)
}

func Messages(ctx ui.Context) ui.Node {
	toasts := widgets.UseToasts(ctx)
	show := func(label string, t widgets.Toast) ui.Node {
		return ui.ButtonWithProps(ui.ButtonProps{
			Variant: ui.Outlined,
			Text:    label,
			OnClick: func() { toasts.Show(t) },
		})
	}
	return ui.ColumnWithProps(ui.StackProps{Gap: 10},
		widgets.Alert(widgets.AlertProps{
			Tone:  widgets.Info,
			Title: "An update is available",
			Text:  "It will be installed at the next start.",
			Action: ui.ButtonWithProps(ui.ButtonProps{
				Variant:    ui.Outlined,
				CSSClasses: []string{"sm"},
				Text:       "Restart",
			}),
		}),
		widgets.Alert(widgets.AlertProps{
			Tone: widgets.Success,
			Text: "Everything was saved.",
		}),
		widgets.Alert(widgets.AlertProps{
			Tone: widgets.Warning,
			Text: "The disk is almost full.",
		}),
		widgets.Alert(widgets.AlertProps{
			Tone:    widgets.Danger,
			Title:   "No connection",
			Text:    "Check your network.",
			OnClose: func() {},
		}),
		line(show("Message", widgets.Toast{
			Text: "The file was moved.",
		}), show("Success", widgets.Toast{
			Tone:  widgets.Success,
			Title: "Saved",
			Text:  "All changes are safe.",
		}),
			show("With an action", widgets.Toast{
				Tone:   widgets.Warning,
				Text:   "3 files deleted",
				Action: "Undo",
			})),
	)
}

func Progress(ctx ui.Context) ui.Node {
	value := ui.UseState(ctx, "value", 0.6)
	return ui.ColumnWithProps(ui.StackProps{Gap: 14},
		widgets.ProgressBar(widgets.ProgressBarProps{Value: value.Get()}),
		widgets.ProgressBar(widgets.ProgressBarProps{Value: 0.9, Tone: widgets.Warning}),
		line(widgets.CircularProgress(
			value.Get(),
			56,
			ui.Text(fmt.Sprintf("%.0f", value.Get()*100)),
		), widgets.Spinner(24),
			ui.Button("More", func() { value.Set(math.Mod(value.Get()+0.1, 1)) }), widgets.Badge(
				"Neutral",
				widgets.Neutral,
			), widgets.Badge("New", widgets.Primary), widgets.Badge("Beta", widgets.Warning),
			widgets.Chip(widgets.ChipProps{
				Text:     "Filter",
				Icon:     icons.Filter,
				Selected: true,
				OnClick:  func() {},
			}), widgets.Chip(widgets.ChipProps{Text: "Remove me", OnRemove: func() {}})),
		widgets.SkeletonText(3),
		widgets.EmptyState(widgets.EmptyStateProps{
			Icon:   icons.Inbox,
			Title:  "No messages",
			Text:   "New messages appear here.",
			Action: ui.Button("Write one"),
		}),
	)
}

type person struct {
	ID       int
	Name     string
	City     string
	Salary   float64
	Employed time.Time
}

func makePeople() []person {
	first, last := []string{"Ada", "Grace", "Alan", "Linus", "Barbara", "Ken", "Margaret"}, []string{"Smith", "Garcia", "Rossi", "Novak", "Larsen", "Weber"}
	cities := []string{"Rome", "Oslo", "Lisbon", "Vienna", "Dublin"}
	out := make([]person, 100_000)
	for i := range out {
		out[i] = person{i + 1, first[i*31%7] + " " + last[i*17%6], cities[i*13%5], float64(30_000 + i*7919%60_000), time.Date(2005+i%20, time.Month(1+i%12), 1+i%28, 0, 0, 0, 0, time.UTC)}
	}
	return out
}

func Grid(ctx ui.Context) ui.Node {
	rows := ui.UseState(ctx, "rows", ui.UseMemo(ctx, "people", makePeople, ui.Once()))
	rename := func(p person, s string) string {
		if s == "" {
			return "The name must not be empty"
		}
		next := append([]person(nil), rows.Get()...)
		next[p.ID-1].Name = s
		rows.Set(next)
		return ""
	}
	columns := []widgets.Column[person]{
		{
			Title:   "ID",
			Width:   80,
			Align:   ui.AlignEnd,
			Frozen:  true,
			Value:   func(p person) string { return fmt.Sprint(p.ID) },
			Compare: widgets.By(func(p person) int { return p.ID }),
		},
		{
			Title:  "Name",
			Width:  180,
			Frozen: true,
			Value:  func(p person) string { return p.Name },
			Edit:   rename,
		},
		{
			Title: "City",
			Width: 120,
			Value: func(p person) string { return p.City },
			Cell:  func(p person) ui.Node { return widgets.Badge(p.City, widgets.Neutral) },
		},
		{
			Title:   "Salary",
			Width:   130,
			Align:   ui.AlignEnd,
			Value:   func(p person) string { return fmt.Sprintf("%.0f €", p.Salary) },
			Compare: widgets.By(func(p person) float64 { return p.Salary }),
		},
		{
			Title: "Since",
			Width: 120,
			Value: func(p person) string { return p.Employed.Format("2006-01-02") },
		},
		{
			Title:    "Share",
			Width:    260,
			NoFilter: true,
			Value:    func(p person) string { return fmt.Sprint(p.Salary / 900) },
			Cell: func(p person) ui.Node {
				return ui.ColumnWithProps(ui.StackProps{Grow: 1},
					widgets.ProgressBar(widgets.ProgressBarProps{Value: p.Salary / 90_000}),
				)
			},
		},
	}
	layout := ui.UseState(ctx, "layout", widgets.GridLayout{}) // could be saved
	return ui.ColumnWithProps(ui.StackProps{
		Gap:   10,
		Style: ui.Style{Height: ui.Px(430)},
	},
		line(widgets.ColumnMenu(
			columns,
			layout.Bind(),
		)),
		widgets.DataGrid(widgets.DataGridProps[person, int]{
			Columns: columns,
			Layout:  layout.Bind(),
			Filters: true,
			Rows:    rows.Get(),
			Key:     func(p person) int { return p.ID },
			Mode:    widgets.SelectMany,
			Menu: func(p person) []widgets.MenuItem {
				return widgets.Items(widgets.Command{
					Label: "Write to " + p.Name,
					Icon:  icons.Mail,
				},
					widgets.Command{Label: "Delete", Icon: icons.Trash},
				)
			},
		}),
	)
}

func ListAndTree(ctx ui.Context) ui.Node {
	tasks := ui.UseState(ctx, "tasks", []string{"Write", "Test", "Document", "Release", "Celebrate"})
	files := map[string][]string{
		"src":    {"src/ui", "src/main.go"},
		"src/ui": {"src/ui/box.go", "src/ui/text.go"},
		"docs":   {"docs/guide.md"},
	}
	name := func(k string) string { return k[strings.LastIndex(k, "/")+1:] }
	return ui.RowWithProps(ui.StackProps{Gap: 16, Style: ui.Style{Height: ui.Px(240)}},
		widgets.List(widgets.ListProps[string, string]{
			Items:  tasks.Get(),
			Key:    func(s string) string { return s },
			Mode:   widgets.SelectMany,
			OnMove: func(from, to int) { tasks.Set(widgets.Move(tasks.Get(), from, to)) },
			Row: func(s string) ui.Node {
				return ui.RowWithProps(ui.StackProps{Gap: 8, Align: ui.AlignCenter},
					ui.Icon(ui.IconProps{
						Icon:       icons.Grip,
						CSSClasses: []string{"muted"},
					}),
					ui.Text(s),
				)
			},
		}),
		widgets.Tree(widgets.TreeProps[string]{
			Roots:    []string{"src", "docs", "go.mod"},
			Children: func(k string) []string { return files[k] },
			Label:    name,
			Default:  []string{"src"},
			Mode:     widgets.SelectOne,
			Checks:   true,
			Icon: func(k string, open bool) *icons.Icon {
				switch {
				case files[k] == nil:
					return icons.File
				case open:
					return icons.FolderOpen
				}
				return icons.Folder
			},
		}),
	)
}

func DragAndDrop(ctx ui.Context) ui.Node {
	left, right := ui.UseState(ctx, "left", []string{"A card", "Another one", "A third one"}), ui.UseState(ctx, "right", []string{"A row", "Another row"})
	dropped := ui.UseState(ctx, "dropped", "")
	take := func(from ui.State[[]string]) func([]string) {
		return func(items []string) {
			from.Set(slices.DeleteFunc(slices.Clone(from.Get()), func(s string) bool { return slices.Contains(items, s) }))
		}
	}
	add := func(to ui.State[[]string]) func(*ui.DropEvent, int) {
		return func(e *ui.DropEvent, at int) { to.Set(slices.Insert(slices.Clone(to.Get()), at, e.Data.([]string)...)) }
	}
	key := func(s string) string { return s }
	return ui.RowWithProps(ui.StackProps{Gap: 16, Style: ui.Style{Height: ui.Px(260)}},
		ui.ColumnWithProps(ui.StackProps{Grow: 1}, widgets.Sortable(widgets.SortableProps[string, string]{
			Items: left.Get(),
			Key:   key,
			Item: func(s string) ui.Node {
				return widgets.Card(
					ui.Text(s),
				)
			},
			OnMove:  func(from, to int) { left.Set(widgets.Move(left.Get(), from, to)) },
			Drag:    true,
			OnTaken: take(left),
			OnDrop:  add(left),
			Empty:   widgets.Caption("Drop something here"),
			Style:   ui.Style{Grow: 1},
		})),
		widgets.List(widgets.ListProps[string, string]{
			Items:   right.Get(),
			Key:     key,
			Row:     func(s string) ui.Node { return ui.Text(s) },
			Mode:    widgets.SelectMany,
			OnMove:  func(from, to int) { right.Set(widgets.Move(right.Get(), from, to)) },
			Drag:    true,
			OnTaken: take(right),
			OnDrop:  add(right),
		}),
		ui.ColumnWithProps(ui.StackProps{Gap: 8, Grow: 1},
			widgets.FileDrop(widgets.FileDropProps{
				Multiple: true,
				OnFiles:  func(paths []string) { dropped.Set(strings.Join(paths, "\n")) },
				Style:    ui.Style{Grow: 1},
			}),
			widgets.Caption(dropped.Get()),
		),
	)
}

func Drawing(ctx ui.Context) ui.Node {
	phase := ui.UseState(ctx, "phase", 30.0)
	return ui.ColumnWithProps(ui.StackProps{Gap: 12},
		ui.Canvas(ui.BoxProps{
			CSSClasses: kit.Class("surface"),
			Style:      ui.Style{Height: ui.Px(180)},
		}, func(c *ui.Painter) {
			color := c.Token("primary")
			for i := range 5 {
				y := 20 + float64(i)*35
				c.Line(40, y, c.Width-20, y, 1, c.Token("border"))
				c.Text(32, y, fmt.Sprint(100-i*25), ui.TextOptions{
					Size:   11,
					Align:  ui.AlignEnd,
					Middle: true,
					Color:  c.Token("muted-foreground"),
				})
			}
			var points []ui.Point
			for x := 40.0; x <= c.Width-20; x += 4 {
				points = append(points, ui.Point{
					X: x,
					Y: 90 - 60*math.Sin((x+phase.Get()*6)/70)*math.Cos(x/190),
				})
			}
			c.Area(points, 160, color.WithAlpha(0.3), color.WithAlpha(0))
			c.Polyline(points, 2, color)
		}),
		widgets.Slider(widgets.SliderProps{Value: phase.Bind()}),
		line(ui.Icon(ui.IconProps{
			Icon: icons.Heart,
			Size: 24,
		}), ui.Icon(ui.IconProps{
			Icon: icons.Globe,
			Size: 24,
		}), ui.Icon(ui.IconProps{Icon: icons.Zap, Size: 24}),
			ui.Icon(ui.IconProps{
				Icon: icons.Settings,
				Size: 24,
			}), ui.BoxWithProps(ui.BoxProps{Style: ui.Style{Width: ui.Px(160)}},
				widgets.Sparkline([]float64{2, 4, 3, 6, 5, 8, 7, 9}, ui.Style{}),
			)),
	)
}

var months = []string{"Jan", "Feb", "Mar", "Apr", "May", "Jun", "Jul", "Aug", "Sep", "Oct", "Nov", "Dec"}

func LineCharts(ctx ui.Context) ui.Node {
	money := func(v float64) string { return fmt.Sprintf("$%.0fk", v) }
	return ui.GridWithProps(ui.GridProps{MinColumn: 320, Gap: 20},
		charts.Chart(charts.ChartProps{
			Title:  "Revenue",
			Labels: months,
			Y:      charts.Axis{Format: money},
			Style:  ui.Style{Height: ui.Px(260)},
			Series: []charts.Series{
				{
					Name: "2026",
					Y:    []float64{42, 48, 45, 58, 63, 61, 72, 78, 74, 86, 91, 98},
					Dots: true,
				},
				{
					Name: "2025",
					Y:    []float64{35, 38, 41, 40, 46, 52, 51, 55, 60, 58, 66, 71},
				},
			},
			References: []charts.Reference{{Value: 80, Label: "Goal"}},
		}),
		charts.Chart(charts.ChartProps{
			Title:   "Visitors",
			Labels:  months,
			Stacked: true,
			Style:   ui.Style{Height: ui.Px(260)},
			Series: []charts.Series{
				{
					Name: "Search",
					Kind: charts.Area,
					Y:    []float64{20, 24, 28, 27, 33, 38, 41, 40, 46, 52, 55, 61},
				},
				{
					Name: "Direct",
					Kind: charts.Area,
					Y:    []float64{14, 13, 16, 18, 17, 21, 20, 24, 23, 26, 29, 28},
				},
				{
					Name: "Social",
					Kind: charts.Area,
					Y:    []float64{6, 8, 7, 11, 14, 12, 17, 19, 22, 20, 25, 31},
				},
			},
		}),
	)
}

func BarCharts(ctx ui.Context) ui.Node {
	stacked := ui.UseState(ctx, "stacked", false)
	quarters := []string{"Q1", "Q2", "Q3", "Q4"}
	return ui.ColumnWithProps(ui.StackProps{Gap: 12},
		ui.Switch(ui.CheckProps{
			Label:    "Stacked",
			Checked:  stacked.Get(),
			OnChange: stacked.Set,
		}),
		ui.GridWithProps(ui.GridProps{MinColumn: 320, Gap: 20},
			charts.Chart(charts.ChartProps{
				Labels:  quarters,
				Stacked: stacked.Get(),
				Style:   ui.Style{Height: ui.Px(230)},
				Series: []charts.Series{
					{Name: "Europe", Kind: charts.Bars, Y: []float64{32, 41, 38, 52}},
					{Name: "Asia", Kind: charts.Bars, Y: []float64{24, 28, 35, 39}},
					{Name: "Average", Y: []float64{28, 34.5, 36.5, 45.5}, Dots: true},
				},
			}),
			charts.Chart(charts.ChartProps{
				Labels:     []string{"Go", "Rust", "TypeScript", "Python"},
				Horizontal: true,
				Stacked:    stacked.Get(),
				Style:      ui.Style{Height: ui.Px(230)},
				Series: []charts.Series{
					{Name: "Used", Kind: charts.Bars, Y: []float64{64, 31, 78, 70}},
					{Name: "Wanted", Kind: charts.Bars, Y: []float64{41, 58, 22, 18}},
				},
			}),
		),
	)
}

func BigCharts(ctx ui.Context) ui.Node {
	type big struct {
		x, y    []float64
		candles []charts.Candle
		a, b    []float64
	}
	// Made once: a chart notices other data by other slices.
	d := ui.UseMemo(ctx, "data", func() (d big) {
		v, start := 100.0, charts.Seconds(time.Date(2026, 1, 1, 0, 0, 0, 0, time.Local))
		for i := range 1_000_000 {
			v += math.Sin(float64(i)*1.7) * math.Cos(float64(i)/9000) * 0.4
			d.x, d.y = append(d.x, start+float64(i)*30), append(d.y, v+8*math.Sin(float64(i)/60000))
		}
		price := 50.0
		for i := range 60 {
			move := 3 * math.Sin(float64(i)*2.3)
			d.candles = append(d.candles, charts.Candle{
				Open:  price,
				Close: price + move,
				High:  max(price, price+move) + 1.2,
				Low:   min(price, price+move) - 1,
			})
			price += move + 0.2
		}
		for i := range 300 {
			d.a, d.b = append(d.a, 50+30*math.Sin(float64(i)*12.9)), append(d.b, 40+25*math.Sin(float64(i)*12.9)*math.Cos(float64(i)*3.1)+float64(i%13))
		}
		return d
	}, ui.Once())
	return ui.ColumnWithProps(ui.StackProps{Gap: 16},
		charts.Chart(charts.ChartProps{
			Title:  "One year, every 30 seconds",
			Zoom:   true,
			X:      charts.Axis{Time: true},
			Series: []charts.Series{{Name: "Sensor", X: d.x, Y: d.y, Width: 1.5}},
			Style:  ui.Style{Height: ui.Px(220)},
		}),
		ui.GridWithProps(ui.GridProps{MinColumn: 320, Gap: 20},
			charts.Chart(charts.ChartProps{
				Title: "Price",
				Zoom:  true,
				Series: []charts.Series{
					{Name: "ACME", Kind: charts.Candles, Candles: d.candles},
				},
				Style: ui.Style{Height: ui.Px(220)},
			}),
			charts.Chart(charts.ChartProps{
				Title: "Height and weight",
				Series: []charts.Series{
					{Name: "Sample", Kind: charts.Points, X: d.a, Y: d.b},
				},
				Style: ui.Style{Height: ui.Px(220)},
			}),
		),
	)
}

func OtherCharts(ctx ui.Context) ui.Node {
	days := []string{"Mon", "Tue", "Wed", "Thu", "Fri", "Sat", "Sun"}
	var hours []string
	for h := range 24 {
		hours = append(hours, fmt.Sprint(h))
	}
	values := make([][]float64, len(days))
	for i := range values {
		for h := range hours {
			values[i] = append(values[i], math.Round(max(0, 50*math.Sin(float64(h-6)/5.5))*(1.2-float64(i)/9)))
		}
	}
	return ui.ColumnWithProps(ui.StackProps{Gap: 16},
		line(charts.Pie(charts.PieProps{
			Hole:   0.62,
			Center: "$84k",
			Slices: []charts.Slice{
				{Label: "Rent", Value: 32},
				{Label: "Food", Value: 21},
				{Label: "Travel", Value: 17},
				{Label: "Other", Value: 14},
			},
		}),
			charts.Gauge(charts.GaugeProps{
				Value:   78,
				Warning: 70,
				Danger:  90,
				Label:   "Memory",
				Format:  func(v float64) string { return fmt.Sprintf("%.0f %%", v) },
			})),
		charts.Heatmap(charts.HeatmapProps{
			Rows:    days,
			Columns: hours,
			Values:  values,
			Style:   ui.Style{Height: ui.Px(200)},
		}),
	)
}

type sale struct {
	ID                    int
	Region, Product       string
	Units, Price, Returns float64
}

func GroupedGrid(ctx ui.Context) ui.Node {
	rows := ui.UseMemo(ctx, "rows", func() (out []sale) {
		regions, products := []string{"Europe", "Asia", "America"}, []string{"Desk", "Chair", "Lamp", "Shelf"}
		for i := range 60 {
			out = append(out, sale{i, regions[i*7%3], products[i*5%4], float64(3 + i*13%40), float64(40 + i*17%160), float64(i * 3 % 5)})
		}
		return out
	}, ui.Once())
	number := func(title, group string, value func(sale) float64) widgets.Column[sale] {
		return widgets.Column[sale]{
			Title:   title,
			Group:   group,
			Width:   120,
			Align:   ui.AlignEnd,
			Compare: widgets.By(value),
			Value:   func(s sale) string { return fmt.Sprintf("%.0f", value(s)) },
			Summary: func(rows []sale) string {
				sum := 0.0
				for _, r := range rows {
					sum += value(r)
				}
				return fmt.Sprintf("%.0f", sum)
			},
		}
	}
	return ui.ColumnWithProps(ui.StackProps{
		Style: ui.Style{Height: ui.Px(360)},
	}, widgets.DataGrid(widgets.DataGridProps[sale, int]{
		Rows:    rows,
		Key:     func(s sale) int { return s.ID },
		GroupBy: "Region",
		Mode:    widgets.SelectCells,
		Columns: []widgets.Column[sale]{
			{
				Title: "Region",
				Group: "Sale",
				Width: 130,
				Value: func(s sale) string { return s.Region },
			},
			{
				Title: "Product",
				Group: "Sale",
				Width: 130,
				Value: func(s sale) string { return s.Product },
			},
			number("Units", "Numbers", func(s sale) float64 { return s.Units }),
			number("Revenue", "Numbers", func(s sale) float64 { return s.Units * s.Price }),
			number("Returns", "Numbers", func(s sale) float64 { return s.Returns }),
		},
	}))
}

func Files(ctx ui.Context) ui.Node {
	home, _ := os.UserHomeDir()
	folder, selected := ui.UseState(ctx, "folder", home), ui.UseState(ctx, "selected", files.Entry{})
	toasts := widgets.UseToasts(ctx)
	return ui.ColumnWithProps(ui.StackProps{Style: ui.Style{Height: ui.Px(480)}},
		widgets.SplitViewWithProps(widgets.SplitViewProps{Default: 190},
			files.FolderTree(files.FolderTreeProps{Value: folder.Bind()}),
			widgets.SplitViewWithProps(widgets.SplitViewProps{
				Default: 220,
				FromEnd: true,
			},
				files.Explorer(files.ExplorerProps{
					Folder: folder.Bind(),
					OnSelect: func(e []files.Entry) {
						if len(e) == 1 {
							selected.Set(e[0])
						}
					},
					OnOpen: func(e files.Entry) { toasts.Show(widgets.Toast{Text: "Open " + e.Name}) },
					Style:  ui.Style{Padding: ui.InsetsXY(10, 0)},
				}),
				files.Preview(selected.Get()),
			),
		),
	)
}
