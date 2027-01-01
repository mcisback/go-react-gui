package widgets

import (
	"errors"
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/mcisback/go-react-gui/backend"
	"github.com/mcisback/go-react-gui/backend/headless"
	"github.com/mcisback/go-react-gui/icons"
	"github.com/mcisback/go-react-gui/themes"
	"github.com/mcisback/go-react-gui/ui"
)

type window struct {
	*headless.Window
	t *testing.T
}

func run(t *testing.T, app func(ui.Context) ui.Node, script func(window)) {
	t.Helper()
	runThemed(t, themes.Default(), app, script)
}

func runThemed(t *testing.T, theme *ui.Theme, app func(ui.Context) ui.Node, script func(window)) {
	t.Helper()
	b := headless.New(func(w *headless.Window) { script(window{w, t}) })
	err := ui.Run(ui.WindowOptions{Backend: b, Width: 800, Height: 600, Theme: theme, OnError: func(err error) { t.Errorf("unexpected error: %v", err) }}, app)
	if err != nil {
		t.Fatal(err)
	}
}

// page puts children below each other.
func page(children ...ui.Node) ui.Node {
	return ui.ColumnWithProps(ui.StackProps{Grow: 1, Padding: 20, Gap: 10, Align: ui.AlignStart}, children...)
}

func (w window) sees(step, want string) {
	w.t.Helper()
	w.Frame()
	w.Advance(time.Second)
	if got := w.Text(); got != want {
		w.t.Fatalf("%s: on screen is %q, want %q", step, got, want)
	}
}

func (w window) keys(ks ...ui.Key) {
	for _, k := range ks {
		w.Press(k, 0)
	}
}

// popup returns the innermost open popup.
func (w window) popup() window {
	w.t.Helper()
	top := w.Window
	for len(top.Windows) > 0 {
		top = top.Windows[len(top.Windows)-1]
	}
	if top == w.Window {
		w.t.Fatal("no popup is open")
	}
	return window{top, w.t}
}

func (w window) closed(step string) {
	w.t.Helper()
	w.Frame()
	if len(w.Windows) > 0 {
		w.t.Fatalf("%s: a popup is still open: %q", step, w.Windows[0].Text())
	}
}

func primary() ui.Modifiers {
	if ui.ModMeta.Primary() {
		return ui.ModMeta
	}
	return ui.ModControl
}

func TestSelect(t *testing.T) {
	var log []string
	options := []Option[string]{{Value: "a", Label: "Apple"}, {Value: "b", Label: "Banana", Disabled: true}, {Value: "c", Label: "Cherry"}, {Value: "d", Label: "Date"}}
	run(t, func(ctx ui.Context) ui.Node {
		return page(Select(SelectProps[string]{Options: options, Placeholder: "Fruit", OnChange: func(s string) { log = append(log, s) }}),
			Select(SelectProps[string]{Options: options, Value: ui.Bind("d", nil), Disabled: true}))
	}, func(w window) {
		w.sees("start", "Fruit|Date")
		w.Click("Date")
		w.closed("disabled")
		w.Click("Fruit")
		w.popup().sees("open", "Apple|Banana|Cherry|Date")
		w.popup().Click("Cherry")
		w.sees("click", "Cherry|Date")
		w.closed("click")
		w.keys(ui.KeyArrowDown) // opens it at the current choice
		p := w.popup()
		p.keys(ui.KeyArrowUp, ui.KeyEnter) // skips the disabled one
		w.sees("keyboard", "Apple|Date")
		w.keys(ui.KeyEnter)
		w.popup().Type("d")
		w.popup().keys(ui.KeyEnter)
		w.sees("first letter", "Date|Date")
		w.keys(ui.KeyEnter)
		w.popup().keys(ui.KeyEscape)
		w.closed("escape")
		if got := strings.Join(log, ""); got != "cad" {
			t.Errorf("changes %q", got)
		}
	})
}

func TestSearchableSelectWithManyOptions(t *testing.T) {
	var options []Option[int]
	for i := range 10_000 {
		options = append(options, Option[int]{Value: i, Label: fmt.Sprintf("Item %05d", i)})
	}
	run(t, func(ctx ui.Context) ui.Node {
		return page(Select(SelectProps[int]{Options: options, Default: 5000, Searchable: true}))
	}, func(w window) {
		w.Click("Item 05000")
		p := w.popup()
		p.Frame()
		p.Find("Item 05000")
		if n := strings.Count(p.Text(), "Item"); n > 20 {
			t.Errorf("%d options are shown", n)
		}
		p.Type("m 07709")
		p.sees("filter", "m 07709|Item 07709")
		p.keys(ui.KeyEnter)
		w.sees("choice", "Item 07709")
		w.keys(ui.KeyEnter)
		w.popup().Type("nonsense")
		w.popup().sees("nothing", "nonsense|Nothing found")
		w.popup().keys(ui.KeyEnter)
	})
}

func TestMultiSelectAndGroups(t *testing.T) {
	var many []string
	run(t, func(ctx ui.Context) ui.Node {
		return page(
			MultiSelect(MultiSelectProps[string]{Options: Options("red", "green", "blue"), Default: []string{"blue"}, OnChange: func(s []string) { many = s }}),
			CheckboxGroup(CheckboxGroupProps[string]{Options: Options("x", "y", "z"), All: "All", Default: []string{"z"}, OnChange: func(s []string) { many = s }}),
			RadioGroup(GroupProps[int]{Options: Options(1, 2, 3), Default: 2, OnChange: func(n int) { many = []string{fmt.Sprint(n)} }}))
	}, func(w window) {
		w.Click("blue")
		w.popup().Click("red")
		if !slices.Equal(many, []string{"blue", "red"}) {
			t.Errorf("chosen %v", many)
		}
		w.popup().Click("blue")
		w.popup().keys(ui.KeyEscape)
		w.sees("multi", "red|All|x|y|z|1|2|3")
		w.Click("x")
		if !slices.Equal(many, []string{"x", "z"}) {
			t.Errorf("checked %v", many)
		}
		w.Click("All")
		if len(many) != 3 {
			t.Errorf("all: %v", many)
		}
		w.Click("All")
		if len(many) != 0 {
			t.Errorf("none: %v", many)
		}
		w.Click("2")
		w.keys(ui.KeyArrowDown, ui.KeyArrowDown)
		if many[0] != "3" {
			t.Errorf("radio %v", many)
		}
	})
}

