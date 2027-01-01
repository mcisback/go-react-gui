package widgets

import (
	"slices"
	"time"

	"github.com/mcisback/go-react-gui/icons"
	"github.com/mcisback/go-react-gui/internal/trace"
	"github.com/mcisback/go-react-gui/ui"
)

// TreeProps configures a Tree. The nodes of the tree are described by keys, for example paths
// or IDs, and functions that say more about them. They are called only for what is visible.
type TreeProps[K comparable] struct {
	ID         string
	CSSClasses []string
	Roots      []K
	// Children returns the nodes inside of an open one. If they have to be loaded first,
	// start that here or in OnToggle, return nil, and pass new props later.
	Children func(K) []K
	// Branch reports whether a node can be opened, without having to know what is inside.
	Branch func(K) bool
	Label  func(K) string
	Icon   func(k K, open bool) *icons.Icon // may be nil
	// Row returns the content of a row instead of Label and Icon.
	Row func(k K, open bool) ui.Node

	Open     ui.Binding[Selection[K]] // the open nodes
	Default  []K                      // open at first
	OnToggle func(k K, open bool)

	// Checks shows a box in front of each node, for the nodes in Checked. A branch is checked
	// if all its visible children are.
	Checks  bool
	Checked ui.Binding[Selection[K]]

	Mode      SelectionMode
	Selection ui.Binding[Selection[K]]
	OnSelect  func(Selection[K])
	OnOpen    func(K) // Enter and double click on a leaf
	Menu      func(K) []MenuItem

	// OnMove lets the user drag nodes to another place in the tree, or move one among its siblings
	// with Alt and the arrow keys. A closed node opens when the user waits on it.
	OnMove func(keys []K, to TreePlace[K])
	// CanMove limits the places for OnMove. Without it, nodes can go between all others, and into
	// those that have children already. Nodes can never go into themselves.
	CanMove func(keys []K, to TreePlace[K]) bool
	// Drag lets the user drag nodes to other places than the tree. What arrives there is a []K with
	// the selected nodes, or the one under the pointer.
	Drag bool
	// OnTaken is called when another place took nodes that were dragged there, to remove them here.
	// It is not called if the user wanted a copy.
	OnTaken func(keys []K)
	// OnDrop is called when something from elsewhere is dropped.
	OnDrop func(e *ui.DropEvent, to TreePlace[K])
	// Accept says what OnDrop takes, and where. By default, that is a []K, so nodes of other trees,
	// in the same places as for OnMove.
	Accept func(e *ui.DropEvent, to TreePlace[K]) bool

	RowHeight float64 // 0 means 28
	Empty     ui.Node
	Style     ui.Style
}

// TreePlace is a place among the nodes of a Tree.
type TreePlace[K comparable] struct {
	// Parent is the node that contains the place.
	Parent K
	// Top tells that the place is among the roots, so there is no Parent.
	Top bool
	// Index is the place among the children of Parent, or among the roots. The nodes that are moved
	// do not count, so take them out first and insert them at Index then.
	Index int
	// Into tells that the user pointed at Parent itself, not at a place between its children. Index
	// is then behind the last one that is known.
	Into bool
}

// Tree shows a hierarchy. The right and left arrow keys open and close nodes, all other keys
// work as in a List. Only the visible rows are evaluated, so trees of any size are fine. Its
// name in stylesheets is "tree"; its parts are row and dropline. A row with something inside has the
// class "open" or "closed". While something would be dropped into a
// row, it has the class "into".
func Tree[K comparable](p TreeProps[K]) ui.Node { return ui.ComponentWithProps(tree[K], p) }

type treeRow[K comparable] struct {
	key    K
	depth  int
	branch bool
	open   bool
	parent int
}

