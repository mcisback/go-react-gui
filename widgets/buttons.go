package widgets

import (
	"cmp"
	"time"

	"github.com/mcisback/go-react-gui/icons"
	"github.com/mcisback/go-react-gui/ui"
)

// IconButtonProps configures an IconButton.
type IconButtonProps struct {
	ID         string
	CSSClasses []string
	Icon       *icons.Icon
	// Label says what the button does. It appears as a tooltip.
	Label    string
	Variant  ui.Variant
	Size     float64 // of the icon; 0 means 16
	Selected bool
	Disabled bool
	OnClick  func()
}

// IconButton is a button with an icon and a tooltip. In stylesheets it is a "button" with
// the class "icon-button".
func IconButton(p IconButtonProps) ui.Node {
	b := ui.ButtonWithProps(ui.ButtonProps{
		ID: p.ID, CSSClasses: classes("icon-button", p.CSSClasses), Variant: p.Variant, State: selected(p.Selected),
		Disabled: p.Disabled, OnClick: p.OnClick, Label: p.Label,
	}, icon(p.Icon, p.Size))
	if p.Label == "" {
		return b
	}
	return Tooltip(p.Label, b)
}

// ActionButtonProps configures an ActionButton.
type ActionButtonProps struct {
	ID         string
	CSSClasses []string
	Text       string
	Icon       *icons.Icon // before the text
	Trailing   *icons.Icon // after the text
	Variant    ui.Variant
	// Loading shows that the action is in progress and prevents it from being started again.
	Loading  bool
	Disabled bool
	Handle   *ui.FocusHandle
	OnClick  func()
}

// ActionButton is a button with icons that can show progress. In stylesheets it is a
// "button", with the class "loading" while it is.
func ActionButton(p ActionButtonProps) ui.Node {
	own := ""
	lead := icon(p.Icon, 16)
	if p.Loading {
		own, lead = "loading", Spinner(14)
	}
	return ui.ButtonWithProps(ui.ButtonProps{
		ID: p.ID, CSSClasses: classes(own, p.CSSClasses), Variant: p.Variant, Disabled: p.Disabled || p.Loading,
		Handle: p.Handle, OnClick: p.OnClick,
	}, lead, ui.Text(p.Text), icon(p.Trailing, 14))
}

// ToggleButtonProps configures a ToggleButton.
type ToggleButtonProps struct {
	ID         string
	CSSClasses []string
	Text       string
	Label      string // the name of a button with only an icon; not shown
	Icon       *icons.Icon
	Value      ui.Binding[bool]
	Default    bool
	Disabled   bool
	OnChange   func(bool)
}

// ToggleButton is a button that stays pressed. In stylesheets it is a "button" that is
// :selected.
func ToggleButton(p ToggleButtonProps) ui.Node { return ui.ComponentWithProps(toggleButton, p) }

func toggleButton(ctx ui.Context, p ToggleButtonProps) ui.Node {
	v := ui.UseBinding(ctx, "value", p.Value, p.Default, p.OnChange)
	return ui.ButtonWithProps(ui.ButtonProps{
		ID: p.ID, CSSClasses: p.CSSClasses, Variant: ui.Ghost, State: selected(v.Get()), Disabled: p.Disabled,
		OnClick: func() { v.Set(!v.Get()) }, Label: p.Label,
	}, icon(p.Icon, 16), when(p.Text != "", ui.Text(p.Text)))
}

// CopyButtonProps configures a CopyButton.
type CopyButtonProps struct {
	Text  string // to be copied
	Label string // empty shows only an icon
}

// CopyButton copies a text to the clipboard and confirms that for a moment.
func CopyButton(p CopyButtonProps) ui.Node { return ui.ComponentWithProps(copyButton, p) }

func copyButton(ctx ui.Context, p CopyButtonProps) ui.Node {
	window := ui.UseWindow(ctx)
	copied := ui.UseState(ctx, "copied", 0)
	n := copied.Get()
	ui.UseEffect(ctx, "back", func() func() {
		if n == 0 {
			return nil
		}
		t := time.AfterFunc(1500*time.Millisecond, func() { copied.Set(0) })
		return func() { t.Stop() }
	}, ui.On(n))
	i := icons.Copy
	if n > 0 {
		i = icons.Check
	}
	var classes []string
	if p.Label == "" {
		classes = []string{"icon-button"} // a square
	}
	return ui.ButtonWithProps(ui.ButtonProps{Variant: ui.Ghost, CSSClasses: classes, Label: cmp.Or(p.Label, "Copy"), OnClick: func() {
		if window.WriteClipboard(p.Text) == nil {
			copied.Set(n + 1)
		}
	}}, icon(i, 14), when(p.Label != "", ui.Text(p.Label)))
}

// ButtonGroup joins buttons that belong together. Its name in stylesheets is "buttongroup".
func ButtonGroup(buttons ...ui.Node) ui.Node {
	return ui.BoxWithProps(ui.BoxProps{Name: "buttongroup"}, buttons...)
}

// MenuButtonProps configures a MenuButton or SplitButton.
type MenuButtonProps struct {
	ID         string
	CSSClasses []string
	Text       string
	Label      string // the name of a button with only an icon; not shown. By default "More"
	Icon       *icons.Icon
	Variant    ui.Variant
	Disabled   bool
	Items      []MenuItem
	OnClick    func() // of the main part of a SplitButton
}

// MenuButton opens a menu.
func MenuButton(p MenuButtonProps) ui.Node { return ui.ComponentWithProps(menuButton, p) }

func menuButton(ctx ui.Context, p MenuButtonProps) ui.Node {
	open := ui.UseState(ctx, "open", false)
	trailing := icon(icons.ChevronDown, 14)
	if p.Text == "" {
		trailing = nil
		p.Label = cmp.Or(p.Label, "More")
	}
	return ui.ButtonWithProps(ui.ButtonProps{
		ID: p.ID, CSSClasses: p.CSSClasses, Variant: p.Variant, Disabled: p.Disabled, Label: p.Label, OnClick: func() { open.Set(!open.Get()) },
	}, icon(p.Icon, 16), when(p.Text != "", ui.Text(p.Text)), trailing,
		when(open.Get(), Menu(MenuProps{Items: p.Items, OnClose: func() { open.Set(false) }})))
}

// SplitButton is a button for the usual action, next to a menu with others.
func SplitButton(p MenuButtonProps) ui.Node {
	return ButtonGroup(
		ActionButton(ActionButtonProps{ID: p.ID, CSSClasses: p.CSSClasses, Text: p.Text, Icon: p.Icon, Variant: p.Variant, Disabled: p.Disabled, OnClick: p.OnClick}),
		MenuButton(MenuButtonProps{CSSClasses: []string{"icon-button"}, Icon: icons.ChevronDown, Variant: p.Variant, Disabled: p.Disabled, Items: p.Items}))
}
