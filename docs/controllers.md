# Controllers

Controllers are **optional**. In a small component, a [function with a name](components.md#names-for-functions-and-elements) inside of it is enough: `add := func() { … }` and `ui.Button("Add", add)`. If you know Laravel: a route can have a function, or a controller. Here it is the same, and you decide it for each component.

When a component does a lot, it becomes a wall of code. A **controller** takes the logic out of it, into a file of its own:

| File | |
| --- | --- |
| `components/loginform/login_form.go` | the **view**: what is on screen, and which method handles which event |
| `components/loginform/login_form_controller.go` | the **controller**: the state, and a method for each event |

Nothing changes for components that you already have, and both ways can be mixed, even in the same component.

- [Create one](#create-one)
- [The two files](#the-two-files)
- [State](#state)
- [Events](#events)
- [Tell other components](#tell-other-components)
- [Work in the background](#work-in-the-background)
- [Properties of the component](#properties-of-the-component)
- [When it appears and disappears](#when-it-appears-and-disappears)
- [Hover, focus and clicks for everything](#hover-focus-and-clicks-for-everything)
- [Test the logic](#test-the-logic)
- [See what happens](#see-what-happens)
- [When not to use one](#when-not-to-use-one)

The [tutorial](tutorials/14-controllers.md) builds an application like that, step by step, and [`examples/login`](../examples/login) is the result. [Another one](tutorials/15-login-form.md) begins with a form that greg writes. [`examples/controllers`](../examples/controllers) has three controllers of different size: a button that counts, a login, and a search that is canceled, repeated and undone.

## Create one

```sh
greg make:component LoginButton -controller    # a new component, with both files
greg make:component LoginForm -controller      # a form: the controller checks the values and stores them
greg make:controller Search                    # the logic for a component that exists
```

With `-test`, there is also a test. Without flags, `greg make:component` asks whether you want a controller; Enter means no. Without greg, write two files like these:

## The two files

```go
// counter_controller.go

// CounterController is the logic.
type CounterController struct {
	ui.Controller // makes it a controller
	Count         ui.State[int]
}

func NewCounterController() *CounterController {
	return ui.NewController(&CounterController{})
}

func (c *CounterController) OnIncrement() { c.Count.Set(c.Count.Get() + 1) }
```

<!-- given: type CounterController struct { ui.Controller; Count ui.State[int] } -->
<!-- given: func NewCounterController() *CounterController { return ui.NewController(&CounterController{}) } -->
<!-- given: func (c *CounterController) OnIncrement() { c.Count.Set(c.Count.Get() + 1) } -->

```go
// counter.go

// Counter is the view.
func Counter(ctx ui.Context) ui.Node {
	c := ui.UseController(ctx, NewCounterController)

	number := ui.Text(fmt.Sprint(c.Count.Get()))
	addButton := ui.Button("Add one", c.OnIncrement) // without (), because it is not called now

	return ui.RowWithProps(ui.StackProps{Gap: 8},
		number,
		addButton,
	)
}
```

`ui.UseController` creates the controller when the component appears. From then on, the component always gets the same one, for as long as it is on screen. Two counters have two controllers.

## State

A field of type `ui.State` replaces a `ui.UseState`. It is used in the same way: `c.Name.Get()`, `c.Name.Set("Ada")`, and `Value: c.Name.Bind()` for an input. When it changes, the component is evaluated again.

States begin empty: `""`, `0`, `false` or `nil`. For another beginning, set it where the controller is created:

```go
type FilterController struct {
	ui.Controller
	Words ui.State[string]
	Limit ui.State[int]
}

func NewFilterController() *FilterController {
	return ui.NewController(&FilterController{Limit: ui.StateOf(50)})
}
```

Fields that are not a `ui.State` are remembered, too, but changing them shows nothing. That is right for what is not visible, such as a connection to a server.

Do not forget `ui.NewController`. Without it, the states cannot be used, and you get an error that says so.

## Events

Every property for an event takes a function, and a method is one. So a method fits everywhere, if it takes the same values:

| Property | Method |
| --- | --- |
| `OnClick func()` | `func (c *X) OnSave()` |
| `OnChange func(string)` | `func (c *X) OnSearch(text string)` |
| `OnMove func(from, to int)` | `func (c *X) OnReorder(from, to int)` |
| `OnKeyDown func(*ui.KeyEvent)` | `func (c *X) OnKey(e *ui.KeyEvent)` |

The compiler checks that, and your editor jumps from the view to the method.

**Names.** Methods that handle an event begin with `On`, as in the table. greg writes them like that, and you see at once which methods the view calls. It is only a custom: any name works.

**Which events are there, and what do they pass?** At the end of each controller that greg writes, there is a list of all of them, as complete methods in comments. Copy a line, remove the `//`, and connect it in the view.

**To keep the methods out of the elements,** make the elements first, without a function, and connect them with `ui.Listen` where they are arranged:

```go
func AddRow(ctx ui.Context) ui.Node {
	c := ui.UseController(ctx, NewCounterController)

	number := ui.Text(fmt.Sprint(c.Count.Get()))
	addButton := ui.Button("Add one")

	return ui.RowWithProps(ui.StackProps{Gap: 8},
		number,
		ui.Listen(ui.Listeners{OnClick: c.OnIncrement}, addButton),
	)
}
```

Both ways do the same. The first one is shorter.

**To say which row was clicked,** use `ui.With`. It passes a value to the method:

<!-- given: type Task struct { ID int; Title string } -->
<!-- given: type TasksController struct { ui.Controller; Tasks ui.State[[]Task] } -->
<!-- given: func NewTasksController() *TasksController { return ui.NewController(&TasksController{}) } -->
<!-- given: func (c *TasksController) OnDelete(id int) {} -->

```go
func Tasks(ctx ui.Context) ui.Node {
	c := ui.UseController(ctx, NewTasksController)
	var rows []ui.Node
	for _, t := range c.Tasks.Get() {
		rows = append(rows, ui.Keyed(t.ID, ui.Button("Delete "+t.Title, ui.With(c.OnDelete, t.ID))))
	}
	return ui.ColumnWithProps(ui.StackProps{Gap: 4}, rows...)
}
```

## Tell other components

A form has logged somebody in, and the application around it should know. The form sends an **event**: a value of a type of your own, which says what has happened.

```go
// LoggedIn is an event.
type LoggedIn struct{ User string }

type FormController struct{ ui.Controller }

func (c *FormController) OnDone() { c.Emit(LoggedIn{User: "Ada"}) }
```

A controller of a component *around* it says in `Events` what it catches:

<!-- given: type LoggedIn struct{ User string } -->

```go
type AppController struct {
	ui.Controller
	User ui.State[string]
}

func (c *AppController) Events() ui.Events {
	return ui.Events{ui.Catch(c.OnLoggedIn)} // more of them with commas
}

func (c *AppController) OnLoggedIn(e LoggedIn) { c.User.Set(e.User) }
```

- The event goes from the inside to the outside. **The nearest controller that catches this type gets it**, and nobody else. If it should go on, call `c.Emit(e)` again there.
- It works through any number of components in between. They do not have to know about it.
- Name events after what *has happened*, such as `CardDeleted`, not after what should be done.
- If nobody catches it, you get an error that says who sent it, which controllers are around, and what to add. `greg events -check` finds that without running the application.

**Is it always right?** For one level, a property such as `OnDelete func(id int)` is just as good, and makes a component easier to use somewhere else. Data that many components show belongs into a [store](greg.md#generating-other-code).

## Work in the background

What takes long must not run in a method for an event, because the window would freeze. `ui.Async` runs it in the background, and then a method with the result:

<!-- given: func download(ctx context.Context, name string) (string, error) { return "", nil } -->

```go
type ReportController struct {
	ui.Controller
	Name, Text, Problem ui.State[string]
	Busy                ui.State[bool]
}

func (c *ReportController) OnLoad() {
	c.Busy.Set(true)
	name := c.Name.Get() // read states before, because the user may change them in the meantime
	ui.Async(
		c,
		func(ctx context.Context) (string, error) { return download(ctx, name) },
		c.loaded,
	)
}

func (c *ReportController) loaded(text string, err error) {
	c.Busy.Set(false)
	if err != nil {
		c.Problem.Set(err.Error())
		return
	}
	c.Text.Set(text)
}
```

- If the component disappears in the meantime, `ctx` ends, and `loaded` is not called. So pass `ctx` on to everything that takes long.
- `ui.Async` returns a function that cancels the work. Keep it to replace a request by a newer one, for example while the user is typing.
- If the work panics, the application goes on, and `loaded` gets the error.

## Properties of the component

The view gives them to the controller, each time. Then methods can use them:

```go
type Card struct {
	ID    int
	Title string
}

type CardController struct {
	ui.Controller
	Card Card
}

func NewCardController() *CardController { return ui.NewController(&CardController{}) }

func (c *CardController) OnDelete() { log.Print("delete ", c.Card.ID) }

func CardView(ctx ui.Context, card Card) ui.Node {
	c := ui.UseController(ctx, NewCardController)
	c.Card = card

	return ui.Row(ui.Text(card.Title), ui.Button("Delete", c.OnDelete))
}
```

[Hooks](components.md#hooks-of-your-own), such as `ui.UseContext`, only work in the component. Pass on what they return in the same way.

## When it appears and disappears

If a controller has these methods, they are called:

```go
type ClockController struct {
	ui.Controller
	Now  ui.State[string]
	stop func()
}

func (c *ClockController) Mounted() { // the component is on screen now
	ticker := time.NewTicker(time.Second)
	c.stop = ticker.Stop
	go func() {
		for {
			select {
			case t := <-ticker.C:
				c.Now.Set(t.Format("15:04:05")) // states can be set from anywhere
			case <-c.Context().Done(): // the component has disappeared
				return
			}
		}
	}()
}

func (c *ClockController) Removed() { c.stop() } // it is gone
```

`c.Context()` ends when the component disappears, and `c.Window()` is the [window](windows.md) that shows it, for dialogs and the clipboard.

## Hover, focus and clicks for everything

Many components have no property for everything that can happen. `ui.Listen` adds them to any element:

```go
type SaveController struct {
	ui.Controller
	Hint ui.State[bool]
}

func NewSaveController() *SaveController { return ui.NewController(&SaveController{}) }

func (c *SaveController) OnSave()           {}
func (c *SaveController) OnHover(over bool) { c.Hint.Set(over) }

func SaveButton(ctx ui.Context) ui.Node {
	c := ui.UseController(ctx, NewSaveController)
	return ui.Listen(ui.Listeners{OnHover: c.OnHover}, ui.Button("Save", c.OnSave))
}
```

It has `OnHover`, `OnFocus`, `OnBlur` and `OnClick`, and [no influence on the layout](widgets/containers.md#listen).

## Test the logic

A controller works without a window. So a test calls the methods like the view would, and looks at the states:

<!-- given: type LoginFormController struct { ui.Controller; Email, Problem ui.State[string]; Busy ui.State[bool] } -->
<!-- given: func NewLoginFormController() *LoginFormController { return ui.NewController(&LoginFormController{}) } -->
<!-- given: func (c *LoginFormController) OnSubmit() {} -->
<!-- given: type LoggedIn struct{ User string } -->

```go
func TestLogin(t *testing.T) {
	c := NewLoginFormController()
	c.Email.Set("ada")
	c.OnSubmit()
	if c.Problem.Get() == "" {
		t.Error("a wrong address was accepted")
	}

	c.Email.Set("ada@example.com")
	c.OnSubmit()
	if sent := c.Sent(); len(sent) != 1 || sent[0] != (LoggedIn{"ada"}) {
		t.Errorf("sent %v", sent)
	}
}
```

Without a window, `ui.Async` waits for the result, and `c.Sent()` returns the events. To test without a server, keep the function that asks it in a field, and replace it in the test; the [example](../examples/login/main_test.go) does that.

## See what happens

```sh
greg dev -trace     # shows each click, the method that handled it, and what that changed
greg events         # shows who handles, sends and catches what
```

[Finding mistakes](debugging.md) explains both.

## When not to use one

- **For a few lines.** A button that opens a menu does not need two files. The code with controllers is longer in total. It is only better sorted.
- **For parts without logic,** which only show something. They are fine as functions with properties.

A good moment to add one is when you look for something in a component and have to scroll.
