package widgets

import (
	"fmt"
	"slices"

	"github.com/mcisback/go-react-gui/icons"
	"github.com/mcisback/go-react-gui/internal/trace"
	"github.com/mcisback/go-react-gui/ui"
)

// TabItem is a page of Tabs.
type TabItem struct {
	ID       string // by default the label
	Label    string
	Icon     *icons.Icon
	Badge    string
	Disabled bool
	Closable bool // shows a button that calls TabsProps.OnClose
	// Content is what the tab shows. Pass components, which are only evaluated while the tab
	// is visible, or was before with Keep.
	Content ui.Node
}

func (t TabItem) id() string {
	if t.ID != "" {
		return t.ID
	}
	return t.Label
}

// TabsProps configures Tabs.
type TabsProps struct {
	ID         string
	CSSClasses []string
	Items      []TabItem
	Value      ui.Binding[string] // ID of the visible tab
	Default    string             // by default the first one
	// Vertical puts the tabs at the side.
	Vertical bool
	// Keep leaves the pages that were visible before in place, so that they keep their
	// state. Without it, a page starts anew each time.
	Keep     bool
	OnChange func(string)
	OnClose  func(id string)
	// OnMove lets the user reorder the tabs by dragging. It receives the old and new index.
	OnMove func(from, to int)
}

// Tabs shows one of several pages. The arrow keys, Home and End change between them. Its name
// in stylesheets is "tabs"; its parts are list and panel, and each tab is a "tab".
func Tabs(p TabsProps) ui.Node { return ui.ComponentWithProps(tabs, p) }

func tabs(ctx ui.Context, p TabsProps) ui.Node {
	if p.Default == "" && len(p.Items) > 0 {
		p.Default = p.Items[0].id()
	}
	v := ui.UseBinding(ctx, "value", p.Value, p.Default, p.OnChange)
	seen := ui.UseRef(ctx, "seen", map[string]bool{})
	drag := ui.UseRef(ctx, "drag", -1)
	now := slices.IndexFunc(p.Items, func(t TabItem) bool { return t.id() == v.Get() })
	if now < 0 && len(p.Items) > 0 {
		now = 0 // the visible one was closed
	}
	var list, pages []ui.Node
	for i, t := range p.Items {
		id := t.id()
		on := i == now
		if on {
			seen.Current[id] = true
		}
		list = append(list, ui.Keyed(id, ui.BoxWithProps(ui.BoxProps{
			Name: "tab", State: selected(on), Disabled: t.Disabled,
			OnPointerDown: func(e *ui.PointerEvent) {
				if e.Button == ui.ButtonPrimary && !t.Disabled {
					v.Set(id)
					drag.Current = i
				}
			},
			OnPointerUp: func(e *ui.PointerEvent) {
				if e.Button == ui.ButtonMiddle && t.Closable && p.OnClose != nil {
					trace.Called("OnClose", p.OnClose)(id)
				}
				drag.Current = -1
			},
			OnPointerMove: func(e *ui.PointerEvent) {
				// Beyond half of the neighbor, the tabs change places.
				if p.OnMove == nil || drag.Current != i {
					return
				}
				at, length := e.X, e.Width
				if p.Vertical {
					at, length = e.Y, e.Height
				}
				if at < -length/2 && i > 0 {
					drag.Current = i - 1
					trace.Called("OnMove", p.OnMove)(i, i-1)
				} else if at > length*1.5 && i < len(p.Items)-1 {
					drag.Current = i + 1
					trace.Called("OnMove", p.OnMove)(i, i+1)
				}
			},
		}, icon(t.Icon, 16), ui.Text(t.Label), when(t.Badge != "", Badge(t.Badge, Neutral)),
			when(t.Closable && p.OnClose != nil, closeButton(func() { trace.Called("OnClose", p.OnClose)(id) })))))
		switch {
		case on:
			pages = append(pages, ui.Keyed(id, partOf("panel", t.Content)))
		case p.Keep && seen.Current[id]:
			pages = append(pages, ui.Keyed(id, ui.BoxWithProps(ui.BoxProps{Part: "panel", CSSClasses: []string{"hidden"}}, t.Content)))
		}
	}
	class := ""
	if p.Vertical {
		class = "vertical"
	}
	move := func(from, dir int) {
		for i := from; i >= 0 && i < len(p.Items); i += dir {
			if !p.Items[i].Disabled {
				v.Set(p.Items[i].id())
				return
			}
		}
	}
	return ui.BoxWithProps(ui.BoxProps{Name: "tabs", ID: p.ID, CSSClasses: classes(class, p.CSSClasses), Composite: true},
		ui.BoxWithProps(ui.BoxProps{Part: "list", CSSClasses: classes(class, nil), Focusable: true, OnKeyDown: func(e *ui.KeyEvent) {
			switch e.Key {
			case ui.KeyArrowLeft, ui.KeyArrowUp:
				move(now-1, -1)
			case ui.KeyArrowRight, ui.KeyArrowDown:
				move(now+1, 1)
			case ui.KeyHome:
				move(0, 1)
			case ui.KeyEnd:
				move(len(p.Items)-1, -1)
			case ui.KeyDelete:
				if t := p.Items[now]; t.Closable && p.OnClose != nil {
					trace.Called("OnClose", p.OnClose)(t.id())
				}
			default:
				return
			}
			e.StopPropagation()
		}}, list...), ui.Fragment(pages...))
}

