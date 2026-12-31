package widgets

import (
	"fmt"
	"math"
	"path/filepath"
	"slices"
	"strings"

	"github.com/mcisback/go-react-gui/icons"
	"github.com/mcisback/go-react-gui/internal/trace"
	"github.com/mcisback/go-react-gui/ui"
)

// dragged is what the user drags from a list at the moment.
type dragged[T any] struct {
	rows   []int
	items  []T
	landed bool // in the same list
}

// unmovable is the data of rows that can only be moved within their list. Nothing else accepts it.
type unmovable struct{}

// rowDrag lets the user drag rows within a list or table, out of it, and other things into it.
type rowDrag[T any] struct {
	count  int
	height float64 // of a row
	handle *ui.ScrollHandle
	item   func(i int) T
	fixed  func(i int) bool // cannot be dragged
	chosen func(i int) bool
	show   func(i int) ui.Node // at the pointer

	out     bool
	onMove  func(from, to int)
	accept  func(*ui.DropEvent) bool
	onDrop  func(*ui.DropEvent, int)
	onTaken func([]T)

	gap  ui.State[int] // between two rows, where something would be inserted, or -1
	drag *ui.Ref[dragged[T]]
}

func useRowDrag[T any](ctx ui.Context, d rowDrag[T]) *rowDrag[T] {
	d.gap = ui.UseState(ctx, "gap", -1)
	d.drag = ui.UseRef(ctx, "dragged", dragged[T]{})
	return &d
}

// source lets the user drag a row, together with the other selected ones.
func (d *rowDrag[T]) source(i int) *ui.DragSource {
	if !d.out && d.onMove == nil || d.fixed != nil && d.fixed(i) {
		return nil
	}
	return &ui.DragSource{
		Data: func() any {
			rows := []int{i}
			if d.chosen(i) {
				rows = rows[:0]
				for j := range d.count {
					if (d.fixed == nil || !d.fixed(j)) && d.chosen(j) {
						rows = append(rows, j)
					}
				}
			}
			items := make([]T, len(rows))
			for k, j := range rows {
				items[k] = d.item(j)
			}
			d.drag.Current = dragged[T]{rows: rows, items: items}
			if d.out {
				return items
			}
			return unmovable{}
		},
		Preview: func() ui.Node { return dragPreview(d.show(i), len(d.drag.Current.rows)) },
		OnEnd: func(r ui.DropResult) {
			was := d.drag.Current
			d.drag.Current = dragged[T]{}
			if r == ui.DropMoved && !was.landed && d.onTaken != nil {
				d.onTaken(was.items)
			}
		},
	}
}

// dragPreview shows what is dragged, with the number of things if there are several.
func dragPreview(content ui.Node, count int) ui.Node {
	if count < 2 {
		return ui.RowWithProps(ui.StackProps{Gap: 8, Align: ui.AlignCenter}, content)
	}
	return ui.RowWithProps(ui.StackProps{Gap: 8, Align: ui.AlignCenter}, content, Badge(fmt.Sprint(count), Info))
}

// target accepts rows of the same list, and what onDrop is for.
func (d *rowDrag[T]) target() *ui.DropTarget { return d.targetAt(d.gapAt) }

func (d *rowDrag[T]) targetAt(gapAt func(*ui.DropEvent) int) *ui.DropTarget {
	if d.onMove == nil && d.onDrop == nil {
		return nil
	}
	return &ui.DropTarget{
		Accept: func(e *ui.DropEvent) bool {
			if d.drag.Current.rows != nil {
				return d.onMove != nil
			}
			if d.onDrop == nil {
				return false
			}
			if d.accept == nil {
				return ui.Accepts[[]T](e)
			}
			return d.accept(e)
		},
		OnOver: func(e *ui.DropEvent) {
			gap := gapAt(e)
			if rows := d.drag.Current.rows; len(moves(rows, gap)) == 0 && rows != nil {
				gap = -1 // they are there already
			}
			d.gap.Set(gap)
		},
		OnLeave: func() { d.gap.Set(-1) },
		OnDrop: func(e *ui.DropEvent) {
			gap := gapAt(e)
			rows := d.drag.Current.rows
			if rows == nil {
				d.onDrop(e, gap)
				return
			}
			d.drag.Current.landed = true
			for _, m := range moves(rows, gap) {
				d.onMove(m[0], m[1])
			}
		},
	}
}

func (d *rowDrag[T]) gapAt(e *ui.DropEvent) int {
	_, y := d.handle.ContentAt(e.WindowX, e.WindowY)
	return max(0, min(int(math.Round(y/d.height)), d.count))
}

// line shows in a row that something would be inserted before it, or after the last one.
func (d *rowDrag[T]) line(i int) ui.Node {
	switch gap := d.gap.Get(); {
	case gap == i:
		return dropLine(false, 0)
	case gap == d.count && i == d.count-1:
		return dropLine(true, 0)
	}
	return nil
}

