// Package kit contains what the larger examples share: a window whose theme the user can
// choose, settings and documents that are saved, a dropdown and notices with an undo
// button. Everything in it is made with the public API.
package kit

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/mcisback/go-react-gui/backend"
	"github.com/mcisback/go-react-gui/backend/ebitengine"
	"github.com/mcisback/go-react-gui/backend/sdl"
	"github.com/mcisback/go-react-gui/themes"
	"github.com/mcisback/go-react-gui/ui"
)

//go:generate go run ../../../greg styles build kit.scss

// Options describe an application.
type Options struct {
	Name          string // of the folder with its data
	Title         string
	Width, Height int
	Styles        *ui.Stylesheet
	Backend       backend.Backend // nil lets the user choose with -backend
	Dir           string          // for data; empty means the user's configuration folder
	Look          Look            // before the user changes it
}

// Main runs an application with the usual flags.
func Main(o Options, app func(ui.Context) ui.Node) error {
	name := flag.String("backend", "sdl", "sdl or ebitengine")
	flag.StringVar(&o.Dir, "data", "", "folder for the data; by default a folder of the user")
	theme := flag.String("theme", "", "start with this theme, such as Bulma or \"Windows 11\"")
	mode := flag.String("mode", "", "start in this mode: system, light or dark")
	flag.Parse()
	o.Backend = sdl.New()
	if *name == "ebitengine" {
		o.Backend = ebitengine.New()
	}
	if o.Dir == "" {
		dir, err := os.UserConfigDir()
		if err != nil {
			return err
		}
		o.Dir = filepath.Join(dir, "goreactgui-examples", o.Name)
	}
	if err := Load(o.Dir, "look", &o.Look); err != nil {
		return err
	}
	if *theme != "" {
		o.Look.Theme = *theme
	}
	if *mode != "" {
		o.Look.Mode = *mode
	}
	return Run(o, app)
}

// Run opens the window.
func Run(o Options, app func(ui.Context) ui.Node) error {
	first := newTheme(o.Look, o.Styles)
	return ui.Run(ui.WindowOptions{
		Title:     o.Title,
		Width:     o.Width,
		Height:    o.Height,
		MinWidth:  420,
		MinHeight: 400,
		Theme:     first,
		Backend:   o.Backend,
	}, func(ctx ui.Context) ui.Node {
		look := ui.UseState(ctx, "look", o.Look)
		l := look.Get()
		// Another theme needs a new object. All other settings change the existing one.
		theme := ui.UseMemo(ctx, "theme", func() *ui.Theme {
			if l.Theme == o.Look.Theme {
				return first
			}
			return newTheme(l, o.Styles)
		}, ui.On(l.Theme))
		ui.UseEffect(ctx, "apply", func() func() {
			l.apply(theme)
			if l != o.Look || theme != first {
				if err := Save(o.Dir, "look", l); err != nil {
					fmt.Fprintln(os.Stderr, "the appearance was not saved:", err)
				}
			}
			return nil
		}, ui.On(l))
		return lookContext.Provide(look, dirContext.Provide(o.Dir,
			ui.ThemeProvider(
				theme,
				ui.BoxWithProps(ui.BoxProps{CSSClasses: []string{"app", "window-background"}},
					ui.Component(app),
				),
			)))
	})
}

var dirContext = ui.NewContext("dir", "")

// Load reads a document. A missing or damaged file leaves v as it is.
func Load[T any](dir, name string, v *T) error {
	// Decoding into *v would keep old values of fields that the file omits.
	var loaded T
	b, err := os.ReadFile(filepath.Join(dir, name+".json"))
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err == nil {
		err = json.Unmarshal(b, &loaded)
	}
	if err != nil {
		return fmt.Errorf("load %s: %w", name, err)
	}
	*v = loaded
	return nil
}

// Save writes a document so that a crash never leaves half of it.
func Save(dir, name string, v any) error {
	b, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return err
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	file := filepath.Join(dir, name+".json")
	if err := os.WriteFile(file+".new", b, 0o600); err != nil {
		return err
	}
	return os.Rename(file+".new", file)
}

// Notice is a short message at the bottom of the window.
type Notice struct {
	ID   int
	Text string
	Undo func() // nil if there is nothing to undo
}

// Document is application data that is saved after every change, with undo.
type Document[T any] struct {
	state  ui.State[version[T]]
	notice ui.State[Notice]
}

type version[T any] struct {
	n     int
	value T
	past  []T
}

// UseDocument loads a document when the component appears and saves it when it changes.
// Values are replaced and never modified, so that earlier ones can be restored.
func UseDocument[T any](ctx ui.Context, name string, example func() T) Document[T] {
	dir := ui.UseContext(ctx, dirContext)
	type loaded struct {
		value T
		err   error
	}
	first := ui.UseMemo(ctx, "load", func() loaded {
		v := example()
		saved := v
		if err := Load(dir, name, &saved); err != nil {
			return loaded{v, err}
		}
		return loaded{saved, nil}
	}, ui.Once())
	d := Document[T]{
		ui.UseState(ctx, "document", version[T]{value: first.value}),
		ui.UseState(ctx, "notice", Notice{}),
	}
	v := d.state.Get()
	ui.UseEffect(ctx, "save", func() func() {
		switch {
		case first.err != nil:
			// A damaged file is left alone: somebody may want to repair it.
			d.Say("Changes are not saved. "+first.err.Error(), nil)
		case v.n > 0:
			if err := Save(dir, name, v.value); err != nil {
				d.Say("Not saved: "+err.Error(), nil)
			}
		}
		return nil
	}, ui.On(v.n))
	return d
}

