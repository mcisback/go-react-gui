// Shopping is the application of the tutorial in docs/getting-started.md.
package main

import (
	"fmt"
	"log"
	"strings"

	"github.com/mcisback/go-react-gui/themes"
	"github.com/mcisback/go-react-gui/ui"
)

//go:generate go run ../../greg styles build .

type Item struct {
	ID   int
	Name string
	Done bool
}

type ItemRowProps struct {
	Item     Item
	OnToggle func(done bool)
	OnRemove func()
}

func ItemRow(ctx ui.Context, p ItemRowProps) ui.Node {
	classes := []string{"item"}
	if p.Item.Done {
		classes = append(classes, "done")
	}

	checkbox := ui.Checkbox(ui.CheckProps{
		Label:    p.Item.Name,
		Checked:  p.Item.Done,
		OnChange: p.OnToggle,
	})
	deleteButton := ui.ButtonWithProps(ui.ButtonProps{
		Variant: ui.Ghost,
		Text:    "Remove",
		OnClick: p.OnRemove,
	})

	return ui.RowWithProps(ui.StackProps{CSSClasses: classes},
		checkbox,
		ui.Spacer(),
		deleteButton,
	)
}

func App(ctx ui.Context) ui.Node {
	items := ui.UseState(ctx, "items", []Item{
		{ID: 1, Name: "Coffee"},
		{ID: 2, Name: "Bread"},
	})
	name := ui.UseState(ctx, "name", "")
	nextID := ui.UseRef(ctx, "next id", 3)
	window := ui.UseWindow(ctx)

	open := 0
	for _, item := range items.Get() {
		if !item.Done {
			open++
		}
	}
	ui.UseEffect(ctx, "title", func() func() {
		window.SetTitle(fmt.Sprintf("Shopping (%d)", open))
		return nil
	}, ui.On(open))

	add := func() {
		text := strings.TrimSpace(name.Get())
		if text == "" {
			return
		}
		item := Item{ID: nextID.Current, Name: text}
		nextID.Current++
		items.Update(func(old []Item) []Item {
			return append(old[:len(old):len(old)], item)
		})
		name.Set("")
	}

	var rows []ui.Node
	for _, item := range items.Get() {
		rows = append(rows, ui.Keyed(item.ID, ui.ComponentWithProps(ItemRow, ItemRowProps{
			Item: item,
			OnToggle: func(done bool) {
				items.Update(func(old []Item) []Item {
					next := make([]Item, len(old))
					for i, o := range old {
						if o.ID == item.ID {
							o.Done = done
						}
						next[i] = o
					}
					return next
				})
			},
			OnRemove: func() {
				items.Update(func(old []Item) []Item {
					var next []Item
					for _, o := range old {
						if o.ID != item.ID {
							next = append(next, o)
						}
					}
					return next
				})
			},
		})))
	}
	if len(rows) == 0 {
		rows = append(rows, ui.TextWithProps(ui.TextProps{
			CSSClasses: []string{"muted"},
		}, "Nothing to buy."))
	}

	title := ui.TextWithProps(ui.TextProps{CSSClasses: []string{"title"}}, "Shopping")
	field := ui.TextField(ui.TextFieldProps{
		Value:       name.Get(),
		OnChange:    name.Set,
		OnSubmit:    add,
		Placeholder: "What do you need?",
		AutoFocus:   true,
		Style:       ui.Style{Grow: 1},
	})
	addButton := ui.Button("Add", add)
	list := ui.ScrollViewWithProps(ui.ScrollProps{Gap: 4}, rows...)

	return ui.ColumnWithProps(ui.StackProps{CSSClasses: []string{"shopping"}, Grow: 1},
		title,
		ui.RowWithProps(ui.StackProps{Gap: 8}, field, addButton),
		list,
	)
}

var theme = themes.Default().Extend(ShoppingStyles)

func main() {
	if err := ui.Run(ui.WindowOptions{
		Title:  "Shopping",
		Width:  420,
		Height: 480,
		Theme:  theme,
	},
		App,
	); err != nil {
		log.Fatal(err)
	}
}
