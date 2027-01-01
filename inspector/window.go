//go:build goreactgui_inspector

package inspector

import (
	"fmt"
	"maps"
	"slices"
	"strconv"
	"time"

	"github.com/mcisback/go-react-gui/backend"
	"github.com/mcisback/go-react-gui/geom"
	"github.com/mcisback/go-react-gui/icons"
	"github.com/mcisback/go-react-gui/internal/runtime"
	"github.com/mcisback/go-react-gui/internal/scene"
	"github.com/mcisback/go-react-gui/style"
	"github.com/mcisback/go-react-gui/ui"
	"github.com/mcisback/go-react-gui/widgets"
)

// rowHeight is that of a line in the list.
const rowHeight = 22

// pointer is the icon for picking an element.
var pointer = &icons.Icon{D: "M5 3l6 16 2.500-6.500L20 10z"}

func css(names ...string) []string { return names }

// shortcut is how the keys for picking are written on this system.
var shortcut = map[bool]string{true: "Ctrl+Shift+C", false: "Cmd+Shift+C"}[backend.Modifiers(backend.ModControl).Primary()]

func window(ctx ui.Context, m *model) ui.Node {
	m.tick = ui.UseState(ctx, "tick", 0)
	m.tick.Get()
	m.shown, m.waiting = time.Now(), false
	m.signature = m.app.Evaluations()<<20 + uint64(m.app.Moves())
	win := ui.UseWindow(ctx)
	ui.UseEffect(ctx, "open", func() func() {
		m.open = true
		m.place(win)
		m.app.Pick(m.picking)
		return func() {
			m.open = false
			m.app.Detach()
		}
	}, ui.Once())
	if m.selected != nil && !m.selected.Mounted() {
		m.selected = nil
	}
	m.forget()
	maps.DeleteFunc(m.closed, func(i *runtime.Instance, _ bool) bool { return !i.Mounted() })
	ui.UseEffect(ctx, "remember", func() func() {
		w, h := win.Size()
		if w > 0 && h > 0 {
			now := saved{Known: true, Picking: m.picking, Inside: m.inside, Width: int(w), Height: int(h), Selected: way(m.app.Root(), m.selected)}
			now.X, now.Y = win.Position()
			now.AppX, now.AppY = m.app.Host().Position()
			m.persistent.save(now)
		}
		return nil
	}, ui.Always())

	toggle := func(e *ui.KeyEvent) {
		switch {
		case e.Key == ui.KeyC && e.Mods.Has(ui.ModShift) && e.Mods.Primary():
			m.Toggle()
		case e.Key == ui.KeyEscape && m.picking:
			m.Escape()
		}
	}
	width, _ := win.Size()
	narrow := width > 0 && width < 740 // the details go below the list
	var hint ui.Node
	if m.picking {
		hint = ui.BoxWithProps(ui.BoxProps{CSSClasses: css("hint")},
			ui.Text("Point at something in your application, and click to see everything about it. To use the application itself, press Esc or "+shortcut+"."))
	}
	return ui.BoxWithProps(ui.BoxProps{CSSClasses: css("inspector", "window-background"), OnShortcut: toggle},
		ui.RowWithProps(ui.StackProps{CSSClasses: css("tools")},
			widgets.ToggleButton(widgets.ToggleButtonProps{ID: "pick", Icon: pointer, Text: "Pick", Value: ui.Bind(m.picking, m.pick)}),
			widgets.SearchInput(widgets.InputProps{
				ID: "search", Placeholder: "Name, #id, .class or text", Style: ui.Style{Grow: 1},
				Value: ui.Bind(m.query, func(s string) { m.query = s; m.draw() }),
			}),
			ui.Checkbox(ui.CheckProps{Label: "Inside of widgets", Checked: m.inside, OnChange: func(on bool) { m.inside = on; m.draw() }}),
		),
		hint,
		ui.Keyed(narrow, widgets.SplitViewWithProps(widgets.SplitViewProps{Vertical: narrow, Default: 360, Min: 120},
			ui.ComponentWithProps(nodes, listProps{m, m.tick.Get()}),
			ui.ComponentWithProps(details, listProps{m, m.tick.Get()}),
		)),
		m.changeBar(win), // at the bottom, so that nothing moves while the user types
	)
}

