// Budget is a complete small application for expenses: an overview with charts, a searchable
// list, budgets per category, and a form that checks its input. Changes can be undone and are
// saved, and the user chooses the theme.
//
//	go run ./examples/budget
//	go run ./examples/budget -theme macOS -mode dark
package main

import (
	"log"
	"strings"
	"time"

	"github.com/mcisback/go-react-gui/examples/internal/kit"
	"github.com/mcisback/go-react-gui/ui"
)

//go:generate go run ../../greg styles build .

var class, label = kit.Class, kit.Label

var pages = []string{"Overview", "Expenses", "Budgets", "Appearance"}

// PageProps are what all pages work with.
type PageProps struct {
	Doc   kit.Document[Book]
	Month time.Time
}

func App(ctx ui.Context) ui.Node {
	doc := kit.UseDocument(ctx, "budget", example)
	page := ui.UseState(ctx, "page", pages[0])
	month := ui.UseState(ctx, "month", monthOf(time.Now()))
	adding := ui.UseState(ctx, "adding", false)

	props := PageProps{doc, month.Get()}
	var content ui.Node
	switch page.Get() {
	case "Overview":
		content = ui.ComponentWithProps(Overview, props)
	case "Expenses":
		content = ui.ComponentWithProps(Expenses, props)
	case "Budgets":
		content = ui.ComponentWithProps(Budgets, props)
	default:
		content = ui.Component(kit.Appearance)
	}

	var header, form ui.Node
	if page.Get() != "Appearance" {
		step := func(text string, n int) ui.Node {
			next := month.Get().AddDate(0, n, 0)
			return ui.ButtonWithProps(ui.ButtonProps{
				Variant:    ui.Outlined,
				CSSClasses: class("step"),
				Text:       text,
				Disabled:   next.After(time.Now()),
				OnClick:    func() { month.Set(next) },
			})
		}
		header = ui.RowWithProps(ui.StackProps{CSSClasses: class("header")},
			ui.BoxWithProps(ui.BoxProps{CSSClasses: class("wide-only")},
				label("title", page.Get()),
			),
			ui.Spacer(),
			step("‹", -1),
			label("month", month.Get().Format("January 2006")),
			step("›", 1),
			ui.ButtonWithProps(ui.ButtonProps{
				Text:     "Add expense",
				Disabled: adding.Get(),
				OnClick:  func() { adding.Set(true) },
			}),
		)
		if adding.Get() {
			form = ui.ComponentWithProps(ExpenseForm, ExpenseFormProps{doc, func() { adding.Set(false) }, func(e Expense) {
				doc.Change(func(b Book) Book { return b.add(e) })
				doc.Say(e.Text+" added.", doc.Undo)
				month.Set(monthOf(e.Date))
				adding.Set(false)
			}})
		}
	}

	var tabs []ui.Node
	for _, name := range pages {
		p := ui.ButtonProps{
			Variant: ui.Ghost,
			Text:    name,
			OnClick: func() { page.Set(name) },
		}
		if name == page.Get() {
			p.State = ui.StateSelected
		}
		tabs = append(tabs, ui.ButtonWithProps(p))
	}
	return ui.BoxWithProps(ui.BoxProps{
		CSSClasses: class("layout budget"),
		OnShortcut: func(e *ui.KeyEvent) {
			switch {
			case !e.Mods.Primary():
				return
			case e.Key == ui.KeyN:
				if page.Get() == "Appearance" {
					page.Set("Expenses")
				}
				adding.Set(true)
			case e.Key == ui.KeyZ:
				doc.Undo()
			case e.Key >= ui.KeyDigit1 && int(e.Key-ui.KeyDigit1) < len(pages):
				page.Set(pages[e.Key-ui.KeyDigit1])
			default:
				return
			}
			e.StopPropagation()
		},
	},
		ui.ColumnWithProps(ui.StackProps{
			CSSClasses: class("sidebar"),
		}, append([]ui.Node{label("brand", "Budget")}, tabs...)...),
		ui.ColumnWithProps(ui.StackProps{CSSClasses: class("main")},
			ui.RowWithProps(ui.StackProps{CSSClasses: class("toolbar narrow-only")}, tabs...),
			header,
			form,
			ui.Keyed(page.Get(), content),
			doc.Notice(),
		),
	)
}

func card(title string, children ...ui.Node) ui.Node {
	return ui.ColumnWithProps(ui.StackProps{CSSClasses: class("card")}, append([]ui.Node{label("heading", title)}, children...)...)
}