func TestSliders(t *testing.T) {
	value, committed, period := 0.0, 0, Range{}
	run(t, func(ctx ui.Context) ui.Node {
		wide := func(n ui.Node) ui.Node {
			return ui.ColumnWithProps(ui.StackProps{Style: ui.Style{Width: ui.Px(216)}}, n)
		}
		return page(wide(Slider(SliderProps{Max: 10, Step: 0.1, OnChange: func(v float64) { value = v }, OnCommit: func(float64) { committed++ }})),
			wide(RangeSlider(RangeSliderProps{OnChange: func(r Range) { period = r }})))
	}, func(w window) {
		w.ClickAt(20+8+100, 32)
		if value != 5 || committed != 1 {
			t.Errorf("click: %v, %d commits", value, committed)
		}
		w.keys(ui.KeyArrowRight, ui.KeyArrowRight, ui.KeyArrowRight)
		if value != 5.3 {
			t.Errorf("arrow keys: %v", value)
		}
		w.keys(ui.KeyPageUp, ui.KeyEnd)
		if value != 10 {
			t.Errorf("end: %v", value)
		}
		w.Move(30, 32)
		w.Button(true)
		w.Move(20+8+50, 300)
		w.Move(-500, 300)
		w.Button(false)
		if value != 0 {
			t.Errorf("drag: %v", value)
		}
		y := 32.0 + 24 + 10
		w.ClickAt(20+8+50, y)
		w.ClickAt(20+8+150, y)
		if period != (Range{25, 75}) {
			t.Errorf("range %v", period)
		}
		w.Move(20+8+50, y)
		w.Button(true)
		w.Move(700, y)
		w.Button(false)
		if period != (Range{75, 75}) {
			t.Errorf("the thumbs crossed: %v", period)
		}
	})
}

func TestInputs(t *testing.T) {
	number, tags, pin := 0.0, []string(nil), ""
	run(t, func(ctx ui.Context) ui.Node {
		name := ui.UseState(ctx, "name", "Ada")
		problem := ""
		if name.Get() == "" {
			problem = "Required"
		}
		return page(
			Input(InputProps{Label: "Name", Value: name.Bind(), Clearable: true, Error: problem, Help: "Your name", Required: true}),
			NumberInput(NumberInputProps{Default: 5, Max: 20, Step: 0.5, Decimals: 1, OnChange: func(v float64) { number = v }}),
			TagInput(TagInputProps{OnChange: func(s []string) { tags = s }, Placeholder: "Tags"}),
			PinInput(PinInputProps{Length: 4, OnComplete: func(s string) { pin = s }}),
			Input(InputProps{Password: true, Default: "abc"}))
	}, func(w window) {
		w.sees("start", "Name|*|Ada|Your name|5.0|Tags|•••")
		w.Click("Ada")
		w.keys(ui.KeyTab, ui.KeyEnter) // the button that empties the field
		w.sees("cleared", "Name|*|Required|5.0|Tags|•••")
		w.Type("Bo")
		w.sees("the focus returned", "Name|*|Bo|Your name|5.0|Tags|•••")

		w.Click("5.0")
		w.keys(ui.KeyArrowUp)
		if number != 5.5 {
			t.Errorf("arrow key: %v", number)
		}
		w.Press(ui.KeyA, primary())
		w.Type("99x")
		w.Press(ui.KeyA, primary())
		w.Type("99")
		w.keys(ui.KeyEnter)
		w.sees("limited", "Name|*|Bo|Your name|20.0|Tags|•••")
		w.Press(ui.KeyA, primary())
		w.Type("-")
		w.keys(ui.KeyEnter)
		w.sees("not a number", "Name|*|Bo|Your name|20.0|Tags|•••")

		w.Click("Tags")
		w.Type("one")
		w.keys(ui.KeyEnter)
		w.Type("two,three,")
		w.Type("one")
		w.keys(ui.KeyEnter, ui.KeyBackspace)
		if !slices.Equal(tags, []string{"one", "two"}) {
			t.Errorf("tags %v", tags)
		}
		w.keys(ui.KeyTab)
		w.Type("12a34")
		if pin != "1234" {
			t.Errorf("pin %q", pin)
		}
	})
}

func TestMenus(t *testing.T) {
	var log []string
	do := func(s string) Command { return Command{Label: s, Run: func() { log = append(log, s) }} }
	open := do("Open")
	open.Shortcut = Shortcut{Key: ui.KeyO, Primary: true}
	quit := do("Quit")
	quit.Disabled = true
	items := []MenuItem{{Command: open}, Separator, {Command: Command{Label: "Export"}, Items: Items(do("PDF"), do("PNG"))}, {Command: quit}, {Command: do("Print")}}
	run(t, func(ctx ui.Context) ui.Node {
		return Shortcuts([]Command{open, quit}, page(
			MenuBar([]MenuItem{{Command: Command{Label: "File"}, Items: items}, {Command: Command{Label: "Edit"}, Items: Items(do("Undo"))}}),
			MenuButton(MenuButtonProps{Text: "More", Items: items}),
			ContextMenu(Items(do("Rename")), ui.Text("right click"))))
	}, func(w window) {
		w.Click("File")
		p := w.popup()
		if got := p.Text(); !strings.HasPrefix(got, "Open|") || !strings.HasSuffix(got, "|Export|Quit|Print") {
			t.Errorf("menu %q", got)
		}
		p.Click("Quit")
		p.keys(ui.KeyArrowDown, ui.KeyArrowDown, ui.KeyArrowDown, ui.KeyEnter) // Open, Export, Print
		w.closed("choice")
		w.Click("File")
		w.popup().keys(ui.KeyE, ui.KeyArrowRight) // the submenu
		w.popup().sees("submenu", "PDF|PNG")
		w.popup().keys(ui.KeyEnd, ui.KeyEnter)
		w.closed("submenu")
		w.Click("File")
		w.popup().keys(ui.KeyArrowLeft)
		w.popup().sees("next menu", "Undo")
		w.popup().keys(ui.KeyEscape)
		w.Press(ui.KeyO, primary())
		w.Click("More")
		w.popup().Click("Export")
		w.popup().Click("PDF")
		w.closed("mouse")

		r := w.Find("right click")
		w.Move(r.X+5, r.Y+5)
		w.Frame(backend.Event{Kind: backend.EventPointerButton, Button: ui.ButtonSecondary, Down: true}, backend.Event{Kind: backend.EventPointerButton, Button: ui.ButtonSecondary})
		w.popup().Click("Rename")
		if got := strings.Join(log, " "); got != "Print PNG Open PDF Rename" {
			t.Errorf("run: %q", got)
		}
	})
}

func TestCommandPalette(t *testing.T) {
	var log []string
	var commands []Command
	for _, s := range []string{"Open file", "Save", "Save as", "Toggle sidebar", "Find in files"} {
		commands = append(commands, Command{ID: s, Label: s, Run: func() { log = append(log, s) }})
	}
	run(t, func(ctx ui.Context) ui.Node {
		open, recent := ui.UseState(ctx, "open", false), ui.UseState(ctx, "recent", []string(nil))
		var p ui.Node
		if open.Get() {
			p = CommandPalette(CommandPaletteProps{Commands: commands, Recent: recent.Bind(), OnClose: func() { open.Set(false) }})
		}
		return page(ui.Button("Commands", func() { open.Set(true) }), p)
	}, func(w window) {
		w.Click("Commands")
		w.Type("tgsb") // letters of "Toggle sidebar"
		w.keys(ui.KeyEnter)
		w.sees("closed", "Commands")
		w.Click("Commands")
		w.keys(ui.KeyArrowDown, ui.KeyArrowDown, ui.KeyEnter) // after the recent one
		w.Click("Commands")
		w.Type("save")
		w.keys(ui.KeyArrowDown, ui.KeyEnter)
		w.Click("Commands")
		w.keys(ui.KeyEscape)
		w.sees("escape", "Commands")
		if got := strings.Join(log, ", "); got != "Toggle sidebar, Save, Save as" {
			t.Errorf("run: %q", got)
		}
	})
}

