# Navigation

- [NavList](#navlist) · [Tabs](#tabs) · [Breadcrumb](#breadcrumb) · [Pagination](#pagination) · [Steps](#steps)

There is no router and there are no addresses. The current page is a state like any other: store its name, and render what belongs to it.
`greg new MyApp -template sidebar` creates an application that works like that, and the
[tutorial about a dashboard](../tutorials/05-budget-dashboard.md) builds one.

## NavList

The entries of a sidebar.

<!-- show: navlist 260x290 -->
<img src="../images/widgets/navlist.png" width="260" alt="Entries with icons, a number and a nested list">

```go
page := ui.UseState(ctx, "page", "Inbox")
return widgets.NavList(widgets.NavListProps{
	Value: page.Bind(),
	Items: []widgets.NavItem{
		{Label: "Mail", Title: true},
		{Label: "Inbox", Icon: icons.Inbox, Badge: "12"},
		{Label: "Sent", Icon: icons.Send},
		{
			Label: "Folders",
			Icon:  icons.Folder,
			Items: []widgets.NavItem{{Label: "Work"}, {Label: "Private"}},
		},
	},
})
```

The value is the `ID` of an entry, or its `Label` if it has none. Give IDs if labels are translated. `Compact` shows only the icons.

## Tabs

Several pages in the same place.

<!-- show: tabs 460x140 -->
<img src="../images/widgets/tabs.png" width="460" alt="Three tabs">

```go
return widgets.Tabs(widgets.TabsProps{
	Default: "General",
	Items: []widgets.TabItem{
		{
			Label:   "General",
			Icon:    icons.Settings,
			Content: widgets.Paragraph("Name and language."),
		},
		{Label: "Accounts", Badge: "2", Content: widgets.Paragraph("Two accounts.")},
		{Label: "Advanced", Content: widgets.Paragraph("Be careful here.")},
	},
})
```

Only the current page is rendered, so the state of the others is lost. `Keep` prevents that. `Vertical` puts the tabs at the left.

**Documents** can be closed and moved. Your code changes the list:

<!-- show: tabs-documents 460x110 -->
<img src="../images/widgets/tabs-documents.png" width="460" alt="Tabs with crosses">

```go
open := ui.UseState(ctx, "open", []string{"main.go", "README.md", "go.mod"})
var items []widgets.TabItem
for _, f := range open.Get() {
	items = append(items, widgets.TabItem{
		Label:    f,
		Icon:     icons.File,
		Closable: true,
		Content:  widgets.Paragraph("The content of " + f),
	})
}
return widgets.Tabs(widgets.TabsProps{
	Items:  items,
	OnMove: func(from, to int) { open.Set(widgets.Move(open.Get(), from, to)) },
	OnClose: func(id string) {
		var rest []string
		for _, f := range open.Get() {
			if f != id {
				rest = append(rest, f)
			}
		}
		open.Set(rest)
	},
})
```

## Breadcrumb

Where the user is, and the way back. The first number says how many entries are visible; if there are more, those in the middle go into a
menu.

<!-- show: breadcrumb 420x60 -->
<img src="../images/widgets/breadcrumb.png" width="420" alt="Four entries, with a menu in the middle">

```go
crumb := func(s string) widgets.Crumb {
	return widgets.Crumb{Label: s, OnClick: func() { log.Print("go to ", s) }}
}
return widgets.Breadcrumb(
	4,
	crumb("Home"),
	crumb("Projects"),
	crumb("2027"),
	crumb("January"),
	crumb("Report"),
)
```

## Pagination

Numbers of pages. The value begins with 0.

<!-- show: pagination 440x70 -->
<img src="../images/widgets/pagination.png" width="440" alt="Page numbers">

```go
page := ui.UseState(ctx, "page", 3)
return widgets.Pagination(widgets.PaginationProps{Pages: 24, Value: page.Bind()})
```

Long lists do not need pages: a [`List`](collections.md#list) or [`DataGrid`](collections.md#datagrid) shows a hundred thousand rows without effort.

## Steps

How far the user has come in a process. The first number is that of the current step, beginning with 0.

<!-- show: steps 460x70 -->
<img src="../images/widgets/steps.png" width="460" alt="Three steps, the second one current">

```go
return widgets.Steps(1, "Cart", "Address", "Payment")
```
