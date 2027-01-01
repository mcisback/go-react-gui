package widgets

import (
	"cmp"
	"encoding/csv"
	"fmt"
	"io"
	"maps"
	"slices"
	"strings"

	"github.com/mcisback/go-react-gui/icons"
	"github.com/mcisback/go-react-gui/internal/trace"
	"github.com/mcisback/go-react-gui/ui"
)

// Column describes a column of a DataGrid.
type Column[T any] struct {
	ID    string // by default the title
	Title string
	Group string  // columns next to each other with the same group get a common title
	Width float64 // 0 means 160
	Min   float64 // 0 means 48
	Align ui.Align
	// Frozen columns stay at the left while the others scroll sideways.
	Frozen bool
	// Value returns the text of a cell. It is used for showing, filtering, copying and
	// exporting, and for sorting if there is no Compare.
	Value func(T) string
	// Cell shows something else than the text.
	Cell func(T) ui.Node
	// Compare orders two rows, for numbers and dates.
	Compare  func(a, b T) int
	NoSort   bool
	NoFilter bool
	// Edit makes the cells editable with Enter, F2 or a double click. It receives what the
	// user typed and returns what is wrong with it, or "". The application saves the value.
	Edit func(row T, text string) (problem string)
	// Summary is shown below the column, and for each group of rows.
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

// GridLayout is what the user can change about the columns of a DataGrid. It can be saved as
// JSON. The columns are given by their IDs.
type GridLayout struct {
	Order  []string           `json:"order,omitempty"` // columns that are missing come last
	Hidden []string           `json:"hidden,omitempty"`
	Widths map[string]float64 `json:"widths,omitempty"`
}

// DataGridProps configures a DataGrid.
type DataGridProps[T any, K comparable] struct {
	ID         string
	CSSClasses []string
	// Rows are the data. Replace the slice instead of changing it, because the grid keeps
	// the sorted order for as long as it gets the same one.
	Rows    []T
	Key     func(T) K
	Columns []Column[T]

	// Layout is the order, width and visibility of the columns. The user can move columns by
	// dragging their titles, unless FixedColumns is set. ColumnMenu shows and hides them.
	Layout       ui.Binding[GridLayout]
	OnLayout     func(GridLayout)
	FixedColumns bool

	Sort   ui.Binding[Sorting]
	OnSort func(Sorting)
	// Unsorted leaves the sorting to the application, for example to a database.
	Unsorted bool
	// Filters shows a field below each title, for finding rows that contain a text.
	Filters bool
	// GroupBy puts rows with the same text in a column below a common title, which can be
	// closed. It is the ID of the column.
	GroupBy string

	Mode      SelectionMode
	Selection ui.Binding[Selection[K]]
	OnSelect  func(Selection[K])
	OnOpen    func(T) // Enter and double click on cells that cannot be edited
	Menu      func(T) []MenuItem

	// OnMove lets the user change the order of the rows by dragging them. It receives the old and
	// the new index in Rows; see Move. It has no effect while the grid is sorted, filtered or grouped,
	// because then the place says nothing about the order.
	OnMove func(from, to int)
	// Drag lets the user drag rows to other places. What arrives there is a []T with the selected
	// rows, or the one under the pointer. Neither works with SelectCells, where dragging selects.
	Drag bool
	// OnTaken is called when another place took rows that were dragged there, to remove them here. It
	// is not called if the user wanted a copy.
	OnTaken func(rows []T)
	// OnDrop is called when something from elsewhere is dropped, with the index in Rows at which it
	// belongs. While the grid is sorted, filtered or grouped, that is the end.
	OnDrop func(e *ui.DropEvent, at int)
	// Accept says what OnDrop takes. By default, that is a []T, so rows of other lists.
	Accept func(e *ui.DropEvent) bool
	// RowDrop lets a row itself accept something, such as a folder that takes files. It returns nil
	// for rows that do not.
	RowDrop func(T) *ui.DropTarget

	Handle    *ui.FocusHandle // see ui.UseFocus
	RowHeight float64         // 0 means 34
	Loading   bool
	Empty     ui.Node // shown if there are no rows, or none match the filters
	Style     ui.Style
}

// DataGrid shows a table of any length. Only the visible rows are evaluated.
//
// Clicking on a title sorts, dragging it moves the column, and dragging the line next to it
// changes the width. The arrow keys move between cells, and with Shift they select several rows
// or, with SelectCells, cells. Ctrl+C, or ⌘C on macOS, copies the selection for use in a
// spreadsheet.
//
// Its name in stylesheets is "datagrid"; its parts are header, heads, column, filters, filter, row,
// group, frozen, cell, summary, resizer and dropline. The current cell has the class "current".
func DataGrid[T any, K comparable](p DataGridProps[T, K]) ui.Node {
	return ui.ComponentWithProps(dataGrid[T, K], p)
}

// ColumnMenu is a button with a menu for showing and hiding columns.
func ColumnMenu[T any](columns []Column[T], layout ui.Binding[GridLayout]) ui.Node {
	var items []MenuItem
	l := layout.Get()
	for i := range columns {
		id := columns[i].id()
		hidden := slices.Contains(l.Hidden, id)
		items = append(items, MenuItem{Command: Command{
			Label: columns[i].Title, Checked: !hidden, Disabled: !hidden && len(l.Hidden) == len(columns)-1, Run: func() {
				l.Hidden = slices.DeleteFunc(slices.Clone(l.Hidden), func(s string) bool { return s == id })
				if !hidden {
					l.Hidden = append(l.Hidden, id)
				}
				layout.Set(l)
			},
		}})
	}
	items = append(items, Separator, MenuItem{Command: Command{Label: "Reset", Run: func() { layout.Set(GridLayout{}) }}})
	return MenuButton(MenuButtonProps{Text: "Columns", Icon: icons.Columns, Variant: ui.Outlined, Items: items})
}

type gridEdit struct {
	row, column int
	text        string
	problem     string
}

// gridLine is what a line of a grid shows: a row, or the title of a group.
type gridLine struct {
	row   int // index in the data, or -1
	group string
	from  int // in the order, for a group
	count int
}

type gridOrder struct {
	rows  []int
	lines []gridLine
}

func dataGrid[T any, K comparable](ctx ui.Context, p DataGridProps[T, K]) ui.Node {
	if p.RowHeight == 0 {
		p.RowHeight = 34
	}
	window := ui.UseWindow(ctx)
	sort := ui.UseBinding(ctx, "sort", p.Sort, Sorting{}, p.OnSort)
	layout := ui.UseBinding(ctx, "layout", p.Layout, GridLayout{}, p.OnLayout)
	filters := ui.UseState(ctx, "filters", map[string]string{})
	closed := ui.UseState(ctx, "closed", map[string]bool{})
	column, corner := ui.UseState(ctx, "column", 0), ui.UseState(ctx, "corner", [2]int{-1, -1})
	editing := ui.UseState(ctx, "editing", gridEdit{row: -1})
	grid := ui.UseFocus(ctx, "grid")
	if p.Handle != nil {
		grid = p.Handle
	}
	drag := ui.UseRef(ctx, "drag", struct {
		width, column string // IDs of columns whose width or place is being changed
		moved, cells  bool
		start, from   float64
	}{})

	l := layout.Get()
	place := func(c *Column[T]) int {
		if i := slices.Index(l.Order, c.id()); i >= 0 {
			return i
		}
		return len(l.Order)
	}
	columns := make([]*Column[T], 0, len(p.Columns))
	for i := range p.Columns {
		if c := &p.Columns[i]; !slices.Contains(l.Hidden, c.id()) {
			columns = append(columns, c)
		}
	}
	slices.SortStableFunc(columns, func(a, b *Column[T]) int {
		if a.Frozen != b.Frozen {
			if a.Frozen {
				return -1
			}
			return 1
		}
		return place(a) - place(b)
	})
	width := func(c *Column[T]) float64 {
		if w := l.Widths[c.id()]; w > 0 {
			return w
		}
		if c.Width > 0 {
			return c.Width
		}
		return 160
	}
	total, frozen, frozenWidth := 0.0, 0, 0.0
	for _, c := range columns {
		total += width(c)
		if c.Frozen {
			frozen++
			frozenWidth = total
		}
	}

	// The order is computed again only for other data, filters or another sorting.
	var first *T
	if len(p.Rows) > 0 {
		first = &p.Rows[0]
	}
	var state strings.Builder
	for i := range p.Columns {
		if f := filters.Get()[p.Columns[i].id()]; f != "" && p.Filters {
			state.WriteString(p.Columns[i].id() + "\x00" + f + "\x00")
		}
	}
	filterState := state.String()
	for _, g := range slices.Sorted(maps.Keys(closed.Get())) {
		state.WriteString("\x01" + g)
	}
	order := ui.UseMemo(ctx, "order", func() gridOrder {
		return orderRows(p.Rows, p.Columns, filters.Get(), filterState != "", sort.Get(), p.Unsorted, p.GroupBy, closed.Get())
	}, ui.On(first, len(p.Rows), sort.Get(), p.Unsorted, p.GroupBy, state.String()))
	lines := order.lines
	row := func(i int) T { return p.Rows[lines[i].row] }

	at := max(0, min(column.Get(), len(columns)-1))
	startEdit := func(i, c int) bool {
		if c >= len(columns) || columns[c].Edit == nil {
			return false
		}
		editing.Set(gridEdit{row: i, column: c, text: columns[c].Value(row(i))})
		return true
	}
	r := useRows(ctx, rowSelector[K]{
		mode: p.Mode, count: len(lines), height: p.RowHeight, key: func(i int) K { return p.Key(row(i)) },
		value: ui.UseBinding(ctx, "selection", p.Selection, Selection[K]{}, p.OnSelect),
		skip:  func(i int) bool { return lines[i].row < 0 },
	})
	if p.Mode == SelectCells {
		r.mode = SelectNone
	}
	r.confirm = func(i int) {
		if !startEdit(i, column.Get()) && p.OnOpen != nil {
			trace.Called("OnOpen", p.OnOpen)(row(i))
		}
	}
	// The place of a row means something only if the grid shows them in the order of the data.
	plain := sort.Get() == Sorting{} && filterState == "" && p.GroupBy == ""
	d := useRowDrag(ctx, rowDrag[T]{
		count: len(lines), height: p.RowHeight, handle: r.handle, item: row, fixed: r.skip,
		chosen: func(i int) bool { return r.value.Get().Has(p.Key(row(i))) },
		show: func(i int) ui.Node {
			if c := columns[0]; c.Cell != nil {
				return c.Cell(row(i))
			}
			return ui.TextWithProps(ui.TextProps{MaxLines: 1}, columns[0].Value(row(i)))
		},
		out: p.Drag, accept: p.Accept, onDrop: p.OnDrop, onTaken: p.OnTaken,
	})
	if p.Mode == SelectCells || len(columns) == 0 {
		d.out = false
	} else if plain {
		d.onMove = p.OnMove
	}
	drop := d.target()
	if !plain {
		drop = d.targetAt(func(*ui.DropEvent) int { return len(p.Rows) })
	}
	draggable := d.out || d.onMove != nil

	// inRange reports whether a cell is in the selected rectangle.
	inRange := func(i, j int) bool {
		a := corner.Get()
		if p.Mode != SelectCells || a[0] < 0 {
			return false
		}
		return i >= min(a[0], r.at.Get()) && i <= max(a[0], r.at.Get()) && j >= min(a[1], at) && j <= max(a[1], at)
	}
	finish := func(save bool) {
		e := editing.Get()
		if e.row < 0 {
			return
		}
		if save && e.row < len(lines) && lines[e.row].row >= 0 && e.column < len(columns) {
			if problem := columns[e.column].Edit(row(e.row), e.text); problem != "" {
				e.problem = problem
				editing.Set(e)
				return
			}
		}
		editing.Set(gridEdit{row: -1})
		grid.Focus()
	}
	copySelection := func() {
		var b strings.Builder
		w := csv.NewWriter(&b)
		w.Comma = '\t'
		n := 0
		for i := range lines {
			if lines[i].row < 0 {
				continue
			}
			var cells []string
			s := r.value.Get()
			all := p.Mode != SelectCells && (s.Has(p.Key(row(i))) || s.Len() == 0 && i == r.at.Get())
			for j, c := range columns {
				if all || inRange(i, j) {
					cells = append(cells, c.Value(row(i)))
				}
			}
			if len(cells) > 0 {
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
	// split puts the frozen cells into a box that stays in place, above the others.
	split := func(cells []ui.Node, head bool, state ui.StyleState) ui.Node {
		if frozen == 0 {
			return ui.Fragment(cells...)
		}
		b := ui.BoxProps{Part: "frozen", Style: ui.Style{Top: ui.Px(0), Bottom: ui.Px(0), Width: ui.Px(frozenWidth)}}
		if head {
			b.CSSClasses = []string{"head"}
			b.Style.Left = ui.Px(0)
			b.Style.Absolute = true
		} else {
			b = b.Sticks(r.handle)
		}
		return ui.Fragment(ui.BoxWithProps(ui.BoxProps{Style: ui.Style{Width: ui.Px(frozenWidth)}}), ui.Fragment(cells[frozen:]...),
			ui.Keyed("frozen", ui.BoxWithProps(b, ui.BoxWithProps(ui.BoxProps{Part: "frozenrow", State: state, Style: ui.Style{Width: ui.Px(frozenWidth)}}, cells[:frozen]...))))
	}
	// across is a line above or below the rows, which moves sideways with them.
	across := func(part string, cells []ui.Node) ui.Node {
		moving, still := cells, ui.Node(nil)
		if frozen > 0 {
			moving = append([]ui.Node{ui.BoxWithProps(ui.BoxProps{Style: ui.Style{Width: ui.Px(frozenWidth)}})}, cells[frozen:]...)
			still = ui.BoxWithProps(ui.BoxProps{Part: "frozen", CSSClasses: []string{"head"}, Style: ui.Style{Absolute: true, Left: ui.Px(0), Top: ui.Px(0), Bottom: ui.Px(0), Width: ui.Px(frozenWidth)}}, cells[:frozen]...)
		}
		return ui.BoxWithProps(ui.BoxProps{Part: part}.Follows(r.handle), ui.RowWithProps(ui.StackProps{Style: ui.Style{Width: ui.Px(total)}}, moving...), still)
	}

	move := func(i, dir int) bool {
		j := i + dir
		if j < 0 || j >= len(columns) || columns[i].Frozen != columns[j].Frozen {
			return false
		}
		ids := make([]string, 0, len(p.Columns))
		for _, c := range columns {
			ids = append(ids, c.id())
		}
		ids[i], ids[j] = ids[j], ids[i]
		for _, id := range l.Order { // hidden ones keep their place at the end
			if !slices.Contains(ids, id) {
				ids = append(ids, id)
			}
		}
		next := l
		next.Order = ids
		layout.Set(next)
		return true
	}
	var titles []ui.Node
	for i, c := range columns {
		id := c.id()
		var mark ui.Node
		if s := sort.Get(); s.Column == id {
			glyph := icons.ArrowUp
			if s.Descending {
				glyph = icons.ArrowDown
			}
			mark = icon(glyph, 12)
		}
		titles = append(titles, ui.Keyed(id, ui.BoxWithProps(ui.BoxProps{
			Part: "column", Style: cellStyle(c),
			OnPointerDown: func(e *ui.PointerEvent) {
				if e.Button == ui.ButtonPrimary && !p.FixedColumns {
					drag.Current.column, drag.Current.moved = id, false
				}
			},
			OnPointerMove: func(e *ui.PointerEvent) {
				if drag.Current.column != id {
					return
				}
				// Beyond half of the neighbor, the columns change places.
				if i > 0 && e.X < -width(columns[i-1])/2 && move(i, -1) ||
					i < len(columns)-1 && e.X > e.Width+width(columns[i+1])/2 && move(i, 1) {
					drag.Current.moved = true
				}
			},
			OnPointerUp: func(*ui.PointerEvent) { drag.Current.column = "" },
			OnClick: func(*ui.PointerEvent) {
				if c.NoSort || drag.Current.moved {
					drag.Current.moved = false
					return
				}
				// Ascending, descending, and back to the order of the data.
				next := Sorting{Column: id}
				if s := sort.Get(); s.Column == id {
					if next.Descending = !s.Descending; s.Descending {
						next = Sorting{}
					}
				}
				sort.Set(next)
			},
		}, ui.TextWithProps(ui.TextProps{MaxLines: 1}, c.Title), mark,
			ui.BoxWithProps(ui.BoxProps{
				Part: "resizer", Cursor: ui.CursorResizeHorizontal, Style: ui.Style{Absolute: true, Top: ui.Px(0), Bottom: ui.Px(0), Right: ui.Px(0), Width: ui.Px(7)},
				OnClick: func(e *ui.PointerEvent) { e.StopPropagation() },
				OnPointerDown: func(e *ui.PointerEvent) {
					drag.Current.width, drag.Current.start, drag.Current.from = id, e.WindowX, width(c)
					e.StopPropagation()
				},
				OnPointerMove: func(e *ui.PointerEvent) {
					if drag.Current.width != id {
						return
					}
					least := c.Min
					if least == 0 {
						least = 48
					}
					next := l
					next.Widths = maps.Clone(l.Widths)
					if next.Widths == nil {
						next.Widths = map[string]float64{}
					}
					next.Widths[id] = max(least, drag.Current.from+e.WindowX-drag.Current.start)
					layout.Set(next)
				},
				OnPointerUp: func(*ui.PointerEvent) { drag.Current.width = "" },
			}))))
	}
	var heads ui.Node
	if slices.ContainsFunc(columns, func(c *Column[T]) bool { return c.Group != "" }) {
		// One box per column keeps the split into frozen and other ones simple: the first of a
		// group is as wide as all of them, and the others have no width.
		cells := make([]ui.Node, len(columns))
		for i := 0; i < len(columns); {
			j, w := i, 0.0
			for ; j < len(columns) && columns[j].Group == columns[i].Group && columns[j].Frozen == columns[i].Frozen; j++ {
				w += width(columns[j])
			}
			cells[i] = ui.BoxWithProps(ui.BoxProps{Part: "heads", Style: ui.Style{Width: ui.Px(w)}}, ui.TextWithProps(ui.TextProps{MaxLines: 1}, columns[i].Group))
			i = j
		}
		heads = across("header", cells)
	}
	var search ui.Node
	if p.Filters {
		cells := make([]ui.Node, len(columns))
		for i, c := range columns {
			id := c.id()
			var field ui.Node
			if !c.NoFilter {
				field = ui.TextField(ui.TextFieldProps{Value: filters.Get()[id], Placeholder: "Filter", CSSClasses: []string{"gridfilter"}, OnChange: func(s string) {
					next := maps.Clone(filters.Get())
					next[id] = s
					filters.Set(next)
				}})
			}
			cells[i] = ui.Keyed(id, ui.BoxWithProps(ui.BoxProps{Part: "filter", Style: ui.Style{Width: ui.Px(width(c))}}, field))
		}
		search = across("filters", cells)
	}

	groupLine := func(g gridLine) ui.Node {
		glyph := icons.ChevronDown
		if closed.Get()[g.group] {
			glyph = icons.ChevronRight
		}
		cells := []ui.Node{}
		if slices.ContainsFunc(columns, func(c *Column[T]) bool { return c.Summary != nil }) {
			rows := make([]T, g.count)
			for i := range rows {
				rows[i] = p.Rows[order.rows[g.from+i]]
			}
			for _, c := range columns {
				s := ""
				if c.Summary != nil {
					s = c.Summary(rows)
				}
				cells = append(cells, ui.BoxWithProps(ui.BoxProps{Part: "cell", Style: cellStyle(c)}, ui.TextWithProps(ui.TextProps{MaxLines: 1}, s)))
			}
		}
		toggle := func() {
			next := maps.Clone(closed.Get())
			if next[g.group] {
				delete(next, g.group)
			} else {
				next[g.group] = true
			}
			closed.Set(next)
		}
		name := g.group
		if name == "" {
			name = "–"
		}
		return ui.BoxWithProps(ui.BoxProps{Part: "group", OnClick: func(*ui.PointerEvent) { toggle() }}, append(cells,
			ui.BoxWithProps(ui.BoxProps{Part: "grouptitle", Style: ui.Style{Top: ui.Px(0), Bottom: ui.Px(1)}}.Sticks(r.handle),
				icon(glyph, 14), ui.Text(name), text("muted", fmt.Sprint(g.count))))...)
	}

	edit := editing.Get()
	line := func(i int) ui.Node {
		if lines[i].row < 0 {
			return groupLine(lines[i])
		}
		t := row(i)
		cells := make([]ui.Node, len(columns))
		for j, c := range columns {
			b := ui.BoxProps{Part: "cell", Label: c.Title, Style: cellStyle(c), State: selected(inRange(i, j)), OnPointerDown: func(e *ui.PointerEvent) {
				column.Set(j)
				if p.Mode == SelectCells && e.Button == ui.ButtonPrimary {
					if !e.Mods.Has(ui.ModShift) {
						corner.Set([2]int{i, j})
					}
					drag.Current.cells = true
				}
			}}
			if p.Mode == SelectCells {
				b.OnPointerEnter = func(*ui.PointerEvent) {
					if drag.Current.cells {
						column.Set(j)
						r.at.Set(i)
					}
				}
				b.OnPointerUp = func(*ui.PointerEvent) { drag.Current.cells = false }
			}
			if i == r.at.Get() && j == at {
				b.CSSClasses = []string{"current"}
			}
			var content ui.Node
			switch {
			case edit.row == i && edit.column == j:
				b.CSSClasses = []string{"editing"}
				content = ui.TextField(ui.TextFieldProps{
					Value: edit.text, AutoFocus: true, Invalid: edit.problem != "", Style: ui.Style{Grow: 1}, CSSClasses: []string{"plain"},
					OnChange: func(s string) { editing.Set(gridEdit{i, j, s, ""}) },
					OnSubmit: func() { finish(true) }, OnBlur: func() { finish(true) },
				})
			case c.Cell != nil:
				content = c.Cell(t)
			default:
				b.Value = c.Value(t)
				content = ui.TextWithProps(ui.TextProps{MaxLines: 1}, b.Value)
			}
			cells[j] = ui.Keyed(c.id(), ui.BoxWithProps(b, content))
		}
		class := ""
		if i%2 == 1 {
			class = "odd"
		}
		on := selected(r.value.Get().Has(p.Key(t)))
		b := ui.BoxProps{Part: "row", CSSClasses: classes(class, nil), State: on, OnPointerDown: func(e *ui.PointerEvent) {
			if e.Button == ui.ButtonPrimary {
				if edit.row != i {
					r.pointer(i, e, draggable)
				}
			} else if !r.value.Get().Has(p.Key(t)) {
				r.at.Set(i)
				r.choose(i, false, false)
			}
		}}
		if draggable && edit.row != i {
			b.Drag, b.OnClick = d.source(i), func(*ui.PointerEvent) { r.released(i) }
		}
		if p.RowDrop != nil {
			b.Drop = p.RowDrop(t)
		}
		var line ui.Node
		if plain {
			line = d.line(i)
		}
		n := ui.BoxWithProps(b, split(cells, false, on), line)
		if p.Menu != nil {
			return ContextMenu(p.Menu(t), n)
		}
		return n
	}

	var content ui.Node
	switch {
	case p.Loading:
		content = ui.BoxWithProps(ui.BoxProps{Style: ui.Style{Padding: ui.Insets(12)}}, SkeletonText(6))
	case len(lines) == 0 && p.Empty != nil:
		content = p.Empty
	default:
		content = ui.VirtualList(ui.VirtualListProps{
			Count: len(lines), RowHeight: p.RowHeight, Handle: r.handle, Horizontal: true, ContentWidth: total,
			Key: func(i int) any {
				if lines[i].row < 0 {
					return "group " + lines[i].group
				}
				return p.Key(row(i))
			}, Row: line,
		})
	}
	var problem, summary ui.Node
	if edit.problem != "" {
		problem = part("problem", edit.problem)
	}
	if slices.ContainsFunc(columns, func(c *Column[T]) bool { return c.Summary != nil }) {
		rows := p.Rows
		if filterState != "" {
			rows = make([]T, len(order.rows))
			for i, k := range order.rows {
				rows[i] = p.Rows[k]
			}
		}
		cells := make([]ui.Node, len(columns))
		for i, c := range columns {
			s := ""
			if c.Summary != nil {
				s = c.Summary(rows)
			}
			cells[i] = ui.BoxWithProps(ui.BoxProps{Part: "cell", Style: cellStyle(c)}, ui.TextWithProps(ui.TextProps{MaxLines: 1}, s))
		}
		summary = across("summary", cells)
	}
	return ui.BoxWithProps(ui.BoxProps{
		Name: "datagrid", ID: p.ID, CSSClasses: p.CSSClasses, Composite: true, Focusable: true, Handle: grid, Style: p.Style, Drop: drop,
		OnFocus: func() {
			if r.at.Get() >= 0 {
				return
			}
			for i := range lines {
				if lines[i].row >= 0 {
					r.at.Set(i)
					corner.Set([2]int{i, at})
					return
				}
			}
		},
		OnKeyDown: func(e *ui.KeyEvent) {
			now := r.at.Get()
			show := func(c int) {
				column.Set(c)
				if columns[c].Frozen {
					return
				}
				from := 0.0
				for _, o := range columns[:c] {
					from += width(o)
				}
				x, y := r.handle.Position()
				if view, _ := r.handle.View(); from-frozenWidth < x {
					r.handle.ScrollTo(from-frozenWidth, y)
				} else if to := from + width(columns[c]); to > x+view {
					r.handle.ScrollTo(to-view, y)
				}
			}
			if edit.row < 0 && e.Mods.Has(ui.ModAlt) {
				return // such combinations belong to the application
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
			case e.Key == ui.KeyF2 && now >= 0 && now < len(lines):
				startEdit(now, at)
			case e.Key == ui.KeyC && e.Mods.Primary():
				copySelection()
				e.StopPropagation()
				return
			case p.Mode == SelectCells && e.Key == ui.KeyA && e.Mods.Primary():
				corner.Set([2]int{0, 0})
				column.Set(len(columns) - 1)
				r.at.Set(len(lines) - 1)
				e.StopPropagation()
				return
			case !r.keyDown(e):
				return // for somebody else
			}
			if !e.Mods.Has(ui.ModShift) {
				corner.Set([2]int{r.at.Get(), min(column.Get(), len(columns)-1)})
			}
			e.StopPropagation()
		},
	}, heads, across("header", titles), search, content, summary, problem)
}

// orderRows filters, sorts and groups the rows of a grid.
func orderRows[T any](data []T, columns []Column[T], filters map[string]string, filtered bool, s Sorting, unsorted bool, groupBy string, closed map[string]bool) (out gridOrder) {
	out.rows = make([]int, 0, len(data))
	type filter struct {
		value func(T) string
		text  string
	}
	var active []filter
	if filtered {
		for i := range columns {
			if f := strings.ToLower(strings.TrimSpace(filters[columns[i].id()])); f != "" {
				active = append(active, filter{columns[i].Value, f})
			}
		}
	}
next:
	for i := range data {
		for _, f := range active {
			if !strings.Contains(strings.ToLower(f.value(data[i])), f.text) {
				continue next
			}
		}
		out.rows = append(out.rows, i)
	}
	column := func(id string) *Column[T] {
		if i := slices.IndexFunc(columns, func(c Column[T]) bool { return c.id() == id }); i >= 0 && id != "" {
			return &columns[i]
		}
		return nil
	}
	if c := column(s.Column); c != nil && !unsorted {
		var compare func(a, b int) int
		if c.Compare != nil {
			compare = func(a, b int) int { return c.Compare(data[a], data[b]) }
		} else {
			texts := make([]string, len(data))
			for _, i := range out.rows {
				texts[i] = strings.ToLower(c.Value(data[i]))
			}
			compare = func(a, b int) int { return strings.Compare(texts[a], texts[b]) }
		}
		slices.SortStableFunc(out.rows, func(a, b int) int {
			if s.Descending {
				return compare(b, a)
			}
			return compare(a, b)
		})
	}

	g := column(groupBy)
	if g == nil {
		out.lines = make([]gridLine, len(out.rows))
		for i, k := range out.rows {
			out.lines[i].row = k
		}
		return out
	}
	names := make([]string, len(data))
	for _, i := range out.rows {
		names[i] = g.Value(data[i])
	}
	slices.SortStableFunc(out.rows, func(a, b int) int {
		// If the grid is sorted by the same column, the groups follow that.
		if s.Column == groupBy && s.Descending {
			a, b = b, a
		}
		if g.Compare != nil {
			if c := g.Compare(data[a], data[b]); c != 0 {
				return c
			}
		}
		return strings.Compare(names[a], names[b])
	})
	for i := 0; i < len(out.rows); {
		name := names[out.rows[i]]
		j := i
		for ; j < len(out.rows) && names[out.rows[j]] == name; j++ {
		}
		out.lines = append(out.lines, gridLine{row: -1, group: name, from: i, count: j - i})
		if !closed[name] {
			for _, k := range out.rows[i:j] {
				out.lines = append(out.lines, gridLine{row: k})
			}
		}
		i = j
	}
	return out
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
