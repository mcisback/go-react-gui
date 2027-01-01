# Components, state and effects

<!-- given: func App(ctx ui.Context) ui.Node { return nil } -->

- [The idea](#the-idea)
- [Components and props](#components-and-props)
- [Names for functions and elements](#names-for-functions-and-elements)
- [Conditions, lists and identity](#conditions-lists-and-identity)
- [State](#state)
- [Effects](#effects)
- [Memos and refs](#memos-and-refs)
- [Context](#context)
- [Hooks of your own](#hooks-of-your-own)
- [Goroutines](#goroutines)
- [Errors](#errors)
- [Performance](#performance)
- [Coming from React](#coming-from-react)

## The idea

A component is a function from props and state to a description of the interface:

```text
state changes ─▶ component is evaluated ─▶ new nodes ─▶ compared with the old ones ─▶ only
                                                                 differences are applied
```

You never change the interface; you change state. Nodes are cheap values without any connection
to the screen. What is on screen, the *instances*, belongs to the framework.

Many things do not evaluate components at all: hovering, transitions, scrolling, resizing the
window and changing the theme all happen below them.

## Components and props

Without props, use `Component`. With props, use `ComponentWithProps` and a struct:

```go
func Clock(ctx ui.Context) ui.Node { return ui.Text(time.Now().Format("15:04")) }

type GreetingProps struct {
	Name     string
	Children []ui.Node
}

func Greeting(ctx ui.Context, p GreetingProps) ui.Node {
	return ui.ColumnWithProps(ui.StackProps{Gap: 4},
		append([]ui.Node{ui.Text("Hello, " + p.Name)}, p.Children...)...)
}
```

```go
ui.Component(Clock)
ui.ComponentWithProps(Greeting, GreetingProps{
	Name:     "Ada",
	Children: []ui.Node{ui.Text("Welcome back.")},
})
```

**The same rule holds for the ready-made components.** The plain name takes only content. With `WithProps` at the end, the properties come first:

<!-- given: var title, text ui.Node -->

```go
ui.Column(title, text)
ui.ColumnWithProps(ui.StackProps{Gap: 8}, title, text)

ui.Text("Hello")
ui.TextWithProps(ui.TextProps{MaxLines: 1}, "Hello")
```

`Box`, `Row`, `Column`, `Stack`, `Wrap`, `Grid`, `ScrollView`, `Button` and `Text` of `ui` have both forms, and so have `Card`, `Toaster` and `SplitView` of `widgets`. Components that make no sense without properties have only one,
which takes them: `widgets.Input(widgets.InputProps{…})`, `widgets.Dialog(widgets.DialogProps{…}, content)`.

Children and slots are ordinary props of the types `[]ui.Node` and `ui.Node`.

**Place components, do not call them.** `Greeting(ctx, props)` compiles, but then it is a part of
the calling component: it shares its hooks, so two of them collide. A plain helper function that
returns a node and uses no hooks can be called directly, and often that is all you need.

## Names for functions and elements

A component can be one large expression. It is easier to read if it has three parts: what happens, what there is, and how it is
arranged. The documentation and the code that greg writes look like this:

<!-- given: type CounterProps struct { Label string; Step int } -->

```go
func Counter(ctx ui.Context, p CounterProps) ui.Node {
	count := ui.UseState(ctx, "count", 0)

	// What happens.
	add := func() { count.Set(count.Get() + p.Step) }
	reset := func() { count.Set(0) }

	// What there is.
	label := ui.Text(fmt.Sprint(p.Label, ": ", count.Get()))
	resetButton := ui.Button("Reset", reset)
	addButton := ui.Button("Add", add)

	// How it is arranged.
	return ui.RowWithProps(ui.StackProps{CSSClasses: []string{"counter"}},
		label,
		ui.Spacer(),
		resetButton,
		addButton,
	)
}
```

It is a suggestion. The names cost nothing at run time, and leaving them out changes nothing: `ui.Button("Reset", func() { count.Set(0) })` right between the other elements
is fine, above all for a single line.

**Where can the function be?** `count` and `p` are variables of the component. As everywhere in Go, only functions *inside* of it can use them. So there are three places:

| | |
| --- | --- |
| **Inside of the component,** with a name, as above | It can use every state, property and [context](#context) of the component. That is right for most of them |
| **Outside, as a function** that gets what it needs | Several components can use it, and a test can call it |
| **Outside, as a method of a [controller](controllers.md)** | The state is a field of the controller, so all methods can use it without passing it on. That is right when there are many |

A `ui.State` is a small value that can be handed to any function. It is still the same state there:

```go
// increase is outside of the component, and changes its state.
func increase(count ui.State[int], step int) { count.Set(count.Get() + step) }

func Likes(ctx ui.Context) ui.Node {
	count := ui.UseState(ctx, "count", 0)

	like := func() { increase(count, 1) }

	return ui.Button(fmt.Sprint("Like (", count.Get(), ")"), like)
}
```

What does not work is calling `ui.UseState`, `ui.UseContext` or another hook in such a function when the button is clicked. Hooks belong to the evaluation of the component: call them there, and pass
on what they return.

**A button does not need a function.** `ui.Button("Add")` is complete. Without one, its clicks go to whatever is around it. `ui.Listen` connects it afterwards, if you
like to keep the elements and the logic apart:

```go
func Stars(ctx ui.Context) ui.Node {
	count := ui.UseState(ctx, "count", 0)
	add := func() { count.Set(count.Get() + 1) }

	addButton := ui.Button("Add a star")

	return ui.Listen(ui.Listeners{OnClick: add}, addButton)
}
```

## Conditions, lists and identity

An instance keeps its state for as long as the next evaluation finds it again. It is recognized
by its function, the type of its props, and its **place among its siblings** or its **key**.

A nil node renders nothing but keeps its place, so the following siblings are not affected when
something comes and goes:

<!-- given: var showDetails ui.State[bool] -->
<!-- given: var header, footer ui.Node -->

```go
var details ui.Node
if showDetails.Get() {
	details = ui.Text("Details")
}
return ui.Column(header, details, footer)
```

In lists, places change. Use a key that belongs to the item, never the index:

<!-- given: type File struct{ Path string } -->
<!-- given: func FileRow(ctx ui.Context, f File) ui.Node { return nil } -->
<!-- given: var documents []File -->

```go
var rows []ui.Node
for _, f := range documents {
	rows = append(rows, ui.Keyed(f.Path, ui.ComponentWithProps(FileRow, f)))
}
return ui.ColumnWithProps(ui.StackProps{Gap: 4}, rows...)
```

Keys can have any comparable type, and must be unique among siblings; repeated ones are
reported.

Another key means another instance. That is the way to *reset* a component: a form with
`ui.Keyed(customer.ID, …)` starts afresh for every customer.

`ui.Fragment` groups nodes without a box around them, for components that return several rows:

```go
return ui.Fragment(ui.Text("First row"), ui.Text("Second row"))
```

## State

```go
count := ui.UseState(ctx, "count", 0)

count.Get()                                    // the current value
count.Set(5)                                   // replaces it
count.Update(func(n int) int { return n + 1 }) // depends on the current one
```

- The id must be unique within the component. The initial value counts only the first time.
- `Get` always returns the **latest** value, also in handlers, on other goroutines, and
  directly after `Set`.
- Setting an equal value does nothing. Types that cannot be compared with `==`, such as slices,
  always count as changed.
- All changes before the next frame lead to one evaluation.
- `Update` is atomic: concurrent updates are never lost. Its function may run more than once,
  so it must not have side effects.
- Never modify a slice, map or pointer target that is in state. Make a new one.

**Where should state live?** In the closest component that contains everyone who needs it. Pass
the value down as a prop and changes up through functions, or hand on the `State` itself: it is a
small comparable value and a fine prop.

Keep state minimal. What can be computed from other state should be computed:

<!-- given: type Task struct{ Done bool } -->
<!-- given: var tasks ui.State[[]Task] -->

```go
open := 0 // not another UseState that somebody forgets to update
for _, t := range tasks.Get() {
	if !t.Done {
		open++
	}
}
```

## Effects

An effect connects a component with something outside: a timer, a file, a subscription, the
window. It runs after the interface was updated.

```go
func Ticker(ctx ui.Context) ui.Node {
	seconds := ui.UseState(ctx, "seconds", 0)

	ui.UseEffect(ctx, "tick", func() func() {
		done := make(chan struct{})
		go func() {
			t := time.NewTicker(time.Second)
			defer t.Stop()
			for {
				select {
				case <-t.C:
					seconds.Update(func(n int) int { return n + 1 })
				case <-done:
					return
				}
			}
		}()
		return func() { close(done) }
	}, ui.Once())

	return ui.Text(fmt.Sprint(seconds.Get(), " s"))
}
```

| Dependencies | The effect runs |
| --- | --- |
| `ui.Once()` | when the component appears |
| `ui.On(a, b)` | when it appears, and when `a` or `b` differs from the last time |
| `ui.Always()` | after every evaluation |

The returned function cleans up. It is called before the effect runs again, when the component
is removed, when the application ends, and when an evaluation no longer reaches the `UseEffect`
call. It may be nil.

- **List everything the effect uses** in `On`, except states, refs and handles, which never
  change. Dependencies must be comparable; use a length, a version or a pointer for others.
- In one round, all cleanups run before the new effects, and the effects of children before those
  of their parents.
- State that an effect sets is shown in the same frame. An effect that sets state every time
  makes an endless loop, which the framework interrupts and reports.
- Do not use an effect to react to a click. Do that in the click handler.

## Memos and refs

`UseMemo` keeps the result of an expensive computation. `UseRef` keeps anything that must
survive evaluations but is not visible:

<!-- given: func sortedBySize(f []File) []File { return f } -->
<!-- given: var version int -->

```go
sorted := ui.UseMemo(ctx, "sorted", func() []File { return sortedBySize(documents) }, ui.On(version))
lastSaved := ui.UseRef(ctx, "last saved", time.Time{})
lastSaved.Current = time.Now() // no evaluation
```

A ref belongs to the UI thread. Use state for values that other goroutines change.

## Context

Context passes a value to everything below, without going through the props in between. Declare
it once, as a package variable:

```go
type User struct{ Name string }

var CurrentUser = ui.NewContext("user", User{Name: "Guest"})

func Profile(ctx ui.Context) ui.Node {
	return ui.Text(ui.UseContext(ctx, CurrentUser).Name)
}
```

```go
return CurrentUser.Provide(User{Name: "Ada"}, ui.Component(Profile))
```

Components that use it are evaluated when the value changes, even inside of a `Memo`. Without a
provider, they get the fallback. Context is good for the user, the language or a store; for
one or two levels, props are easier to follow.

## Hooks of your own

A function that takes a `ctx` and calls hooks is a hook. Let the caller choose the id if it may
be used several times in one component:

```go
// UseToggle returns a value and a function that inverts it.
func UseToggle(ctx ui.Context, id string, initial bool) (on bool, toggle func()) {
	s := ui.UseState(ctx, id, initial)
	return s.Get(), func() { s.Update(func(v bool) bool { return !v }) }
}
```

If it needs several ids, derive them: `id + "/open"`.

Hooks may be called in conditions and loops and in any order, since ids identify them. They must
be called while the component is evaluated, not in handlers, effects or goroutines.

**For a component with a lot of logic,** a [controller](controllers.md) is often better than a hook: it has a file of its own, with a method for each event.

## Goroutines

Components, effects and handlers all run on one goroutine, the **UI thread**. What takes longer
than a few milliseconds there makes the window stutter, so do it elsewhere:

<!-- given: func fetchPrice() (string, error) { return "", nil } -->

```go
price := ui.UseState(ctx, "price", "…")

refresh := func() {
	go func() {
		p, err := fetchPrice()
		if err != nil {
			p = "unknown"
		}
		price.Set(p) // allowed anywhere; wakes the window
	}()
}
return ui.Button(price.Get(), refresh)
```

| From any goroutine | Only on the UI thread |
| --- | --- |
| `State.Get`, `Set`, `Update` | hooks |
| `ui.Dispatch` | methods of `Window` |
| methods of `Theme` | refs, `FocusHandle.Focus` |

`ui.Dispatch(ctx, fn)` runs a function on the UI thread. Use it to call window functions, and to
make several updates visible together:

<!-- given: var loading ui.State[bool] -->
<!-- given: var result ui.State[string] -->

```go
ui.Dispatch(ctx, func() {
	loading.Set(false)
	result.Set("done")
})
```

A goroutine that belongs to a component should end with it: start it in an effect, and stop it
in the cleanup. Setting state of a removed component does no harm. See
[loading data](recipes.md#loading-data) for the complete pattern.

## Errors

A panic in a component, handler or effect does not end the application. It is reported with the
path of the component, such as

```text
panic in component main.App > main.Row[7]: runtime error: index out of range [3] with length 3
```

A component that failed is replaced by a message until an evaluation succeeds; the others keep
working. By default, reports go to the log, with a stack trace. To handle them yourself:

```go
err := ui.Run(ui.WindowOptions{
	Title: "App",
	OnError: func(err error) {
		var c *ui.ComponentError
		if errors.As(err, &c) {
			log.Printf("%s in %s: %v\n%s", c.Phase, c.Path, c.Value, c.Stack)
			return
		}
		log.Print(err)
	},
}, App)
```

`OnError` runs on the UI thread. It also receives mistakes such as repeated keys. Panics in
goroutines that you start are yours: Go ends the program, as always. [Error reports](recipes.md#error-reports-from-your-users) save both kinds in files.

Expected errors are not panics. Keep them in state and show them.

## Performance

Evaluating 1000 rows takes about a millisecond, so most applications need no optimization. If
yours does, in this order:

1. **Keep state low.** A state in a row evaluates the row, a state in `App` evaluates everything.
2. **`ui.Memo`** skips a component while its props are equal. The props must be comparable, so
   they cannot contain functions or slices; pass a `State` or an ID instead, as in the
   example below. The component must depend on nothing but its props, state and context.
3. **Reuse nodes.** If an evaluation returns the very same node as before, everything below it is
   skipped. A constant part of the interface can be a package variable.
4. **Show less.** All rows of a list are laid out, visible or not. Beyond some thousands, show
   pages or a search.

```go
type RowProps struct {
	ID       int
	Name     string
	Selected ui.State[int] // comparable, and the row can set it
}

func Row(ctx ui.Context, p RowProps) ui.Node {
	return ui.Button(p.Name, func() { p.Selected.Set(p.ID) })
}

func List(ctx ui.Context, names []string) ui.Node {
	selected := ui.UseState(ctx, "selected", 0)
	var rows []ui.Node
	for i, n := range names {
		rows = append(rows, ui.Keyed(n, ui.Memo(Row, RowProps{i, n, selected})))
	}
	return ui.Column(rows...)
}
```

Create themes, stylesheets and bitmaps once, not in every evaluation.

## Coming from React

| React | GoReactGUI |
| --- | --- |
| `<Row id={1} />` | `ui.ComponentWithProps(Row, RowProps{ID: 1})` |
| `key={id}` | `ui.Keyed(id, node)` |
| `useState(0)` | `ui.UseState(ctx, "count", 0)` |
| `useEffect(fn, [])`, `[a]`, no list | `ui.Once()`, `ui.On(a)`, `ui.Always()` |
| `useMemo`, `useRef` | `ui.UseMemo`, `ui.UseRef` |
| `useCallback` | not needed; pass a `State` to `Memo` components |
| `createContext`, `Provider` | `ui.NewContext`, `Provide` |
| `React.memo` | `ui.Memo` |
| `createPortal` | `ui.Popup`, `ui.SubWindow` |
| error boundary | built in around every component |

What is different:

- Hooks have ids, and no rules about their order.
- `Get` returns the latest value, not that of the evaluation in which a function was created.
- State can be set from any goroutine.
- `:hover` and other states belong to styles; there is no re-render for them.