// Overview shows the month at a glance.
func Overview(ctx ui.Context, p PageProps) ui.Node {
	b := p.Doc.Get()
	expenses := b.selectExpenses(p.Month, "", "")
	spent, budget := sum(expenses), b.budget()

	days := p.Month.AddDate(0, 1, -1).Day()
	if p.Month.Equal(monthOf(time.Now())) {
		days = time.Now().Day()
	}
	left, leftClass := budget-spent, "number"
	if left < 0 {
		leftClass = "number over"
	}
	figure := func(title, classes, value, note string) ui.Node {
		return ui.ColumnWithProps(ui.StackProps{CSSClasses: class("card figure")},
			label("muted", title),
			label(classes, value),
			label("muted small", note),
		)
	}

	var latest []ui.Node
	for _, e := range expenses[:min(5, len(expenses))] {
		latest = append(latest, ui.Keyed(e.ID, ui.RowWithProps(ui.StackProps{CSSClasses: class("line")},
			label("day muted", e.Date.Format("2 Jan")),
			label("text", e.Text),
			label("", money(e.Amount)),
		)))
	}
	if len(latest) == 0 {
		latest = append(latest, label("muted", "Nothing was spent in this month."))
	}
	return ui.ScrollViewWithProps(ui.ScrollProps{CSSClasses: class("page"), Gap: 16},
		ui.RowWithProps(ui.StackProps{CSSClasses: class("columns figures")},
			figure("Spent", "number", money(spent), kit.Count(len(expenses), "expense")),
			figure("Left", leftClass, money(left), "of "+money(budget)),
			figure("Per day", "number", money(spent/days), "on average"),
		),
		ui.RowWithProps(ui.StackProps{CSSClasses: class("columns")},
			card("By category", categoryBars(b, p.Month)...),
			card("Last six months", ui.ComponentWithProps(MonthChart, p)),
		),
		card("Latest", latest...),
	)
}

// categoryBars shows how much of each budget is used.
func categoryBars(b Book, month time.Time) (out []ui.Node) {
	for _, c := range b.Categories {
		spent := sum(b.selectExpenses(month, c.Name, ""))
		part := 100.0
		if c.Budget > 0 {
			part = float64(spent) / float64(c.Budget) * 100
		}
		bar := "bar"
		switch {
		case spent > c.Budget:
			bar = "bar over"
		case part > 85:
			bar = "bar near"
		}
		out = append(out, ui.Keyed(c.Name, ui.ColumnWithProps(ui.StackProps{Gap: 4},
			ui.RowWithProps(ui.StackProps{CSSClasses: class("line")},
				label("text", c.Name),
				label("muted small", money(spent)+" of "+money(c.Budget)),
			),
			ui.BoxWithProps(ui.BoxProps{CSSClasses: class("track")},
				ui.BoxWithProps(ui.BoxProps{
					CSSClasses: class(bar),
					Style:      ui.Style{Width: ui.Percent(min(100, part))},
				}),
			),
		)))
	}
	return out
}

// MonthChart compares the last six months. Hovering a column shows its exact sum.
func MonthChart(ctx ui.Context, p PageProps) ui.Node {
	hovered := ui.UseState(ctx, "hovered", -1)
	const height = 130
	var sums [6]int
	most := 1
	for i := range sums {
		sums[i] = sum(p.Doc.Get().selectExpenses(p.Month.AddDate(0, i-5, 0), "", ""))
		most = max(most, sums[i])
	}
	var columns []ui.Node
	for i, s := range sums {
		bar := "column"
		if i == 5 {
			bar = "column current"
		}
		var tip ui.Node
		if hovered.Get() == i {
			tip = ui.Popup(ui.PopupProps{
				CSSClasses: class("tooltip"),
				Placement:  ui.PlaceAbove,
				Gap:        4,
				Passive:    true,
			},
				ui.Text(money(s)),
			)
		}
		columns = append(columns, ui.BoxWithProps(ui.BoxProps{
			CSSClasses:     class("month-column"),
			OnPointerEnter: func(*ui.PointerEvent) { hovered.Set(i) },
			OnPointerLeave: func(*ui.PointerEvent) {
				hovered.Update(func(n int) int {
					if n == i {
						return -1
					}
					return n
				})
			},
		},
			ui.BoxWithProps(ui.BoxProps{
				CSSClasses: class(bar),
				Style:      ui.Style{Height: ui.Px(max(2, float64(s)/float64(most)*height))},
			},
				tip,
			),
			label("muted small", p.Month.AddDate(0, i-5, 0).Format("Jan")),
		))
	}
	return ui.RowWithProps(ui.StackProps{CSSClasses: class("chart")}, columns...)
}

