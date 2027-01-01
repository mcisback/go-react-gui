package widgets

import (
	"fmt"
	"runtime"
	"slices"
	"strings"

	"github.com/mcisback/go-react-gui/icons"
	"github.com/mcisback/go-react-gui/ui"
)

// Shortcut is a combination of keys.
type Shortcut struct {
	Key ui.Key
	// Primary is the usual modifier of the system: ⌘ on macOS and Ctrl elsewhere.
	Primary, Shift, Alt bool
}

// Matches reports whether a key event is this shortcut.
func (s Shortcut) Matches(e *ui.KeyEvent) bool {
	return s.Key != ui.KeyUnknown && e.Key == s.Key && e.Mods.Primary() == s.Primary &&
		e.Mods.Has(ui.ModShift) == s.Shift && e.Mods.Has(ui.ModAlt) == s.Alt
}

// String returns how the shortcut is written on the current system.
func (s Shortcut) String() string {
	if s.Key == ui.KeyUnknown {
		return ""
	}
	names := []string{"Ctrl", "Alt", "Shift"}
	if runtime.GOOS == "darwin" {
		names = []string{"Cmd", "Option", "Shift"}
	}
	var out []string
	for i, on := range []bool{s.Primary, s.Alt, s.Shift} {
		if on {
			out = append(out, names[i])
		}
	}
	return strings.Join(append(out, keyName(s.Key)), "+")
}

func keyName(k ui.Key) string {
	switch {
	case k >= ui.KeyA && k <= ui.KeyZ:
		return string(rune('A' + k - ui.KeyA))
	case k >= ui.KeyDigit0 && k <= ui.KeyDigit9:
		return string(rune('0' + k - ui.KeyDigit0))
	case k >= ui.KeyF1 && k <= ui.KeyF12:
		n := int(k-ui.KeyF1) + 1
		if n > 9 {
			return "F1" + string(rune('0'+n-10))
		}
		return "F" + string(rune('0'+n))
	}
	return map[ui.Key]string{
		ui.KeyEnter: "Enter", ui.KeyEscape: "Esc", ui.KeyDelete: "Del", ui.KeyBackspace: "Backspace", ui.KeySpace: "Space", ui.KeyTab: "Tab",
		ui.KeyArrowUp: "Up", ui.KeyArrowDown: "Down", ui.KeyArrowLeft: "Left", ui.KeyArrowRight: "Right",
		ui.KeyHome: "Home", ui.KeyEnd: "End", ui.KeyPageUp: "PgUp", ui.KeyPageDown: "PgDn",
		ui.KeyComma: ",", ui.KeyPeriod: ".", ui.KeyMinus: "-", ui.KeyEqual: "+", ui.KeySlash: "/",
	}[k]
}

// Command is something that the application can do. Menus, toolbars, the CommandPalette and
// Shortcuts all work with commands, so that each is described only once.
type Command struct {
	ID       string // unique, for remembering recently used ones
	Label    string
	Icon     *icons.Icon
	Group    string // in the CommandPalette
	Shortcut Shortcut
	Disabled bool
	Checked  bool // shows a tick, for settings that are on
	Run      func()
}

// MenuItem is a row of a menu: a Command, a submenu if it has Items, or a line.
type MenuItem struct {
	Command
	Items     []MenuItem
	Separator bool
}

// Separator is a line between items.
var Separator = MenuItem{Separator: true}

// Items makes menu items from commands.
func Items(commands ...Command) []MenuItem {
	out := make([]MenuItem, len(commands))
	for i, c := range commands {
		out[i].Command = c
	}
	return out
}

func (m MenuItem) usable() bool { return !m.Separator && !m.Disabled }

// MenuProps configures a Menu.
type MenuProps struct {
	Items     []MenuItem
	Placement ui.Placement
	X, Y      float64 // for ui.PlaceAt
	// OnClose is called when the menu should disappear: after a choice, with Escape, and
	// after a click elsewhere.
	OnClose func()

	parent func() // closes all menus
	left   func(dir int)
}

