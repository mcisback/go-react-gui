// Themesheet shows the typical parts of an application in one of the built-in themes. The pictures in docs/themes.md are
// made with it, and it is a quick way to judge a theme while working on it:
//
//	go run ./internal/themesheet -theme "Material 3" -mode dark
package main

import (
	"flag"
	"log"
	"strings"

	"github.com/mcisback/go-react-gui/backend/ebitengine"
	"github.com/mcisback/go-react-gui/icons"
	"github.com/mcisback/go-react-gui/themes"
	"github.com/mcisback/go-react-gui/ui"
	"github.com/mcisback/go-react-gui/widgets"
)

type invoice struct {
	Customer, State string
	Amount          string
}

var invoices = []invoice{{"Ada Lovelace", "Paid", "€ 1,200"}, {"Grace Hopper", "Open", "€ 860"}, {"Alan Turing", "Late", "€ 2,340"}}

func sheet(ctx ui.Context) ui.Node {
	selection := ui.UseState(ctx, "selection", widgets.NewSelection("Grace Hopper"))

	sidebar := widgets.NavList(widgets.NavListProps{
		Default: "invoices",
		Items: []widgets.NavItem{
			{ID: "home", Label: "Overview", Icon: icons.Home},
			{ID: "invoices", Label: "Invoices", Icon: icons.File},
			{ID: "customers", Label: "Customers", Icon: icons.User},
			{ID: "settings", Label: "Settings", Icon: icons.Settings},
		},
	})

	buttons := ui.WrapWithProps(ui.StackProps{Gap: 8},
		ui.Button("Save", func() {}),
		ui.ButtonWithProps(ui.ButtonProps{Text: "Secondary", Variant: ui.Secondary}),
		ui.ButtonWithProps(ui.ButtonProps{Text: "Outlined", Variant: ui.Outlined}),
		ui.ButtonWithProps(ui.ButtonProps{Text: "Ghost", Variant: ui.Ghost}),
		ui.ButtonWithProps(ui.ButtonProps{Text: "Delete", Variant: ui.Danger}),
	)
	form := widgets.CardWithProps(widgets.CardProps{Title: "New invoice", Style: ui.Style{Grow: 1, Basis: ui.Px(0)}},
		widgets.Input(widgets.InputProps{Label: "Customer", Default: "Ada Lovelace"}),
		widgets.Field(widgets.FieldProps{Label: "Payment"},
			widgets.Select(widgets.SelectProps[string]{Options: widgets.Options("Bank transfer", "Card"), Default: "Bank transfer"}),
		),
		widgets.Slider(widgets.SliderProps{Default: 40}),
		ui.RowWithProps(ui.StackProps{Gap: 16, Align: ui.AlignCenter},
			ui.Checkbox(ui.CheckProps{Label: "Reminder", Checked: true}),
			ui.Radio(ui.RadioProps{Label: "Net", Checked: true}),
		),
		ui.RowWithProps(ui.StackProps{Gap: 16, Align: ui.AlignCenter},
			ui.Switch(ui.CheckProps{Label: "Send", Checked: true}),
			ui.Switch(ui.CheckProps{Label: "Repeat"}),
		),
	)
	choice := widgets.Segmented(widgets.GroupProps[string]{Options: widgets.Options("Day", "Week", "Month"), Default: "Week"})
	state := widgets.CardWithProps(widgets.CardProps{Title: "This month", Style: ui.Style{Grow: 1, Basis: ui.Px(0)}},
		choice,
		widgets.ProgressBar(widgets.ProgressBarProps{Value: 0.62}),
		ui.WrapWithProps(ui.StackProps{Gap: 6, Align: ui.AlignCenter},
			widgets.Badge("New", ""), widgets.Badge("Paid", widgets.Success), widgets.Badge("Open", widgets.Warning), widgets.Badge("Late", widgets.Danger),
			widgets.Chip(widgets.ChipProps{Text: "Chip", Selected: true, OnClick: func() {}}),
		),
		widgets.Alert(widgets.AlertProps{Tone: widgets.Info, Text: "Two invoices are open."}),
		widgets.Pagination(widgets.PaginationProps{Pages: 4}),
	)
	table := widgets.DataGrid(widgets.DataGridProps[invoice, string]{
		Rows: invoices,
		Key:  func(i invoice) string { return i.Customer },
		Columns: []widgets.Column[invoice]{
			{Title: "Customer", Width: 240, Value: func(i invoice) string { return i.Customer }},
			{Title: "State", Width: 160, Value: func(i invoice) string { return i.State }},
			{Title: "Amount", Width: 160, Value: func(i invoice) string { return i.Amount }},
		},
		Mode:      widgets.SelectOne,
		Selection: selection.Bind(),
		Style:     ui.Style{Height: ui.Px(140)},
	})
	content := widgets.Tabs(widgets.TabsProps{
		Default: "a",
		Items: []widgets.TabItem{
			{ID: "a", Label: "Invoices", Content: ui.ColumnWithProps(ui.StackProps{Gap: 14},
				buttons,
				ui.RowWithProps(ui.StackProps{Gap: 14, Align: ui.AlignStretch}, form, state),
				table,
			)},
			{ID: "b", Label: "Drafts"},
			{ID: "c", Label: "Archive"},
		},
	})

	return ui.RowWithProps(ui.StackProps{Grow: 1, Align: ui.AlignStretch},
		ui.ColumnWithProps(ui.StackProps{CSSClasses: []string{"sidebar"}, Style: ui.Style{Width: ui.Px(186)}}, sidebar),
		ui.ColumnWithProps(ui.StackProps{Grow: 1, Padding: 18}, content),
	)
}

