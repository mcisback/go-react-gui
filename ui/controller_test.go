package ui_test

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/mcisback/go-react-gui/backend/headless"
	"github.com/mcisback/go-react-gui/ui"
	"github.com/mcisback/go-react-gui/widgets"
)

// app runs an application with a script. It returns the errors that were reported, and the trace.
func app(t *testing.T, root func(ui.Context) ui.Node, script func(*headless.Window)) (errs []string, records []ui.TraceRecord, text string) {
	t.Helper()
	var b strings.Builder
	write := ui.TraceText(&b)
	err := ui.Run(ui.WindowOptions{
		Backend: headless.New(script), OnError: func(err error) { errs = append(errs, err.Error()) },
		Trace: func(r ui.TraceRecord) { records = append(records, r); write(r) },
	}, root)
	if err != nil {
		t.Fatal(err)
	}
	return errs, records, b.String()
}

// waits shows frames until something is on screen.
func waits(t *testing.T, w *headless.Window, want string) {
	t.Helper()
	for range 400 {
		if w.Frame(); strings.Contains(w.Text(), want) {
			return
		}
		time.Sleep(5 * time.Millisecond)
	}
	t.Fatalf("%q does not appear in %q", want, w.Text())
}

type ItemRemoved struct{ ID int }

type Renamed struct{ ID, To string }

// Common is part of several controllers.
type Common struct{ Page ui.State[int] }

type ListController struct {
	ui.Controller
	Common
	Items   ui.State[[]int]
	private ui.State[string]
	Log     []string
}

func NewListController() *ListController {
	return ui.NewController(&ListController{Items: ui.StateOf([]int{1, 2, 3}), private: ui.StateOf("start")})
}

func (c *ListController) Events() ui.Events { return ui.Events{ui.Catch(c.ItemRemoved)} }
func (c *ListController) Mounted()          { c.private.Set("mounted") }
func (c *ListController) Next()             { c.Page.Set(c.Page.Get() + 1) }
func (c *ListController) ItemRemoved(e ItemRemoved) {
	c.Items.Set(slices.DeleteFunc(slices.Clone(c.Items.Get()), func(i int) bool { return i == e.ID }))
}

type ItemController struct {
	ui.Controller
	ID      int
	Removes int
	log     *[]string
}

func (c *ItemController) Remove()          { c.Removes++; c.Emit(ItemRemoved{c.ID}) }
func (c *ItemController) Rename(to string) { c.Emit(Renamed{fmt.Sprint(c.ID), to}) }
func (c *ItemController) Removed()         { *c.log = append(*c.log, fmt.Sprint("gone ", c.ID)) }

func TestControllers(t *testing.T) {
	var log []string
	evaluated := 0
	item := func(ctx ui.Context, id int) ui.Node {
		c := ui.UseController(ctx, func() *ItemController { return ui.NewController(&ItemController{log: &log}) })
		c.ID = id
		return ui.Row(ui.Button(fmt.Sprint("remove ", id), c.Remove), ui.Button(fmt.Sprint("rename ", id), ui.With(c.Rename, "x")))
	}
	list := func(ctx ui.Context) ui.Node {
		evaluated++
		c := ui.UseController(ctx, NewListController)
		children := []ui.Node{ui.Text(c.private.Get()), ui.Button(fmt.Sprint("page ", c.Page.Get()), c.Next)}
		for _, id := range c.Items.Get() {
			children = append(children, ui.Keyed(id, ui.ComponentWithProps(item, id)))
		}
		return ui.Column(children...)
	}
	errs, _, text := app(t, list, func(w *headless.Window) {
		expect := func(want string) {
			t.Helper()
			w.Frame()
			if got := w.Text(); got != want {
				t.Fatalf("%q, want %q", got, want)
			}
		}
		expect("mounted|page 0|remove 1|rename 1|remove 2|rename 2|remove 3|rename 3")
		w.Click("page 0")
		before := evaluated
		expect("mounted|page 1|remove 1|rename 1|remove 2|rename 2|remove 3|rename 3")
		w.Click("remove 2")
		expect("mounted|page 1|remove 1|rename 1|remove 3|rename 3")
		if evaluated != before+1 {
			t.Errorf("evaluated %d times", evaluated-before)
		}
		if !slices.Equal(log, []string{"gone 2"}) {
			t.Error(log)
		}
		w.Click("rename 3")
	})
	if len(errs) != 1 {
		t.Fatalf("errors: %q", errs)
	}
	for _, want := range []string{"nobody catches the event Renamed", "ItemController.Rename sent at controller_test.go:", "ListController, which catches ItemRemoved", "ui.Catch(c.OnRenamed)"} {
		if !strings.Contains(errs[0], want) {
			t.Errorf("the error does not say %q:\n%s", want, errs[0])
		}
	}
	for _, want := range []string{`click button "remove 2"`, "ItemController.Remove (OnClick)", "emit", "ItemRemoved {ID:2}: caught by", "ListController.ItemRemoved", "ListController.Items [1 2 3] → [1 3]", "ItemController.Rename (With)", "nobody catches it"} {
		if !strings.Contains(text, want) {
			t.Errorf("the trace lacks %q:\n%s", want, text)
		}
	}
}