// Menu is an open menu next to the box around it. Render it for as long as it should be
// open; MenuButton, ContextMenu and MenuBar do that for you. The arrow keys, Enter and the
// first letter of an item work. In stylesheets it is a "popup" with the class "menu"; its
// rows are called "menuitem", with the parts icon, label and shortcut.
func Menu(p MenuProps) ui.Node { return ui.ComponentWithProps(menu, p) }

func menu(ctx ui.Context, p MenuProps) ui.Node {
	at, sub := ui.UseState(ctx, "at", -1), ui.UseState(ctx, "sub", -1)
	closeAll := p.OnClose
	if p.parent != nil {
		closeAll = p.parent
	}
	run := func(i int) {
		m := p.Items[i]
		switch {
		case !m.usable():
		case len(m.Items) > 0:
			sub.Set(i)
		default:
			closeAll()
			call("Run", m.Run)
		}
	}
	hasIcons := slices.ContainsFunc(p.Items, func(m MenuItem) bool { return m.Icon != nil || m.Checked })
	var rows []ui.Node
	for i, m := range p.Items {
		if m.Separator {
			rows = append(rows, ui.Divider())
			continue
		}
		var mark, trailing, submenu ui.Node
		if hasIcons {
			glyph := m.Icon
			if m.Checked {
				glyph = icons.Check
			}
			mark = ui.Icon(ui.IconProps{Icon: glyph, Size: 16, Part: "icon"})
		}
		if len(m.Items) > 0 {
			trailing = ui.Icon(ui.IconProps{Icon: icons.ChevronRight, Size: 14, Part: "icon"})
			if sub.Get() == i {
				submenu = Menu(MenuProps{Items: m.Items, Placement: ui.PlaceRight, parent: closeAll, OnClose: func() { sub.Set(-1) }, left: func(int) { sub.Set(-1) }})
			}
		} else if s := m.Shortcut.String(); s != "" {
			trailing = part("shortcut", s)
		}
		rows = append(rows, ui.BoxWithProps(ui.BoxProps{
			Name: "menuitem", Composite: true, State: selected(at.Get() == i) | checked(m.Checked), Disabled: m.Disabled,
			OnClick: func(e *ui.PointerEvent) { e.StopPropagation(); run(i) },
			OnPointerEnter: func(*ui.PointerEvent) {
				at.Set(i)
				if len(m.Items) > 0 {
					sub.Set(i)
				} else {
					sub.Set(-1)
				}
			},
		}, mark, part("label", m.Label), ui.Spacer(), trailing, submenu))
	}
	return ui.Popup(ui.PopupProps{CSSClasses: []string{"menu"}, Placement: p.Placement, X: p.X, Y: p.Y, Gap: 4, OnDismiss: p.OnClose, Attached: p.parent != nil},
		ui.BoxWithProps(ui.BoxProps{Style: ui.Style{Gap: 1}, OnShortcut: func(e *ui.KeyEvent) {
			now := at.Get()
			n := len(p.Items)
			move := func(dir int) {
				for i := range n {
					next := ((now+dir*(i+1))%n + n) % n
					if now < 0 && dir < 0 {
						next = n - 1 - i
					}
					if p.Items[next].usable() {
						at.Set(next)
						return
					}
				}
			}
			switch e.Key {
			case ui.KeyArrowDown:
				move(1)
			case ui.KeyArrowUp:
				move(-1)
			case ui.KeyHome:
				now = -1
				move(1)
			case ui.KeyEnd:
				now = 0
				move(-1)
			case ui.KeyEnter, ui.KeyNumpadEnter, ui.KeySpace:
				if now >= 0 {
					run(now)
				}
			case ui.KeyArrowRight:
				if now >= 0 && len(p.Items[now].Items) > 0 {
					run(now)
				} else if p.left != nil && p.parent == nil {
					p.left(1)
				} else {
					return
				}
			case ui.KeyArrowLeft:
				if p.left == nil {
					return
				}
				p.left(-1)
			default:
				if e.Key < ui.KeyA || e.Key > ui.KeyZ || e.Mods != 0 {
					return
				}
				letter := strings.ToLower(keyName(e.Key))
				for i := range n {
					next := (max(now, -1) + 1 + i) % n
					if m := p.Items[next]; m.usable() && strings.HasPrefix(strings.ToLower(m.Label), letter) {
						at.Set(next)
						break
					}
				}
			}
			e.StopPropagation()
		}}, rows...))
}