func dropLine(below bool, left float64) ui.Node {
	s := ui.Style{Absolute: true, Left: ui.Px(left), Right: ui.Px(0), Height: ui.Px(2)}
	if below {
		s.Bottom = ui.Px(0)
	} else {
		s.Top = ui.Px(0)
	}
	return ui.BoxWithProps(ui.BoxProps{Part: "dropline", Style: s})
}

// moves returns the steps, each from an index to another, that bring rows to a gap between rows
// without changing their order.
func moves(rows []int, gap int) (out [][2]int) {
	first := gap // where the first of them will be
	for _, r := range rows {
		if r < gap {
			first--
		}
	}
	// In this order, no step changes the places of those that follow.
	for i, r := range slices.Backward(rows) {
		if r < first+i {
			out = append(out, [2]int{r, first + i})
		}
	}
	for i, r := range rows {
		if r > first+i {
			out = append(out, [2]int{r, first + i})
		}
	}
	return out
}

// SortableProps configures a Sortable.
type SortableProps[T any, K comparable] struct {
	ID         string
	CSSClasses []string
	Items      []T
	Key        func(T) K // identifies an item
	// Item returns the content of an item, such as a card. It can have any size.
	Item func(T) ui.Node
	// Horizontal puts the items next to each other.
	Horizontal bool
	Gap        float64 // between the items; 0 means 8

	// OnMove lets the user change the order by dragging, or with Alt and the arrow keys. It
	// receives the old and the new index; see Move.
	OnMove func(from, to int)
	// Drag lets the user drag items to other places. What arrives there is a []T with one item.
	Drag bool
	// OnTaken is called when another place took an item that was dragged there, to remove it here. It
	// is not called if the user wanted a copy.
	OnTaken func(items []T)
	// OnDrop is called when something from elsewhere is dropped, with the index at which it belongs.
	OnDrop func(e *ui.DropEvent, at int)
	// Accept says what OnDrop takes. By default, that is a []T, so items of other lists.
	Accept func(e *ui.DropEvent) bool

	Empty ui.Node // shown if there are no items
	Style ui.Style
}

// Sortable shows items below or next to each other, which the user can put into another order, and drag
// to another Sortable or List. All items are evaluated. For long lists of rows with equal height, use a
// List.
//
// Its name in stylesheets is "sortable"; its parts are item and dropline.
func Sortable[T any, K comparable](p SortableProps[T, K]) ui.Node {
	return ui.ComponentWithProps(sortable[T, K], p)
}

func sortable[T any, K comparable](ctx ui.Context, p SortableProps[T, K]) ui.Node {
	if p.Gap == 0 {
		p.Gap = 8
	}
	d := useRowDrag(ctx, rowDrag[T]{
		count: len(p.Items), item: func(i int) T { return p.Items[i] }, chosen: func(int) bool { return false },
		out: p.Drag, onMove: p.OnMove, accept: p.Accept, onDrop: p.OnDrop, onTaken: p.OnTaken,
	})
	at := func(e *ui.DropEvent) int {
		for i, r := range e.Children() {
			if i == len(p.Items) {
				break
			}
			if p.Horizontal && e.X < r.X+r.W/2 || !p.Horizontal && e.Y < r.Y+r.H/2 {
				return i
			}
		}
		return len(p.Items)
	}
	target := d.targetAt(at)

	children := make([]ui.Node, 0, len(p.Items))
	for i, item := range p.Items {
		b := ui.BoxProps{Part: "item", Drag: d.source(i)}
		if b.Drag != nil {
			b.Drag.Preview = nil // a picture of the item
		}
		if p.OnMove != nil {
			b.Focusable = true
			back, forward := ui.KeyArrowUp, ui.KeyArrowDown
			if p.Horizontal {
				back, forward = ui.KeyArrowLeft, ui.KeyArrowRight
			}
			b.OnKeyDown = func(e *ui.KeyEvent) {
				to := i
				switch {
				case !e.Mods.Has(ui.ModAlt):
					return
				case e.Key == back:
					to--
				case e.Key == forward:
					to++
				default:
					return
				}
				if e.StopPropagation(); to >= 0 && to < len(p.Items) {
					trace.Called("OnMove", p.OnMove)(i, to)
				}
			}
		}
		var line ui.Node
		if gap := d.gap.Get(); gap == i || gap == len(p.Items) && i == gap-1 {
			line = p.line(gap > i)
		}
		children = append(children, ui.Keyed(p.Key(item), ui.BoxWithProps(b, p.Item(item), line)))
	}
	if len(p.Items) == 0 {
		children = append(children, p.Empty)
	}
	style := p.Style
	style.Gap = p.Gap
	b := ui.BoxProps{Name: "sortable", ID: p.ID, CSSClasses: p.CSSClasses, Composite: true, Style: style, Drop: target}
	if p.Horizontal {
		b.Style.Direction = ui.DirectionRow
	}
	return ui.BoxWithProps(b, children...)
}