// place puts the window next to the application. If there is not enough room, both move and the inspector gets narrower.
func (m *model) place(win ui.Window) {
	app := m.app.Host()
	if s := &m.persistent.saved; s.Known {
		// As the user has arranged them before the application was started again.
		if s.X != 0 || s.Y != 0 {
			win.SetPosition(s.X, s.Y)
		}
		if s.AppX != 0 || s.AppY != 0 {
			app.SetPosition(s.AppX, s.AppY)
		}
		return
	}
	const gap, least = 12, 480
	x, y := app.Position()
	w, _ := m.app.Size()
	left, width, own, screen := float64(x), w, float64(m.width), float64(app.Display().Width)
	switch {
	case screen == 0 || left+width+gap+own <= screen: // on the right
	case left-gap-own >= 0:
		win.SetPosition(int(left-gap-own), y)
		return
	case width+gap+least <= screen:
		own = min(own, screen-width-gap)
		left = screen - width - gap - own
		app.SetPosition(int(left), y)
		win.SetSize(int(own), m.height)
	default: // above the right part of the application
		left = screen - own - gap - width
	}
	win.SetPosition(int(left+width+gap), y)
}

// listProps make a part of the window follow the model.
type listProps struct {
	*model
	tick int
}

func nodes(ctx ui.Context, p listProps) ui.Node {
	m := p.model
	rows := m.rows()
	scroll, focus := ui.UseScroll(ctx, "scroll"), ui.UseFocus(ctx, "focus")
	at := slices.IndexFunc(rows, func(r row) bool { return r.at == m.selected })
	if m.reveal && at >= 0 {
		m.reveal = false
		// A few lines around it help to see where it is.
		scroll.Reveal(float64(max(0, at-3))*rowHeight, float64(at+4)*rowHeight)
	}
	move := func(to int) {
		if to >= 0 && to < len(rows) {
			m.choose(rows[to].at, false)
			scroll.Reveal(float64(to)*rowHeight, float64(to+1)*rowHeight)
			m.app.Highlight(rows[to].at)
		}
	}
	keys := func(e *ui.KeyEvent) {
		if at < 0 {
			if e.Key == ui.KeyArrowDown {
				move(0)
			}
			return
		}
		r := rows[at]
		isOpen := r.branch && !m.closed[r.at]
		switch e.Key {
		case ui.KeyArrowDown:
			move(at + 1)
		case ui.KeyArrowUp:
			move(at - 1)
		case ui.KeyArrowRight:
			if r.branch && !isOpen {
				m.fold(r.at, false)
			} else {
				move(at + 1)
			}
		case ui.KeyArrowLeft:
			if isOpen {
				m.fold(r.at, true)
				return
			}
			for i := at - 1; i >= 0; i-- {
				if rows[i].depth < r.depth {
					move(i)
					return
				}
			}
		default:
			return
		}
		e.StopPropagation()
	}
	if len(rows) == 0 {
		return ui.ColumnWithProps(ui.StackProps{CSSClasses: css("nothing")}, ui.Text("Nothing is called like that."))
	}
	return ui.BoxWithProps(ui.BoxProps{
		CSSClasses: css("nodes"), Focusable: true, Handle: focus, OnKeyDown: keys,
		OnPointerLeave: func(*ui.PointerEvent) { m.app.Highlight(nil) },
	},
		ui.VirtualList(ui.VirtualListProps{
			Count: len(rows), RowHeight: rowHeight, Handle: scroll, Key: func(i int) any { return rows[i].at },
			Row: func(i int) ui.Node {
				r := rows[i]
				return line(m, r)
			},
		}),
	)
}

// fold closes or opens something in the list.
func (m *model) fold(i *runtime.Instance, close bool) {
	if close {
		m.closed[i] = true
	} else {
		delete(m.closed, i)
	}
	m.draw()
}

