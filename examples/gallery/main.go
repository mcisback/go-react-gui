// Gallery shows the components of package widgets: live, in all themes, and with the source of
// each example.
//
//	go run ./examples/gallery
//	go run ./examples/gallery -theme "Windows 11" -mode dark -backend ebitengine
package main

import (
	_ "embed"
	"log"
	"strings"

	"github.com/mcisback/go-react-gui/examples/internal/kit"
	"github.com/mcisback/go-react-gui/icons"
	"github.com/mcisback/go-react-gui/ui"
	"github.com/mcisback/go-react-gui/widgets"
)

//go:generate go run ../../greg styles build .

//go:embed demos.go
var source string

// sourceOf returns the code of a function in demos.go.
func sourceOf(name string) string {
	_, rest, ok := strings.Cut(source, "\nfunc "+name+"(")
	if !ok {
		return ""
	}
	body, _, _ := strings.Cut(rest, "\n}\n")
	return "func " + name + "(" + strings.ReplaceAll(body, "\t", "    ") + "\n}"
}

// Demo is an entry of the catalog.
type Demo struct {
	Category string
	Name     string // of the components
	Func     string // in demos.go
	About    string
	Show     func(ui.Context) ui.Node
}

func App(ctx ui.Context) ui.Node {
	query := ui.UseState(ctx, "query", "")
	page := ui.UseState(ctx, "page", demos[0].Category)
	palette := ui.UseState(ctx, "palette", false)

	var nav []widgets.NavItem
	symbols := map[string]*icons.Icon{
		"Text":        icons.FileText,
		"Buttons":     icons.Play,
		"Inputs":      icons.Edit,
		"Choices":     icons.CheckCircle,
		"Dates":       icons.Calendar,
		"Forms":       icons.Save,
		"Navigation":  icons.Menu,
		"Menus":       icons.List,
		"Containers":  icons.Layers,
		"Overlays":    icons.Message,
		"Feedback":    icons.Bell,
		"Collections": icons.Table,
		"Charts":      icons.Chart,
		"Files":       icons.Folder,
		"Drawing":     icons.Image,
	}
	var commands []widgets.Command
	for _, d := range demos {
		if len(nav) == 0 || nav[len(nav)-1].Label != d.Category {
			nav = append(nav, widgets.NavItem{
				Label: d.Category,
				Icon:  symbols[d.Category],
			})
		}
		commands = append(commands, widgets.Command{
			ID:    d.Name,
			Label: d.Name,
			Group: d.Category,
			Run:   func() { query.Set(d.Name) },
		})
	}
	nav = append(nav, widgets.NavItem{
		Label: "Settings",
		Title: true,
	}, widgets.NavItem{Label: "Appearance", Icon: icons.Settings})

	open := widgets.Command{
		Label:    "Find a component",
		Icon:     icons.Search,
		Shortcut: widgets.Shortcut{Key: ui.KeyK, Primary: true},
		Run:      func() { palette.Set(true) },
	}

	var cards []ui.Node
	words := strings.Fields(strings.ToLower(query.Get()))
next:
	for _, d := range demos {
		if len(words) == 0 && d.Category != page.Get() {
			continue
		}
		for _, w := range words {
			if !strings.Contains(strings.ToLower(d.Name+" "+d.Category+" "+d.About), w) {
				continue next
			}
		}
		cards = append(cards, ui.Keyed(d.Name, ui.ComponentWithProps(DemoCard, d)))
	}
	title := page.Get()
	if len(words) > 0 {
		title = widgetsCount(len(cards))
	}
	if len(cards) == 0 {
		cards = append(cards, widgets.EmptyState(widgets.EmptyStateProps{
			Icon:  icons.Search,
			Title: "Nothing found",
			Text:  "Try a shorter word, or choose a category.",
		}))
	}
	content := ui.ColumnWithProps(ui.StackProps{CSSClasses: kit.Class("main")},
		ui.RowWithProps(ui.StackProps{CSSClasses: kit.Class("gallery-head")},
			widgets.Heading(1, title),
			ui.Spacer(),
			widgets.SearchInput(widgets.InputProps{
				Value: query.Bind(),
				Style: ui.Style{Width: ui.Px(230)},
			}),
			widgets.IconButton(widgets.IconButtonProps{
				Icon:    icons.Terminal,
				Label:   open.Label + "  " + open.Shortcut.String(),
				Variant: ui.Ghost,
				OnClick: open.Run,
			}),
		),
		ui.Keyed(title, ui.ScrollViewWithProps(ui.ScrollProps{
			CSSClasses: kit.Class("gallery"),
			Gap:        16,
		}, cards...)),
	)
	if page.Get() == "Appearance" && len(words) == 0 {
		content = ui.ColumnWithProps(ui.StackProps{CSSClasses: kit.Class("main")},
			ui.Component(kit.Appearance),
		)
	}
	var finder ui.Node
	if palette.Get() {
		finder = widgets.CommandPalette(widgets.CommandPaletteProps{
			Commands: commands,
			OnClose:  func() { palette.Set(false) },
		})
	}
	return widgets.Toaster(widgets.Shortcuts([]widgets.Command{open},
		ui.BoxWithProps(ui.BoxProps{CSSClasses: kit.Class("layout")},
			ui.ColumnWithProps(ui.StackProps{CSSClasses: kit.Class("sidebar")},
				kit.Label("brand", "Components"),
				ui.ScrollView(
					widgets.NavList(widgets.NavListProps{
						Items: nav,
						Value: ui.Bind(page.Get(), func(s string) { query.Set(""); page.Set(s) }),
					}),
				),
			),
			content,
		), finder))
}

func widgetsCount(n int) string { return kit.Count(n, "result") }

// DemoCard shows an example, and its source if the user wants to see it.
func DemoCard(ctx ui.Context, d Demo) ui.Node {
	code := ui.UseState(ctx, "code", false)
	var text ui.Node
	if code.Get() {
		text = widgets.CodeBlock(sourceOf(d.Func))
	}
	return widgets.CardWithProps(widgets.CardProps{
		Title:       d.Name,
		Description: d.About,
		Actions: []ui.Node{
			widgets.ToggleButton(widgets.ToggleButtonProps{
				Text:  "Code",
				Icon:  icons.Code,
				Value: code.Bind(),
			}),
		},
	},
		ui.ColumnWithProps(ui.StackProps{CSSClasses: kit.Class("demo")},
			ui.Component(d.Show),
		),
		text,
	)
}

var options = kit.Options{
	Name:   "gallery",
	Title:  "Gallery",
	Width:  1080,
	Height: 760,
	Styles: GalleryStyles,
}

func main() {
	if err := kit.Main(options, App); err != nil {
		log.Fatal(err)
	}
}
