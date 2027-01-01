// Windows shows menus, further windows, modal windows and native dialogs. They need a
// backend that supports them, such as SDL, the default.
package main

import (
	"fmt"
	"log"
	"strings"

	"github.com/mcisback/go-react-gui/ui"
	"github.com/mcisback/go-react-gui/widgets"
)

type MenuItem struct {
	Label  string
	Action func()
	Items  []MenuItem // of a submenu
}

type MenuProps struct {
	Label     string
	Items     []MenuItem
	Placement ui.Placement
	Variant   ui.Variant
	OnDone    func() // an item was chosen
}

// Menu is a button that opens a list of actions. It uses itself for submenus.
func Menu(ctx ui.Context, p MenuProps) ui.Node {
	open := ui.UseState(ctx, "open", false)
	done := func() {
		open.Set(false)
		if p.OnDone != nil {
			p.OnDone()
		}
	}

	var popup ui.Node
	if open.Get() {
		var rows []ui.Node
		for _, item := range p.Items {
			if item.Items != nil {
				rows = append(rows, ui.ComponentWithProps(Menu, MenuProps{
					Label:     item.Label + " ›",
					Items:     item.Items,
					Placement: ui.PlaceRight,
					Variant:   ui.Ghost,
					OnDone:    done,
				}))
				continue
			}
			rows = append(rows, ui.ButtonWithProps(ui.ButtonProps{
				Variant: ui.Ghost,
				OnClick: func() {
					done()
					item.Action()
				},
			},
				ui.Text(item.Label),
				ui.Spacer(),
			))
		}
		popup = ui.Popup(ui.PopupProps{
			CSSClasses: []string{"menu"},
			Gap:        4,
			Placement:  p.Placement,
			MatchWidth: true,
			OnDismiss:  func() { open.Set(false) },
		}, rows...)
	}
	return ui.Box(
		ui.ButtonWithProps(ui.ButtonProps{
			Variant: p.Variant,
			OnClick: func() { open.Update(func(o bool) bool { return !o }) },
		},
			ui.Text(p.Label),
			ui.Spacer(),
		),
		popup,
	)
}

type InspectorProps struct {
	Count ui.State[int]
}

// Inspector lives in its own window but shares state with the main one.
func Inspector(ctx ui.Context, p InspectorProps) ui.Node {
	window := ui.UseWindow(ctx)
	return ui.ColumnWithProps(ui.StackProps{Gap: 12, Padding: 16, Align: ui.AlignStart},
		ui.Text(fmt.Sprintf("Shared count: %d", p.Count.Get())),
		ui.Button("Add one", func() { p.Count.Update(func(n int) int { return n + 1 }) }),
		ui.ButtonWithProps(ui.ButtonProps{
			Variant: ui.Secondary,
			OnClick: func() { window.SetSize(420, 260) },
		},
			ui.Text("Enlarge"),
		),
	)
}

func App(ctx ui.Context) ui.Node {
	window := ui.UseWindow(ctx)
	count := ui.UseState(ctx, "count", 0)
	inspector := ui.UseState(ctx, "inspector", false)
	confirm := ui.UseState(ctx, "confirm", false)
	status := ui.UseState(ctx, "status", "Ready")

	var windows []ui.Node
	if inspector.Get() {
		windows = append(windows, ui.Keyed("inspector", ui.SubWindow(ui.WindowProps{
			Title:   "Inspector",
			Width:   300,
			Height:  180,
			OnClose: func() { inspector.Set(false) },
		}, ui.ComponentWithProps(Inspector, InspectorProps{Count: count}))))
	}
	if confirm.Get() {
		answer := func(s string) func() { return func() { confirm.Set(false); status.Set(s) } }
		windows = append(windows, ui.Keyed("confirm", ui.SubWindow(ui.WindowProps{
			Title:     "Reset?",
			Width:     280,
			Height:    120,
			FixedSize: true,
			Modal:     true,
			OnClose:   answer("Not reset"),
		}, ui.ColumnWithProps(ui.StackProps{Gap: 16, Padding: 16},
			ui.Text("Set the count back to zero?"),
			ui.RowWithProps(ui.StackProps{Gap: 8, Justify: ui.JustifyEnd},
				ui.ButtonWithProps(ui.ButtonProps{
					Variant: ui.Secondary,
					OnClick: answer("Not reset"),
				},
					ui.Text("No"),
				),
				ui.Button("Yes", func() { count.Set(0); answer("Reset")() }),
			),
		))))
	}

	// On macOS, this menu is at the top of the screen, and elsewhere in the window.
	commands := []widgets.Command{
		{Label: "Add one", Shortcut: widgets.Shortcut{Key: ui.KeyU, Primary: true}, Run: func() { count.Set(count.Get() + 1) }},
		{Label: "Back to zero", Disabled: count.Get() == 0, Run: func() { count.Set(0) }},
		{Label: "Inspector", Shortcut: widgets.Shortcut{Key: ui.KeyI, Primary: true}, Checked: inspector.Get(), Run: func() { inspector.Set(!inspector.Get()) }},
	}
	content := ui.ColumnWithProps(ui.StackProps{Gap: 16, Padding: 16, Align: ui.AlignStart},
		widgets.SystemMenuBar([]widgets.MenuItem{{Command: widgets.Command{Label: "Count"}, Items: widgets.Items(commands...)}}),
		ui.ComponentWithProps(Menu, MenuProps{
			Label: "File",
			Items: []MenuItem{
				{
					Label: "Open…",
					Action: func() {
						window.ShowFileDialog(ui.FileDialog{
							Multiple: true,
							Filters: []ui.FileFilter{
								{Name: "Go files", Extensions: []string{"go"}},
								{Name: "All files"},
							},
						}, func(paths []string, err error) {
							switch {
							case err != nil:
								status.Set("Error: " + err.Error())
							case len(paths) == 0:
								status.Set("Nothing chosen")
							default:
								status.Set("Chosen: " + strings.Join(paths, ", "))
							}
						})
					},
				},
				{
					Label: "Windows",
					Items: []MenuItem{
						{Label: "Inspector", Action: func() { inspector.Set(true) }},
						{Label: "Reset count", Action: func() { confirm.Set(true) }},
					},
				},
				{
					Label: "About",
					Action: func() {
						window.ShowMessage(ui.MessageDialog{
							Title:   "About",
							Text:    "GoReactGUI with SDL",
							Buttons: []string{"Nice", "Close"},
						},
							func(button int, err error) { status.Set(fmt.Sprint("Button ", button, ", error: ", err)) })
					},
				},
				{Label: "Quit", Action: window.Close},
			},
		}),
		ui.StyledText(ui.TextStyle{Size: 28, Weight: ui.WeightBold},
			fmt.Sprintf("Count: %d", count.Get()),
		),
		ui.Text(status.Get()),
		ui.Fragment(windows...),
	)
	return widgets.Shortcuts(commands, content)
}

func main() {
	err := ui.Run(ui.WindowOptions{
		Title: "Windows", Width: 420, Height: 260, ID: "com.example.goreactgui.windows",
		OnStartedAgain: func([]string) {}, // the window comes to the front instead of a second one
	}, App)
	if err != nil {
		log.Fatal(err)
	}
}