func TestDialogs(t *testing.T) {
	yes := 0
	run(t, func(ctx ui.Context) ui.Node {
		open := ui.UseState(ctx, "open", "")
		close := func() { open.Set("") }
		var d ui.Node
		switch open.Get() {
		case "confirm":
			d = ConfirmDialog(ConfirmDialogProps{Title: "Sure?", Confirm: "Delete", Destructive: true, OnCancel: close, OnConfirm: func() { yes++; close() }})
		case "dialog":
			d = Dialog(DialogProps{Title: "Edit", OnClose: close}, Input(InputProps{Default: "text", AutoFocus: true}), Select(SelectProps[string]{Options: Options("1", "2"), Default: "1"}))
		case "drawer":
			d = Drawer(DrawerProps{Title: "Details", OnClose: close}, ui.Text("content"))
		}
		return page(ui.Button("Ask", func() { open.Set("confirm") }), ui.Button("Form", func() { open.Set("dialog") }), ui.Button("Side", func() { open.Set("drawer") }), d)
	}, func(w window) {
		w.Click("Ask")
		w.sees("confirm", "Ask|Form|Side|Sure?|Cancel|Delete")
		w.ClickAt(790, 590) // a modal dialog stays
		w.keys(ui.KeyEnter) // cancel has the focus
		w.sees("canceled", "Ask|Form|Side")
		w.keys(ui.KeyEnter) // the focus is back on the button
		w.keys(ui.KeyTab, ui.KeyEnter)
		if w.sees("confirmed", "Ask|Form|Side"); yes != 1 {
			t.Errorf("confirmed %d times", yes)
		}
		w.Click("Form")
		w.keys(ui.KeyEnd)
		w.Type("!")
		w.sees("typing", "Ask|Form|Side|Edit|text!|1")
		w.Click("1")
		w.popup().Click("2") // a popup of a dialog
		w.sees("nested", "Ask|Form|Side|Edit|text!|2")
		w.ClickAt(790, 590)
		w.sees("click outside", "Ask|Form|Side")
		w.Click("Side")
		w.sees("drawer", "Ask|Form|Side|Details|content")
		w.keys(ui.KeyEscape)
		w.sees("escape", "Ask|Form|Side")
	})
}

func TestToasts(t *testing.T) {
	var toasts Toasts
	undone := false
	run(t, func(ctx ui.Context) ui.Node {
		return ToasterWithProps(ToasterProps{Max: 2}, ui.Component(func(ctx ui.Context) ui.Node {
			toasts = UseToasts(ctx)
			return page(ui.Text("app"))
		}))
	}, func(w window) {
		done := make(chan int)
		go func() { done <- toasts.Show(Toast{Text: "one", Duration: -1}) }()
		one := <-done
		toasts.Show(Toast{Tone: Success, Title: "two", Action: "Undo", OnAction: func() { undone = true }})
		w.sees("two messages", "app|one|two|Undo")
		w.Click("Undo")
		if w.sees("undone", "app|one"); !undone {
			t.Error("the action was not called")
		}
		toasts.Show(Toast{Text: "three", Duration: 500 * time.Millisecond})
		toasts.Show(Toast{Text: "four"})
		w.sees("at most two", "app|three|four")
		for end := time.Now().Add(10 * time.Second); strings.Contains(w.Text(), "three") && time.Now().Before(end); w.Frame() {
			time.Sleep(5 * time.Millisecond)
		}
		w.sees("one ended", "app|one|four")
		toasts.Dismiss(one)
		w.sees("dismissed", "app|four")
	})
	if (Toasts{}).Show(Toast{}) != 0 {
		t.Error("without a Toaster")
	}
}

func TestTooltip(t *testing.T) {
	// Neither part depends on how fast the computer is.
	app := func(delay time.Duration) func(ui.Context) ui.Node {
		return func(ctx ui.Context) ui.Node {
			return page(ui.Text("space"), HoverCard(HoverCardProps{Child: ui.Text("over"), Delay: delay, Passive: true}, ui.Text("more")))
		}
	}
	over := func(w window) {
		r := w.Find("over")
		w.Move(r.X+2, r.Y+2)
	}
	run(t, app(time.Hour), func(w window) {
		over(w)
		w.closed("too early")
	})
	run(t, app(time.Millisecond), func(w window) {
		over(w)
		for end := time.Now().Add(10 * time.Second); len(w.Windows) == 0 && time.Now().Before(end); w.Frame() {
			time.Sleep(time.Millisecond)
		}
		if got := w.popup().Text(); got != "more" {
			t.Errorf("tooltip %q", got)
		}
		w.Move(700, 500)
		w.closed("left")
	})
}

func TestTabs(t *testing.T) {
	counter := func(ctx ui.Context, name string) ui.Node {
		n := ui.UseState(ctx, "n", 0)
		return ui.Button(fmt.Sprint(name, n.Get()), func() { n.Set(n.Get() + 1) })
	}
	app := func(keep bool) func(ui.Context) ui.Node {
		return func(ctx ui.Context) ui.Node {
			names := ui.UseState(ctx, "names", []string{"A", "B", "C"})
			var items []TabItem
			for _, n := range names.Get() {
				items = append(items, TabItem{Label: n, Closable: true, Disabled: n == "B", Content: ui.ComponentWithProps(counter, "page "+n)})
			}
			return Tabs(TabsProps{Items: items, Keep: keep, OnMove: func(from, to int) { names.Set(Move(names.Get(), from, to)) },
				OnClose: func(id string) {
					names.Set(slices.DeleteFunc(slices.Clone(names.Get()), func(s string) bool { return s == id }))
				}})
		}
	}
	for _, keep := range []bool{false, true} {
		run(t, app(keep), func(w window) {
			w.Click("page A0")
			w.Click("C")
			w.sees("tab", "A|B|C|page C0")
			w.keys(ui.KeyArrowLeft)
			want := "A|B|C|page A0"
			if keep {
				want = "A|B|C|page A1"
			}
			w.sees("keyboard skips the disabled one", want)
			w.keys(ui.KeyEnd, ui.KeyDelete)
			w.sees("closed", strings.Replace(want, "|C", "", 1))
			a := w.Find("A")
			w.Move(a.X+2, a.Y+2)
			w.Button(true)
			w.Move(a.X+100, a.Y+2)
			w.Button(false)
			w.sees("dragged", strings.Replace(want, "A|B|C", "B|A", 1))
		})
	}
}

