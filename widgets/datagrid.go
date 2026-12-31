package widgets

import (
	"cmp"
	"encoding/csv"
	"io"
	"slices"
	"strings"

	"github.com/mcisback/go-react-gui/icons"
	"github.com/mcisback/go-react-gui/ui"
)

// Column describes a column of a DataGrid.
type Column[T any] struct {
	ID    string // by default the title
	Title string
	Width float64 // 0 means 160
	Min   float64 // 0 means 48
	Align ui.Align
	// Value returns the text of a cell. It is used for showing, copying and exporting, and
	// for sorting if there is no Compare.
	Value func(T) string
	// Cell shows something else than the text.
	Cell func(T) ui.Node
	// Compare orders two rows, for numbers and dates.
	Compare func(a, b T) int
	NoSort  bool
	// Edit makes the cells editable with Enter, F2 or a double click. It receives what the
	// user typed and returns what is wrong with it, or "". The application saves the value.
	Edit func(row T, text string) (problem string)
	// Summary is shown below the column.
	Summary func(rows []T) string
}

func (c *Column[T]) id() string {
	if c.ID != "" {
		return c.ID
	}
	return c.Title
}

// By returns a Compare function that orders rows by something, such as a number.
func By[T any, V cmp.Ordered](value func(T) V) func(a, b T) int {
	return func(a, b T) int { return cmp.Compare(value(a), value(b)) }
}

// Sorting is the order of a DataGrid.
type Sorting struct {
	Column     string // ID; empty means the order of the data
	Descending bool
}

// DataGridProps configures a DataGrid.
type DataGridProps[T any, K comparable] struct {
	ID      string
	Classes []string
	// Rows are the data. Replace the slice instead of changing it, because the grid keeps
	// the sorted order for as long as it gets the same one.
	Rows    []T
	Key     func(T) K
	Columns []Column[T]
	Hidden  []string // IDs of columns that are not shown

	Sort   ui.Binding[Sorting]
	OnSort func(Sorting)
	// Unsorted leaves the sorting to the application, for example to a database.
	Unsorted bool

	Mode      SelectionMode
	Selection ui.Binding[Selection[K]]
	OnSelect  func(Selection[K])
	OnOpen    func(T) // Enter and double click on cells that cannot be edited
	Menu      func(T) []MenuItem

	RowHeight float64 // 0 means 34
	Loading   bool
	Empty     ui.Node
	Style     ui.Style
}

// DataGrid shows a table of any length. Only the visible rows are evaluated.
//
// Clicking on a title sorts, and dragging the line next to it changes the width of the column.
// The arrow keys move between cells, with Shift they select several rows. Ctrl+C, or ⌘C on
// macOS, copies the selected rows for use in a spreadsheet.
//
// Its name in stylesheets is "datagrid"; its parts are header, column, row, cell, summary and
// resizer. The current cell has the class "current".
func DataGrid[T any, K comparable](p DataGridProps[T, K]) ui.Node {
	return ui.ComponentWith(dataGrid[T, K], p)
}

type gridEdit struct {
	row, column int
	text        string
	problem     string
}

