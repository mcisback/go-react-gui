// Board is a board with cards, as teams use it for planning. It shows drag and drop:
//
//   - Cards go to another place, another column, or into the trash.
//   - Files from the Finder, the Explorer or another file manager go onto a card.
//   - Everything works without a mouse, too: with Alt and the arrow keys, and in the menu of a card.
//
// Run it with:
//
//	go run ./examples/board
//	go run ./examples/board -theme "macOS" -mode dark
package main

import (
	"fmt"
	"log"
	"path/filepath"
	"slices"
	"strings"

	"github.com/mcisback/go-react-gui/examples/internal/kit"
	"github.com/mcisback/go-react-gui/icons"
	"github.com/mcisback/go-react-gui/ui"
	"github.com/mcisback/go-react-gui/widgets"
)

//go:generate go run ../../greg styles build .

// Card is something to do. All values are replaced instead of modified.
type Card struct {
	ID     int      `json:"id"`
	Title  string   `json:"title"`
	Column string   `json:"column"`
	Tag    string   `json:"tag,omitempty"`
	Files  []string `json:"files,omitempty"`
}

// Board is the document that the application edits. The cards of a column are in their order.
type Board struct {
	Columns []string `json:"columns"`
	Cards   []Card   `json:"cards"`
	Next    int      `json:"next"` // ID of the next card
}

func example() Board {
	b := Board{Columns: []string{"To do", "In progress", "Done"}, Next: 1}
	for _, c := range []Card{
		{Column: "To do", Title: "Drag this card to another column"},
		{Column: "To do", Title: "Drop a file from your computer on a card", Tag: "Idea"},
		{
			Column: "To do",
			Title:  "Choose the pictures for the new brochure and send them to the printer",
			Tag:    "Design",
		},
		{Column: "In progress", Title: "Compare the offers", Tag: "Office"},
		{Column: "In progress", Title: "Write the invitation", Tag: "Design"},
		{Column: "Done", Title: "Book the room", Tag: "Office"},
	} {
		c.ID = b.Next
		b.Next++
		b.Cards = append(b.Cards, c)
	}
	return b
}

func (b Board) column(name string) (out []Card) {
	for _, c := range b.Cards {
		if c.Column == name {
			out = append(out, c)
		}
	}
	return out
}

func (b Board) without(id int) Board {
	b.Cards = slices.DeleteFunc(slices.Clone(b.Cards), func(c Card) bool { return c.ID == id })
	return b
}

// put moves a card, or adds one, to a place in a column.
func (b Board) put(c Card, column string, at int) Board {
	b = b.without(c.ID)
	c.Column = column
	place := len(b.Cards)
	for i, o := range b.Cards {
		if o.Column != column {
			continue
		}
		if at == 0 {
			place = i
			break
		}
		at--
	}
	b.Cards = slices.Insert(b.Cards, place, c)
	return b
}

// attach adds files to a card, but none twice.
func (b Board) attach(id int, paths []string) Board {
	b.Cards = slices.Clone(b.Cards)
	for i := range b.Cards {
		if c := &b.Cards[i]; c.ID == id {
			files := slices.Clone(c.Files)
			for _, p := range paths {
				if !slices.Contains(files, p) {
					files = append(files, p)
				}
			}
			c.Files = files
		}
	}
	return b
}

// App shows the columns, and the trash below them.
func App(ctx ui.Context) ui.Node {
	doc := kit.UseDocument(ctx, "board", example)
	settings := ui.UseState(ctx, "settings", false)
	remove := func(c Card) {
		doc.Change(func(b Board) Board { return b.without(c.ID) })
		doc.Say(fmt.Sprintf("%q was deleted.", c.Title), doc.Undo)
	}

	content := ui.Component(kit.Appearance)
	if !settings.Get() {
		var columns []ui.Node
		for _, name := range doc.Get().Columns {
			columns = append(columns, ui.Keyed(name, ui.ComponentWithProps(Column, ColumnProps{doc, name, remove})))
		}
		content = ui.Fragment(
			ui.RowWithProps(ui.StackProps{CSSClasses: kit.Class("columns")}, columns...),
			ui.BoxWithProps(ui.BoxProps{
				CSSClasses: kit.Class("trash"),
				Drop:       ui.Drop(func(cards []Card, _ *ui.DropEvent) { remove(cards[0]) }),
			},
				ui.Icon(ui.IconProps{
					Icon: icons.Trash,
					Size: 18,
				}),
				ui.Text("Drop a card here to delete it"),
			),
		)
	}

	brand := kit.Label("brand", "Board")
	settingsButton := ui.ButtonWithProps(ui.ButtonProps{
		Variant: ui.Ghost,
		Text: map[bool]string{
			true:  "Back to the board",
			false: "Appearance",
		}[settings.Get()],
		OnClick: func() { settings.Set(!settings.Get()) },
	})

	return ui.BoxWithProps(ui.BoxProps{
		CSSClasses: kit.Class("board"),
		OnShortcut: func(e *ui.KeyEvent) {
			if e.Key == ui.KeyZ && e.Mods.Primary() {
				doc.Undo()
				e.StopPropagation()
			}
		},
	},
		ui.RowWithProps(ui.StackProps{CSSClasses: kit.Class("head")},
			brand,
			ui.Spacer(),
			settingsButton,
		),
		content,
		doc.Notice(),
	)
}