// ContextMenu opens a menu where its children are clicked with the secondary button. Its name
// in stylesheets is "contextmenu".
func ContextMenu(items []MenuItem, children ...ui.Node) ui.Node {
	return ui.ComponentWithProps(contextMenu, contextMenuProps{items, children})
}

type contextMenuProps struct {
	items    []MenuItem
	children []ui.Node
}

func contextMenu(ctx ui.Context, p contextMenuProps) ui.Node {
	type place struct {
		open bool
		x, y float64
	}
	at := ui.UseState(ctx, "at", place{})
	var open ui.Node
	if a := at.Get(); a.open {
		open = Menu(MenuProps{Items: p.items, Placement: ui.PlaceAt, X: a.x, Y: a.y, OnClose: func() { at.Set(place{}) }})
	}
	return ui.BoxWithProps(ui.BoxProps{Name: "contextmenu", OnPointerUp: func(e *ui.PointerEvent) {
		if e.Button == ui.ButtonSecondary && len(p.items) > 0 {
			at.Set(place{true, e.X, e.Y})
			e.StopPropagation()
		}
	}}, append(slices.Clone(p.children), open)...)
}

// MenuBar shows menus side by side, usually at the top of the window. Each item needs Items.
// The left and right arrow keys change between open menus. Its name in stylesheets is
// "menubar"; its part is item.
func MenuBar(items []MenuItem) ui.Node { return ui.ComponentWithProps(menuBar, items) }

func menuBar(ctx ui.Context, items []MenuItem) ui.Node {
	open := ui.UseState(ctx, "open", -1)
	var out []ui.Node
	for i, m := range items {
		var panel ui.Node
		if open.Get() == i {
			panel = ui.Keyed(i, Menu(MenuProps{Items: m.Items, OnClose: func() { open.Set(-1) }, left: func(dir int) {
				open.Set((i + dir + len(items)) % len(items))
			}}))
		}
		out = append(out, ui.BoxWithProps(ui.BoxProps{
			Part: "item", State: selected(open.Get() == i), Focusable: true, Disabled: m.Disabled,
			OnClick: func(*ui.PointerEvent) { open.Set(i) },
			OnPointerEnter: func(*ui.PointerEvent) {
				if open.Get() >= 0 {
					open.Set(i)
				}
			},
		}, ui.Text(m.Label), panel))
	}
	return ui.BoxWithProps(ui.BoxProps{Name: "menubar", Composite: true}, out...)
}

// SystemMenuBar shows the menus where the system has them: on macOS at the top of the screen, next to the menus with "Quit"
// and "Window", and elsewhere as a MenuBar. Use it once, in the main window. The shortcuts are only shown, as in other menus;
// Shortcuts makes them work.
func SystemMenuBar(items []MenuItem) ui.Node { return ui.ComponentWithProps(systemMenuBar, items) }