type job struct {
	ui.Controller
	Result ui.State[string]
	start  chan string
	cancel func()
}

func (c *job) Load() {
	if c.cancel != nil {
		c.cancel()
	}
	c.cancel = ui.Async(c, func(ctx context.Context) (string, error) {
		if ctx.Err() != nil {
			return "", ctx.Err() // canceled before it began; it must not take what is for the next one
		}
		select {
		case s := <-c.start:
			if s == "panic" {
				panic("broken")
			}
			return s, nil
		case <-ctx.Done():
			return "", ctx.Err()
		}
	}, func(s string, err error) {
		if err != nil {
			s = "failed: " + err.Error()
		}
		c.Result.Set(s)
	})
}

func TestAsync(t *testing.T) {
	start := make(chan string)
	var hide ui.State[bool]
	var c *job
	view := func(ctx ui.Context) ui.Node {
		c = ui.UseController(ctx, func() *job { return ui.NewController(&job{start: start}) })
		return ui.Column(ui.Button("load", c.Load), ui.Text("result "+c.Result.Get()))
	}
	errs, _, text := app(t, func(ctx ui.Context) ui.Node {
		hide = ui.UseState(ctx, "hide", false)
		if hide.Get() {
			return ui.Text("hidden")
		}
		return ui.Component(view)
	}, func(w *headless.Window) {
		w.Click("load")
		w.Click("load") // instead of the first one
		start <- "one"
		waits(t, w, "result one")
		w.Click("load")
		start <- "panic"
		waits(t, w, "failed:")
		w.Click("load")
		life := c.Context()
		hide.Set(true)
		w.Frame()
		if life.Err() == nil {
			t.Error("the work goes on after the component has disappeared")
		}
		time.Sleep(20 * time.Millisecond)
		w.Frame()
		if c.Result.Get() == "" || strings.Contains(c.Result.Get(), "canceled") {
			t.Errorf("done was called afterwards: %q", c.Result.Get())
		}
	})
	if len(errs) != 1 || !strings.Contains(errs[0], "background work of job") || !strings.Contains(errs[0], "broken") {
		t.Errorf("errors: %q", errs)
	}
	if strings.Count(text, "canceled") != 2 || !strings.Contains(text, "job.Load.func1: started") {
		t.Errorf("trace:\n%s", text)
	}
}

func TestControllerWithoutWindow(t *testing.T) {
	c := NewListController()
	c.Next()
	c.ItemRemoved(ItemRemoved{1})
	if c.Page.Get() != 1 || !slices.Equal(c.Items.Get(), []int{2, 3}) || c.private.Get() != "start" {
		t.Error(c.Page.Get(), c.Items.Get(), c.private.Get())
	}
	i := ui.NewController(&ItemController{ID: 7})
	i.Remove()
	if !reflect.DeepEqual(i.Sent(), []any{ItemRemoved{7}}) {
		t.Error(i.Sent())
	}
	i.Window().SetTitle("nothing happens")
	done := ""
	ui.Async(i, func(context.Context) (string, error) { return "x", errors.New("e") }, func(s string, err error) { done = s + err.Error() })
	if done != "xe" {
		t.Error("Async did not run at once")
	}
	// Forgetting NewController is explained.
	defer func() {
		if v := fmt.Sprint(recover()); !strings.Contains(v, "ui.NewController") {
			t.Error(v)
		}
	}()
	(&ItemController{}).Remove()
}

func TestPointerEventsAreExplained(t *testing.T) {
	inner := func(ctx ui.Context) ui.Node {
		c := ui.UseController(ctx, func() *ItemController { return ui.NewController(&ItemController{log: new([]string)}) })
		return ui.Button("send", func() { c.Emit(&ItemRemoved{1}) })
	}
	errs, _, _ := app(t, func(ctx ui.Context) ui.Node {
		ui.UseController(ctx, NewListController)
		return ui.Component(inner)
	}, func(w *headless.Window) { w.Click("send") })
	if len(errs) != 1 || !strings.Contains(errs[0], "because of the pointer") {
		t.Errorf("%q", errs)
	}
	errs, _, _ = app(t, inner, func(w *headless.Window) { w.Click("send") })
	if len(errs) != 1 || !strings.Contains(errs[0], "There is no controller around") {
		t.Errorf("%q", errs)
	}
}

