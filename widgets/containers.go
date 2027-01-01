package widgets

import (
	"fmt"
	"slices"

	"github.com/mcisback/go-react-gui/icons"
	"github.com/mcisback/go-react-gui/ui"
)

// CardProps configures a Card.
type CardProps struct {
	ID          string
	CSSClasses  []string
	Title       string
	Description string
	Icon        *icons.Icon
	Actions     []ui.Node // next to the title
	Footer      []ui.Node
	Style       ui.Style
}

// Card groups content that belongs together. In stylesheets it is a "box" with the class
// "card"; its parts are header, title, description and footer.
func Card(children ...ui.Node) ui.Node { return CardWithProps(CardProps{}, children...) }

// CardWithProps is a Card with properties, such as a Title.
func CardWithProps(p CardProps, children ...ui.Node) ui.Node {
	var header, footer ui.Node
	if p.Title != "" || len(p.Actions) > 0 {
		header = partOf("header", append([]ui.Node{icon(p.Icon, 18), ui.ColumnWithProps(ui.StackProps{Gap: 2, Style: ui.Style{Grow: 1, Shrink: 1, Basis: ui.Px(0)}},
			part("title", p.Title), when(p.Description != "", part("description", p.Description)))}, p.Actions...)...)
	}
	if len(p.Footer) > 0 {
		footer = partOf("footer", p.Footer...)
	}
	return ui.BoxWithProps(ui.BoxProps{ID: p.ID, CSSClasses: classes("card", p.CSSClasses), Composite: true, Style: p.Style}, header, ui.Fragment(children...), footer)
}

// StatCardProps configures a StatCard.
type StatCardProps struct {
	CSSClasses []string
	Label      string
	Value      string
	Icon       *icons.Icon
	Change     float64 // in percent, compared to before; 0 is not shown
	Inverse    bool    // less is better
	Note       string
	Trend      []float64 // shown as a line
}

// StatCard shows an important number. In stylesheets it is a "card" with the class "stat"; its
// parts are label, value, change and note.
func StatCard(p StatCardProps) ui.Node {
	var change ui.Node
	if p.Change != 0 {
		tone, i := Success, icons.ArrowUp
		if p.Change < 0 {
			i = icons.ArrowDown
		}
		if p.Change < 0 != p.Inverse {
			tone = Danger
		}
		change = ui.BoxWithProps(ui.BoxProps{Part: "change", CSSClasses: []string{string(tone)}}, icon(i, 12), ui.Text(fmt.Sprintf("%.1f%%", max(p.Change, -p.Change))))
	}
	return ui.BoxWithProps(ui.BoxProps{CSSClasses: classes("card stat", p.CSSClasses), Composite: true},
		ui.RowWithProps(ui.StackProps{Gap: 8, Align: ui.AlignCenter}, part("label", p.Label), ui.Spacer(), icon(p.Icon, 16)),
		part("value", p.Value),
		when(change != nil || p.Note != "", ui.RowWithProps(ui.StackProps{Gap: 6, Align: ui.AlignCenter}, change, when(p.Note != "", part("note", p.Note)))),
		when(len(p.Trend) > 1, Sparkline(p.Trend, ui.Style{})))
}

// GroupBox puts a title above related content. Its name in stylesheets is "groupbox"; its
// parts are title and body.
func GroupBox(title string, children ...ui.Node) ui.Node {
	return ui.BoxWithProps(ui.BoxProps{Name: "groupbox", Composite: true}, part("title", title), partOf("body", children...))
}

// CollapsibleProps configures a Collapsible.
type CollapsibleProps struct {
	ID         string
	CSSClasses []string
	Title      string
	Icon       *icons.Icon
	Open       ui.Binding[bool]
	Default    bool // open at first
	// Keep leaves the content in place while it is hidden, so that it keeps its state.
	Keep     bool
	Disabled bool
	OnChange func(bool)
}

// Collapsible shows its content only while it is open. Its name in stylesheets is
// "collapsible"; its parts are header, title and body.
func Collapsible(p CollapsibleProps, children ...ui.Node) ui.Node {
	return ui.ComponentWithProps(collapsible, collapsibleProps{p, children})
}