// Expenses lists the expenses of a month.
func Expenses(ctx ui.Context, p PageProps) ui.Node {
	search := ui.UseState(ctx, "search", "")
	category := ui.UseState(ctx, "category", "")
	b := p.Doc.Get()
	list := b.selectExpenses(p.Month, category.Get(), search.Get())

	options := []kit.Option{{Value: "", Label: "All categories"}}
	for _, c := range b.Categories {
		options = append(options, kit.Option{Value: c.Name, Label: c.Name})
	}
	var rows []ui.Node
	for _, e := range list {
		rows = append(rows, ui.Keyed(e.ID, ui.RowWithProps(ui.StackProps{CSSClasses: class("line expense")},
			label("day muted", e.Date.Format("2 Jan")),
			label("text", e.Text),
			ui.RowWithProps(ui.StackProps{CSSClasses: class("badge wide-only")},
				ui.Text(e.Category),
			),
			label("amount", money(e.Amount)),
			ui.ButtonWithProps(ui.ButtonProps{
				Variant: ui.Ghost,
				Text:    "Delete",
				OnClick: func() {
					p.Doc.Change(func(b Book) Book { return b.remove(e.ID) })
					p.Doc.Say(e.Text+" deleted.", p.Doc.Undo)
				},
			}),
		)))
	}
	if len(rows) == 0 {
		title, hint := "No expenses", "Add one with the button above."
		if search.Get() != "" || category.Get() != "" {
			title, hint = "Nothing found", "Try another word or category."
		}
		rows = append(rows, ui.ColumnWithProps(ui.StackProps{CSSClasses: class("empty")},
			label("heading", title),
			label("muted", hint),
		))
	}
	return ui.Fragment(
		ui.RowWithProps(ui.StackProps{CSSClasses: class("filters")},
			ui.TextField(ui.TextFieldProps{
				Value:       search.Get(),
				Placeholder: "Search",
				OnChange:    search.Set,
				CSSClasses:  class("find"),
			}),
			kit.Select(kit.SelectProps{
				Options: options,
				Value:   category.Get(),
				OnPick:  category.Set,
			}),
			ui.Spacer(),
			label("muted", kit.Count(len(list), "expense")),
			label("total", money(sum(list))),
		),
		ui.Keyed(p.Month, ui.ScrollViewWithProps(ui.ScrollProps{CSSClasses: class("page")},
			ui.ColumnWithProps(ui.StackProps{CSSClasses: class("card list")}, rows...),
		)),
	)
}

// Budgets edits the budget of each category.
func Budgets(ctx ui.Context, p PageProps) ui.Node {
	rows := []ui.Node{label("muted", "How much may each category cost per month?")}
	for _, c := range p.Doc.Get().Categories {
		rows = append(rows, ui.Keyed(c.Name, ui.ComponentWithProps(BudgetRow, BudgetRowProps{p.Doc, c})))
	}
	return ui.ScrollViewWithProps(ui.ScrollProps{CSSClasses: class("page"), Gap: 16},
		ui.ColumnWithProps(ui.StackProps{CSSClasses: class("card")}, append(rows, ui.Divider(),
			ui.RowWithProps(ui.StackProps{CSSClasses: class("line")},
				label("text heading", "Together"),
				label("heading", money(p.Doc.Get().budget())),
			))...),
	)
}

type BudgetRowProps struct {
	Doc      kit.Document[Book]
	Category Category
}

func BudgetRow(ctx ui.Context, p BudgetRowProps) ui.Node {
	saved := strings.TrimPrefix(money(p.Category.Budget), "$")
	text := ui.UseState(ctx, "text", saved)
	// Undo changes the budget from outside.
	ui.UseEffect(ctx, "changed", func() func() { text.Set(saved); return nil }, ui.On(saved))
	amount, err := parseMoney(text.Get())
	save := func() {
		if err == nil && amount != p.Category.Budget {
			p.Doc.Change(func(b Book) Book { return b.setBudget(p.Category.Name, amount) })
			p.Doc.Say("Budget for "+p.Category.Name+" saved.", p.Doc.Undo)
		}
	}
	var problem ui.Node
	if err != nil {
		problem = label("problem small", err.Error())
	}
	return ui.RowWithProps(ui.StackProps{CSSClasses: class("line")},
		label("text", p.Category.Name),
		problem,
		ui.TextField(ui.TextFieldProps{
			Value:      text.Get(),
			OnChange:   text.Set,
			OnSubmit:   save,
			OnBlur:     save,
			Invalid:    err != nil,
			MaxLength:  12,
			CSSClasses: class("money"),
		}),
	)
}