func systemMenuBar(ctx ui.Context, items []MenuItem) ui.Node {
	window := ui.UseWindow(ctx)
	// The menu is only made again if it looks different. What its items do can change each time.
	latest := ui.UseRef(ctx, "run", []func(){})
	var runs []func()
	looks := ""
	var convert func(items []MenuItem) []ui.SystemMenuItem
	convert = func(items []MenuItem) (out []ui.SystemMenuItem) {
		for _, m := range items {
			s := ui.SystemMenuItem{Label: m.Label, Separator: m.Separator, Disabled: m.Disabled, Checked: m.Checked, Key: m.Shortcut.Key}
			for mod, on := range map[ui.Modifiers]bool{ui.ModMeta: m.Shortcut.Primary, ui.ModShift: m.Shortcut.Shift, ui.ModAlt: m.Shortcut.Alt} {
				if on {
					s.Mods |= mod
				}
			}
			i := len(runs)
			runs = append(runs, m.Run)
			s.Run = func() { call("Run", latest.Current[i]) }
			looks += fmt.Sprintf("%q %v %v %v %v %v(", m.Label, m.Separator, m.Disabled, m.Checked, s.Key, s.Mods)
			s.Items = convert(m.Items)
			looks += ")"
			out = append(out, s)
		}
		return out
	}
	menu := convert(items)
	latest.Current = runs
	native := window.Capabilities().SystemMenu
	ui.UseEffect(ctx, "menu", func() func() {
		if native {
			window.SetSystemMenu(menu)
		}
		return nil
	}, ui.On(native, looks))
	ui.UseEffect(ctx, "remove", func() func() {
		return func() {
			if native {
				window.SetSystemMenu(nil)
			}
		}
	}, ui.On(native))
	if native {
		return nil
	}
	return MenuBar(items)
}

// Shortcuts runs commands when their shortcuts are pressed anywhere in the window, unless
// something at the focus uses the keys. It draws nothing itself.
func Shortcuts(commands []Command, children ...ui.Node) ui.Node {
	return ui.BoxWithProps(ui.BoxProps{Name: "shortcuts", Style: ui.Style{Grow: 1, Shrink: 1}, OnShortcut: func(e *ui.KeyEvent) {
		for _, c := range commands {
			if !c.Disabled && c.Shortcut.Matches(e) {
				e.StopPropagation()
				call("Run", c.Run)
				return
			}
		}
	}}, children...)
}

// Toolbar shows commands as buttons with icons. A command without ID, Label and Icon is a
// line between groups. Its name in stylesheets is "row", with the class "toolbar".
func Toolbar(commands []Command, extra ...ui.Node) ui.Node {
	var out []ui.Node
	for _, c := range commands {
		if c.Label == "" && c.Icon == nil {
			out = append(out, ui.VerticalDivider())
			continue
		}
		label := c.Label
		if s := c.Shortcut.String(); s != "" {
			label += "  " + s
		}
		if c.Icon == nil {
			out = append(out, ui.ButtonWithProps(ui.ButtonProps{Variant: ui.Ghost, Text: c.Label, Disabled: c.Disabled, State: selected(c.Checked), OnClick: c.Run}))
			continue
		}
		out = append(out, IconButton(IconButtonProps{Icon: c.Icon, Label: label, Variant: ui.Ghost, Disabled: c.Disabled, Selected: c.Checked, OnClick: c.Run}))
	}
	return ui.RowWithProps(ui.StackProps{CSSClasses: []string{"toolbar"}}, append(out, extra...)...)
}

// StatusBar shows information at the bottom of the window. Its name in stylesheets is
// "statusbar".
func StatusBar(children ...ui.Node) ui.Node {
	return ui.BoxWithProps(ui.BoxProps{Name: "statusbar"}, children...)
}

// CommandPaletteProps configures a CommandPalette.
type CommandPaletteProps struct {
	Commands    []Command
	Placeholder string
	// Recent holds the IDs of commands that were used, the latest first. They are listed at
	// the top.
	Recent  ui.Binding[[]string]
	OnClose func()
}

// CommandPalette finds and runs commands with the keyboard. Render it while it should be
// open. In stylesheets it is a "dialog" with the class "palette".
func CommandPalette(p CommandPaletteProps) ui.Node { return ui.ComponentWithProps(commandPalette, p) }

