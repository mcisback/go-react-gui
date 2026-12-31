package widgets

import (
	"github.com/mcisback/go-react-gui/icons"
	"github.com/mcisback/go-react-gui/ui"
)

// TreeProps configures a Tree. The nodes of the tree are described by keys, for example paths
// or IDs, and functions that say more about them. They are called only for what is visible.
type TreeProps[K comparable] struct {
	ID      string
	Classes []string
	Roots   []K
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
	RowHeight float64 // 0 means 28
	Empty     ui.Node
	Style     ui.Style
}

// Tree shows a hierarchy. The right and left arrow keys open and close nodes, all other keys
// work as in a List. Only the visible rows are evaluated, so trees of any size are fine. Its
// name in stylesheets is "tree"; its part is row.
func Tree[K comparable](p TreeProps[K]) ui.Node { return ui.ComponentWith(tree[K], p) }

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
				p.OnToggle(r.key, on)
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
				p.OnOpen(rows[i].key)
			}
		},
	})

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
		content = ui.VirtualList(ui.VirtualListProps{
			Count: len(rows), RowHeight: p.RowHeight, Handle: r.handle, Key: func(i int) any { return rows[i].key },
			Row: func(i int) ui.Node {
				t := rows[i]
				arrow := ui.Box(ui.BoxProps{Style: ui.Style{Width: ui.Px(16)}})
				if t.branch {
					glyph := icons.ChevronRight
					if t.open {
						glyph = icons.ChevronDown
					}
					arrow = ui.Box(ui.BoxProps{Part: "arrow", OnPointerDown: func(e *ui.PointerEvent) {
						toggle(i, !t.open)
						e.StopPropagation()
					}}, icon(glyph, 14))
				}
				var box ui.Node
				if p.Checks {
					all, some := state(t.key, 0)
					box = ui.Checkbox(ui.CheckProps{Checked: all, Indeterminate: some && !all, OnChange: func(bool) { mark(t.key, !all) }})
				}
				var label ui.Node
				if p.Row != nil {
					label = p.Row(t.key, t.open)
				} else {
					var glyph *icons.Icon
					if p.Icon != nil {
						glyph = p.Icon(t.key, t.open)
					}
					label = ui.Fragment(icon(glyph, 16), ui.TextWith(ui.TextProps{MaxLines: 1}, p.Label(t.key)))
				}
				b := ui.BoxProps{
					Part: "row", State: selected(r.value.Get().Has(t.key)), Style: ui.Style{Padding: ui.Edges{Left: 4 + float64(t.depth)*16, Right: 8}},
					OnPointerDown: func(e *ui.PointerEvent) {
						if e.Button == ui.ButtonPrimary {
							r.pointer(i, e)
						} else if !r.value.Get().Has(t.key) {
							r.at.Set(i)
							r.choose(i, false, false)
						}
					},
				}
				if i == r.at.Get() {
					b.Classes = []string{"current"}
				}
				row := ui.Box(b, arrow, box, label)
				if p.Menu != nil {
					return ContextMenu(p.Menu(t.key), row)
				}
				return row
			},
		})
	}
	return ui.Box(ui.BoxProps{
		Name: "tree", ID: p.ID, Classes: p.Classes, Composite: true, Focusable: true, Style: p.Style,
		OnFocus: func() {
			if r.at.Get() < 0 && len(rows) > 0 {
				r.at.Set(0)
			}
		},
		OnKeyDown: func(e *ui.KeyEvent) {
			now := min(r.at.Get(), len(rows)-1)
			switch {
			case now < 0:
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