func TestNavigation(t *testing.T) {
	where := ""
	run(t, func(ctx ui.Context) ui.Node {
		crumb := func(s string) Crumb { return Crumb{Label: s, OnClick: func() { where = s }} }
		return page(
			Breadcrumb(4, crumb("root"), crumb("one"), crumb("two"), crumb("three"), crumb("here")),
			Pagination(PaginationProps{Pages: 20, OnChange: func(i int) { where = fmt.Sprint(i) }}),
			NavList(NavListProps{Default: "x", OnChange: func(s string) { where = s }, Items: []NavItem{{Label: "Group", Items: []NavItem{{Label: "x"}, {Label: "y"}}}, {Label: "z", Badge: "7"}}}),
			Steps(1, "First", "Second"))
	}, func(w window) {
		w.Click("three")
		if where != "three" {
			t.Error(where)
		}
		w.Click("20")
		w.Frame()
		if !strings.Contains(w.Text(), "1|…|19|20") {
			t.Errorf("pages: %q", w.Text())
		}
		w.Click("y")
		if where != "y" {
			t.Error(where)
		}
		w.Click("Group")
		if w.Frame(); strings.Contains(w.Text(), "|y|") {
			t.Errorf("the group is open: %q", w.Text())
		}
	})
}

func TestCalendar(t *testing.T) {
	var day time.Time
	var period DateRange
	start := time.Date(2027, 1, 31, 0, 0, 0, 0, time.UTC)
	run(t, func(ctx ui.Context) ui.Node {
		r := ui.UseState(ctx, "range", DateRange{From: start, To: start})
		period = r.Get()
		return page(ui.RowWithProps(ui.StackProps{Gap: 20},
			Calendar(CalendarProps{Default: start, AutoFocus: true, OnChange: func(d time.Time) { day = d }, Disabled: func(d time.Time) bool { return d.Weekday() == time.Sunday }}),
			Calendar(CalendarProps{Range: r.Bind()})), DatePicker(DatePickerProps{Default: start, Max: start.AddDate(0, 0, 5)}))
	}, func(w window) {
		if !strings.HasPrefix(w.Text(), "January 2027|Mo|Tu|We|Th|Fr|Sa|Su|28|29|30|31|1|") {
			t.Errorf("calendar %q", w.Text())
		}
		w.keys(ui.KeyPageDown, ui.KeyEnter) // 28 February is a Sunday
		if !day.IsZero() {
			t.Errorf("a disabled day was chosen: %v", day)
		}
		w.keys(ui.KeyArrowLeft, ui.KeyEnter)
		if want := time.Date(2027, 2, 27, 0, 0, 0, 0, time.UTC); !day.Equal(want) {
			t.Errorf("chosen %v", day)
		}
		w.keys(ui.KeyTab, ui.KeyTab, ui.KeyTab)
		w.keys(ui.KeyHome, ui.KeyEnter, ui.KeyArrowDown, ui.KeyEnter)
		if !period.To.Equal(start) && period.From.Day() != 1 || period.From.Day() != 1 || period.To.Day() != 8 {
			t.Errorf("period %v", period)
		}
		w.Click("2027-01-31")
		p := w.popup()
		p.keys(ui.KeyArrowRight, ui.KeyEnter)
		w.closed("picked")
		w.Find("2027-02-01")
	})
}

func TestTime(t *testing.T) {
	for in, want := range map[string]string{"9": "09:00", "930": "09:30", "9:30 pm": "21:30", "12am": "00:00", "12.15pm": "12:15", "2359": "23:59", "24": "", "13pm": "", "9:75": "", "": "", "x": ""} {
		d, ok := parseTime(in)
		if got := formatTime(d, false); ok != (want != "") || ok && got != want {
			t.Errorf("%q is %s, %v", in, got, ok)
		}
	}
	var got time.Duration
	run(t, func(ctx ui.Context) ui.Node {
		return page(TimeInput(TimeInputProps{Default: 23*time.Hour + 58*time.Minute, Hours12: true, OnChange: func(d time.Duration) { got = d }}))
	}, func(w window) {
		w.Click("11:58 PM")
		w.keys(ui.KeyArrowUp)
		if got != 3*time.Minute {
			t.Errorf("after midnight: %v", got)
		}
	})
}

func TestForm(t *testing.T) {
	type login struct {
		Name string
		Age  float64
	}
	gate := make(chan error)
	var saved []login
	var form Form[login]
	run(t, func(ctx ui.Context) ui.Node {
		form = UseForm(ctx, "form", FormOptions[login]{
			Validate: func(l login) Problems {
				p := Problems{}
				if l.Name == "" {
					p["name"] = "Name is missing"
				}
				if l.Age > 100 && l.Name != "Noah" {
					p["age"] = "Only Noah is that old"
				}
				return p
			},
			Submit: func(l login) (Problems, error) {
				if err := <-gate; err != nil {
					return nil, err
				}
				if l.Name == "taken" {
					return Problems{"name": "Name is taken"}, nil
				}
				return nil, nil
			},
			OnSuccess: func(l login) { saved = append(saved, l) },
		})
		name := FormField(form, "name", func(l *login) *string { return &l.Name })
		age := FormField(form, "age", func(l *login) *float64 { return &l.Age })
		return page(Input(InputProps{Value: name.Value, Error: name.Error, OnBlur: name.Touch, OnSubmit: form.Submit, AutoFocus: true}),
			NumberInput(NumberInputProps{Value: age.Value}), when(age.Error != "", ui.Text(age.Error)),
			when(form.Problem() != "", ui.Text(form.Problem())), ActionButton(ActionButtonProps{Text: "Save", Loading: form.Sending(), OnClick: form.Submit}))
	}, func(w window) {
		w.sees("no reproach yet", "0|Save")
		w.keys(ui.KeyTab)
		w.sees("left the field", "Name is missing|0|Save")
		w.Press(ui.KeyTab, ui.ModShift)
		w.Type("taken")
		w.sees("corrected", "taken|0|Save")
		if !form.Dirty() || !form.Valid() {
			t.Error("dirty and valid?")
		}
		wait := func() {
			for i := 0; form.Sending(); i++ {
				if i > 200 {
					t.Fatal("still sending")
				}
				time.Sleep(5 * time.Millisecond)
				w.Frame()
			}
		}
		w.keys(ui.KeyEnter)
		form.Submit() // is ignored
		gate <- nil
		wait()
		w.sees("problem of the server", "taken|Name is taken|0|Save")
		w.Type("2")
		w.sees("it was about the old value", "taken2|0|Save")
		w.keys(ui.KeyEnter)
		gate <- errors.New("offline")
		wait()
		w.sees("error", "taken2|0|offline|Save")
		w.keys(ui.KeyEnter)
		gate <- nil
		wait()
		if len(saved) != 1 || saved[0].Name != "taken2" {
			t.Errorf("saved %v", saved)
		}
		form.Set(login{"Eve", 500})
		w.sees("fields compared", "Eve|500|Only Noah is that old|Save")
		form.Reset()
		if w.sees("reset", "0|Save"); form.Dirty() {
			t.Error("dirty after a reset")
		}
	})
}

