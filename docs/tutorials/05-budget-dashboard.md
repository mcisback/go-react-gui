# 5. A budget with charts

An application with several pages: an overview with numbers and charts, a page to enter expenses, and settings.

<img src="../images/tutorials/budget-overview.png" width="800" alt="A sidebar, three numbers and two charts">

- [Step 1: a project with a sidebar](#step-1-a-project-with-a-sidebar)
- [Step 2: data for all pages](#step-2-data-for-all-pages)
- [Step 3: numbers](#step-3-numbers)
- [Step 4: charts](#step-4-charts)
- [Step 5: a page to enter expenses](#step-5-a-page-to-enter-expenses)
- [Step 6: a test](#step-6-a-test)

## Step 1: a project with a sidebar

greg has a template for that:

<!-- run -->
```sh
greg new Budget -template sidebar
cd Budget
```

```sh
greg dev
```

Look at `app.go`. The list `navigation` contains the pages, each with a label, an icon, and a component. The current page is a state, and `App` shows the component that belongs to it. There is no more to
"navigation" than that. The pages are in the folder `pages`. *Settings* works already: it switches between light and dark.

## Step 2: data for all pages

Both pages need the expenses: one shows them, the other changes them. A state belongs to one component, so where should it be? **In a component above both of them.** To avoid passing it through everything in between, there is **context**: a
value that is available to everything below.

greg can generate such a *store*:

<!-- run -->
```sh
greg make:store Ledger
```

Open `stores/ledger.go`. `ProvideLedger` keeps the data and makes it available, and `UseLedger` gets it. Only the type has to be changed. Replace the file:

<!-- file: stores/ledger.go -->
```go
// Package stores contains the data that several pages share.
package stores

import (
	"slices"
	"time"

	"github.com/mcisback/go-react-gui/ui"
)

// Categories are the kinds of expenses.
var Categories = []string{"Rent", "Food", "Travel", "Fun"}

// Expense is an entry of the ledger.
type Expense struct {
	Day      time.Time
	Category string
	Text     string
	Amount   float64
}

// Ledger contains all expenses. Treat it as unchangeable: Update it with a changed copy.
type Ledger struct {
	Expenses []Expense
	Limit    float64 // per month
}

// With returns the ledger with another expense.
func (l Ledger) With(e Expense) Ledger {
	l.Expenses = append(slices.Clone(l.Expenses), e)
	return l
}

// Total adds up the expenses of a month, for one category or, with "", for all.
func (l Ledger) Total(year int, month time.Month, category string) float64 {
	sum := 0.0
	for _, e := range l.Expenses {
		if e.Day.Year() == year && e.Day.Month() == month && (category == "" || e.Category == category) {
			sum += e.Amount
		}
	}
	return sum
}

// examples returns some expenses, so that there is something to see.
func examples() Ledger {
	l := Ledger{Limit: 1500}
	for month := time.January; month <= time.June; month++ {
		m := float64(month)
		day := func(d int) time.Time { return time.Date(2027, month, d, 0, 0, 0, 0, time.Local) }
		l.Expenses = append(l.Expenses,
			Expense{day(1), "Rent", "Flat", 820},
			Expense{day(9), "Food", "Supermarket", 240 + 15*m},
			Expense{day(15), "Travel", "Train", 60 + 35*float64(month%3)},
			Expense{day(21), "Fun", "Cinema and books", 90 + 12*m})
	}
	return l
}

// LedgerStore gives access to the Ledger. It can be used from any goroutine.
type LedgerStore struct {
	value  Ledger
	update func(func(Ledger) Ledger)
}

// Get returns the value at the time of UseLedger.
func (s LedgerStore) Get() Ledger { return s.value }

// Update changes the value. Every component that uses it is evaluated again.
func (s LedgerStore) Update(change func(Ledger) Ledger) { s.update(change) }

var ledgerContext = ui.NewContext("ledger", LedgerStore{update: func(func(Ledger) Ledger) {
	panic("UseLedger was called outside of ProvideLedger")
}})

// ProvideLedger is a hook that keeps the Ledger and gives everything in children access to it.
func ProvideLedger(ctx ui.Context, children ...ui.Node) ui.Node {
	state := ui.UseState(ctx, "ledger", examples())
	return ledgerContext.Provide(LedgerStore{state.Get(), state.Update}, children...)
}

// UseLedger returns the Ledger of the nearest ProvideLedger.
func UseLedger(ctx ui.Context) LedgerStore { return ui.UseContext(ctx, ledgerContext) }
```

In `app.go`, `ProvideLedger` goes around everything. The page *Expenses* follows in step 5, but let greg create it now, so that everything compiles:

<!-- run -->
```sh
greg make:page Expenses
```

<!-- file: app.go -->
```go
package main

import (
	"github.com/mcisback/go-react-gui/icons"
	"github.com/mcisback/go-react-gui/ui"
	"github.com/mcisback/go-react-gui/widgets"

	"budget/pages"
	"budget/stores"
)

// navigation lists the pages.
var navigation = []struct {
	Label string
	Icon  *icons.Icon
	Show  func(ui.Context) ui.Node
}{
	{"Overview", icons.Home, pages.Home},
	{"Expenses", icons.List, pages.Expenses},
	{"Settings", icons.Settings, pages.Settings},
}

// App shows the sidebar and the current page.
func App(ctx ui.Context) ui.Node {
	current := ui.UseState(ctx, "page", navigation[0].Label)

	var items []widgets.NavItem
	var page ui.Node
	for _, n := range navigation {
		items = append(items, widgets.NavItem{Label: n.Label, Icon: n.Icon})
		if n.Label == current.Get() {
			page = ui.Keyed(n.Label, ui.Component(n.Show))
		}
	}

	brand := ui.TextWithProps(ui.TextProps{CSSClasses: []string{"brand"}}, "Budget")
	pages := widgets.NavList(widgets.NavListProps{
		Items: items,
		Value: current.Bind(),
	})
	sidebar := ui.ColumnWithProps(ui.StackProps{CSSClasses: []string{"navigation"}},
		brand,
		pages,
	)
	content := ui.ScrollViewWithProps(ui.ScrollProps{CSSClasses: []string{"content"}},
		page,
	)

	return stores.ProvideLedger(ctx, widgets.Toaster(
		ui.RowWithProps(ui.StackProps{CSSClasses: []string{"layout"}, Grow: 1},
			sidebar,
			content,
		),
	))
}
```

<!-- check: code -->

**Why does the ledger survive when you change the page?** Because its state belongs to `App`, which is always there. A state inside of a page disappears together with the page.

## Step 3: numbers

Replace `pages/home.go`. The month is chosen above, and three cards show the most important numbers:

<!-- file: pages/home.go -->
```go
// Package pages contains the pages of the application.
package pages

import (
	"fmt"
	"time"

	"github.com/mcisback/go-react-gui/icons"
	"github.com/mcisback/go-react-gui/ui"
	"github.com/mcisback/go-react-gui/widgets"

	"budget/stores"
)

const year = 2027

func money(v float64) string { return fmt.Sprintf("€%.0f", v) }

// Home shows a month in numbers.
func Home(ctx ui.Context) ui.Node {
	ledger := stores.UseLedger(ctx).Get()
	month := ui.UseState(ctx, "month", time.June)

	var months []widgets.Option[time.Month]
	var trend []float64
	for m := time.January; m <= time.June; m++ {
		months = append(months, widgets.Option[time.Month]{
			Value: m,
			Label: m.String()[:3],
		})
		trend = append(trend, ledger.Total(year, m, ""))
	}

	spent := ledger.Total(year, month.Get(), "")
	before := ledger.Total(year, month.Get()-1, "")
	change := 0.0
	if before > 0 {
		change = (spent/before - 1) * 100
	}

	title := widgets.Heading(1, "Overview")
	monthChoice := widgets.Segmented(widgets.GroupProps[time.Month]{
		Options: months,
		Value:   month.Bind(),
	})
	spentCard := widgets.StatCard(widgets.StatCardProps{
		Label:   "Spent",
		Value:   money(spent),
		Icon:    icons.Chart,
		Change:  change,
		Inverse: true,
		Note:    "to last month",
		Trend:   trend,
	})
	leftCard := widgets.StatCard(widgets.StatCardProps{
		Label: "Left",
		Value: money(ledger.Limit - spent),
		Icon:  icons.Check,
		Note:  "of " + money(ledger.Limit),
	})
	rentCard := widgets.StatCard(widgets.StatCardProps{
		Label: "Rent",
		Value: money(ledger.Total(year, month.Get(), "Rent")),
		Icon:  icons.Home,
		Note:  "every month",
	})

	return ui.ColumnWithProps(ui.StackProps{CSSClasses: []string{"page"}},
		ui.RowWithProps(ui.StackProps{Align: ui.AlignCenter},
			title,
			ui.Spacer(),
			monthChoice,
		),
		ui.GridWithProps(ui.GridProps{MinColumn: 170, Gap: 14},
			spentCard,
			leftCard,
			rentCard,
		),
	)
}
```

<!-- check: code -->

`ui.Grid` with `MinColumn` makes as many columns as fit. Make the window narrow, and the cards move below each other.

## Step 4: charts

Charts are in their own package. The first one shows all months with stacked bars, one color for each category, and the limit as a line. The second one shows the chosen month as a ring. Create
`pages/charts.go`:

<!-- file: pages/charts.go -->
```go
package pages

import (
	"time"

	"github.com/mcisback/go-react-gui/charts"
	"github.com/mcisback/go-react-gui/ui"
	"github.com/mcisback/go-react-gui/widgets"

	"budget/stores"
)

// monthsChart shows the expenses of all months.
func monthsChart(ledger stores.Ledger) ui.Node {
	var labels []string
	series := make([]charts.Series, len(stores.Categories))
	for i, c := range stores.Categories {
		series[i] = charts.Series{Name: c, Kind: charts.Bars}
	}
	for m := time.January; m <= time.June; m++ {
		labels = append(labels, m.String()[:3])
		for i, c := range stores.Categories {
			series[i].Y = append(series[i].Y, ledger.Total(year, m, c))
		}
	}
	return widgets.CardWithProps(widgets.CardProps{Title: "By month"},
		charts.Chart(charts.ChartProps{
			Labels:     labels,
			Series:     series,
			Stacked:    true,
			Y:          charts.Axis{Format: money},
			References: []charts.Reference{{Value: ledger.Limit, Label: "Limit"}},
			Style:      ui.Style{Height: ui.Px(230)},
		}),
	)
}

// categoriesChart shows what the money of a month was spent for.
func categoriesChart(ledger stores.Ledger, month time.Month) ui.Node {
	var slices []charts.Slice
	for _, c := range stores.Categories {
		slices = append(slices, charts.Slice{
			Label: c,
			Value: ledger.Total(year, month, c),
		})
	}
	return widgets.CardWithProps(widgets.CardProps{Title: month.String()},
		charts.Pie(charts.PieProps{
			Slices: slices,
			Hole:   0.6,
			Center: money(ledger.Total(year, month, "")),
			Format: money,
		}),
	)
}
```

These are ordinary functions, not components: they have no state, and get everything as arguments. That is often enough.

Show them at the end of `Home`. The complete `pages/home.go`:

<!-- file: pages/home.go -->
```go
// Package pages contains the pages of the application.
package pages

import (
	"fmt"
	"time"

	"github.com/mcisback/go-react-gui/icons"
	"github.com/mcisback/go-react-gui/ui"
	"github.com/mcisback/go-react-gui/widgets"

	"budget/stores"
)

const year = 2027

func money(v float64) string { return fmt.Sprintf("€%.0f", v) }

// Home shows a month in numbers and charts.
func Home(ctx ui.Context) ui.Node {
	ledger := stores.UseLedger(ctx).Get()
	month := ui.UseState(ctx, "month", time.June)

	var months []widgets.Option[time.Month]
	var trend []float64
	for m := time.January; m <= time.June; m++ {
		months = append(months, widgets.Option[time.Month]{
			Value: m,
			Label: m.String()[:3],
		})
		trend = append(trend, ledger.Total(year, m, ""))
	}

	spent := ledger.Total(year, month.Get(), "")
	before := ledger.Total(year, month.Get()-1, "")
	change := 0.0
	if before > 0 {
		change = (spent/before - 1) * 100
	}

	title := widgets.Heading(1, "Overview")
	monthChoice := widgets.Segmented(widgets.GroupProps[time.Month]{
		Options: months,
		Value:   month.Bind(),
	})
	spentCard := widgets.StatCard(widgets.StatCardProps{
		Label:   "Spent",
		Value:   money(spent),
		Icon:    icons.Chart,
		Change:  change,
		Inverse: true,
		Note:    "to last month",
		Trend:   trend,
	})
	leftCard := widgets.StatCard(widgets.StatCardProps{
		Label: "Left",
		Value: money(ledger.Limit - spent),
		Icon:  icons.Check,
		Note:  "of " + money(ledger.Limit),
	})
	rentCard := widgets.StatCard(widgets.StatCardProps{
		Label: "Rent",
		Value: money(ledger.Total(year, month.Get(), "Rent")),
		Icon:  icons.Home,
		Note:  "every month",
	})

	return ui.ColumnWithProps(ui.StackProps{CSSClasses: []string{"page"}},
		ui.RowWithProps(ui.StackProps{Align: ui.AlignCenter},
			title,
			ui.Spacer(),
			monthChoice,
		),
		ui.GridWithProps(ui.GridProps{MinColumn: 170, Gap: 14},
			spentCard,
			leftCard,
			rentCard,
		),
		ui.GridWithProps(ui.GridProps{MinColumn: 260, Gap: 14},
			monthsChart(ledger),
			categoriesChart(ledger, month.Get()),
		),
	)
}
```

<!-- check: code -->
<!-- shot: budget-overview 940x690 -->

Move the pointer over the charts: they show the exact values. The [guide to charts](../widgets/charts.md) has all other kinds.

## Step 5: a page to enter expenses

A small form in a row, and a table below. Replace `pages/expenses.go`:

<!-- file: pages/expenses.go -->
```go
package pages

import (
	"strings"
	"time"

	"github.com/mcisback/go-react-gui/ui"
	"github.com/mcisback/go-react-gui/widgets"

	"budget/stores"
)

// Expenses lists all expenses and adds new ones.
func Expenses(ctx ui.Context) ui.Node {
	store := stores.UseLedger(ctx)
	toasts := widgets.UseToasts(ctx)
	text := ui.UseState(ctx, "text", "")
	amount := ui.UseState(ctx, "amount", 10.0)
	category := ui.UseState(ctx, "category", "Food")
	day := ui.UseState(ctx, "day", time.Date(year, time.June, 28, 0, 0, 0, 0, time.Local))

	add := func() {
		e := stores.Expense{
			Day:      day.Get(),
			Category: category.Get(),
			Text:     strings.TrimSpace(text.Get()),
			Amount:   amount.Get(),
		}
		if e.Text == "" || e.Amount <= 0 {
			toasts.Show(widgets.Toast{
				Tone: widgets.Warning,
				Text: "Enter what it was, and how much it cost.",
			})
			return
		}
		store.Update(func(l stores.Ledger) stores.Ledger { return l.With(e) })
		text.Set("")
	}

	title := widgets.Heading(1, "Expenses")
	textField := widgets.Input(widgets.InputProps{
		Label:     "What",
		Value:     text.Bind(),
		OnSubmit:  add,
		AutoFocus: true,
	})
	amountField := widgets.Field(widgets.FieldProps{Label: "Amount"},
		widgets.NumberInput(widgets.NumberInputProps{
			Value:    amount.Bind(),
			Min:      0,
			Max:      100000,
			Decimals: 2,
			Prefix:   "€",
		}),
	)
	categoryField := widgets.Field(widgets.FieldProps{Label: "Category"},
		widgets.Select(widgets.SelectProps[string]{
			Options: widgets.Options(stores.Categories...),
			Value:   category.Bind(),
		}),
	)
	dayField := widgets.Field(widgets.FieldProps{Label: "Day"},
		widgets.DatePicker(widgets.DatePickerProps{Value: day.Bind()}),
	)
	addButton := ui.Button("Add", add)
	table := widgets.DataGrid(widgets.DataGridProps[row, int]{
		Rows:    rows(store.Get()),
		Key:     func(r row) int { return r.number },
		Columns: expenseColumns,
		Style:   ui.Style{Height: ui.Px(330)},
	})

	return ui.ColumnWithProps(ui.StackProps{CSSClasses: []string{"page"}},
		title,
		ui.GridWithProps(ui.GridProps{MinColumn: 150, Gap: 10},
			textField,
			amountField,
			categoryField,
			dayField,
		),
		ui.Row(addButton),
		table,
	)
}

// row is an expense with a number that identifies it.
type row struct {
	stores.Expense
	number int
}

// rows returns the newest expenses first.
func rows(l stores.Ledger) []row {
	out := make([]row, len(l.Expenses))
	for i, e := range l.Expenses {
		out[len(out)-1-i] = row{e, i}
	}
	return out
}

var expenseColumns = []widgets.Column[row]{
	{
		Title: "Day",
		Width: 110,
		Value: func(r row) string { return r.Day.Format(time.DateOnly) },
	},
	{Title: "What", Width: 180, Value: func(r row) string { return r.Text }},
	{
		Title: "Category",
		Width: 110,
		Value: func(r row) string { return r.Category },
		Cell:  func(r row) ui.Node { return widgets.Badge(r.Category, widgets.Neutral) },
	},
	{
		Title:   "Amount",
		Width:   110,
		Align:   ui.AlignEnd,
		Value:   func(r row) string { return money(r.Amount) },
		Compare: widgets.By(func(r row) float64 { return r.Amount }),
		Summary: func(rows []row) string {
			sum := 0.0
			for _, r := range rows {
				sum += r.Amount
			}
			return money(sum)
		},
	},
}
```

<!-- check: code -->
<!-- shot: budget-expenses 940x640 click=80,104 -->
<img src="../images/tutorials/budget-expenses.png" width="800" alt="A form above a table with a sum">

Add an expense, go back to *Overview*, and the charts contain it. Neither page knows the other one: both only use the store.

`store.Update` takes a function that turns the old ledger into the new one. This is safer than `Get` and `Set` if several things change it at the same time.

## Step 6: a test

<!-- file: app_test.go -->
```go
package main

import (
	"strings"
	"testing"

	"github.com/mcisback/go-react-gui/backend/headless"
	"github.com/mcisback/go-react-gui/ui"

	"budget/styles"
)

func TestBudget(t *testing.T) {
	b := headless.New(func(w *headless.Window) {
		if !strings.Contains(w.Text(), "€1372") {
			t.Errorf("June: %q", w.Text())
		}
		w.Click("Expenses")
		w.Frame()
		w.Type("Ice cream")
		w.Click("Add")
		w.Frame()
		if !strings.Contains(w.Text(), "Ice cream") {
			t.Errorf("the expense is missing: %q", w.Text())
		}
		w.Click("Overview")
		w.Frame()
		if !strings.Contains(w.Text(), "€1382") {
			t.Errorf("June with ice cream: %q", w.Text())
		}
	})
	if err := ui.Run(ui.WindowOptions{
		Backend: b,
		Width:   900,
		Height:  900,
		Theme:   styles.Theme,
	},
		App,
	); err != nil {
		t.Fatal(err)
	}
}
```

<!-- check -->

## What you have learned

- **Pages** are components, and the current one is a state.
- **Shared data** belongs to a component above all that need it. Context, or a store made by greg, brings it to them.
- `StatCard`, `Chart` and `Pie` show numbers.
- Parts without state can be ordinary functions.

## Ideas to continue

- Save the ledger, as in [the to-do list](03-todo-list.md#step-7-save): `Ledger` can be written as JSON.
- Let the user change the limit with a [`Slider`](../widgets/choices.md#slider) in the settings.
- Look at [`examples/budget`](../../examples/budget), a larger application of this kind.

Next: [A text editor](06-text-editor.md).