func TestListen(t *testing.T) {
	var log []string
	add := func(s string) { log = append(log, s) }
	step := func(name string, want ...string) {
		t.Helper()
		if !slices.Equal(log, want) {
			t.Errorf("%s: %q, want %q", name, log, want)
		}
		log = nil
	}
	plain := func(wrap func(ui.Node) ui.Node) func(ui.Context) ui.Node {
		return func(ui.Context) ui.Node {
			return ui.RowWithProps(ui.StackProps{Gap: 10}, ui.Text("before"),
				wrap(ui.Fragment(ui.BoxWithProps(ui.BoxProps{Style: ui.Style{Grow: 1}}, ui.Button("one", nil)), ui.Button("two", nil))), ui.Button("three", nil))
		}
	}
	var positions [2]string
	for i, wrap := range []func(ui.Node) ui.Node{
		func(n ui.Node) ui.Node { return n },
		func(n ui.Node) ui.Node {
			return ui.Listen(ui.Listeners{OnHover: func(over bool) { add(fmt.Sprint("hover ", over)) }, OnFocus: func() { add("focus") }, OnBlur: func() { add("blur") }}, n)
		},
	} {
		app(t, plain(wrap), func(w *headless.Window) {
			positions[i] = fmt.Sprint(w.Find("before"), w.Find("one"), w.Find("two"), w.Find("three"))
			if i == 0 {
				return
			}
			w.Click("one")
			step("click", "hover true", "focus")
			two := w.Find("two")
			w.Move(two.X, two.Y+5)
			w.Press(ui.KeyTab, 0)
			step("within")
			w.Press(ui.KeyTab, 0)
			step("focus outside", "blur")
			w.Move(500, 500)
			step("pointer outside", "hover false")
		})
	}
	if positions[0] != positions[1] {
		t.Errorf("Listen changes the layout:\n%s\n%s", positions[0], positions[1])
	}
}

type LoginController struct {
	ui.Controller
	Name, Kennwort ui.State[string]
	Note           ui.State[string] `trace:"-"`
	Token          ui.State[string]
	Form           ui.State[struct{ User, Password string }]
}

func (c *LoginController) Fill() {
	c.Note.Set("xyzzy1")
	c.Token.Set("xyzzy2")
	c.Form.Set(struct{ User, Password string }{"ada", "xyzzy3"})
}

// TestTraceKeepsSecrets types a password in every way.
func TestTraceKeepsSecrets(t *testing.T) {
	_, records, text := app(t, func(ctx ui.Context) ui.Node {
		c := ui.UseController(ctx, func() *LoginController { return ui.NewController(&LoginController{}) })
		return ui.Column(
			widgets.Input(widgets.InputProps{Label: "Name", Value: c.Name.Bind()}),
			widgets.Input(widgets.InputProps{Label: "Kennwort", Password: true, Value: c.Kennwort.Bind()}),
			ui.Button("fill", c.Fill))
	}, func(w *headless.Window) {
		w.Press(ui.KeyTab, 0)
		w.Type("visible")
		w.Press(ui.KeyTab, 0)
		w.Type("xyzzy4")
		w.Press(ui.KeyTab, 0) // the button that reveals it
		w.Type("xyzzy5")
		w.Press(ui.KeySpace, 0)
		w.Press(ui.KeyTab, ui.ModShift)
		w.Type("xyzzy6")
		w.Click("fill")
	})
	out, _ := json.Marshal(records)
	if s := string(out) + text; strings.Contains(s, "xyzzy") {
		t.Errorf("a secret is in the trace:\n%s", s[max(0, strings.Index(s, "xyzzy")-300):])
	}
	if !strings.Contains(text, `LoginController.Name "" → "visible"`) || !strings.Contains(text, "LoginController.Kennwort (hidden)") || !strings.Contains(text, "Form") {
		t.Errorf("trace:\n%s", text)
	}
}