// How the last attempt to submit has ended.
func TestFormResult(t *testing.T) {
	type login struct{ Name string }
	var offline = errors.New("offline")
	var answer func() (Problems, error)
	var form Form[login]
	var calls []string
	var last error
	visible := ui.StateOf(true)
	run(t, func(ctx ui.Context) ui.Node {
		show := ui.UseState(ctx, "show", true)
		visible = show
		if !show.Get() {
			return ui.Text("gone")
		}
		return ui.Component(func(ctx ui.Context) ui.Node {
			form = UseForm(ctx, "form", FormOptions[login]{
				Validate: func(l login) Problems {
					if l.Name == "" {
						return Problems{"name": "missing"}
					}
					return nil
				},
				Submit:    func(login) (Problems, error) { return answer() },
				OnSuccess: func(l login) { calls = append(calls, "success "+l.Name) },
				OnFailure: func(l login, err error) { calls, last = append(calls, "failure "+l.Name), err },
			})
			name := FormField(form, "name", func(l *login) *string { return &l.Name })
			return page(Input(InputProps{Value: name.Value, Error: name.Error, AutoFocus: true}),
				when(form.Failed(), ui.Text("Login failed")), when(form.Succeeded(), ui.Text("Welcome")), ErrorText(form.Problem()))
		})
	}, func(w window) {
		submit := func(p Problems, err error) {
			t.Helper()
			calls, last = nil, nil
			started := make(chan bool)
			answer = func() (Problems, error) { started <- true; return p, err }
			form.Submit()
			if form.Failed() || form.Succeeded() {
				t.Error("there is a result while it is running")
			}
			<-started
			for i := 0; form.Sending() && i < 400; i++ {
				time.Sleep(time.Millisecond)
				w.Frame()
			}
			w.Frame()
		}
		has := func(what string, failed, succeeded bool, call string) {
			t.Helper()
			if form.Failed() != failed || form.Succeeded() != succeeded || strings.Join(calls, ",") != call {
				t.Errorf("%s: failed %v, succeeded %v, calls %q", what, form.Failed(), form.Succeeded(), calls)
			}
		}
		form.Submit()
		w.Frame()
		has("nothing was submitted", false, false, "")

		w.Type("ada")
		submit(nil, offline)
		has("an error", true, false, "failure ada")
		if last != offline {
			t.Errorf("OnFailure got %v", last)
		}
		w.sees("an error", "ada|Login failed|offline")
		w.Type("2")
		has("it stays until the next attempt", true, false, "failure ada")

		submit(Problems{"name": "taken", "": "no"}, nil)
		var p Problems
		if has("problems", true, false, "failure ada2"); !errors.As(last, &p) || p["name"] != "taken" || last.Error() != "no; name: taken" {
			t.Errorf("OnFailure got %v", last)
		}
		w.sees("problems", "ada2|taken|Login failed|no")
		submit(nil, fmt.Errorf("server: %w", Problems{"name": "too short"}))
		has("problems as an error", true, false, "failure ada2")
		w.sees("problems as an error", "ada2|too short|Login failed")

		submit(nil, nil)
		has("success", false, true, "success ada2")
		w.sees("success", "ada2|Welcome")
		w.Type("3")
		w.sees("changed after that", "ada23")
		submit(nil, nil)
		form.Reset()
		w.sees("reset", "")

		// Problems without content are not nil as an error, but nothing is wrong.
		w.Type("bob")
		submit(nil, Problems(nil))
		has("nil problems as an error", false, true, "success bob")
		submit(Problems{}, Problems{})
		has("empty problems as an error", false, true, "success bob")
		form.Set(login{"carl"})
		has("set after that", false, false, "success bob")

		// The user goes on while the server is still busy.
		during := func(p Problems, err error, act func()) {
			t.Helper()
			calls, last = nil, nil
			gate := make(chan bool)
			answer = func() (Problems, error) { <-gate; return p, err }
			form.Submit()
			w.Frame()
			act()
			w.Frame()
			gate <- true
			for i := 0; len(calls) == 0 && i < 400; i++ {
				time.Sleep(time.Millisecond)
				w.Frame()
			}
			w.Frame()
		}
		during(nil, offline, form.Reset)
		has("reset before the answer", false, false, "failure carl")
		w.sees("reset before the answer", "")
		w.Type("dora")
		during(nil, nil, func() { w.Type("2") })
		has("changed before the answer", false, false, "success dora")
		during(Problems{"name": "taken", "": "no"}, nil, func() { w.Type("3") })
		has("changed before the answer", true, false, "failure dora2")
		w.sees("a problem of the old value", "dora23|Login failed|no")
		form.Reset()

		// Nobody is told anything if the form has disappeared in the meantime.
		w.Type("eve")
		calls = nil
		gate := make(chan bool)
		answer = func() (Problems, error) { <-gate; return nil, offline }
		form.Submit()
		visible.Set(false)
		w.Frame()
		gate <- true
		time.Sleep(20 * time.Millisecond)
		w.Frame()
		if len(calls) != 0 {
			t.Errorf("calls %v", calls)
		}
	})
}

func TestList(t *testing.T) {
	var chosen Selection[int]
	var opened []int
	var items []int
	run(t, func(ctx ui.Context) ui.Node {
		s := ui.UseState(ctx, "items", func() (out []int) {
			for i := range 50_000 {
				out = append(out, i)
			}
			return out
		}())
		items = s.Get()
		return page(ui.BoxWithProps(ui.BoxProps{Style: ui.Style{Width: ui.Px(300), Height: ui.Px(400)}}, List(ListProps[int, int]{
			Items: items, Key: func(i int) int { return i }, Row: func(i int) ui.Node { return ui.Text(fmt.Sprint("n", i)) },
			Mode: SelectMany, OnSelect: func(s Selection[int]) { chosen = s }, OnOpen: func(i int) { opened = append(opened, i) },
			OnMove: func(from, to int) { s.Set(Move(s.Get(), from, to)) },
		})))
	}, func(w window) {
		keys := func() []int { k := chosen.Keys(); slices.Sort(k); return k }
		expect := func(step string, want ...int) {
			t.Helper()
			if !slices.Equal(keys(), want) {
				t.Errorf("%s: %v, want %v", step, keys(), want)
			}
		}
		w.Click("n2")
		expect("click", 2)
		w.Press(ui.KeyArrowDown, ui.ModShift)
		w.Press(ui.KeyArrowDown, ui.ModShift)
		expect("shift", 2, 3, 4)
		w.keys(ui.KeyArrowUp)
		expect("arrow", 3)
		key := func(k ui.Key, m ui.Modifiers, down bool) backend.Event {
			return backend.Event{Kind: backend.EventKey, Key: k, Mods: m, Down: down}
		}
		mod := ui.KeyControlLeft
		if primary() == ui.ModMeta {
			mod = ui.KeyMetaLeft
		}
		w.Frame(key(mod, 0, true))
		w.Click("n6")
		w.Frame(key(mod, 0, false))
		expect("ctrl click", 3, 6)
		w.keys(ui.KeyEnd)
		expect("end", 49_999)
		w.Find("n49999")
		w.keys(ui.KeyEnter)
		w.Press(ui.KeyA, primary())
		if chosen.Len() != 50_000 {
			t.Errorf("all: %d", chosen.Len())
		}
		w.keys(ui.KeyHome)
		w.Press(ui.KeyArrowDown, ui.ModAlt)
		if items[0] != 1 || items[1] != 0 {
			t.Errorf("not moved: %v", items[:3])
		}
		a := w.Find("n3")
		w.Move(a.X+1, a.Y+5)
		w.Button(true)
		w.Move(a.X+1, a.Y+5+80)
		w.Button(false)
		if !slices.Equal(items[:7], []int{1, 0, 2, 4, 5, 3, 6}) {
			t.Errorf("dragged: %v", items[:7])
		}
		if !slices.Equal(opened, []int{49_999}) {
			t.Errorf("opened %v", opened)
		}
	})
}

