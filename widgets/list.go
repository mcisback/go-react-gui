package widgets

import (
	"slices"

	"github.com/mcisback/go-react-gui/internal/trace"
	"github.com/mcisback/go-react-gui/ui"
)

// SelectionMode says how many rows can be selected.
type SelectionMode uint8

// Selection modes.
const (
	SelectNone SelectionMode = iota
	SelectOne
	// SelectMany selects several rows with Ctrl or ⌘ and Shift, as in a file manager.
	SelectMany
	// SelectCells selects a rectangle of cells with Shift or by dragging. It is only for
	// DataGrid.
	SelectCells
)

// Selection is a set of selected rows, by their keys.
type Selection[K comparable] struct {
	keys map[K]bool
}

// NewSelection returns a selection of some keys.
func NewSelection[K comparable](keys ...K) Selection[K] {
	s := Selection[K]{map[K]bool{}}
	for _, k := range keys {
		s.keys[k] = true
	}
	return s
}

// Has reports whether a key is selected.
func (s Selection[K]) Has(k K) bool { return s.keys[k] }

// Len returns the number of selected keys.
func (s Selection[K]) Len() int { return len(s.keys) }

// Keys returns the selected keys in no particular order.
func (s Selection[K]) Keys() []K {
	out := make([]K, 0, len(s.keys))
	for k := range s.keys {
		out = append(out, k)
	}
	return out
}

// With returns the selection with a key added or removed.
func (s Selection[K]) With(k K, on bool) Selection[K] {
	next := make(map[K]bool, len(s.keys)+1)
	for o := range s.keys {
		next[o] = true
	}
	if on {
		next[k] = true
	} else {
		delete(next, k)
	}
	return Selection[K]{next}
}

// rowSelector contains what lists, grids and trees have in common: a current row and a
// selection, changed with the pointer and the keyboard.
type rowSelector[K comparable] struct {
	mode    SelectionMode
	count   int
	height  float64
	key     func(int) K
	skip    func(int) bool
	value   ui.Binding[Selection[K]]
	at      ui.State[int]
	anchor  *ui.Ref[int]
	later   *ui.Ref[int] // to be selected when the button is released, or -1
	handle  *ui.ScrollHandle
	confirm func(int) // Enter and double click
}

func useRows[K comparable](ctx ui.Context, r rowSelector[K]) rowSelector[K] {
	r.at = ui.UseState(ctx, "row", -1)
	r.anchor = ui.UseRef(ctx, "anchor", 0)
	r.later = ui.UseRef(ctx, "later", -1)
	if r.handle == nil {
		r.handle = ui.UseScroll(ctx, "row scroll")
	}
	return r
}

func (r *rowSelector[K]) moveTo(i int, mods ui.Modifiers) {
	r.at.Set(i)
	r.handle.Reveal(float64(i)*r.height, float64(i+1)*r.height)
	if r.mode != SelectNone && !(r.mode == SelectMany && mods.Primary()) {
		r.choose(i, mods.Has(ui.ModShift), false)
	}
}

func (r *rowSelector[K]) choose(i int, span, toggle bool) {
	if i < 0 || i >= r.count || r.skip != nil && r.skip(i) {
		return
	}
	switch {
	case r.mode == SelectNone:
	case r.mode == SelectMany && span:
		next := NewSelection[K]()
		for j := min(i, r.anchor.Current); j <= max(i, r.anchor.Current) && j < r.count; j++ {
			if r.skip == nil || !r.skip(j) {
				next.keys[r.key(j)] = true
			}
		}
		r.value.Set(next)
	case r.mode == SelectMany && toggle:
		k := r.key(i)
		r.value.Set(r.value.Get().With(k, !r.value.Get().Has(k)))
		r.anchor.Current = i
	default:
		r.anchor.Current = i
		if s := r.value.Get(); s.Len() != 1 || !s.Has(r.key(i)) {
			r.value.Set(NewSelection(r.key(i)))
		}
	}
}

