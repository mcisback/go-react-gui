package widgets

import (
	"time"

	"github.com/mcisback/go-react-gui/icons"
	"github.com/mcisback/go-react-gui/ui"
)

// Tooltip explains its child after the pointer has rested on it for a moment.
func Tooltip(s string, child ui.Node) ui.Node {
	return HoverCard(HoverCardProps{Child: child, CSSClasses: []string{"tooltip"}, Placement: ui.PlaceAbove, Passive: true}, ui.Text(s))
}

// HoverCardProps configures a HoverCard.
type HoverCardProps struct {
	Child      ui.Node
	CSSClasses []string // of the popup; "card" by default
	Placement  ui.Placement
	Delay      time.Duration // 0 means half a second
	Passive    bool          // the popup ignores the pointer
}

// HoverCard shows more about its child while the pointer is on it or, unless Passive is set, on
// the card itself.
func HoverCard(p HoverCardProps, content ...ui.Node) ui.Node {
	return ui.ComponentWithProps(hoverCard, hoverCardProps{p, content})
}

type hoverCardProps struct {
	HoverCardProps
	content []ui.Node
}

func hoverCard(ctx ui.Context, p hoverCardProps) ui.Node {
	over, visible := ui.UseState(ctx, "over", false), ui.UseState(ctx, "visible", false)
	if p.Delay == 0 {
		p.Delay = 500 * time.Millisecond
	}
	if p.CSSClasses == nil {
		p.CSSClasses = []string{"card"}
	}
	ui.UseEffect(ctx, "wait", func() func() {
		show, delay := over.Get(), p.Delay
		if !show {
			if p.Passive || !visible.Get() {
				visible.Set(false)
				return nil
			}
			delay = 200 * time.Millisecond // time to reach the card
		}
		t := time.AfterFunc(delay, func() { visible.Set(show) })
		return func() { t.Stop() }
	}, ui.On(over.Get()))
	enter, leave := func(*ui.PointerEvent) { over.Set(true) }, func(*ui.PointerEvent) { over.Set(false) }
	card := ui.Fragment(p.content...)
	if !p.Passive {
		card = ui.BoxWithProps(ui.BoxProps{OnPointerEnter: enter, OnPointerLeave: leave, OnPointerDown: func(e *ui.PointerEvent) { e.StopPropagation() }}, p.content...)
	}
	return ui.BoxWithProps(ui.BoxProps{
		Name: "hover", OnPointerEnter: enter, OnPointerLeave: leave,
		OnPointerDown: func(*ui.PointerEvent) { over.Set(false); visible.Set(false) },
	}, p.Child, when(visible.Get(), ui.Popup(ui.PopupProps{CSSClasses: p.CSSClasses, Placement: p.Placement, Gap: 6, Passive: p.Passive, Persistent: true}, card)))
}

// PopoverProps configures a Popover.
type PopoverProps struct {
	CSSClasses []string // in addition to "popover"
	Placement  ui.Placement
	Open       ui.Binding[bool]
	// Trigger returns what opens the popover, usually a button that calls toggle.
	Trigger func(toggle func()) ui.Node
	// Content is evaluated while the popover is open. close closes it.
	Content func(close func()) ui.Node
}

// Popover shows a panel next to a button. In stylesheets it is a "popup" with the class
// "popover".
func Popover(p PopoverProps) ui.Node { return ui.ComponentWithProps(popover, p) }

func popover(ctx ui.Context, p PopoverProps) ui.Node {
	open := ui.UseBinding(ctx, "open", p.Open, false, nil)
	var panel ui.Node
	if open.Get() {
		close := func() { open.Set(false) }
		panel = ui.Popup(ui.PopupProps{CSSClasses: classes("popover", p.CSSClasses), Placement: p.Placement, Gap: 6, OnDismiss: close}, p.Content(close))
	}
	return ui.BoxWithProps(ui.BoxProps{Name: "hover"}, p.Trigger(func() { open.Set(!open.Get()) }), panel)
}

// DialogProps configures a Dialog.
type DialogProps struct {
	ID         string
	CSSClasses []string
	Title      string
	Text       string
	Width      float64 // 0 means 440
	Tone       Tone    // shows an icon
	// Footer is at the bottom, usually buttons.
	Footer []ui.Node
	// OnClose is called when the user presses Escape or clicks on the close button or, unless
	// Modal is set, outside of the dialog.
	OnClose func()
	// Modal dialogs can only be left with their buttons or Escape.
	Modal bool
}