type collapsibleProps struct {
	CollapsibleProps
	children []ui.Node
}

func collapsible(ctx ui.Context, p collapsibleProps) ui.Node {
	open := ui.UseBinding(ctx, "open", p.Open, p.Default, p.OnChange)
	mark := icons.ChevronRight
	if open.Get() {
		mark = icons.ChevronDown
	}
	var body ui.Node
	switch {
	case open.Get():
		body = partOf("body", p.children...)
	case p.Keep:
		body = ui.BoxWithProps(ui.BoxProps{Part: "body", CSSClasses: []string{"hidden"}}, p.children...)
	}
	return ui.BoxWithProps(ui.BoxProps{Name: "collapsible", ID: p.ID, CSSClasses: p.CSSClasses, Composite: true, State: selected(open.Get())},
		ui.BoxWithProps(ui.BoxProps{Part: "header", Focusable: true, Disabled: p.Disabled, OnClick: func(e *ui.PointerEvent) {
			e.StopPropagation()
			open.Set(!open.Get())
		}}, icon(p.Icon, 16), part("title", p.Title), ui.Spacer(), icon(mark, 16)), body)
}

// AccordionItem is a section of an Accordion.
type AccordionItem struct {
	ID       string // what Open refers to; by default the title
	Title    string
	Icon     *icons.Icon
	Disabled bool
	Content  ui.Node
}

// AccordionProps configures an Accordion.
type AccordionProps struct {
	ID         string
	CSSClasses []string
	Items      []AccordionItem
	Open       ui.Binding[[]string] // IDs of the open sections
	Default    []string
	Multiple   bool // more than one section can be open
	OnChange   func([]string)
}

// Accordion shows sections of which normally only one is open. Its name in stylesheets is
// "accordion"; each section is a "collapsible".
func Accordion(p AccordionProps) ui.Node { return ui.ComponentWithProps(accordion, p) }

func accordion(ctx ui.Context, p AccordionProps) ui.Node {
	open := ui.UseBinding(ctx, "open", p.Open, p.Default, p.OnChange)
	var out []ui.Node
	for _, it := range p.Items {
		id := it.ID
		if id == "" {
			id = it.Title
		}
		out = append(out, ui.Keyed(id, Collapsible(CollapsibleProps{
			Title: it.Title, Icon: it.Icon, Disabled: it.Disabled,
			Open: ui.Bind(slices.Contains(open.Get(), id), func(on bool) {
				rest := slices.DeleteFunc(slices.Clone(open.Get()), func(s string) bool { return s == id || !p.Multiple })
				if on {
					rest = append(rest, id)
				}
				open.Set(rest)
			}),
		}, it.Content)))
	}
	return ui.BoxWithProps(ui.BoxProps{Name: "accordion", ID: p.ID, CSSClasses: p.CSSClasses}, out...)
}

// SplitViewProps configures a SplitView.
type SplitViewProps struct {
	ID         string
	CSSClasses []string
	// Vertical puts the panes on top of each other.
	Vertical bool
	// Size is that of the first pane, or of the second one with FromEnd, in logical units.
	Size     ui.Binding[float64]
	Default  float64 // 0 means 240
	Min, Max float64 // Min 0 means 80; Max 0 means no limit
	FromEnd  bool
	OnChange func(float64)
}

// SplitView divides its area into two panes with a handle between them that can be dragged, or
// moved with the arrow keys. The other pane takes the rest. Its name in stylesheets is
// "splitview"; its parts are pane and handle.
func SplitView(first, second ui.Node) ui.Node {
	return SplitViewWithProps(SplitViewProps{}, first, second)
}

// SplitViewWithProps is a SplitView with properties, such as the size at the beginning.
func SplitViewWithProps(p SplitViewProps, first, second ui.Node) ui.Node {
	return ui.ComponentWithProps(splitView, splitViewProps{p, first, second})
}

type splitViewProps struct {
	SplitViewProps
	first, second ui.Node
}