// line is in the middle between two items.
func (p *SortableProps[T, K]) line(after bool) ui.Node {
	const width = 2
	away := ui.Px(-(p.Gap + width) / 2)
	s := ui.Style{Absolute: true}
	switch {
	case p.Horizontal && after:
		s.Top, s.Bottom, s.Right, s.Width = ui.Px(0), ui.Px(0), away, ui.Px(width)
	case p.Horizontal:
		s.Top, s.Bottom, s.Left, s.Width = ui.Px(0), ui.Px(0), away, ui.Px(width)
	case after:
		s.Left, s.Right, s.Bottom, s.Height = ui.Px(0), ui.Px(0), away, ui.Px(width)
	default:
		s.Left, s.Right, s.Top, s.Height = ui.Px(0), ui.Px(0), away, ui.Px(width)
	}
	return ui.BoxWithProps(ui.BoxProps{Part: "dropline", Style: s})
}

// FileDropProps configures a FileDrop.
type FileDropProps struct {
	ID         string
	CSSClasses []string
	Text       string      // by default "Drop a file here" or "Drop files here"
	Hint       string      // below, for example what kind of files; by default the Extensions
	Icon       *icons.Icon // by default an arrow
	// Extensions limits what is accepted, such as "png" and "jpg". Without them, everything is, also
	// folders.
	Extensions []string
	// Multiple accepts more than one file at a time.
	Multiple bool
	Disabled bool
	// OnFiles receives the paths. The files stay where they are.
	OnFiles func(paths []string)
	Style   ui.Style
}

// FileDrop is an area onto which the user drops files from the Finder, the Explorer or another file
// manager. A click, Enter or Space opens a dialog for choosing them instead.
//
// Its name in stylesheets is "filedrop"; its parts are icon, text, hint and problem. While files are over
// it, it is :drop-over, and as soon as they are over the window, :drop-ready.
func FileDrop(p FileDropProps) ui.Node { return ui.ComponentWithProps(fileDrop, p) }

func fileDrop(ctx ui.Context, p FileDropProps) ui.Node {
	window := ui.UseWindow(ctx)
	problem := ui.UseState(ctx, "problem", "")
	kinds := make([]string, len(p.Extensions))
	for i, x := range p.Extensions {
		kinds[i] = strings.ToUpper(strings.TrimPrefix(x, "."))
	}
	names := strings.Join(kinds, ", ")
	if n := len(kinds); n > 1 {
		names = strings.Join(kinds[:n-1], ", ") + " or " + kinds[n-1]
	}
	if p.Hint == "" {
		p.Hint = names
	}
	if p.Icon == nil {
		p.Icon = icons.Upload
	}
	if p.Text == "" {
		p.Text = "Drop a file here"
		if p.Multiple {
			p.Text = "Drop files here"
		}
	}
	take := func(paths []string) {
		var good []string
		for _, f := range paths {
			if len(kinds) == 0 || slices.Contains(kinds, strings.ToUpper(strings.TrimPrefix(filepath.Ext(f), "."))) {
				good = append(good, f)
			}
		}
		switch {
		case len(good) < len(paths):
			problem.Set("Only " + names + " can be used here.")
		case len(good) > 1 && !p.Multiple:
			problem.Set("Only one file can be used here.")
			return
		default:
			problem.Set("")
		}
		if len(good) > 0 && p.OnFiles != nil {
			trace.Called("OnFiles", p.OnFiles)(good)
		}
	}
	choose := func() {
		d := ui.FileDialog{Multiple: p.Multiple}
		if len(p.Extensions) > 0 {
			f := ui.FileFilter{Name: names}
			for _, x := range p.Extensions {
				f.Extensions = append(f.Extensions, strings.TrimPrefix(x, "."))
			}
			d.Filters = []ui.FileFilter{f}
		}
		window.ShowFileDialog(d, func(paths []string, err error) {
			switch {
			case err != nil:
				problem.Set("Files cannot be chosen: " + err.Error())
			case len(paths) > 0:
				take(paths)
			}
		})
	}
	return ui.BoxWithProps(ui.BoxProps{
		Name: "filedrop", ID: p.ID, CSSClasses: p.CSSClasses, Composite: true, Style: p.Style, Focusable: true, Disabled: p.Disabled,
		Drop: ui.DropFiles(func(paths []string, _ *ui.DropEvent) { take(paths) }), OnClick: func(e *ui.PointerEvent) { e.StopPropagation(); choose() },
	}, icon(p.Icon, 26), part("text", p.Text), when(p.Hint != "", part("hint", p.Hint)), when(problem.Get() != "", part("problem", problem.Get())))
}