// pointer handles a press. If the row can be dragged and is one of several selected ones, the others
// stay selected until released decides otherwise.
func (r *rowSelector[K]) pointer(i int, e *ui.PointerEvent, draggable bool) {
	r.at.Set(i)
	if r.later.Current = -1; draggable && e.Mods == 0 && r.value.Get().Len() > 1 && r.value.Get().Has(r.key(i)) {
		r.later.Current = i
		return
	}
	r.choose(i, e.Mods.Has(ui.ModShift), e.Mods.Primary())
	if e.Clicks == 2 && r.confirm != nil {
		r.confirm(i)
	}
}

// released handles a click, which does not happen if the row was dragged.
func (r *rowSelector[K]) released(i int) {
	if r.later.Current == i {
		r.choose(i, false, false)
	}
	r.later.Current = -1
}

// keyDown handles the keys for moving and selecting. It reports whether it did.
func (r *rowSelector[K]) keyDown(e *ui.KeyEvent) bool {
	now := min(r.at.Get(), r.count-1)
	_, view := r.handle.View()
	if i, ok := step(e, now, r.count, max(1, int(view/r.height)-1), r.skip); ok {
		if r.count > 0 {
			r.moveTo(i, e.Mods)
		}
		return true
	}
	switch {
	case e.Key == ui.KeyA && e.Mods.Primary() && r.mode == SelectMany:
		all := NewSelection[K]()
		for i := range r.count {
			if r.skip == nil || !r.skip(i) {
				all.keys[r.key(i)] = true
			}
		}
		r.value.Set(all)
	case e.Key == ui.KeySpace && now >= 0:
		r.choose(now, false, r.mode == SelectMany)
	case (e.Key == ui.KeyEnter || e.Key == ui.KeyNumpadEnter) && now >= 0 && r.confirm != nil:
		r.confirm(now)
	default:
		return false
	}
	return true
}

// ListProps configures a List.
type ListProps[T any, K comparable] struct {
	ID         string
	CSSClasses []string
	Items      []T
	Key        func(T) K // identifies an item
	// Row returns the content of a row.
	Row       func(T) ui.Node
	RowHeight float64 // 0 means 36
	Disabled  func(T) bool

	Mode      SelectionMode
	Selection ui.Binding[Selection[K]]
	OnSelect  func(Selection[K])
	// OnOpen is called for Enter and double clicks.
	OnOpen func(T)
	// Menu returns the context menu of an item.
	Menu func(T) []MenuItem
	// OnMove lets the user change the order by dragging, or with Alt and the arrow keys. It
	// receives the old and the new index; see Move. If several rows are selected, it is called for
	// each of them.
	OnMove func(from, to int)
	// Drag lets the user drag rows to other places. What arrives there is a []T with the selected
	// items, or the one under the pointer.
	Drag bool
	// OnTaken is called when another place took items that were dragged there, to remove them here.
	// It is not called if the user wanted a copy.
	OnTaken func(items []T)
	// OnDrop is called when something from elsewhere is dropped, with the index at which it belongs.
	OnDrop func(e *ui.DropEvent, at int)
	// Accept says what OnDrop takes. By default, that is a []T, so rows of other lists.
	Accept func(e *ui.DropEvent) bool
	// RowDrop lets a row itself accept something, such as a folder that takes files. It returns nil
	// for rows that do not.
	RowDrop func(T) *ui.DropTarget

	Loading bool
	Empty   ui.Node // shown if there are no items
	Handle  *ui.ScrollHandle
	Style   ui.Style
}

// List shows any number of items below each other; only the visible ones are evaluated. The
// arrow keys, Page Up and Page Down, Home and End move, with Shift they select several, and
// Space selects one. Its name in stylesheets is "list"; its parts are row, which can be :selected,
// and has the class "current" where the keyboard is, and dropline, which shows where something
// would be inserted.
func List[T any, K comparable](p ListProps[T, K]) ui.Node {
	return ui.ComponentWithProps(list[T, K], p)
}