func tree[K comparable](ctx ui.Context, p TreeProps[K]) ui.Node {
	if p.RowHeight == 0 {
		p.RowHeight = 28
	}
	open := ui.UseBinding(ctx, "open", p.Open, NewSelection(p.Default...), nil)
	marks := ui.UseBinding(ctx, "checked", p.Checked, Selection[K]{}, nil)
	branch := p.Branch
	if branch == nil {
		branch = func(k K) bool { return len(p.Children(k)) > 0 }
	}

	var rows []treeRow[K]
	var add func(keys []K, depth, parent int)
	add = func(keys []K, depth, parent int) {
		for _, k := range keys {
			r := treeRow[K]{key: k, depth: depth, branch: branch(k), parent: parent}
			r.open = r.branch && open.Get().Has(k)
			rows = append(rows, r)
			if r.open {
				add(p.Children(k), depth+1, len(rows)-1)
			}
		}
	}
	add(p.Roots, 0, -1)

	toggle := func(i int, on bool) {
		if r := rows[i]; r.branch && r.open != on {
			open.Set(open.Get().With(r.key, on))
			if p.OnToggle != nil {
				trace.Called("OnToggle", p.OnToggle)(r.key, on)
			}
		}
	}
	r := useRows(ctx, rowSelector[K]{
		mode: p.Mode, count: len(rows), height: p.RowHeight, key: func(i int) K { return rows[i].key },
		value: ui.UseBinding(ctx, "selection", p.Selection, Selection[K]{}, p.OnSelect),
		confirm: func(i int) {
			if rows[i].branch {
				toggle(i, !rows[i].open)
			} else if p.OnOpen != nil {
				trace.Called("OnOpen", p.OnOpen)(rows[i].key)
			}
		},
	})

	// The keyboard continues at what was dropped.
	dropped := ui.UseState(ctx, "dropped", []K(nil))
	if move := p.OnMove; move != nil {
		p.OnMove = func(keys []K, to TreePlace[K]) {
			dropped.Set(keys[:1])
			move(keys, to)
		}
	}
	if k := dropped.Get(); k != nil {
		now := slices.IndexFunc(rows, func(r treeRow[K]) bool { return r.key == k[0] })
		ui.UseEffect(ctx, "continue", func() func() {
			if now >= 0 {
				r.at.Set(now)
				dropped.Set(nil)
			}
			return nil
		}, ui.On(now))
	}
	d := useTreeDrag(ctx, &p, rows, branch, r.handle, func(k K) bool { return r.value.Get().Has(k) }, toggle)

	// state returns whether everything or something inside is checked.
	var state func(k K, depth int) (all, some bool)
	state = func(k K, depth int) (all, some bool) {
		var kids []K
		if depth < 64 && branch(k) {
			kids = p.Children(k)
		}
		if len(kids) == 0 {
			on := marks.Get().Has(k)
			return on, on
		}
		all = true
		for _, c := range kids {
			a, s := state(c, depth+1)
			all, some = all && a, some || s
		}
		return all, some
	}
	mark := func(k K, on bool) {
		next := NewSelection(marks.Get().Keys()...)
		var visit func(k K, depth int)
		visit = func(k K, depth int) {
			if on {
				next.keys[k] = true
			} else {
				delete(next.keys, k)
			}
			if depth < 64 && branch(k) {
				for _, c := range p.Children(k) {
					visit(c, depth+1)
				}
			}
		}
		visit(k, 0)
		marks.Set(next)
	}

	var content ui.Node
	if len(rows) == 0 && p.Empty != nil {
		content = p.Empty
	} else {
		label := func(t treeRow[K]) ui.Node {
			if p.Row != nil {
				return p.Row(t.key, t.open)
			}
			var glyph *icons.Icon
			if p.Icon != nil {
				glyph = p.Icon(t.key, t.open)
			}
			return ui.Fragment(icon(glyph, 16), ui.TextWithProps(ui.TextProps{MaxLines: 1}, p.Label(t.key)))
		}
		content = ui.VirtualList(ui.VirtualListProps{
			Count: len(rows), RowHeight: p.RowHeight, Handle: r.handle, Key: func(i int) any { return rows[i].key },
			Row: func(i int) ui.Node {
				t := rows[i]
				arrow := ui.BoxWithProps(ui.BoxProps{Style: ui.Style{Width: ui.Px(16)}})
				if t.branch {
					glyph := icons.ChevronRight
					if t.open {
						glyph = icons.ChevronDown
					}
					arrow = ui.BoxWithProps(ui.BoxProps{Part: "arrow", OnPointerDown: func(e *ui.PointerEvent) {
						toggle(i, !t.open)
						e.StopPropagation()
					}}, icon(glyph, 14))
				}
				var box ui.Node
				if p.Checks {
					all, some := state(t.key, 0)
					box = ui.Checkbox(ui.CheckProps{Checked: all, Indeterminate: some && !all, OnChange: func(bool) { mark(t.key, !all) }})
				}
				b := ui.BoxProps{
					Part: "row", State: selected(r.value.Get().Has(t.key)), Style: ui.Style{Padding: ui.Edges{Left: 4 + float64(t.depth)*16, Right: 8}},
					OnPointerDown: func(e *ui.PointerEvent) {
						if e.Button == ui.ButtonPrimary {
							r.pointer(i, e, p.Drag || p.OnMove != nil)
						} else if !r.value.Get().Has(t.key) {
							r.at.Set(i)
							r.choose(i, false, false)
						}
					},
					OnClick: func(*ui.PointerEvent) { r.released(i) },
					Drag:    d.source(i, func() ui.Node { return label(t) }),
				}
				if i == r.at.Get() {
					b.CSSClasses = []string{"current"}
				}
				if t.open {
					b.CSSClasses = append(b.CSSClasses, "open")
				} else if t.branch {
					b.CSSClasses = append(b.CSSClasses, "closed")
				}
				mark, into := d.mark(i)
				if into {
					b.CSSClasses = append(b.CSSClasses, "into")
				}
				row := ui.BoxWithProps(b, arrow, box, label(t), mark)
				if p.Menu != nil {
					return ContextMenu(p.Menu(t.key), row)
				}
				return row
			},
		})
	}
	return ui.BoxWithProps(ui.BoxProps{
		Name: "tree", ID: p.ID, CSSClasses: p.CSSClasses, Composite: true, Focusable: true, Style: p.Style, Drop: d.target(),
		OnFocus: func() {
			if r.at.Get() < 0 && len(rows) > 0 {
				r.at.Set(0)
			}
		},
		OnKeyDown: func(e *ui.KeyEvent) {
			now := min(r.at.Get(), len(rows)-1)
			switch {
			case now < 0:
			case e.Mods.Has(ui.ModAlt) && p.OnMove != nil && (e.Key == ui.KeyArrowUp || e.Key == ui.KeyArrowDown):
				if to := d.step(now, e.Key == ui.KeyArrowDown); to >= 0 {
					r.at.Set(to)
					r.handle.Reveal(float64(to)*p.RowHeight, float64(to+1)*p.RowHeight)
				}
				e.StopPropagation()
				return
			case e.Mods.Has(ui.ModAlt):
				return
			case e.Key == ui.KeyArrowRight:
				if t := rows[now]; t.branch && !t.open {
					toggle(now, true)
				} else if t.open && now+1 < len(rows) {
					r.moveTo(now+1, 0)
				}
				e.StopPropagation()
				return
			case e.Key == ui.KeyArrowLeft:
				if t := rows[now]; t.open {
					toggle(now, false)
				} else if t.parent >= 0 {
					r.moveTo(t.parent, 0)
				}
				e.StopPropagation()
				return
			case e.Key == ui.KeySpace && p.Checks:
				all, _ := state(rows[now].key, 0)
				mark(rows[now].key, !all)
				e.StopPropagation()
				return
			}
			if r.keyDown(e) {
				e.StopPropagation()
			}
		},
	}, content)
}