// Get returns the current value.
func (d Document[T]) Get() T { return d.state.Get().value }

// Change replaces the value.
func (d Document[T]) Change(fn func(T) T) {
	d.state.Update(func(v version[T]) version[T] {
		past := append(v.past[:len(v.past):len(v.past)], v.value)
		if len(past) > 50 {
			past = past[1:]
		}
		return version[T]{v.n + 1, fn(v.value), past}
	})
}

// Undo returns to the value before the last change.
func (d Document[T]) Undo() {
	if len(d.state.Get().past) == 0 {
		return
	}
	d.state.Update(func(v version[T]) version[T] {
		n := len(v.past) - 1
		return version[T]{v.n + 1, v.past[n], v.past[:n]}
	})
	d.Say("Undone.", nil)
}

// Say shows a message for some seconds.
func (d Document[T]) Say(text string, undo func()) {
	d.notice.Update(func(n Notice) Notice { return Notice{n.ID + 1, text, undo} })
}

// Notice returns the place for messages.
func (d Document[T]) Notice() ui.Node { return ui.ComponentWithProps(notice, d.notice) }

func notice(ctx ui.Context, s ui.State[Notice]) ui.Node {
	n := s.Get()
	hide := func() {
		s.Update(func(now Notice) Notice {
			if now.ID == n.ID {
				now.Text = ""
			}
			return now
		})
	}
	ui.UseEffect(ctx, "hide", func() func() {
		if n.Text == "" {
			return nil
		}
		t := time.AfterFunc(6*time.Second, hide)
		return func() { t.Stop() }
	}, ui.On(n.ID, n.Text))
	if n.Text == "" {
		return nil
	}
	var undo ui.Node
	if n.Undo != nil {
		undo = ui.ButtonWithProps(ui.ButtonProps{
			Variant: ui.Link,
			Text:    "Undo",
			OnClick: n.Undo,
		})
	}
	return ui.Keyed(n.ID, ui.RowWithProps(ui.StackProps{CSSClasses: []string{"notice"}},
		ui.Text(n.Text),
		ui.Spacer(),
		undo,
		ui.ButtonWithProps(ui.ButtonProps{
			Variant: ui.Link,
			Text:    "Close",
			OnClick: hide,
		}),
	))
}

// Option is a choice of a Select.
type Option struct{ Value, Label string }

// OptionsOf makes options whose values are their labels.
func OptionsOf(labels ...string) (out []Option) {
	for _, l := range labels {
		out = append(out, Option{l, l})
	}
	return out
}

// SelectProps configures a Select.
type SelectProps struct {
	Options []Option
	Value   string
	Prefix  string // before the current choice, such as "Priority: "
	OnPick  func(string)
}

// Select shows the current choice, and all of them in a menu after a click. The arrow keys
// and Enter work, too.
func Select(p SelectProps) ui.Node { return ui.ComponentWithProps(selectBox, p) }

func selectBox(ctx ui.Context, p SelectProps) ui.Node {
	open := ui.UseState(ctx, "open", false)
	at := ui.UseState(ctx, "at", 0)
	label, current := "", 0
	for i, o := range p.Options {
		if o.Value == p.Value {
			label, current = o.Label, i
		}
	}
	pick := func(i int) {
		open.Set(false)
		p.OnPick(p.Options[i].Value)
	}
	var menu ui.Node
	if open.Get() {
		var rows []ui.Node
		for i, o := range p.Options {
			var st ui.StyleState
			if i == at.Get() {
				st = ui.StateSelected
			}
			rows = append(rows, ui.ButtonWithProps(ui.ButtonProps{
				Variant: ui.Ghost,
				Text:    o.Label,
				State:   st,
				OnClick: func() { pick(i) },
			}))
		}
		menu = ui.Popup(ui.PopupProps{
			CSSClasses: []string{"menu"},
			Gap:        4,
			MatchWidth: true,
			OnDismiss:  func() { open.Set(false) },
		},
			ui.BoxWithProps(ui.BoxProps{
				Style: ui.Style{Gap: 2},
				OnShortcut: func(e *ui.KeyEvent) {
					n := len(p.Options)
					switch e.Key {
					case ui.KeyArrowDown:
						at.Set((at.Get() + 1) % n)
					case ui.KeyArrowUp:
						at.Set((at.Get() + n - 1) % n)
					case ui.KeyEnter, ui.KeyNumpadEnter:
						pick(at.Get())
					default:
						return
					}
					e.StopPropagation()
				},
			}, rows...),
		)
	}
	return ui.ButtonWithProps(ui.ButtonProps{
		Variant:    ui.Outlined,
		CSSClasses: []string{"select"},
		Text:       p.Prefix + label,
		OnClick:    func() { at.Set(current); open.Set(!open.Get()) },
	},
		ui.TextWithProps(ui.TextProps{CSSClasses: []string{"arrow"}}, "▼"),
		menu,
	)
}

// Count returns "1 task" or "3 tasks".
func Count(n int, one string) string {
	if n == 1 {
		return "1 " + one
	}
	return fmt.Sprint(n, " ", one, "s")
}

// Class is a short way to write classes separated by spaces.
func Class(names string) []string { return strings.Fields(names) }

// Label shows text with classes.
func Label(classes, text string) ui.Node {
	return ui.TextWithProps(ui.TextProps{CSSClasses: Class(classes)}, text)
}

func findTheme(name string) int {
	for i, t := range themes.All() {
		if strings.EqualFold(t.Name, name) {
			return i
		}
	}
	return 0
}