type ExpenseFormProps struct {
	Doc    kit.Document[Book]
	Cancel func()
	Save   func(Expense)
}

// ExpenseForm shows problems only after the first attempt to save, and from then on
// immediately.
func ExpenseForm(ctx ui.Context, p ExpenseFormProps) ui.Node {
	categories := p.Doc.Get().Categories
	amount := ui.UseState(ctx, "amount", "")
	text := ui.UseState(ctx, "text", "")
	category := ui.UseState(ctx, "category", categories[0].Name)
	date := ui.UseState(ctx, "date", "Today")
	tried := ui.UseState(ctx, "tried", false)
	amountField, textField := ui.UseFocus(ctx, "amount field"), ui.UseFocus(ctx, "text field")

	cents, amountErr := parseMoney(amount.Get())
	what := strings.TrimSpace(text.Get())
	save := func() {
		tried.Set(true)
		switch {
		case amountErr != nil:
			amountField.Focus()
		case what == "":
			textField.Focus()
		default:
			y, m, d := time.Now().Date()
			back := map[string]int{
				"Today":      0,
				"Yesterday":  1,
				"A week ago": 7,
			}[date.Get()]
			p.Save(Expense{
				Amount:   cents,
				Text:     what,
				Category: category.Get(),
				Date:     time.Date(y, m, d-back, 0, 0, 0, 0, time.Local),
			})
		}
	}
	var names []string
	for _, c := range categories {
		names = append(names, c.Name)
	}
	field := func(classes, title, problem string, control ui.Node) ui.Node {
		var note ui.Node
		if tried.Get() && problem != "" {
			note = label("problem small", problem)
		}
		return ui.ColumnWithProps(ui.StackProps{CSSClasses: class("field " + classes)},
			label("small", title),
			control,
			note,
		)
	}
	amountProblem, textProblem := "", ""
	if amountErr != nil {
		amountProblem = amountErr.Error()
	}
	if what == "" {
		textProblem = "What was it for?"
	}

	amountInput := field("grow", "Amount", amountProblem, ui.TextField(ui.TextFieldProps{
		Value:       amount.Get(),
		Placeholder: "0.00",
		OnChange:    amount.Set,
		OnSubmit:    save,
		AutoFocus:   true,
		MaxLength:   12,
		Invalid:     tried.Get() && amountProblem != "",
		Handle:      amountField,
	}))
	textInput := field("grow", "Description", textProblem, ui.TextField(ui.TextFieldProps{
		Value:       text.Get(),
		Placeholder: "Groceries",
		OnChange:    text.Set,
		OnSubmit:    save,
		MaxLength:   60,
		Invalid:     tried.Get() && textProblem != "",
		Handle:      textField,
	}))
	cancelButton := ui.ButtonWithProps(ui.ButtonProps{
		Variant: ui.Ghost,
		Text:    "Cancel",
		OnClick: p.Cancel,
	})
	saveButton := ui.Button("Save", save)

	return ui.BoxWithProps(ui.BoxProps{
		CSSClasses: class("card form"),
		OnKeyDown: func(e *ui.KeyEvent) {
			if e.Key == ui.KeyEscape {
				p.Cancel()
				e.StopPropagation()
			}
		},
	},
		ui.RowWithProps(ui.StackProps{CSSClasses: class("fields")},
			amountInput,
			textInput,
			field("", "Category", "", kit.Select(kit.SelectProps{
				Options: kit.OptionsOf(names...),
				Value:   category.Get(),
				OnPick:  category.Set,
			})),
			field("", "Date", "", kit.Select(kit.SelectProps{
				Options: kit.OptionsOf("Today", "Yesterday", "A week ago"),
				Value:   date.Get(),
				OnPick:  date.Set,
			})),
		),
		ui.RowWithProps(ui.StackProps{CSSClasses: class("wrap")},
			label("muted small wide-only", "Enter saves, Escape cancels."),
			ui.Spacer(),
			cancelButton,
			saveButton,
		),
	)
}

var options = kit.Options{
	Name:   "budget",
	Title:  "Budget",
	Width:  960,
	Height: 700,
	Styles: BudgetStyles,
}

func main() {
	if err := kit.Main(options, App); err != nil {
		log.Fatal(err)
	}
}