func TestTree(t *testing.T) {
	asked := 0
	children := func(k string) (out []string) {
		asked++
		for i := range 3 {
			out = append(out, fmt.Sprint(k, ".", i))
		}
		return out
	}
	var opened string
	var marks Selection[string]
	run(t, func(ctx ui.Context) ui.Node {
		m := ui.UseState(ctx, "marks", Selection[string]{})
		marks = m.Get()
		return page(ui.BoxWithProps(ui.BoxProps{Style: ui.Style{Width: ui.Px(300), Height: ui.Px(400)}}, Tree(TreeProps[string]{
			Roots: []string{"a", "b"}, Children: children, Branch: func(k string) bool { return len(k) < 5 }, Label: func(k string) string { return k },
			Mode: SelectOne, OnOpen: func(k string) { opened = k }, Checks: true, Checked: m.Bind(),
		})))
	}, func(w window) {
		w.sees("closed", "a|b")
		w.keys(ui.KeyTab, ui.KeyArrowRight)
		w.sees("open", "a|a.0|a.1|a.2|b")
		w.keys(ui.KeyArrowRight, ui.KeyArrowRight, ui.KeyArrowRight, ui.KeyEnter)
		w.sees("deeper", "a|a.0|a.0.0|a.0.1|a.0.2|a.1|a.2|b")
		if opened != "a.0.0" {
			t.Errorf("opened %q", opened)
		}
		w.keys(ui.KeySpace, ui.KeyArrowLeft, ui.KeyArrowLeft)
		w.sees("closed again", "a|a.0|a.1|a.2|b")
		if !marks.Has("a.0.0") || marks.Len() != 1 {
			t.Errorf("checked %v", marks.Keys())
		}
		w.keys(ui.KeyArrowLeft, ui.KeySpace) // the root, with everything inside
		if !marks.Has("a.2.1") || marks.Has("b") {
			t.Errorf("checked %v", marks.Keys())
		}
	})
}

type person struct {
	ID   int
	Name string
	Age  int
}

func people(n int) (out []person) {
	for i := range n {
		out = append(out, person{i, fmt.Sprintf("P%05d", (i*7919)%n), i % 90})
	}
	return out
}

func columns(edit func(person, string) string) []Column[person] {
	return []Column[person]{
		{Title: "Name", Value: func(p person) string { return p.Name }, Edit: edit},
		{Title: "Age", Width: 80, Align: ui.AlignEnd, Value: func(p person) string { return fmt.Sprint(p.Age) }, Compare: By(func(p person) int { return p.Age }),
			Summary: func(ps []person) string { return fmt.Sprint(len(ps), " people") }},
		{Title: "ID", Width: 400, Value: func(p person) string { return fmt.Sprint("#", p.ID) }},
	}
}

func TestDataGrid(t *testing.T) {
	saved := ""
	run(t, func(ctx ui.Context) ui.Node {
		rows := ui.UseState(ctx, "rows", people(50_000))
		return page(ui.BoxWithProps(ui.BoxProps{Style: ui.Style{Width: ui.Px(500), Height: ui.Px(400)}}, DataGrid(DataGridProps[person, int]{
			Rows: rows.Get(), Key: func(p person) int { return p.ID }, Mode: SelectMany,
			Columns: columns(func(p person, s string) string {
				if s == "" {
					return "The name is missing"
				}
				saved = fmt.Sprint(p.ID, s)
				next := slices.Clone(rows.Get())
				next[p.ID].Name = s
				rows.Set(next)
				return ""
			}),
		})))
	}, func(w window) {
		if !strings.HasPrefix(w.Text(), "Name|Age|ID|P00000|0|#0|") || !strings.Contains(w.Text(), "|50000") {
			t.Fatalf("grid %q", w.Text())
		}
		if n := strings.Count(w.Text(), "#"); n > 14 {
			t.Errorf("%d rows are shown", n)
		}
		w.Click("Name")
		w.Click("Name") // descending
		w.Find("P49999")
		w.Click("Name") // and back
		w.Find("#0")

		w.Click("P00000")
		w.keys(ui.KeyArrowDown, ui.KeyF2)
		w.Press(ui.KeyA, primary())
		w.keys(ui.KeyBackspace, ui.KeyEnter)
		if !strings.Contains(w.Text(), "The name is missing") {
			t.Errorf("no problem is shown: %q", w.Text())
		}
		w.Type("Zoe")
		w.keys(ui.KeyEnter)
		if saved != "1Zoe" {
			t.Errorf("saved %q", saved)
		}
		w.Press(ui.KeyArrowDown, ui.ModShift) // the grid has the focus again
		w.Press(ui.KeyC, primary())
		if s, _ := w.ReadClipboard(); s != "Zoe\t1\t#1\nP15838\t2\t#2\n" {
			t.Errorf("copied %q", s)
		}
		x := w.Find("ID").X
		w.keys(ui.KeyArrowRight, ui.KeyArrowRight) // scrolls sideways, with the titles
		if now := w.Find("ID").X; now >= x || now != w.Find("#0").X {
			t.Errorf("the title is at %v, was at %v; the cell is at %v", now, x, w.Find("#0").X)
		}
	})
	var b strings.Builder
	if err := WriteCSV(&b, columns(nil)[:2], []person{{1, "a,b", 3}}); err != nil || b.String() != "Name,Age\n\"a,b\",3\n" {
		t.Errorf("csv %q, %v", b.String(), err)
	}
}