func commandPalette(ctx ui.Context, p CommandPaletteProps) ui.Node {
	query, at := ui.UseState(ctx, "query", ""), ui.UseState(ctx, "at", 0)
	handle := ui.UseScroll(ctx, "scroll")
	recent := ui.UseBinding(ctx, "recent", p.Recent, nil, nil)
	if p.Placeholder == "" {
		p.Placeholder = "What do you want to do?"
	}

	type found struct {
		Command
		title string
		score int
	}
	var list []found
	q := strings.ToLower(strings.TrimSpace(query.Get()))
	if q == "" {
		for _, id := range recent.Get() {
			if i := slices.IndexFunc(p.Commands, func(c Command) bool { return c.ID == id && id != "" }); i >= 0 && !p.Commands[i].Disabled {
				list = append(list, found{p.Commands[i], "Recent", 0})
			}
		}
	}
	for _, c := range p.Commands {
		if c.Disabled {
			continue
		}
		if s, ok := fuzzy(q, strings.ToLower(c.Label)); ok {
			list = append(list, found{c, c.Group, s})
		}
	}
	if q != "" {
		slices.SortStableFunc(list, func(a, b found) int { return b.score - a.score })
	}
	now := max(0, min(at.Get(), len(list)-1))
	run := func(i int) {
		if i >= len(list) {
			return
		}
		c := list[i].Command
		if c.ID != "" {
			ids := append([]string{c.ID}, slices.DeleteFunc(slices.Clone(recent.Get()), func(s string) bool { return s == c.ID })...)
			recent.Set(ids[:min(5, len(ids))])
		}
		call("OnClose", p.OnClose)
		call("Run", c.Run)
	}
	const height = 36.0
	return ui.Popup(ui.PopupProps{Inside: true, Placement: ui.PlaceFill, OnDismiss: func() { call("OnClose", p.OnClose) }},
		ui.BoxWithProps(ui.BoxProps{Name: "backdrop", CSSClasses: []string{"top"}, OnClick: func(*ui.PointerEvent) { call("OnClose", p.OnClose) }},
			ui.BoxWithProps(ui.BoxProps{
				Name: "dialog", CSSClasses: []string{"palette"}, Style: ui.Style{Width: ui.Px(560), MaxWidth: ui.Percent(100)},
				OnClick: func(e *ui.PointerEvent) { e.StopPropagation() },
				OnKeyDown: func(e *ui.KeyEvent) {
					if i, ok := step(e, now, len(list), 8, nil); ok {
						at.Set(i)
						handle.Reveal(float64(i)*height, float64(i+1)*height)
						e.StopPropagation()
					}
				},
			},
				ui.TextField(ui.TextFieldProps{
					Value: query.Get(), OnChange: func(s string) { query.Set(s); at.Set(0) }, Placeholder: p.Placeholder, AutoFocus: true,
					Prefix: icon(icons.Search, 16), OnSubmit: func() { run(now) },
				}),
				when(len(list) == 0, text("muted", "Nothing found")),
				ui.VirtualList(ui.VirtualListProps{
					Count: len(list), RowHeight: height, Handle: handle, Style: ui.Style{Height: ui.Px(float64(min(len(list), 9)) * height)},
					Row: func(i int) ui.Node {
						c := list[i]
						return ui.BoxWithProps(ui.BoxProps{
							Name: "option", State: selected(i == now), OnClick: func(e *ui.PointerEvent) { e.StopPropagation(); run(i) },
							OnPointerMove: func(*ui.PointerEvent) { at.Set(i) },
						}, icon(c.Icon, 16), ui.Text(c.Label), ui.Spacer(), when(c.title != "", text("small muted", c.title)),
							when(c.Shortcut.Key != ui.KeyUnknown, Kbd(strings.Split(c.Shortcut.String(), "+")...)))
					},
				}))))
}

// fuzzy reports whether the letters of q occur in s in that order, and how well.
func fuzzy(q, s string) (score int, ok bool) {
	if i := strings.Index(s, q); i >= 0 {
		score = 1000 - i
		if i == 0 || s[i-1] == ' ' {
			score += 500
		}
		return score, true
	}
	at := 0
	runes := []rune(s)
	for _, r := range q {
		if r == ' ' {
			continue
		}
		i := slices.Index(runes[at:], r)
		if i < 0 {
			return 0, false
		}
		score -= i
		at += i + 1
	}
	return score, true
}