// more shows what lies above the rest, and larger components.
func more(ctx ui.Context) ui.Node {
	return widgets.Toaster(ui.Component(func(ctx ui.Context) ui.Node {
		toasts := widgets.UseToasts(ctx)
		ui.UseEffect(ctx, "toast", func() func() {
			toasts.Show(widgets.Toast{Tone: widgets.Success, Title: "Invoice sent", Action: "Undo", Duration: -1})
			return nil
		}, ui.Once())

		files := []string{"Contract.pdf", "Offer.pdf", "Photos"}
		selection := ui.UseState(ctx, "selection", widgets.NewSelection("Offer.pdf"))
		list := widgets.List(widgets.ListProps[string, string]{
			Items:     files,
			Key:       func(s string) string { return s },
			Row:       func(s string) ui.Node { return ui.Text(s) },
			Mode:      widgets.SelectOne,
			Selection: selection.Bind(),
			Style:     ui.Style{Height: ui.Px(120)},
		})
		menu := widgets.Menu(widgets.MenuProps{OnClose: func() {}, Items: widgets.Items(
			widgets.Command{Label: "Open", Icon: icons.Folder}, widgets.Command{Label: "Save", Icon: icons.Save}, widgets.Command{Label: "Print", Disabled: true},
		)})
		accordion := widgets.Accordion(widgets.AccordionProps{Default: []string{"a"}, Items: []widgets.AccordionItem{
			{ID: "a", Title: "Address", Content: ui.Text("12 St James's Square, London")}, {ID: "b", Title: "Bank"},
		}})
		dialog := widgets.Dialog(widgets.DialogProps{
			Title:   "Delete the invoice?",
			Text:    "It cannot be restored after that.",
			OnClose: func() {},
			Footer:  []ui.Node{ui.ButtonWithProps(ui.ButtonProps{Text: "Cancel", Variant: ui.Ghost}), ui.ButtonWithProps(ui.ButtonProps{Text: "Delete", Variant: ui.Danger})},
		})
		return ui.RowWithProps(ui.StackProps{Grow: 1, Gap: 18, Padding: 18},
			ui.ColumnWithProps(ui.StackProps{Gap: 14, Style: ui.Style{Width: ui.Px(270)}}, widgets.Calendar(widgets.CalendarProps{}), list, menu),
			ui.ColumnWithProps(ui.StackProps{Gap: 14, Grow: 1}, accordion,
				widgets.Input(widgets.InputProps{Label: "Email", Default: "ada", Error: "Enter an email address"}),
				widgets.Alert(widgets.AlertProps{Tone: widgets.Danger, Title: "Not saved", Text: "There is no connection."}),
				widgets.TagInput(widgets.TagInputProps{Default: []string{"urgent", "2026"}}), dialog),
		)
	}))
}

func main() {
	name := flag.String("theme", "Default", "the name of the theme, as in themes.All")
	mode := flag.String("mode", "light", "light or dark")
	page := flag.String("page", "sheet", "sheet or more")
	system := flag.Bool("system", false, "with the fonts of the system")
	contrast := flag.Bool("contrast", false, "with high contrast")
	flag.Parse()
	app := sheet
	if *page == "more" {
		app = more
	}
	for _, t := range themes.All() {
		if !strings.EqualFold(t.Name, *name) {
			continue
		}
		theme := t.New().SetMode(ui.ThemeLight).SetHighContrast(*contrast)
		if *mode == "dark" {
			theme.SetMode(ui.ThemeDark)
		}
		o := ui.WindowOptions{Title: t.Name, Width: 860, Height: 680, Theme: theme, Backend: ebitengine.New()}
		if *system {
			o.Fonts = ui.SystemFonts()
		}
		if err := ui.Run(o, app); err != nil {
			log.Fatal(err)
		}
		return
	}
	log.Fatalf("there is no theme %q", *name)
}