func TestResizingColumns(t *testing.T) {
	run(t, func(ctx ui.Context) ui.Node {
		return page(ui.BoxWithProps(ui.BoxProps{Style: ui.Style{Width: ui.Px(700), Height: ui.Px(200)}}, DataGrid(DataGridProps[person, int]{
			Rows: people(3), Key: func(p person) int { return p.ID }, Columns: columns(nil)})))
	}, func(w window) {
		x := w.Find("Age").X
		w.Move(20+1+158, 40)
		w.Button(true)
		w.Move(20+1+208, 40)
		w.Button(false)
		if d := w.Find("Age").X - x; d < 1 || w.Find("P00001").Y < 0 {
			t.Errorf("the column moved by %v", d)
		}
		if w.Frame(); !strings.HasPrefix(w.Text(), "Name|Age|ID|P00000") {
			t.Errorf("dragging sorted the table: %q", w.Text())
		}
	})
}

func TestSplitViewAndCollapsible(t *testing.T) {
	size := 0.0
	run(t, func(ctx ui.Context) ui.Node {
		return SplitViewWithProps(SplitViewProps{Default: 200, Min: 100, Max: 300, OnChange: func(v float64) { size = v }},
			Accordion(AccordionProps{Default: []string{"One"}, Items: []AccordionItem{{Title: "One", Content: ui.Text("first")}, {Title: "Two", Content: ui.Text("second")}}}),
			ui.Text("right"))
	}, func(w window) {
		w.sees("start", "One|first|Two|right")
		w.Click("Two")
		w.sees("only one is open", "One|Two|second|right")
		w.keys(ui.KeyEnter)
		w.sees("closed", "One|Two|right")
		x := w.Find("right").X
		w.Move(202, 300)
		w.Button(true)
		w.Move(252, 300)
		if w.Find("right").X != x+50 || size != 250 {
			t.Errorf("moved to %v from %v", w.Find("right").X, x)
		}
		w.Move(700, 300)
		w.Button(false)
		w.keys(ui.KeyArrowLeft)
		if size != 290 {
			t.Errorf("size %v", size)
		}
	})
}

// everything shows all components at once.
func everything(ctx ui.Context) ui.Node {
	return ui.ScrollViewWithProps(ui.ScrollProps{Gap: 10},
		Heading(1, "H1"), Paragraph("Text"), Code("x"), CodeBlock("a\nb"), Quote(ui.Text("q")), Kbd("Ctrl", "K"), Link("link", nil), Truncated("long", 1),
		IconButton(IconButtonProps{Icon: icons.Plus, Label: "Add"}), ActionButton(ActionButtonProps{Text: "Go", Icon: icons.Play, Loading: true}),
		ToggleButton(ToggleButtonProps{Text: "Bold", Icon: icons.Bold}), SplitButton(MenuButtonProps{Text: "Run"}),
		Alert(AlertProps{Tone: Warning, Title: "T", Text: "x", OnClose: func() {}}), Badge("b", Info), Chip(ChipProps{Text: "c", OnClick: func() {}}),
		ProgressBar(ProgressBarProps{Value: 0.5}), ProgressBar(ProgressBarProps{Indeterminate: true}), CircularProgress(0.3, 40), Spinner(16), SkeletonText(2),
		EmptyState(EmptyStateProps{Icon: icons.Inbox, Title: "Empty", Text: "x"}), Sparkline([]float64{1, 3, 2}, ui.Style{}),
		Input(InputProps{Label: "L", Rows: 3, MaxLength: 10, Counter: true}), SearchInput(InputProps{}), Rating(RatingProps{Default: 3}),
		Segmented(GroupProps[string]{Options: Options("a", "b"), Default: "a"}), ColorSwatches(SwatchesProps{Colors: []ui.Color{ui.RGB(1, 2, 3)}}),
		Toolbar([]Command{{Label: "Save", Icon: icons.Save}, {}, {Label: "Text"}}), StatusBar(ui.Text("ready")),
		CardWithProps(CardProps{Title: "Card", Description: "d", Footer: []ui.Node{ui.Button("OK", nil)}}, ui.Text("x")),
		StatCard(StatCardProps{Label: "Sales", Value: "7", Change: -3, Trend: []float64{1, 2}}), GroupBox("Group", ui.Text("x")),
		DescriptionList(Detail{Label: "k", Value: "v"}), Avatar("Ada Lovelace", 32), Steps(1, "a", "b", "c"),
		Calendar(CalendarProps{}), DatePicker(DatePickerProps{}), TimeInput(TimeInputProps{}), PinInput(PinInputProps{}), TagInput(TagInputProps{Default: []string{"t"}}),
		Select(SelectProps[string]{Options: Options("s"), Default: "s"}), Slider(SliderProps{Default: 30, Format: func(v float64) string { return fmt.Sprint(v) }}),
		ui.BoxWithProps(ui.BoxProps{Style: ui.Style{Height: ui.Px(200)}}, DataGrid(DataGridProps[person, int]{Rows: people(5), Key: func(p person) int { return p.ID }, Columns: columns(nil)})),
	)
}

func TestEverythingInAllThemes(t *testing.T) {
	for _, theme := range themes.All() {
		for _, mode := range []ui.ThemeMode{ui.ThemeLight, ui.ThemeDark} {
			runThemed(t, theme.New().SetMode(mode), everything, func(w window) {
				for range 60 { // the focus visits everything
					w.keys(ui.KeyTab)
				}
				w.SetSize(420, 500)
				w.Frame()
			})
		}
	}
}

func TestIdle(t *testing.T) {
	run(t, func(ctx ui.Context) ui.Node {
		return page(Input(InputProps{Label: "x"}), Select(SelectProps[string]{Options: Options("s")}), Slider(SliderProps{}), Tabs(TabsProps{Items: []TabItem{{Label: "a"}}}))
	}, func(w window) {
		w.Advance(time.Second)
		if w.Advance(time.Second) || w.Woken() {
			t.Error("something is drawn although nothing happens")
		}
	})
}

func BenchmarkDataGridScroll(b *testing.B) {
	rows := people(100_000)
	cols := columns(nil)
	be := headless.New(func(w *headless.Window) {
		w.Move(100, 200)
		b.ReportAllocs()
		for b.Loop() {
			w.Frame(backend.Event{Kind: backend.EventScroll, DY: 340}) // ten rows
			w.Frame(backend.Event{Kind: backend.EventScroll, DY: -340})
		}
	})
	ui.Run(ui.WindowOptions{Backend: be, Width: 900, Height: 700}, func(ctx ui.Context) ui.Node {
		return DataGrid(DataGridProps[person, int]{Rows: rows, Key: func(p person) int { return p.ID }, Columns: cols})
	})
}

func BenchmarkDataGridSort(b *testing.B) {
	rows := people(100_000)
	cols := columns(nil)
	be := headless.New(func(w *headless.Window) {
		for b.Loop() {
			w.Click("Name")
		}
	})
	ui.Run(ui.WindowOptions{Backend: be, Width: 900, Height: 700}, func(ctx ui.Context) ui.Node {
		return DataGrid(DataGridProps[person, int]{Rows: rows, Key: func(p person) int { return p.ID }, Columns: cols})
	})
}