// Crumb is a step of a Breadcrumb.
type Crumb struct {
	Label   string
	Icon    *icons.Icon
	OnClick func()
}

// Breadcrumb shows where the user is in a hierarchy. The last step is the current one. If
// there are more than max steps, and max is not 0, those in the middle are in a menu. Its name
// in stylesheets is "breadcrumb".
func Breadcrumb(max int, crumbs ...Crumb) ui.Node {
	var hidden []MenuItem
	if max > 2 && len(crumbs) > max {
		cut := len(crumbs) - max + 1
		for _, c := range crumbs[1 : 1+cut] {
			hidden = append(hidden, MenuItem{Command: Command{Label: c.Label, Icon: c.Icon, Run: c.OnClick}})
		}
		crumbs = append([]Crumb{crumbs[0]}, crumbs[1+cut:]...)
	}
	var out []ui.Node
	arrow := func() ui.Node {
		return ui.Icon(ui.IconProps{Icon: icons.ChevronRight, Size: 12, CSSClasses: []string{"muted"}})
	}
	for i, c := range crumbs {
		if i > 0 {
			out = append(out, arrow())
		}
		if i == 1 && len(hidden) > 0 {
			out = append(out, MenuButton(MenuButtonProps{Variant: ui.Ghost, CSSClasses: []string{"icon-button", "close"}, Icon: icons.More, Items: hidden}), arrow())
		}
		if i == len(crumbs)-1 || c.OnClick == nil {
			out = append(out, icon(c.Icon, 14), ui.TextWithProps(ui.TextProps{CSSClasses: []string{"current"}}, c.Label))
			continue
		}
		out = append(out, ui.ButtonWithProps(ui.ButtonProps{Variant: ui.Link, OnClick: c.OnClick}, icon(c.Icon, 14), ui.Text(c.Label)))
	}
	return ui.BoxWithProps(ui.BoxProps{Name: "breadcrumb"}, out...)
}

// PaginationProps configures a Pagination.
type PaginationProps struct {
	ID         string
	CSSClasses []string
	Pages      int
	Value      ui.Binding[int] // beginning with 0
	OnChange   func(int)
}

// Pagination chooses one of several pages of a list. Its name in stylesheets is "pagination".
func Pagination(p PaginationProps) ui.Node { return ui.ComponentWithProps(pagination, p) }

func pagination(ctx ui.Context, p PaginationProps) ui.Node {
	v := ui.UseBinding(ctx, "value", p.Value, 0, p.OnChange)
	now := max(0, min(v.Get(), p.Pages-1))
	arrow := func(i *icons.Icon, to int) ui.Node {
		label := "Next"
		if to < now {
			label = "Previous"
		}
		return ui.ButtonWithProps(ui.ButtonProps{Variant: ui.Ghost, CSSClasses: []string{"icon-button"}, Label: label, Disabled: to < 0 || to >= p.Pages, OnClick: func() { v.Set(to) }}, icon(i, 16))
	}
	out := []ui.Node{arrow(icons.ChevronLeft, now-1)}
	last := -1
	for i := range p.Pages {
		// The first, the last, and those around the current one.
		if i != 0 && i != p.Pages-1 && (i < now-1 || i > now+1) && !(p.Pages <= 7) {
			continue
		}
		if i > last+1 {
			out = append(out, text("muted", "…"))
		}
		last = i
		out = append(out, ui.Keyed(i, ui.ButtonWithProps(ui.ButtonProps{Variant: ui.Ghost, State: selected(i == now), Text: fmt.Sprint(i + 1), OnClick: func() { v.Set(i) }})))
	}
	return ui.BoxWithProps(ui.BoxProps{Name: "pagination", ID: p.ID, CSSClasses: p.CSSClasses}, append(out, arrow(icons.ChevronRight, now+1))...)
}