func line(m *model, r row) ui.Node {
	var state ui.StyleState
	if r.at == m.selected {
		state |= ui.StateSelected
	}
	var arrow ui.Node
	if r.branch {
		glyph := icons.ChevronDown
		if m.closed[r.at] && m.query == "" {
			glyph = icons.ChevronRight
		}
		arrow = symbol(glyph, 12)
	}
	classes := []string{}
	if r.title.element.Hidden {
		classes = append(classes, "faded")
	}
	return ui.BoxWithProps(ui.BoxProps{
		Name: "noderow", CSSClasses: classes, State: state, Style: ui.Style{Padding: ui.Edges{Left: 4 + float64(r.depth)*12}},
		OnPointerEnter: func(*ui.PointerEvent) { m.app.Highlight(r.at) },
		OnPointerDown:  func(*ui.PointerEvent) { m.choose(r.at, false) },
	},
		ui.BoxWithProps(ui.BoxProps{Part: "arrow", OnPointerDown: func(e *ui.PointerEvent) {
			if r.branch {
				m.fold(r.at, !m.closed[r.at])
				e.StopPropagation()
			}
		}}, arrow),
		ui.Fragment(titleNodes(r.title, true)...),
	)
}

func colored(class, s string) ui.Node {
	return ui.TextWithProps(ui.TextProps{CSSClasses: css(class), MaxLines: 1}, s)
}

// titleNodes writes the name of a component or element in colors.
func titleNodes(t title, text bool) (out []ui.Node) {
	if t.component != "" {
		name := t.component
		if t.key != nil {
			name += fmt.Sprintf(" [%.12v]", t.key)
		}
		return []ui.Node{colored("node-component", name)}
	}
	e := &t.element
	name := e.Name
	if e.Part != "" {
		name = "::part(" + e.Part + ")"
	}
	out = append(out, colored("node", name))
	if e.ID != "" {
		out = append(out, colored("node-id", "#"+e.ID))
	}
	for _, c := range e.Classes {
		out = append(out, colored("node-class", "."+c))
	}
	if text && e.Text != "" {
		s := []rune(e.Text)
		if len(s) > 60 {
			s = append(s[:59], '…')
		}
		out = append(out, colored("node-text", strconv.Quote(string(s))))
	}
	return out
}

// details shows everything about the selected component or element.
func details(ctx ui.Context, p listProps) ui.Node {
	m := p.model
	i := m.selected
	if i == nil {
		return ui.ColumnWithProps(ui.StackProps{CSSClasses: css("nothing")},
			symbol(pointer, 28),
			ui.Text("Click an element in your application, or a line in the list."))
	}
	t, _ := titleOf(i)
	var element *scene.Node // the one whose box is shown
	for _, h := range i.Hosts() {
		if n := h.(*scene.Node); element == nil {
			element = n
		}
	}
	parts := []ui.Node{
		ui.RowWithProps(ui.StackProps{CSSClasses: css("selector"), ID: "selector"}, titleNodes(t, false)...),
		crumbs(m, i),
	}
	var d scene.Inspected
	if element != nil {
		d = element.Inspect()
		if theme := element.Theme(); theme != nil {
			w, h := m.app.Size()
			m.tokens = theme.AllTokens(style.Window{Width: w, Height: h})
		}
	}
	section := func(title string, content ...ui.Node) {
		if len(content) > 0 {
			// With a key, since others appear and disappear while the user types into a field in one of them.
			parts = append(parts, ui.Keyed(title, widgets.Collapsible(widgets.CollapsibleProps{ID: title, Title: title, Default: title != "Computed"}, content...)))
		}
	}
	if element != nil {
		chips := []ui.Node{}
		for _, s := range d.States {
			chips = append(chips, widgets.Badge(s, ""))
		}
		if d.Hidden {
			chips = append(chips, widgets.Badge("hidden", widgets.Warning))
		} else if !m.app.Visible(element) {
			chips = append(chips, widgets.Badge("outside of the visible area", widgets.Warning))
		}
		if len(chips) > 0 {
			parts = append(parts, ui.Keyed("states", ui.WrapWithProps(ui.StackProps{Gap: 4}, chips...)))
		}
		if t.component == "" {
			section("Box", boxModel(d))
		}
	}
	section("Component", m.component(i)...)
	if t.component == "" && element != nil {
		var events []ui.Node
		for _, h := range d.Handlers {
			events = append(events, pair(h.Event, h.Name, h.At))
		}
		section("Events", events...)
		own := nodeTarget{m, element, element.Selector() + " in " + i.Path(), d.Own}
		rules := []ui.Node{m.rule("This element", "what the code says, and what you add", "", own, d.Own)}
		for _, r := range d.Rules {
			rules = append(rules, m.rule(r.Selector, r.Sheet+", "+r.From, r.Media,
				ruleTarget{m, r.Rule, ruleRef{element.Theme(), element.Element(), r.Selector, r.Sheet, r.From, r.Media}}, r.Decls))
		}
		section("Styles", rules...)
		var tokens []ui.Node
		for _, x := range d.Tokens {
			tokens = append(tokens, m.token(element.Theme(), x))
		}
		if len(tokens) > 0 {
			section("Variables", ui.ColumnWithProps(ui.StackProps{CSSClasses: css("rule")}, tokens...))
		}
		var all []ui.Node
		for _, c := range d.Computed {
			all = append(all, property(c.Name, c.Value, "", c.Color, false))
		}
		section("Computed", ui.ColumnWithProps(ui.StackProps{CSSClasses: css("mono")}, all...))
	}
	return ui.ScrollView(ui.ColumnWithProps(ui.StackProps{CSSClasses: css("details")}, parts...))
}