// treeDrag lets the user drag nodes within a tree, out of it, and other things into it.
type treeDrag[K comparable] struct {
	p      *TreeProps[K]
	rows   []treeRow[K]
	branch func(K) bool
	handle *ui.ScrollHandle
	chosen func(K) bool
	place  ui.State[treeMark[K]]
	drag   *ui.Ref[dragged[K]]
}

// treeMark is where something would be inserted, and how that is shown.
type treeMark[K comparable] struct {
	place TreePlace[K]
	row   int // in which the line is, or -1
	below bool
	depth int
}

func useTreeDrag[K comparable](ctx ui.Context, p *TreeProps[K], rows []treeRow[K], branch func(K) bool, handle *ui.ScrollHandle, chosen func(K) bool, toggle func(int, bool)) *treeDrag[K] {
	d := &treeDrag[K]{
		p: p, rows: rows, branch: branch, handle: handle, chosen: chosen,
		place: ui.UseState(ctx, "place", treeMark[K]{row: -1}), drag: ui.UseRef(ctx, "dragged", dragged[K]{}),
	}
	// Waiting on a closed node opens it.
	m := d.place.Get()
	closed := m.row >= 0 && m.place.Into && m.row < len(rows) && rows[m.row].branch && !rows[m.row].open
	latest := ui.UseRef(ctx, "toggle", toggle)
	latest.Current = toggle
	ui.UseEffect(ctx, "open after a while", func() func() {
		if !closed {
			return nil
		}
		t := time.AfterFunc(700*time.Millisecond, func() { ui.Dispatch(ctx, func() { latest.Current(m.row, true) }) })
		return func() { t.Stop() }
	}, ui.On(closed, m.place.Parent, m.row))
	return d
}

