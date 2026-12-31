# Feedback

What is going on, and what has happened. For messages that disappear by themselves, see
[Toaster](overlays.md#toaster-and-usetoasts).

- [Alert](#alert) · [Badge](#badge) · [Chip](#chip) · [EmptyState](#emptystate)
- [ProgressBar](#progressbar) · [CircularProgress](#circularprogress) · [Spinner](#spinner) · [Skeleton and SkeletonText](#skeleton-and-skeletontext)
- [Sparkline](#sparkline)

<!-- given: func restart() {} -->
<!-- given: func hide() {} -->

## Tones

The `Tone` gives a meaning and so a color: `widgets.Neutral`, `Primary`, `Info`, `Success`, `Warning` and `Danger`. The colors come from the theme.

## Alert

A message in the page that stays.

<!-- show: alert 520x280 -->
<img src="../images/widgets/alert.png" width="520" alt="Four messages in different colors">

```go
return ui.ColumnWithProps(ui.StackProps{Gap: 10},
	widgets.Alert(widgets.AlertProps{
		Tone:  widgets.Info,
		Title: "An update is available",
		Text:  "It will be installed at the next start.",
		Action: ui.ButtonWithProps(ui.ButtonProps{
			Variant: ui.Outlined,
			Text:    "Restart",
			OnClick: restart,
		}),
	}),
	widgets.Alert(widgets.AlertProps{
		Tone: widgets.Success,
		Text: "Everything was saved.",
	}),
	widgets.Alert(widgets.AlertProps{
		Tone: widgets.Warning,
		Text: "The disk is almost full.",
	}),
	widgets.Alert(widgets.AlertProps{
		Tone:    widgets.Danger,
		Title:   "No connection",
		Text:    "Check your network.",
		OnClose: hide,
	}),
)
```

With `OnClose`, it has a cross. Stop rendering it then.

## Badge

A word or a number, such as a status.

<!-- show: badge 420x60 -->
<img src="../images/widgets/badge.png" width="420" alt="Badges in six colors">

```go
return ui.RowWithProps(ui.StackProps{Gap: 8},
	widgets.Badge("Draft", widgets.Neutral),
	widgets.Badge("New", widgets.Primary),
	widgets.Badge("Info", widgets.Info),
	widgets.Badge("Done", widgets.Success),
	widgets.Badge("Beta", widgets.Warning),
	widgets.Badge("Failed", widgets.Danger),
)
```

## Chip

Like a badge, but the user can click on it or remove it, for example for filters.

<!-- show: chip 340x70 -->
<img src="../images/widgets/chip.png" width="340" alt="A selected and a removable chip">

```go
mine := ui.UseState(ctx, "mine", true)
return ui.RowWithProps(ui.StackProps{Gap: 8},
	widgets.Chip(widgets.ChipProps{
		Text:     "Only mine",
		Icon:     icons.Filter,
		Selected: mine.Get(),
		OnClick:  func() { mine.Set(!mine.Get()) },
	}),
	widgets.Chip(widgets.ChipProps{Text: "ada@example.com", OnRemove: hide}),
)
```

## EmptyState

Instead of an empty list: what would be here, and how to begin.

<!-- show: emptystate 380x220 -->
<img src="../images/widgets/emptystate.png" width="380" alt="An icon, a text and a button">

```go
return widgets.EmptyState(widgets.EmptyStateProps{
	Icon:   icons.Inbox,
	Title:  "No messages",
	Text:   "New messages appear here.",
	Action: ui.Button("Write one", restart),
})
```

## ProgressBar

`Value` goes from 0 to 1. If nobody knows how long it takes, set `Indeterminate`.

<!-- show: progressbar 360x80 -->
<img src="../images/widgets/progressbar.png" width="360" alt="Two bars">

```go
return ui.ColumnWithProps(ui.StackProps{Gap: 14},
	widgets.ProgressBar(widgets.ProgressBarProps{Value: 0.6}),
	widgets.ProgressBar(widgets.ProgressBarProps{Value: 0.9, Tone: widgets.Warning}),
)
```

## CircularProgress

The same as a ring, with something in the middle. The second number is its size.

<!-- show: circularprogress 200x100 -->
<img src="../images/widgets/circularprogress.png" width="200" alt="A ring with a number">

```go
return ui.Row(widgets.CircularProgress(0.6, 60, ui.Text("60")))
```

## Spinner

Something is in progress, for a short time. The number is its size.

<!-- show: spinner 160x70 -->
<img src="../images/widgets/spinner.png" width="160" alt="A part of a circle">

```go
return ui.RowWithProps(ui.StackProps{Gap: 10, Align: ui.AlignCenter},
	widgets.Spinner(20),
	ui.Text("Loading …"),
)
```

It moves, so the window is painted all the time. Remove it when it is not needed.

## Skeleton and SkeletonText

Gray areas in the place of content that is still loading. The page does not jump when the content arrives.

<!-- show: skeleton 340x130 -->
<img src="../images/widgets/skeleton.png" width="340" alt="Gray lines">

```go
return ui.ColumnWithProps(ui.StackProps{Gap: 12},
	widgets.Skeleton(ui.Px(120), 20), // width and height
	widgets.SkeletonText(3),          // lines
)
```

## Sparkline

A tiny chart without axes, for a line of text or a table.

<!-- show: sparkline 260x70 -->
<img src="../images/widgets/sparkline.png" width="260" alt="A small line">

```go
return widgets.Sparkline([]float64{2, 4, 3, 6, 5, 8, 7, 9},
	ui.Style{Width: ui.Px(160)},
)
```

For everything else, see [Charts](charts.md).