// crumbs are the components and elements around the selected one, to select them.
func crumbs(m *model, i *runtime.Instance) ui.Node {
	var around []*runtime.Instance
	for p := i; p != nil; p = p.Parent() {
		if m.listed(p) || p == i {
			around = append(around, p)
		}
	}
	slices.Reverse(around)
	var out []ui.Node
	for n, p := range around {
		t, _ := titleOf(p)
		name := t.component
		if name == "" {
			name = p.HostNode().(*scene.Node).Selector()
		}
		if n > 0 {
			out = append(out, ui.TextWithProps(ui.TextProps{CSSClasses: css("muted")}, "›"))
		}
		out = append(out, ui.BoxWithProps(ui.BoxProps{
			CSSClasses: css("crumb"), OnClick: func(*ui.PointerEvent) { m.choose(p, true) },
			OnPointerEnter: func(*ui.PointerEvent) { m.app.Highlight(p) }, OnPointerLeave: func(*ui.PointerEvent) { m.app.Highlight(nil) },
		}, ui.Text(name)))
	}
	return ui.RowWithProps(ui.StackProps{CSSClasses: css("crumbs")}, out...)
}

// boxModel draws the element with everything around it, as the highlight does.
func boxModel(d scene.Inspected) ui.Node {
	r := d.Rect
	inner := geom.Rect{W: r.W - d.Border.Horizontal() - d.Padding.Horizontal(), H: r.H - d.Border.Vertical() - d.Padding.Vertical()}
	n := func(v float64) string { return strconv.FormatFloat(v, 'f', -1, 64) }
	size := func(v float64) string { return strconv.FormatFloat(float64(int(v*10+0.5))/10, 'f', -1, 64) }
	ring := func(name string, e geom.Edges, content ui.Node) ui.Node {
		side := func(v float64) ui.Node {
			s := "–"
			if v != 0 {
				s = n(v)
			}
			return ui.BoxWithProps(ui.BoxProps{CSSClasses: css("ring-side")}, ui.Text(s))
		}
		return ui.BoxWithProps(ui.BoxProps{CSSClasses: css("ring", "ring-"+name)},
			ui.TextWithProps(ui.TextProps{CSSClasses: css("ring-name")}, name),
			side(e.Top),
			ui.RowWithProps(ui.StackProps{CSSClasses: css("ring-row")}, side(e.Left), content, side(e.Right)),
			side(e.Bottom),
		)
	}
	return ui.ColumnWithProps(ui.StackProps{Gap: 8},
		ring("margin", d.Margin, ring("border", d.Border, ring("padding", d.Padding,
			ui.BoxWithProps(ui.BoxProps{CSSClasses: css("ring-content")}, ui.Text(size(inner.W)+" × "+size(inner.H)))))),
		ui.WrapWithProps(ui.StackProps{Gap: 14, CSSClasses: css("mono")},
			ui.Text("size "+size(r.W)+" × "+size(r.H)), ui.Text("at "+size(r.X)+", "+size(r.Y))),
	)
}