// NavItem is an entry of a NavList.
type NavItem struct {
	ID       string // by default the label
	Label    string
	Icon     *icons.Icon
	Badge    string
	Disabled bool
	Items    []NavItem // nested entries, which can be hidden
	Title    bool      // a title between entries instead of an entry
}

func (n NavItem) id() string {
	if n.ID != "" {
		return n.ID
	}
	return n.Label
}

// NavListProps configures a NavList.
type NavListProps struct {
	ID         string
	CSSClasses []string
	Items      []NavItem
	Value      ui.Binding[string] // ID of the current entry
	Default    string
	// Compact shows only icons, with the labels as tooltips.
	Compact  bool
	OnChange func(string)
}

// NavList is the navigation at the side of a window. Its name in stylesheets is "navlist"; each
// entry is a "navitem".
func NavList(p NavListProps) ui.Node { return ui.ComponentWithProps(navList, p) }

func navList(ctx ui.Context, p NavListProps) ui.Node {
	v := ui.UseBinding(ctx, "value", p.Value, p.Default, p.OnChange)
	closed := ui.UseState(ctx, "closed", map[string]bool{})
	var add func(items []NavItem, depth int) []ui.Node
	add = func(items []NavItem, depth int) (out []ui.Node) {
		for _, n := range items {
			id := n.id()
			if n.Title {
				if !p.Compact {
					out = append(out, ui.Keyed("title "+id, ui.BoxWithProps(ui.BoxProps{Part: "title"}, ui.Text(n.Label))))
				}
				continue
			}
			var arrow ui.Node
			hidden := closed.Get()[id]
			if len(n.Items) > 0 {
				i := icons.ChevronDown
				if hidden {
					i = icons.ChevronRight
				}
				arrow = icon(i, 14)
			}
			b := ui.BoxProps{
				Name: "navitem", State: selected(v.Get() == id), Focusable: true, Disabled: n.Disabled,
				Style: ui.Style{Margin: ui.Edges{Left: float64(depth) * 14}},
				OnClick: func(*ui.PointerEvent) {
					if len(n.Items) > 0 {
						next := map[string]bool{id: !hidden}
						for k, c := range closed.Get() {
							if k != id {
								next[k] = c
							}
						}
						closed.Set(next)
						return
					}
					v.Set(id)
				},
			}
			if p.Compact {
				out = append(out, ui.Keyed(id, Tooltip(n.Label, ui.BoxWithProps(b, icon(n.Icon, 18)))))
				continue
			}
			out = append(out, ui.Keyed(id, ui.BoxWithProps(b, icon(n.Icon, 16), ui.TextWithProps(ui.TextProps{MaxLines: 1}, n.Label), ui.Spacer(),
				when(n.Badge != "", Badge(n.Badge, Neutral)), arrow)))
			if !hidden {
				out = append(out, add(n.Items, depth+1)...)
			}
		}
		return out
	}
	return ui.BoxWithProps(ui.BoxProps{Name: "navlist", ID: p.ID, CSSClasses: p.CSSClasses, Composite: true}, add(p.Items, 0)...)
}

// Steps shows how far the user is in a sequence. now is the index of the current step. Its name
// in stylesheets is "steps"; its parts are step, number and line.
func Steps(now int, labels ...string) ui.Node {
	var out []ui.Node
	for i, l := range labels {
		if i > 0 {
			out = append(out, ui.BoxWithProps(ui.BoxProps{Part: "line", State: checked(i <= now)}))
		}
		mark := ui.Text(fmt.Sprint(i + 1))
		if i < now {
			mark = ui.Icon(ui.IconProps{Icon: icons.Check, Size: 12, Width: 3})
		}
		out = append(out, ui.BoxWithProps(ui.BoxProps{Part: "step", State: selected(i == now) | checked(i < now)},
			ui.BoxWithProps(ui.BoxProps{Part: "number", State: selected(i == now) | checked(i < now)}, mark), ui.Text(l)))
	}
	return ui.BoxWithProps(ui.BoxProps{Name: "steps", Composite: true}, out...)
}
