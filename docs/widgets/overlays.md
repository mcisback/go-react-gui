# Dialogs, messages and popups

- [Dialog](#dialog) · [ConfirmDialog](#confirmdialog) · [Drawer](#drawer)
- [Toaster and UseToasts](#toaster-and-usetoasts): short messages
- [Tooltip](#tooltip) · [HoverCard](#hovercard) · [Popover](#popover) · [Popup](#popup)
- [SubWindow](#subwindow)

<!-- given: func remove() {} -->
<!-- given: func save() {} -->

**They are open for as long as they are rendered.** So opening something means to set a state, and closing means to set it back. This pattern
appears in all examples below:

```go
open := ui.UseState(ctx, "open", false)
var dialog ui.Node // nil shows nothing
if open.Get() {
	dialog = widgets.Dialog(widgets.DialogProps{
		Title:   "Hello",
		OnClose: func() { open.Set(false) },
	})
}
return ui.Column(ui.StackProps{},
	ui.Button("Open", func() { open.Set(true) }),
	dialog,
)
```

It does not matter where in the tree they are rendered.

## Dialog

<!-- show: dialog 560x340 -->
<img src="../images/widgets/dialog.png" width="560" alt="A dialog with an input and two buttons">

```go
close := func() { log.Print("close it") }
return widgets.Dialog(widgets.DialogProps{
	Title:   "Edit profile",
	Text:    "Changes are visible to everybody.",
	OnClose: close,
	Footer: []ui.Node{
		ui.ButtonWith(ui.ButtonProps{
			Variant: ui.Ghost,
			Text:    "Cancel",
			OnClick: close,
		}),
		ui.Button("Save", save),
	},
}, widgets.Input(widgets.InputProps{Label: "Name", Default: "Ada", AutoFocus: true}))
```

The keyboard stays inside of the dialog, and returns to where it was afterwards. `OnClose` is called on Escape, a click outside and the
cross. With `Modal`, only Escape and your buttons close it. `greg make:dialog Rename` writes one for you.

## ConfirmDialog

A question before something happens that cannot be undone.

<!-- show: confirmdialog 520x260 -->
<img src="../images/widgets/confirmdialog.png" width="520" alt="A question with a red button">

```go
return widgets.ConfirmDialog(widgets.ConfirmDialogProps{
	Title:       "Delete the project?",
	Text:        "This cannot be undone.",
	Tone:        widgets.Danger,
	Confirm:     "Delete",
	Destructive: true,
	OnConfirm:   remove,
	OnCancel:    func() {},
})
```

Better than a question is a way back: do it, and offer *Undo* in a [message](#toaster-and-usetoasts).

For the dialogs of the system, also for choosing files, see [Native dialogs](../windows.md#native-dialogs).

## Drawer

A panel at the side, for example for filters or details. `Left` puts it at the other side.

<!-- show: drawer 560x300 -->
<img src="../images/widgets/drawer.png" width="560" alt="A panel at the right">

```go
mine := ui.UseState(ctx, "mine", true)
return widgets.Drawer(widgets.DrawerProps{
	Title:   "Filters",
	Width:   280,
	OnClose: func() {},
},
	ui.Checkbox(ui.CheckProps{
		Label:    "Only mine",
		Checked:  mine.Get(),
		OnChange: mine.Set,
	}),
	widgets.RangeSlider(widgets.RangeSliderProps{
		Default: widgets.Range{From: 10, To: 60},
	}),
)
```

## Toaster and UseToasts

Short messages that disappear by themselves. They need one `Toaster` around the application. Everything inside can then show messages:

<!-- show: toast 480x260 click=70,38 -->
<img src="../images/widgets/toast.png" width="480" alt="A message in the corner">

```go
func Shell(ctx ui.Context) ui.Node {
	return widgets.Toaster(widgets.ToasterProps{}, ui.Component(Files))
}

func Files(ctx ui.Context) ui.Node {
	toasts := widgets.UseToasts(ctx)
	return ui.Row(ui.StackProps{}, ui.Button("Delete", func() {
		remove()
		toasts.Show(widgets.Toast{
			Tone:     widgets.Success,
			Title:    "Deleted",
			Text:     "3 files",
			Action:   "Undo",
			OnAction: func() { log.Print("undo") },
		})
	}))
}
```

`UseToasts` must be called in a component *below* the `Toaster`, not in the one that renders it. `Show` works from any goroutine, and returns a
number for `Dismiss`. `Duration` changes how long the message stays; with a negative one, until the user closes it.

## Tooltip

An explanation while the pointer rests on something.

<!-- show: tooltip 300x110 move=60,38 -->
<img src="../images/widgets/tooltip.png" width="300" alt="A button with an explanation">

```go
return ui.Row(ui.StackProps{},
	widgets.Tooltip("Saves all open files", ui.Button("Save", save)),
)
```

## HoverCard

Like a tooltip, but with any content. The pointer can move into it, unless `Passive` is set.

<!-- show: hovercard 320x160 move=40,40 -->
<img src="../images/widgets/hovercard.png" width="320" alt="A card below an avatar">

```go
return ui.Row(ui.StackProps{}, widgets.HoverCard(widgets.HoverCardProps{
	Child: widgets.Avatar("Grace Hopper", 40),
},
	widgets.Heading(4, "Grace Hopper"), widgets.Caption("Wrote the first compiler")))
```

## Popover

A small area at a button, for example for settings.

<!-- show: popover 340x220 click=60,38 -->
<img src="../images/widgets/popover.png" width="340" alt="An open area with an input">

```go
return ui.Row(ui.StackProps{}, widgets.Popover(widgets.PopoverProps{
	Trigger: func(toggle func()) ui.Node {
		return ui.ButtonWith(ui.ButtonProps{
			Variant: ui.Outlined,
			Text:    "Size",
			OnClick: toggle,
		})
	},
	Content: func(close func()) ui.Node {
		return ui.Column(ui.StackProps{Gap: 10, Style: ui.Style{Width: ui.Px(200)}},
			widgets.Input(widgets.InputProps{
				Label:     "Width",
				Default:   "100",
				AutoFocus: true,
			}),
			ui.Button("Apply", close),
		)
	},
}))
```

## Popup

The element below all of them. It appears next to the box that contains it, or somewhere in the window, above everything else. Use it when nothing else
fits.

<!-- show: popup 300x130 click=60,38 -->
<img src="../images/widgets/popup.png" width="300" alt="A box below a button">

```go
open := ui.UseState(ctx, "open", false)
var popup ui.Node
if open.Get() {
	popup = ui.Popup(ui.PopupProps{
		CSSClasses: []string{"menu"},
		Gap:        4,
		OnDismiss:  func() { open.Set(false) },
	},
		ui.Text("Anything you like"),
	)
}
return ui.Row(ui.StackProps{},
	ui.ButtonWith(ui.ButtonProps{Text: "Open", OnClick: func() { open.Set(true) }},
		popup,
	),
)
```

[Windows, popups and dialogs](../windows.md#popups) describes it, and its options are in the [reference](../reference/ui.md#popup).

## SubWindow

A real second window, for example for a preview on another monitor.

```go
open := ui.UseState(ctx, "open", false)
var preview ui.Node
if open.Get() {
	preview = ui.SubWindow(ui.WindowProps{
		Title:   "Preview",
		Width:   480,
		Height:  320,
		OnClose: func() { open.Set(false) },
	},
		ui.Text("This is another window"),
	)
}
return ui.Column(ui.StackProps{},
	ui.Button("Open the preview", func() { open.Set(true) }),
	preview,
)
```

The [tutorial about several windows](../tutorials/08-several-windows.md)
builds an application with them; see also [More windows](../windows.md#more-windows) and the [reference](../reference/ui.md#subwindow).