func dataGrid[T any, K comparable](ctx ui.Context, p DataGridProps[T, K]) ui.Node {
	if p.RowHeight == 0 {
		p.RowHeight = 34
	}
	window := ui.UseWindow(ctx)
	sort := ui.UseBinding(ctx, "sort", p.Sort, Sorting{}, p.OnSort)
	widths := ui.UseState(ctx, "widths", map[string]float64{})
	column := ui.UseState(ctx, "column", 0)
	editing := ui.UseState(ctx, "editing", gridEdit{row: -1})
	grid := ui.UseFocus(ctx, "grid")
	drag := ui.UseRef(ctx, "drag", struct {
		id          string
		start, from float64
	}{})

	columns := make([]*Column[T], 0, len(p.Columns))
	total := 0.0
	width := func(c *Column[T]) float64 {
		if w := widths.Get()[c.id()]; w > 0 {
			return w
		}
		if c.Width > 0 {
			return c.Width
		}
		return 160
	}
	for i := range p.Columns {
		if c := &p.Columns[i]; !slices.Contains(p.Hidden, c.id()) {
			columns = append(columns, c)
			total += width(c)
		}
	}

	// The order is computed again only for other data or another sorting.
	var first *T
	if len(p.Rows) > 0 {
		first = &p.Rows[0]
	}
	order := ui.UseMemo(ctx, "order", func() []int {
		out := make([]int, len(p.Rows))
		for i := range out {
			out[i] = i
		}
		s := sort.Get()
		i := slices.IndexFunc(p.Columns, func(c Column[T]) bool { return c.id() == s.Column })
		if p.Unsorted || s.Column == "" || i < 0 {
			return out
		}
		c := p.Columns[i]
		compare := func(a, b int) int { return 0 }
		if c.Compare != nil {
			compare = func(a, b int) int { return c.Compare(p.Rows[a], p.Rows[b]) }
		} else {
			texts := make([]string, len(p.Rows))
			for j, row := range p.Rows {
				texts[j] = strings.ToLower(c.Value(row))
			}
			compare = func(a, b int) int { return strings.Compare(texts[a], texts[b]) }
		}
		slices.SortStableFunc(out, func(a, b int) int {
			if s.Descending {
				return compare(b, a)
			}
			return compare(a, b)
		})
		return out
	}, ui.On(first, len(p.Rows), sort.Get(), p.Unsorted))
	row := func(i int) T { return p.Rows[order[i]] }

	at := max(0, min(column.Get(), len(columns)-1))
	startEdit := func(i, c int) bool {
		if c >= len(columns) || columns[c].Edit == nil {
			return false
		}
		editing.Set(gridEdit{row: i, column: c, text: columns[c].Value(row(i))})
		return true
	}
	r := useRows(ctx, rowSelector[K]{
		mode: p.Mode, count: len(p.Rows), height: p.RowHeight, key: func(i int) K { return p.Key(row(i)) },
		value: ui.UseBinding(ctx, "selection", p.Selection, Selection[K]{}, p.OnSelect),
	})
	r.confirm = func(i int) {
		if !startEdit(i, column.Get()) && p.OnOpen != nil {
			p.OnOpen(row(i))
		}
	}
	finish := func(save bool) {
		e := editing.Get()
		if e.row < 0 {
			return
		}
		if save && e.row < len(p.Rows) && e.column < len(columns) {
			if problem := columns[e.column].Edit(row(e.row), e.text); problem != "" {
				e.problem = problem
				editing.Set(e)
				return
			}
		}
		editing.Set(gridEdit{row: -1})
		grid.Focus()
	}
	copyRows := func() {
		var b strings.Builder
		w := csv.NewWriter(&b)
		w.Comma = '\t'
		n := 0
		for i := range p.Rows {
			if s := r.value.Get(); s.Has(p.Key(row(i))) || s.Len() == 0 && i == r.at.Get() {
				var cells []string
				for _, c := range columns {
					cells = append(cells, c.Value(row(i)))
				}
				w.Write(cells)
				n++
			}
		}
		if w.Flush(); n > 0 {
			window.WriteClipboard(b.String())
		}
	}

	cellStyle := func(c *Column[T]) ui.Style {
		s := ui.Style{Width: ui.Px(width(c))}
		switch c.Align {
		case ui.AlignEnd:
			s.Justify = ui.JustifyEnd
		case ui.AlignCenter:
			s.Justify = ui.JustifyCenter
		}
		return s
	}
	var titles []ui.Node
	for i, c := range columns {
		var mark ui.Node
		if s := sort.Get(); s.Column == c.id() {
			glyph := icons.ArrowUp
			if s.Descending {
				glyph = icons.ArrowDown
			}
			mark = icon(glyph, 12)
		}
		titles = append(titles, ui.Keyed(c.id(), ui.Box(ui.BoxProps{
			Part: "column", Style: cellStyle(c), OnClick: func(*ui.PointerEvent) {
				if c.NoSort {
					return
				}
				// Ascending, descending, and back to the order of the data.
				next := Sorting{Column: c.id()}
				if s := sort.Get(); s.Column == c.id() {
					if next.Descending = !s.Descending; s.Descending {
						next = Sorting{}
					}
				}
				sort.Set(next)
			},
		}, ui.TextWith(ui.TextProps{MaxLines: 1}, c.Title), mark,
			ui.Box(ui.BoxProps{
				Part: "resizer", Cursor: ui.CursorResizeHorizontal, Style: ui.Style{Absolute: true, Top: ui.Px(0), Bottom: ui.Px(0), Right: ui.Px(0), Width: ui.Px(7)},
				OnClick: func(e *ui.PointerEvent) { e.StopPropagation() },
				OnPointerDown: func(e *ui.PointerEvent) {
					drag.Current.id, drag.Current.start, drag.Current.from = c.id(), e.WindowX, width(columns[i])
				},
				OnPointerMove: func(e *ui.PointerEvent) {
					if drag.Current.id != c.id() {
						return
					}
					least := c.Min
					if least == 0 {
						least = 48
					}
					next := map[string]float64{}
					for k, w := range widths.Get() {
						next[k] = w
					}
					next[c.id()] = max(least, drag.Current.from+e.WindowX-drag.Current.start)
					widths.Set(next)
				},
				OnPointerUp: func(*ui.PointerEvent) { drag.Current.id = "" },
			}))))
	}

	edit := editing.Get()
	line := func(i int) ui.Node {
		t := row(i)
		cells := make([]ui.Node, len(columns))
		for j, c := range columns {
			b := ui.BoxProps{Part: "cell", Style: cellStyle(c), OnPointerDown: func(*ui.PointerEvent) { column.Set(j) }}
			if i == r.at.Get() && j == at {
				b.Classes = []string{"current"}
			}
			var content ui.Node
			switch {
			case edit.row == i && edit.column == j:
				b.Classes = []string{"editing"}
				content = ui.TextField(ui.TextFieldProps{
					Value: edit.text, AutoFocus: true, Invalid: edit.problem != "", Style: ui.Style{Grow: 1}, Classes: []string{"plain"},
					OnChange: func(s string) { editing.Set(gridEdit{i, j, s, ""}) },
					OnSubmit: func() { finish(true) }, OnBlur: func() { finish(true) },
				})
			case c.Cell != nil:
				content = c.Cell(t)
			default:
				content = ui.TextWith(ui.TextProps{MaxLines: 1}, c.Value(t))
			}
			cells[j] = ui.Box(b, content)
		}
		class := ""
		if i%2 == 1 {
			class = "odd"
		}
		n := ui.Box(ui.BoxProps{Part: "row", Classes: classes(class, nil), State: selected(r.value.Get().Has(p.Key(t))), OnPointerDown: func(e *ui.PointerEvent) {
			if e.Button == ui.ButtonPrimary {
				if edit.row != i {
					r.pointer(i, e)
				}
			} else if !r.value.Get().Has(p.Key(t)) {
				r.at.Set(i)
				r.choose(i, false, false)
			}
		}}, cells...)
		if p.Menu != nil {
			return ContextMenu(p.Menu(t), n)
		}
		return n
	}

	var content ui.Node
	switch {
	case p.Loading:
		content = ui.Box(ui.BoxProps{Style: ui.Style{Padding: ui.Insets(12)}}, SkeletonText(6))
	case len(p.Rows) == 0 && p.Empty != nil:
		content = p.Empty
	default:
		content = ui.VirtualList(ui.VirtualListProps{
			Count: len(p.Rows), RowHeight: p.RowHeight, Handle: r.handle, Horizontal: true, ContentWidth: total,
			Key: func(i int) any { return p.Key(row(i)) }, Row: line,
		})
	}
	var problem, summary ui.Node
	if edit.problem != "" {
		problem = part("problem", edit.problem)
	}
	if slices.ContainsFunc(columns, func(c *Column[T]) bool { return c.Summary != nil }) {
		var cells []ui.Node
		for _, c := range columns {
			s := ""
			if c.Summary != nil {
				s = c.Summary(p.Rows)
			}
			cells = append(cells, ui.Box(ui.BoxProps{Part: "cell", Style: cellStyle(c)}, ui.TextWith(ui.TextProps{MaxLines: 1}, s)))
		}
		summary = ui.Box(ui.BoxProps{Part: "summary"}.Follows(r.handle), ui.Row(ui.StackProps{Style: ui.Style{Width: ui.Px(total)}}, cells...))
	}
	return ui.Box(ui.BoxProps{
		Name: "datagrid", ID: p.ID, Classes: p.Classes, Composite: true, Focusable: true, Handle: grid, Style: p.Style,
		OnFocus: func() {
			if r.at.Get() < 0 && len(p.Rows) > 0 {
				r.at.Set(0)
			}
		},
		OnKeyDown: func(e *ui.KeyEvent) {
			now := r.at.Get()
			show := func(c int) {
				column.Set(c)
				from := 0.0
				for _, o := range columns[:c] {
					from += width(o)
				}
				x, y := r.handle.Position()
				if view, _ := r.handle.View(); from < x {
					r.handle.ScrollTo(from, y)
				} else if to := from + width(columns[c]); to > x+view {
					r.handle.ScrollTo(to-view, y)
				}
			}
			switch {
			case edit.row >= 0:
				if e.Key == ui.KeyEscape {
					finish(false)
				} else if e.Key == ui.KeyTab {
					finish(true)
				}
			case e.Key == ui.KeyArrowLeft && at > 0:
				show(at - 1)
			case e.Key == ui.KeyArrowRight && at < len(columns)-1:
				show(at + 1)
			case e.Key == ui.KeyF2 && now >= 0 && now < len(p.Rows):
				startEdit(now, at)
			case e.Key == ui.KeyC && e.Mods.Primary():
				copyRows()
			case !r.keyDown(e):
				return // for somebody else
			}
			e.StopPropagation()
		},
	},
		ui.Box(ui.BoxProps{Part: "header"}.Follows(r.handle), ui.Row(ui.StackProps{Style: ui.Style{Width: ui.Px(total)}}, titles...)),
		content, summary, problem)
}

// WriteCSV exports rows with the texts of their columns, and the titles in the first line.
func WriteCSV[T any](w io.Writer, columns []Column[T], rows []T) error {
	c := csv.NewWriter(w)
	line := make([]string, len(columns))
	for i := range columns {
		line[i] = columns[i].Title
	}
	if err := c.Write(line); err != nil {
		return err
	}
	for _, r := range rows {
		for i := range columns {
			line[i] = columns[i].Value(r)
		}
		if err := c.Write(line); err != nil {
			return err
		}
	}
	c.Flush()
	return c.Error()
}