func BenchmarkFormWith100Inputs(b *testing.B) {
	be := headless.New(func(w *headless.Window) {
		w.Click("field 0")
		b.ReportAllocs()
		for b.Loop() {
			w.Type("x")
			w.Press(ui.KeyBackspace, 0)
		}
	})
	ui.Run(ui.WindowOptions{Backend: be, Width: 900, Height: 700}, func(ctx ui.Context) ui.Node {
		var rows []ui.Node
		for i := range 100 {
			rows = append(rows, Input(InputProps{Label: "Label", Default: fmt.Sprint("field ", i), Icon: icons.User}))
		}
		return ui.ScrollViewWithProps(ui.ScrollProps{Gap: 8}, rows...)
	})
}

func TestLongBreadcrumbShowsItsEnd(t *testing.T) {
	run(t, func(ctx ui.Context) ui.Node {
		return page(ui.BoxWithProps(ui.BoxProps{Style: ui.Style{Width: ui.Px(120)}}, Breadcrumb(0, Crumb{Label: "a long beginning"}, Crumb{Label: "and more"}, Crumb{Label: "the end"})), Breadcrumb(0, Crumb{Label: "short"}))
	}, func(w window) {
		if r := w.Find("the end"); r.X < 20 || r.X+r.W > 141 {
			t.Errorf("the end is at %v", r)
		}
		if r := w.Find("short"); r.X > 25 {
			t.Errorf("a short one is at %v", r)
		}
	})
}

// Themes let collections fill the free space, with "flex: 1 1 0". A height given in Go has priority.
func TestExplicitHeight(t *testing.T) {
	grid := func(style ui.Style) ui.Node {
		return DataGrid(DataGridProps[string, string]{
			Rows: []string{"first", "second"}, Key: func(s string) string { return s }, Style: style,
			Columns: []Column[string]{{Title: "Text", Value: func(s string) string { return s }}},
		})
	}
	for _, grow := range []float64{0, 1} {
		run(t, func(ctx ui.Context) ui.Node {
			return ui.ColumnWithProps(ui.StackProps{Grow: grow}, grid(ui.Style{Height: ui.Px(120)}), ui.Text("below"))
		}, func(w window) {
			w.sees("grid", "Text|first|second|below")
			if y := w.Find("below").Y; y < 118 || y > 130 {
				t.Errorf("grow %v: the grid ends at %v", grow, y)
			}
		})
	}
	// The width in a column, or an own Grow, change nothing about filling the space.
	for _, style := range []ui.Style{{Width: ui.Px(300)}, {Height: ui.Px(120), Grow: 1}} {
		run(t, func(ctx ui.Context) ui.Node {
			return ui.ColumnWithProps(ui.StackProps{Grow: 1}, grid(style), ui.Text("below"))
		}, func(w window) {
			if y := w.Find("below").Y; y < 500 {
				t.Errorf("%+v: the grid ends at %v", style, y)
			}
		})
	}
}

// What concerns the place of an input in its surroundings applies to all of it.
func TestInputStyle(t *testing.T) {
	run(t, func(ctx ui.Context) ui.Node {
		return ui.Column(
			ui.Row(Input(InputProps{Label: "One", Style: ui.Style{Grow: 1}}), ui.Text("end")),
			ui.Row(Input(InputProps{Style: ui.Style{Width: ui.Px(300), Margin: ui.InsetsXY(10, 0)}}), ui.Text("after")),
			ui.Row(Field(FieldProps{Label: "Two", Style: ui.Style{Grow: 1}}, Slider(SliderProps{})), ui.Text("last")))
	}, func(w window) {
		for _, s := range []string{"end", "last"} {
			if r := w.Find(s); r.X+r.W < 795 {
				t.Errorf("%s is at %v", s, r)
			}
		}
		if r := w.Find("after"); r.X < 319 || r.X > 321 {
			t.Errorf("after the input: %v", r)
		}
	})
}

func TestSmallThings(t *testing.T) {
	run(t, func(ctx ui.Context) ui.Node {
		return page(ErrorText(""), CopyButton(CopyButtonProps{Text: "x", Label: "Copy the link"}))
	}, func(w window) {
		w.sees("label", "Copy the link")
		// On one line, and without a gap for the empty text above.
		if r := w.Find("Copy the link"); r.H > 25 || r.Y > 40 {
			t.Errorf("label at %v", r)
		}
	})
}

func TestHoverCard(t *testing.T) {
	for _, inside := range []bool{false, true} { // the popup is drawn in the window, or in its own
		for _, passive := range []bool{false, true} {
			clicks := 0
			b := headless.New(func(w *headless.Window) {
				card := func() *headless.Window {
					w.Frame()
					for _, o := range append([]*headless.Window{w}, w.Windows...) {
						if strings.Contains(o.Text(), "More") {
							return o
						}
					}
					return nil
				}
				wait := func(open bool) {
					t.Helper()
					for end := time.Now().Add(3 * time.Second); (card() != nil) != open; time.Sleep(5 * time.Millisecond) {
						if time.Now().After(end) {
							t.Fatalf("inside %v, passive %v: open should be %v", inside, passive, open)
						}
					}
				}
				r := w.Find("Child")
				w.Move(r.X+2, r.Y+2)
				wait(true)
				if passive {
					w.Move(700, 500)
					wait(false)
					return
				}
				// From the child to the card, where a click works, and away.
				c := card()
				if c != w {
					w.Move(-1, -1)
				}
				more := c.Find("More")
				c.Move(more.X+3, more.Y+3)
				time.Sleep(300 * time.Millisecond)
				wait(true)
				c.Click("More")
				if clicks != 1 {
					t.Errorf("inside %v: %d clicks", inside, clicks)
				}
				c.Move(-1, -1)
				if c == w {
					w.Move(700, 500)
				}
				wait(false)
			})
			if inside {
				b.Limit = &backend.Capabilities{}
			}
			if err := ui.Run(ui.WindowOptions{Backend: b, Width: 800, Height: 600, OnError: func(err error) { t.Error(err) }}, func(ctx ui.Context) ui.Node {
				return page(HoverCard(HoverCardProps{Child: ui.Text("Child"), Delay: time.Millisecond, Passive: passive}, ui.Button("More", func() { clicks++ })))
			}); err != nil {
				t.Fatal(err)
			}
		}
	}
}

// The shadow of a message reaches beyond it. It must not be cut off where the message ends.
func TestShadowOfPopup(t *testing.T) {
	var toasts Toasts
	run(t, func(ctx ui.Context) ui.Node {
		return Toaster(ui.Component(func(ctx ui.Context) ui.Node {
			toasts = UseToasts(ctx)
			return ui.Text("app")
		}))
	}, func(w window) {
		toasts.Show(Toast{Title: "Saved"})
		w.Advance(time.Second)
		clips := w.Commands(backend.KindClip)
		if len(clips) == 0 {
			t.Fatal("the popup is not drawn above the window")
		}
		if last := clips[len(clips)-1].Rect; last.X > 0 || last.Y > 0 || last.W < 600 || last.H < 400 {
			t.Errorf("the message is cut off at %v", last)
		}
	})
}