// Dialog shows its children in the middle of the window, above everything else, for as long
// as it is rendered. It works with every backend. While it is open, the keyboard stays inside,
// and afterwards the focus is where it was.
//
// Its name in stylesheets is "dialog"; its parts are header, title, text, body and footer. The
// darkened area around it is the "backdrop".
func Dialog(p DialogProps, children ...ui.Node) ui.Node {
	if p.Width == 0 {
		p.Width = 440
	}
	var mark, close ui.Node
	if p.Tone != Neutral {
		mark = ui.Icon(ui.IconProps{Icon: p.Tone.icon(), Size: 20, CSSClasses: []string{string(p.Tone)}})
	}
	if p.OnClose != nil && !p.Modal {
		close = closeButton(p.OnClose)
	}
	return ui.Popup(ui.PopupProps{Inside: true, Placement: ui.PlaceFill, OnDismiss: func() { call("OnClose", p.OnClose) }},
		ui.BoxWithProps(ui.BoxProps{Name: "backdrop", OnClick: func(*ui.PointerEvent) {
			if !p.Modal {
				call("OnClose", p.OnClose)
			}
		}},
			ui.BoxWithProps(ui.BoxProps{
				Name: "dialog", ID: p.ID, CSSClasses: p.CSSClasses, Composite: true, Style: ui.Style{Width: ui.Px(p.Width), MaxWidth: ui.Percent(100)},
				OnClick: func(e *ui.PointerEvent) { e.StopPropagation() },
			},
				when(p.Title != "" || close != nil, partOf("header", mark, part("title", p.Title), ui.Spacer(), close)),
				when(p.Text != "", part("text", p.Text)),
				when(len(children) > 0, partOf("body", children...)),
				when(len(p.Footer) > 0, partOf("footer", p.Footer...)))))
}

// ConfirmDialogProps configures a ConfirmDialog.
type ConfirmDialogProps struct {
	Title, Text string
	Tone        Tone
	Confirm     string // label of the button; by default "OK"
	Cancel      string // by default "Cancel"
	// Destructive warns with the color of the button.
	Destructive bool
	Loading     bool // while the action is in progress
	OnConfirm   func()
	OnCancel    func()
}

// ConfirmDialog asks a question. The button for confirming has the focus, unless that would
// be destructive.
func ConfirmDialog(p ConfirmDialogProps) ui.Node { return ui.ComponentWithProps(confirmDialog, p) }

func confirmDialog(ctx ui.Context, p ConfirmDialogProps) ui.Node {
	yes, no := ui.UseFocus(ctx, "yes"), ui.UseFocus(ctx, "no")
	ui.UseEffect(ctx, "focus", func() func() {
		if p.Destructive {
			no.Focus()
		} else {
			yes.Focus()
		}
		return nil
	}, ui.Once())
	variant := ui.Primary
	if p.Destructive {
		variant = ui.Danger
	}
	if p.Confirm == "" {
		p.Confirm = "OK"
	}
	if p.Cancel == "" {
		p.Cancel = "Cancel"
	}
	return Dialog(DialogProps{Title: p.Title, Text: p.Text, Tone: p.Tone, OnClose: p.OnCancel, Modal: true, Footer: []ui.Node{
		ActionButton(ActionButtonProps{Variant: ui.Secondary, Text: p.Cancel, Handle: no, OnClick: p.OnCancel}),
		ActionButton(ActionButtonProps{Variant: variant, Text: p.Confirm, Handle: yes, Loading: p.Loading, OnClick: p.OnConfirm}),
	}})
}

// DrawerProps configures a Drawer.
type DrawerProps struct {
	ID         string
	CSSClasses []string
	Title      string
	Width      float64 // 0 means 360
	Left       bool    // at the left edge instead of the right one
	OnClose    func()
}

// Drawer shows a panel along the edge of the window, above everything else, for as long as it
// is rendered. Its name in stylesheets is "drawer"; its parts are header, title and body.
func Drawer(p DrawerProps, children ...ui.Node) ui.Node {
	if p.Width == 0 {
		p.Width = 360
	}
	justify, side := ui.JustifyEnd, "right"
	if p.Left {
		justify, side = ui.JustifyStart, "left"
	}
	return ui.Popup(ui.PopupProps{Inside: true, Placement: ui.PlaceFill, OnDismiss: func() { call("OnClose", p.OnClose) }},
		ui.BoxWithProps(ui.BoxProps{Name: "backdrop", CSSClasses: []string{"edge"}, Style: ui.Style{Justify: justify}, OnClick: func(*ui.PointerEvent) { call("OnClose", p.OnClose) }},
			ui.BoxWithProps(ui.BoxProps{
				Name: "drawer", ID: p.ID, CSSClasses: classes(side, p.CSSClasses), Composite: true, Style: ui.Style{Width: ui.Px(p.Width), MaxWidth: ui.Percent(90)},
				OnClick: func(e *ui.PointerEvent) { e.StopPropagation() },
			},
				partOf("header", part("title", p.Title), ui.Spacer(), closeButton(p.OnClose)),
				ui.ScrollViewWithProps(ui.ScrollProps{CSSClasses: []string{"body"}, Gap: 12}, children...))))
}

var _ = icons.X