// component describes the component that an instance is or belongs to: those of the framework up to the first one of the
// application.
func (m *model) component(i *runtime.Instance) (out []ui.Node) {
	for p := i; p != nil; p = p.Parent() {
		name, at, own, _, ok := p.Component()
		if !ok {
			continue
		}
		values := ui.InspectProps(p)
		var hooks []ui.InspectedValue
		for _, h := range p.Hooks() {
			hooks = append(hooks, ui.InspectHook(h)...)
		}
		if !own && p != i && len(values) == 0 {
			continue
		}
		lines := []ui.Node{ui.RowWithProps(ui.StackProps{CSSClasses: css("rule-head")},
			colored("node-component", name),
			ui.TextWithProps(ui.TextProps{CSSClasses: css("muted")}, fmt.Sprintf("evaluated %d ×", p.Evaluated())),
		)}
		if own {
			lines = append(lines, ui.TextWithProps(ui.TextProps{CSSClasses: css("muted")}, at))
		}
		for _, v := range values {
			lines = append(lines, m.keptValue(p, name, v))
		}
		for _, v := range hooks {
			if own || p == i { // what widgets keep is only interesting if somebody asks for it
				lines = append(lines, m.keptValue(p, name, v))
			}
		}
		out = append(out, ui.Keyed(fmt.Sprintf("%p", p), ui.ColumnWithProps(ui.StackProps{CSSClasses: css("rule")}, lines...)))
		if own {
			break
		}
	}
	return out
}

func pair(name, value, at string) ui.Node {
	var place ui.Node
	if at != "" {
		place = ui.TextWithProps(ui.TextProps{CSSClasses: css("muted")}, at)
	}
	return ui.RowWithProps(ui.StackProps{CSSClasses: css("pair")},
		ui.TextWithProps(ui.TextProps{CSSClasses: css("pair-name")}, name),
		ui.ColumnWithProps(ui.StackProps{CSSClasses: css("pair-value")}, ui.Text(value), place),
	)
}

// rule shows a rule of a stylesheet. What another one overrides is pale.
func (m *model) rule(selector, from, media string, t target, decls []style.MatchedDecl) ui.Node {
	lines := []ui.Node{ui.RowWithProps(ui.StackProps{CSSClasses: css("rule-head")},
		ui.TextWithProps(ui.TextProps{CSSClasses: css("node"), Style: ui.TextStyle{Weight: ui.WeightBold}}, selector),
		ui.TextWithProps(ui.TextProps{CSSClasses: css("muted")}, from),
	)}
	if media != "" {
		lines = append(lines, ui.TextWithProps(ui.TextProps{CSSClasses: css("muted")}, "@media "+media))
	}
	for i, d := range decls {
		if m.edit != nil && m.edit.key == t.key()+" add" && i >= m.edit.hide {
			break // it is still in the field
		}
		lines = append(lines, m.declaration(t, i, d))
	}
	lines = append(lines, m.adder(t))
	return ui.Keyed(t.key(), ui.ColumnWithProps(ui.StackProps{CSSClasses: css("rule")}, lines...))
}

func property(name, value, resolved string, color ui.Color, overridden bool) ui.Node {
	classes := css("property")
	if overridden {
		classes = append(classes, "overridden")
	}
	var swatch, result ui.Node
	if color.IsSet() {
		swatch = ui.BoxWithProps(ui.BoxProps{CSSClasses: css("swatch"), Style: ui.Style{Background: color}})
	}
	if resolved != "" {
		result = ui.TextWithProps(ui.TextProps{CSSClasses: css("muted")}, resolved)
	}
	return ui.RowWithProps(ui.StackProps{CSSClasses: classes},
		ui.TextWithProps(ui.TextProps{CSSClasses: css("property-name")}, name), swatch, ui.Text(value), result)
}

func symbol(i *icons.Icon, size float64) ui.Node { return ui.Icon(ui.IconProps{Icon: i, Size: size}) }