// ColumnProps configures a Column.
type ColumnProps struct {
	Doc    kit.Document[Board]
	Name   string
	Remove func(Card)
}

// Column is a list of cards. Everything in it accepts cards: the Sortable between its cards, and the
// column around it at the end.
func Column(ctx ui.Context, p ColumnProps) ui.Node {
	title := ui.UseState(ctx, "title", "")
	cards := p.Doc.Get().column(p.Name)
	put := func(c Card, at int) {
		p.Doc.Change(func(b Board) Board { return b.put(c, p.Name, at) })
	}
	add := func() {
		if s := strings.TrimSpace(title.Get()); s != "" {
			title.Set("")
			p.Doc.Change(func(b Board) Board {
				b.Next++
				return b.put(Card{ID: b.Next - 1, Title: s}, p.Name, len(cards))
			})
		}
	}

	heading := kit.Label("strong", p.Name)
	count := widgets.Badge(fmt.Sprint(len(cards)), widgets.Neutral)
	list := widgets.Sortable(widgets.SortableProps[Card, int]{
		Items: cards,
		Key:   func(c Card) int { return c.ID },
		Drag:  true,
		Item: func(c Card) ui.Node {
			return ui.ComponentWithProps(CardView, CardProps{p, c})
		},
		OnMove: func(from, to int) { put(cards[from], to) },
		OnDrop: func(e *ui.DropEvent, at int) { put(e.Data.([]Card)[0], at) },
		Empty:  kit.Label("nothing muted", "No cards"),
	})
	newCard := ui.TextField(ui.TextFieldProps{
		Value:       title.Get(),
		OnChange:    title.Set,
		OnSubmit:    add,
		Placeholder: "Add a card",
		MaxLength:   200,
	})

	return ui.BoxWithProps(ui.BoxProps{
		CSSClasses: kit.Class("lane"),
		Drop:       ui.Drop(func(c []Card, _ *ui.DropEvent) { put(c[0], len(cards)) }),
	},
		ui.RowWithProps(ui.StackProps{CSSClasses: kit.Class("lanehead")}, heading, count),
		ui.ScrollViewWithProps(ui.ScrollProps{CSSClasses: kit.Class("cards")},
			list,
		),
		newCard,
	)
}

// CardProps configures a CardView.
type CardProps struct {
	Column ColumnProps
	Card   Card
}

// CardView shows a card, which accepts files.
func CardView(ctx ui.Context, p CardProps) ui.Node {
	c, doc := p.Card, p.Column.Doc
	attach := func(paths []string, _ *ui.DropEvent) {
		doc.Change(func(b Board) Board { return b.attach(c.ID, paths) })
	}
	var menu []widgets.MenuItem
	for _, name := range doc.Get().Columns {
		menu = append(menu, widgets.MenuItem{Command: widgets.Command{
			Label:    "Move to " + name,
			Disabled: name == c.Column,
			Run: func() {
				doc.Change(func(b Board) Board { return b.put(c, name, len(b.column(name))) })
			},
		}})
	}
	menu = append(menu, widgets.Separator, widgets.MenuItem{
		Command: widgets.Command{
			Label: "Delete",
			Icon:  icons.Trash,
			Run:   func() { p.Column.Remove(c) },
		},
	})

	var details []ui.Node
	if c.Tag != "" {
		details = append(details, widgets.Badge(c.Tag, widgets.Info))
	}
	for _, f := range c.Files {
		details = append(details, ui.Keyed(f, ui.RowWithProps(ui.StackProps{CSSClasses: kit.Class("file")},
			ui.Icon(ui.IconProps{Icon: icons.File, Size: 13}),
			ui.TextWithProps(ui.TextProps{MaxLines: 1}, filepath.Base(f)),
		)))
	}

	title := ui.TextWithProps(ui.TextProps{CSSClasses: kit.Class("name")}, c.Title)
	menuButton := widgets.MenuButton(widgets.MenuButtonProps{
		Icon:       icons.More,
		CSSClasses: []string{"icon-button"},
		Variant:    ui.Ghost,
		Items:      menu,
	})

	return widgets.ContextMenu(menu, ui.BoxWithProps(ui.BoxProps{
		CSSClasses: kit.Class("card"),
		Drop:       ui.DropFiles(attach),
	},
		ui.RowWithProps(ui.StackProps{CSSClasses: kit.Class("line")}, title, menuButton),
		when(len(details) > 0, ui.WrapWithProps(ui.StackProps{Gap: 6}, details...)),
	))
}

func when(on bool, n ui.Node) ui.Node {
	if on {
		return n
	}
	return nil
}

var options = kit.Options{
	Name:   "board",
	Title:  "Board",
	Width:  980,
	Height: 680,
	Styles: BoardStyles,
}

func main() {
	if err := kit.Main(options, App); err != nil {
		log.Fatal(err)
	}
}