func (d *treeDrag[K]) source(i int, show func() ui.Node) *ui.DragSource {
	if !d.p.Drag && d.p.OnMove == nil {
		return nil
	}
	return &ui.DragSource{
		Data: func() any {
			keys := []K{d.rows[i].key}
			if d.chosen(d.rows[i].key) {
				keys = keys[:0]
				for j, r := range d.rows {
					// Those inside of others go along with them.
					if d.chosen(r.key) && !d.within(r.parent, d.chosen) {
						keys = append(keys, d.rows[j].key)
					}
				}
			}
			d.drag.Current = dragged[K]{items: keys}
			if d.p.Drag {
				return keys
			}
			return unmovable{}
		},
		Preview: func() ui.Node { return dragPreview(show(), len(d.drag.Current.items)) },
		OnEnd: func(r ui.DropResult) {
			was := d.drag.Current
			d.drag.Current = dragged[K]{}
			if r == ui.DropMoved && !was.landed && d.p.OnTaken != nil {
				trace.Called("OnTaken", d.p.OnTaken)(was.items)
			}
		},
	}
}

// within reports whether a row, or one around it, fulfills a condition.
func (d *treeDrag[K]) within(i int, is func(K) bool) bool {
	for ; i >= 0; i = d.rows[i].parent {
		if is(d.rows[i].key) {
			return true
		}
	}
	return false
}

func (d *treeDrag[K]) children(parent int) []K {
	if parent < 0 {
		return d.p.Roots
	}
	return d.p.Children(d.rows[parent].key)
}

// at returns the place before the child of a row at an index, or behind it.
func (d *treeDrag[K]) at(parent, index int, into bool) TreePlace[K] {
	place := TreePlace[K]{Top: parent < 0, Into: into}
	if parent >= 0 {
		place.Parent = d.rows[parent].key
	}
	place.Index = index
	for i, k := range d.children(parent) {
		if i < index && slices.Contains(d.drag.Current.items, k) {
			place.Index--
		}
	}
	return place
}

// beside returns the place before a row, or behind it and everything inside of it.
func (d *treeDrag[K]) beside(row int, after bool) TreePlace[K] {
	i := slices.Index(d.children(d.rows[row].parent), d.rows[row].key)
	if after {
		i++
	}
	return d.at(d.rows[row].parent, i, false)
}

// allowed reports whether something can be dropped at a place below a row.
func (d *treeDrag[K]) allowed(e *ui.DropEvent, parent int, place TreePlace[K]) bool {
	usual := !place.Into || d.branch(place.Parent)
	if keys := d.drag.Current.items; keys != nil {
		switch {
		case d.p.OnMove == nil || d.within(parent, func(k K) bool { return slices.Contains(keys, k) }):
			return false
		case d.p.CanMove != nil:
			return d.p.CanMove(keys, place)
		}
		return usual
	}
	switch {
	case d.p.OnDrop == nil:
		return false
	case d.p.Accept != nil:
		return d.p.Accept(e, place)
	}
	return ui.Accepts[[]K](e) && usual
}