func list[T any, K comparable](ctx ui.Context, p ListProps[T, K]) ui.Node {
	if p.RowHeight == 0 {
		p.RowHeight = 36
	}
	r := useRows(ctx, rowSelector[K]{
		mode: p.Mode, count: len(p.Items), height: p.RowHeight, handle: p.Handle, key: func(i int) K { return p.Key(p.Items[i]) },
		value: ui.UseBinding(ctx, "selection", p.Selection, Selection[K]{}, p.OnSelect),
	})
	if p.Disabled != nil {
		r.skip = func(i int) bool { return p.Disabled(p.Items[i]) }
	}
	if p.OnOpen != nil {
		r.confirm = func(i int) { trace.Called("OnOpen", p.OnOpen)(p.Items[i]) }
	}
	d := useRowDrag(ctx, rowDrag[T]{
		count: len(p.Items), height: p.RowHeight, handle: r.handle, item: func(i int) T { return p.Items[i] },
		fixed: r.skip, chosen: func(i int) bool { return r.value.Get().Has(p.Key(p.Items[i])) }, show: func(i int) ui.Node { return p.Row(p.Items[i]) },
		out: p.Drag, onMove: p.OnMove, accept: p.Accept, onDrop: p.OnDrop, onTaken: p.OnTaken,
	})
	if p.OnMove != nil {
		d.onMove = func(from, to int) {
			r.at.Set(to)
			trace.Called("OnMove", p.OnMove)(from, to)
		}
	}
	move := func(from, to int) {
		if to >= 0 && to < len(p.Items) && from != to {
			r.at.Set(to)
			trace.Called("OnMove", p.OnMove)(from, to)
			r.handle.Reveal(float64(to)*p.RowHeight, float64(to+1)*p.RowHeight)
		}
	}
	var content ui.Node
	switch {
	case p.Loading:
		content = ui.BoxWithProps(ui.BoxProps{Style: ui.Style{Padding: ui.Insets(12)}}, SkeletonText(4))
	case len(p.Items) == 0 && p.Empty != nil:
		content = p.Empty
	default:
		content = ui.VirtualList(ui.VirtualListProps{
			Count: len(p.Items), RowHeight: p.RowHeight, Handle: r.handle, Key: func(i int) any { return p.Key(p.Items[i]) },
			Row: func(i int) ui.Node {
				item := p.Items[i]
				b := ui.BoxProps{
					Part: "row", State: selected(r.value.Get().Has(p.Key(item))), Disabled: r.skip != nil && r.skip(i), Drag: d.source(i),
					OnPointerDown: func(e *ui.PointerEvent) {
						if e.Button == ui.ButtonPrimary {
							r.pointer(i, e, p.Drag || p.OnMove != nil)
						} else if !r.value.Get().Has(p.Key(item)) {
							r.at.Set(i)
							r.choose(i, false, false)
						}
					},
					OnClick: func(*ui.PointerEvent) { r.released(i) },
				}
				if i == r.at.Get() {
					b.CSSClasses = []string{"current"}
				}
				if p.RowDrop != nil {
					b.Drop = p.RowDrop(item)
				}
				row := ui.BoxWithProps(b, p.Row(item), d.line(i))
				if p.Menu != nil {
					return ContextMenu(p.Menu(item), row)
				}
				return row
			},
		})
	}
	return ui.BoxWithProps(ui.BoxProps{
		Name: "list", ID: p.ID, CSSClasses: p.CSSClasses, Composite: true, Focusable: true, Style: p.Style, Drop: d.target(),
		OnFocus: func() {
			if r.at.Get() < 0 && len(p.Items) > 0 {
				r.at.Set(0)
			}
		},
		OnKeyDown: func(e *ui.KeyEvent) {
			if now := r.at.Get(); p.OnMove != nil && e.Mods.Has(ui.ModAlt) && now >= 0 && (e.Key == ui.KeyArrowUp || e.Key == ui.KeyArrowDown) {
				d := 1
				if e.Key == ui.KeyArrowUp {
					d = -1
				}
				move(now, now+d)
				e.StopPropagation()
				return
			}
			if r.keyDown(e) {
				e.StopPropagation()
			}
		},
	}, content)
}

// Move returns the items with one of them at another place, for ListProps.OnMove.
func Move[T any](items []T, from, to int) []T {
	out := slices.Delete(slices.Clone(items), from, from+1)
	return slices.Insert(out, to, items[from])
}