func splitView(ctx ui.Context, p splitViewProps) ui.Node {
	if p.Default == 0 {
		p.Default = 240
	}
	if p.Min == 0 {
		p.Min = 80
	}
	size := ui.UseBinding(ctx, "size", p.Size, p.Default, p.OnChange)
	drag := ui.UseRef(ctx, "drag", struct {
		on          bool
		start, from float64
	}{})
	set := func(v float64) {
		v = max(p.Min, v)
		if p.Max > 0 {
			v = min(p.Max, v)
		}
		if v != size.Get() {
			size.Set(v)
		}
	}
	at := func(e *ui.PointerEvent) float64 {
		v := e.WindowX
		if p.Vertical {
			v = e.WindowY
		}
		if p.FromEnd {
			return -v
		}
		return v
	}
	cursor, dir := ui.CursorResizeHorizontal, ui.DirectionRow
	fixed := ui.Style{Width: ui.Px(size.Get()), Clip: true}
	class := ""
	if p.Vertical {
		cursor, dir, class = ui.CursorResizeVertical, ui.DirectionColumn, "vertical"
		fixed = ui.Style{Height: ui.Px(size.Get()), Clip: true}
	}
	rest := ui.Style{Grow: 1, Shrink: 1, Basis: ui.Px(0), Clip: true}
	styles := [2]ui.Style{fixed, rest}
	if p.FromEnd {
		styles = [2]ui.Style{rest, fixed}
	}
	return ui.BoxWithProps(ui.BoxProps{Name: "splitview", ID: p.ID, CSSClasses: classes(class, p.CSSClasses), Composite: true, Style: ui.Style{Direction: dir}},
		ui.BoxWithProps(ui.BoxProps{Part: "pane", Style: styles[0]}, p.first),
		ui.BoxWithProps(ui.BoxProps{
			Part: "handle", Label: "Size", CSSClasses: classes(class, nil), Cursor: cursor, Focusable: true,
			OnPointerDown: func(e *ui.PointerEvent) {
				if e.Button == ui.ButtonPrimary {
					drag.Current.on, drag.Current.start, drag.Current.from = true, at(e), size.Get()
				}
			},
			OnPointerMove: func(e *ui.PointerEvent) {
				if d := drag.Current; d.on {
					set(d.from + at(e) - d.start)
				}
			},
			OnPointerUp: func(*ui.PointerEvent) { drag.Current.on = false },
			OnKeyDown: func(e *ui.KeyEvent) {
				d := 10.0
				if p.FromEnd {
					d = -d
				}
				switch e.Key {
				case ui.KeyArrowLeft, ui.KeyArrowUp:
					d = -d
				case ui.KeyArrowRight, ui.KeyArrowDown:
				default:
					return
				}
				set(size.Get() + d)
				e.StopPropagation()
			},
		}),
		ui.BoxWithProps(ui.BoxProps{Part: "pane", Style: styles[1]}, p.second))
}

// Detail is a row of a DescriptionList.
type Detail struct {
	Label string
	Value string
	Node  ui.Node // instead of Value
}

// DescriptionList shows properties and their values. Its name in stylesheets is
// "descriptions"; its parts are row, label and value.
func DescriptionList(details ...Detail) ui.Node {
	var rows []ui.Node
	for _, d := range details {
		value := d.Node
		if value == nil {
			value = part("value", d.Value)
		}
		rows = append(rows, partOf("row", part("label", d.Label), value))
	}
	return ui.BoxWithProps(ui.BoxProps{Name: "descriptions", Composite: true}, rows...)
}

// Avatar shows the first letters of a name in a circle, whose color depends on the name. Its
// name in stylesheets is "avatar".
func Avatar(name string, size float64) ui.Node {
	colors := []string{"#2563eb", "#7c3aed", "#db2777", "#dc2626", "#c2410c", "#4d7c0f", "#047857", "#0e7490"}
	sum, initials, start := 0, "", true
	for _, r := range name {
		sum += int(r)
		if start && r != ' ' && len([]rune(initials)) < 2 {
			initials += string(r)
		}
		start = r == ' '
	}
	return ui.BoxWithProps(ui.BoxProps{Name: "avatar", Style: ui.Style{
		Width: ui.Px(size), Height: ui.Px(size), BorderRadius: size / 2, Background: ui.Hex(colors[sum%len(colors)]),
	}}, ui.StyledText(ui.TextStyle{Size: size * 0.4, Weight: 600}, initials))
}