// TestTraceIsATree checks what programs rely on.
func TestTraceIsATree(t *testing.T) {
	errs, records, text := app(t, func(ctx ui.Context) ui.Node {
		n := ui.UseState(ctx, "n", 0)
		return ui.Column(ui.Button("add", func() { n.Set(n.Get() + 1) }), ui.ButtonWithProps(ui.ButtonProps{Text: "off", Disabled: true}),
			ui.Button("break", func() { panic("oh no") }), ui.Text(fmt.Sprint("n ", n.Get())))
	}, func(w *headless.Window) {
		w.Move(5, 5) // leads to nothing
		w.Click("add")
		w.Click("off")
		w.Click("break")
		w.ClickAt(700, 500)
	})
	by := map[int]ui.TraceRecord{}
	for i, r := range records {
		if r.N != i+1 || r.Cause >= r.N || r.Kind == "" || r.Time.IsZero() {
			t.Errorf("%+v", r)
		}
		by[r.N] = r
	}
	i := slices.IndexFunc(records, func(r ui.TraceRecord) bool { return r.Kind == "state" })
	if i < 0 {
		t.Fatal(text)
	}
	state := records[i]
	call := by[state.Cause]
	click := by[call.Cause]
	if state.From != "0" || state.To != "1" || !strings.HasPrefix(state.At, "controller_test.go:") || call.Prop != "OnClick" || click.Name != "click" || click.Target != `button "add"` {
		t.Errorf("%+v\n%+v\n%+v", state, call, click)
	}
	for _, want := range []string{`click button "off": it is disabled`, "nothing here reacts to clicks", "oh no: panic in event handler OnClick of button \"break\""} {
		if !strings.Contains(text, want) {
			t.Errorf("the trace lacks %q:\n%s", want, text)
		}
	}
	if len(errs) != 1 || !strings.Contains(errs[0], `event handler OnClick of button "break"`) {
		t.Errorf("errors: %q", errs)
	}
}

func TestOutline(t *testing.T) {
	app(t, func(ctx ui.Context) ui.Node {
		return ui.Column(
			widgets.Heading(2, "Settings"),
			widgets.Input(widgets.InputProps{Label: "Name", Value: ui.Bind("Ada", nil), Error: "taken"}),
			ui.Checkbox(ui.CheckProps{Label: "Agree", Checked: true}),
			ui.ButtonWithProps(ui.ButtonProps{Text: "Save", Disabled: true}),
			ui.Popup(ui.PopupProps{Inside: true}, ui.Button("In front", nil)))
	}, func(w *headless.Window) {
		w.Press(ui.KeyTab, 0)
		out := w.Outline()
		for _, want := range []string{"\"Settings\"\n", "input \"Name\" = \"Ada\" (invalid)", "checkbox \"Agree\" (checked)", "button \"Save\" (disabled)", "popup\n  button \"In front\""} {
			if !strings.Contains(out, want) {
				t.Errorf("%q is missing in:\n%s", want, out)
			}
		}
	})
}

func TestButtonWithoutFunction(t *testing.T) {
	var log []string
	add := func(s string) func() { return func() { log = append(log, s) } }
	step := func(name string, want ...string) {
		t.Helper()
		if !slices.Equal(log, want) {
			t.Errorf("%s: %q, want %q", name, log, want)
		}
		log = nil
	}
	_, _, text := app(t, func(ui.Context) ui.Node {
		plain, both, own := ui.Button("plain"), ui.Button("both", add("1"), nil, add("2")), ui.Button("own", add("own"))
		disabled := ui.ButtonWithProps(ui.ButtonProps{Text: "off", Disabled: true})
		return ui.BoxWithProps(ui.BoxProps{OnClick: func(*ui.PointerEvent) { log = append(log, "card") }},
			ui.Listen(ui.Listeners{OnClick: add("listen")}, plain, own, disabled), both, ui.Button("alone"), ui.Button("nil", nil),
			ui.Listen(ui.Listeners{OnClick: add("listen")},
				ui.Checkbox(ui.CheckProps{Label: "box"}), ui.Switch(ui.CheckProps{Label: "switch"}), ui.Radio(ui.RadioProps{Label: "radio"}),
				ui.Checkbox(ui.CheckProps{Label: "own box", OnChange: func(bool) { log = append(log, "own") }}),
				ui.Radio(ui.RadioProps{Label: "own radio", Checked: true, OnSelect: add("own")})))
	}, func(w *headless.Window) {
		w.Click("plain")
		step("a button without a function", "listen")
		w.Press(ui.KeyEnter, 0)
		step("with the keyboard", "listen")
		w.Click("own")
		step("a button that handles it itself", "own")
		w.Click("off")
		step("disabled")
		w.Click("both")
		step("several functions", "1", "2")
		w.Click("alone")
		w.Click("nil")
		step("in a card that can be clicked", "card", "card")
		for _, name := range []string{"box", "switch", "radio"} {
			w.Click(name)
			step("a "+name+" without a function", "listen")
		}
		w.Click("own box")
		step("a checkbox with a function", "own")
		w.Click("own radio")
		step("a radio that is chosen already")
	})
	if !strings.Contains(text, "(OnClick)") {
		t.Error(text)
	}
}