// find returns where something would be dropped.
func (d *treeDrag[K]) find(e *ui.DropEvent) (m treeMark[K], ok bool) {
	x, y := d.handle.ContentAt(e.WindowX, e.WindowY)
	i := int(y / d.p.RowHeight)
	if i >= len(d.rows) || y < 0 {
		// Below the last row is the end of the roots.
		m = treeMark[K]{place: d.at(-1, len(d.p.Roots), false), row: len(d.rows) - 1, below: true}
		return m, d.allowed(e, -1, m.place)
	}
	r := d.rows[i]
	try := func(parent int, next treeMark[K]) bool {
		if ok = d.allowed(e, parent, next.place); ok {
			m = next
		}
		return ok
	}
	into := func() bool {
		return try(i, treeMark[K]{place: d.at(i, len(d.children(i)), true), row: i, depth: r.depth})
	}
	before := func() bool {
		return try(r.parent, treeMark[K]{place: d.beside(i, false), row: i, depth: r.depth})
	}
	after := func() bool {
		if r.open && i+1 < len(d.rows) && d.rows[i+1].parent == i {
			return try(i, treeMark[K]{place: d.at(i, 0, false), row: i, below: true, depth: r.depth + 1})
		}
		// Behind the last child of a node, the pointer chooses to which of the nodes around it the
		// place belongs.
		least := 0
		if i+1 < len(d.rows) {
			least = d.rows[i+1].depth
		}
		depth := max(min(least, r.depth), min(int((x-4)/16), r.depth))
		at := i
		for d.rows[at].depth > depth {
			at = d.rows[at].parent
		}
		return try(d.rows[at].parent, treeMark[K]{place: d.beside(at, true), row: i, below: true, depth: depth})
	}
	switch part := y/d.p.RowHeight - float64(i); {
	case part < 0.25:
		_ = before() || into()
	case part > 0.75:
		_ = after() || into()
	case part < 0.5:
		_ = into() || before()
	default:
		_ = into() || after()
	}
	return m, ok
}

// unchanged reports whether the dragged nodes are at a place already.
func (d *treeDrag[K]) unchanged(place TreePlace[K]) bool {
	keys := d.drag.Current.items
	list := d.p.Roots
	if !place.Top {
		list = d.p.Children(place.Parent)
	}
	for _, k := range keys {
		if !slices.Contains(list, k) {
			return false
		}
	}
	rest := slices.DeleteFunc(slices.Clone(list), func(k K) bool { return slices.Contains(keys, k) })
	return place.Index <= len(rest) && slices.Equal(slices.Insert(rest, place.Index, keys...), list)
}

func (d *treeDrag[K]) target() *ui.DropTarget {
	if d.p.OnMove == nil && d.p.OnDrop == nil {
		return nil
	}
	nowhere := treeMark[K]{row: -1}
	return &ui.DropTarget{
		Accept: func(e *ui.DropEvent) bool {
			if !e.Over {
				return d.drag.Current.items != nil && d.p.OnMove != nil || d.p.OnDrop != nil && (d.p.Accept != nil || ui.Accepts[[]K](e))
			}
			_, ok := d.find(e)
			return ok
		},
		OnOver: func(e *ui.DropEvent) {
			m, ok := d.find(e)
			if !ok || d.drag.Current.items != nil && d.unchanged(m.place) {
				m = nowhere
			}
			d.place.Set(m)
		},
		OnLeave: func() { d.place.Set(nowhere) },
		OnDrop: func(e *ui.DropEvent) {
			m, _ := d.find(e)
			keys := d.drag.Current.items
			if keys == nil {
				trace.Called("OnDrop", d.p.OnDrop)(e, m.place)
				return
			}
			d.drag.Current.landed = true
			if !d.unchanged(m.place) {
				trace.Called("OnMove", d.p.OnMove)(keys, m.place)
			}
		},
	}
}

// mark returns what a row shows about the place.
func (d *treeDrag[K]) mark(i int) (line ui.Node, into bool) {
	m := d.place.Get()
	if m.row != i {
		return nil, false
	}
	if m.place.Into {
		return nil, true
	}
	return dropLine(m.below, 4+float64(m.depth)*16), false
}

// step moves a node among its siblings and returns the row where it is then, or -1.
func (d *treeDrag[K]) step(row int, down bool) int {
	parent, k := d.rows[row].parent, d.rows[row].key
	list := d.children(parent)
	i := slices.Index(list, k)
	if down && i+1 >= len(list) || !down && i <= 0 {
		return -1
	}
	place := TreePlace[K]{Top: parent < 0, Index: i - 1}
	if parent >= 0 {
		place.Parent = d.rows[parent].key
	}
	if down {
		place.Index = i + 1
	}
	keys := []K{k}
	if d.p.CanMove != nil && !d.p.CanMove(keys, place) {
		return -1
	}
	// It goes past a sibling with everything inside of it.
	size := func(row int) int {
		n := 1
		for row+n < len(d.rows) && d.rows[row+n].depth > d.rows[row].depth {
			n++
		}
		return n
	}
	to := row
	if down {
		to += size(row + size(row))
	} else {
		for to--; d.rows[to].depth > d.rows[row].depth; to-- {
		}
	}
	trace.Called("OnMove", d.p.OnMove)(keys, place)
	return to
}
