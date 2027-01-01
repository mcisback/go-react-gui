# Finding mistakes

You click, and nothing happens. Or the wrong thing does. These tools show why: for people, and for programs such as coding agents.

- [Look at it](#look-at-it)
- [Watch what happens](#watch-what-happens)
- [How to read it](#how-to-read-it)
- [Questions and answers](#questions-and-answers)
- [Who handles what](#who-handles-what)
- [Use the application without a window](#use-the-application-without-a-window)
- [In tests](#in-tests)
- [For programs and agents](#for-programs-and-agents)
- [Secrets](#secrets)

If something is broken before the application even starts, see [Troubleshooting](troubleshooting.md).

## Look at it

```sh
greg dev -inspector
```

opens a second window. Point at something in your application to see its box, its name and its component, and click for everything else: properties, states, events and styles. You can change them there, too, and see the result at once. [The inspector](inspector.md) explains it.

## Watch what happens

```sh
greg dev -trace
```

Use the application as usual. For each thing that you do, the terminal shows which function handled it, what that changed, and which line did it:

```text
20:22:10.954  input   click button "Log in"                             App > LoginForm
              call      LoginFormController.OnSubmit (OnClick)
              state       LoginFormController.Busy false → true         components/loginform/login_form_controller.go:42 LoginFormController.OnSubmit
              async       LoginFormController.OnSubmit.func1: started   components/loginform/login_form_controller.go:45 LoginFormController.OnSubmit
              render    LoginForm
              async         LoginFormController.OnSubmit.func1 after 612 ms: done
              call            LoginFormController.finished (done)
              state             LoginFormController.Busy true → false   components/loginform/login_form_controller.go:54 LoginFormController.finished
              emit              LoggedIn {User:"ada"}: caught by AppController.OnLoggedIn
              state               AppController.User "" → "ada"         app_controller.go:21 AppController.OnLoggedIn
              render    App
```

Most editors open the file with a click on `login_form_controller.go:42`. It works with every application, with and without [controllers](controllers.md). Without greg:

```sh
GOREACTGUI_TRACE=text go run .
```

On Windows, in PowerShell: `$env:GOREACTGUI_TRACE="text"; go run .`

## How to read it

What is indented happened **because of** the line above it.

| | |
| --- | --- |
| `input` | what you did, with which element, and in which components |
| `call` | a function of yours was called, and the property that led to it |
| `state` | a state changed, from what to what |
| `emit` | a controller sent an event, and who caught it |
| `async` | work in the background started, ended, failed or was canceled |
| `render` | these components were evaluated again, because of the changes |
| `mounted`, `removed` | a controller appeared or disappeared |
| `error` | something went wrong |

Moving the mouse and scrolling only appear if something follows from it. What happens inside of the ready-made components is left out.

## Questions and answers

**"I click, and nothing happens."** Look for the line `click`:

| It says | |
| --- | --- |
| nothing at all | the click did not reach the window, or something covers the element |
| `nothing here reacts to clicks` | the element has no `OnClick`, such as `ui.Button("Save")` without a function, and nothing around it has one. Or you clicked next to it; the line names the element |
| `it is disabled` | it, or something around it, has `Disabled: true` |
| there is a `call`, but no `state` | your function ran, but changed nothing. It returned early, or set the value that was there already |
| there is a `state`, but no `render` | the state belongs to something that is not on screen anymore |
| there is a `render`, but it looks the same | the component does not use the state, or shows something else |

**"The value is wrong."** Look for its `state` lines, from the last one upwards. Each says who changed it.

**"It happens twice."** Then there are two `call` lines. The property names on the right say where they come from, such as `OnBlur` and `OnClick`.

**"The event does not arrive."** Its `emit` line says `nobody catches it`, and the error below it which controllers are around.

**"It is slow."** The numbers behind `async` say how long your work took, and `render` lists what was evaluated. `Row ×500` means 500 rows for one click; see [Performance](components.md#performance).

**A panic** in a function of yours does not end the application. The message names the element and the components, for example `event handler OnClick of button "Save"`, and then the lines of code.

## Who handles what

```sh
greg events
```

```text
LoginFormController for LoginForm  components/loginform/login_form_controller.go:14
  OnEmailBlur        OnBlur of widgets.Input                        components/loginform/login_form.go:17
                     LoginFormController.OnSubmit                   components/loginform/login_form_controller.go:39
  OnSubmit           OnSubmit of widgets.Input                      components/loginform/login_form.go:24
                     OnClick of widgets.ActionButton                components/loginform/login_form.go:30
  finished           LoginFormController.OnSubmit                   components/loginform/login_form_controller.go:48
  → LoggedIn         caught by AppController.OnLoggedIn             components/loginform/login_form_controller.go:59
```

It reads the code, so the application does not have to run. It also finds what does not fit together: an event that nobody catches, one that is caught but never sent, a method that nothing uses. `greg events -check` shows only that,
and ends with an error if there is something, for CI.

## Use the application without a window

`greg drive` starts the application, does what you say, and shows what happened and what is on screen then. It needs no screen, so it also works on a server:

```sh
greg drive 'fill "Email" "ada@example.com"' 'fill "Password" "secret"' 'click "Log in"' 'wait "Hello"'
```

At the end, it lists what is on screen, with captions, values and states:

```text
window "Members"
  "Hello ada"
  button "Log out"
```

| Command | |
| --- | --- |
| `screen` | shows that list |
| `click "Save"` | clicks what has this caption, label or text. Also `double`, `right` and `hover` |
| `fill "Email" "ada@example.com"` | replaces the text in a field |
| `type "text"`, `key Ctrl+S` | uses the keyboard, where the focus is |
| `drag "One" to "Two"` | drags one thing to another |
| `drop "/tmp/a.png" on "Drop files here"` | drops a file of another application |
| `wait "Saved" 5`, `gone "Loading"` | waits until something appears or disappears, at most so many seconds |
| `choose "/tmp/a.png"` | answers a dialog of the system |
| `size 500 700` | changes the size of the window |

`greg drive -` reads the commands from the keyboard or a file, one per line. That is a good way to try something out.

**Your own data is safe.** The application gets an empty home folder, so it starts like on a new computer. To keep what it saves between two calls, use `-home folder`.

## In tests

The [backend for tests](testing.md) can do the same. `Outline` shows more than `Text`: what belongs together, what is selected, and where the focus is. And with `Trace`, a failing test shows what happened before:

```go
func TestSave(t *testing.T) {
	b := headless.New(func(w *headless.Window) {
		w.Click("Save")
		if !strings.Contains(w.Text(), "Saved") {
			t.Errorf("it is not saved:\n%s", w.Outline())
		}
	})
	trace := ui.TraceText(t.Output()) // is only shown if the test fails, or with -v
	if err := ui.Run(ui.WindowOptions{Backend: b, Trace: trace}, App); err != nil {
		t.Fatal(err)
	}
}

func App(ctx ui.Context) ui.Node { return nil } // your application
```

## For programs and agents

Everything also exists as JSON:

| | |
| --- | --- |
| `greg dev -trace=trace.jsonl` | writes each record as a line into a file, while somebody uses the application |
| `greg dev -trace=json` | the same into the terminal |
| `greg drive -json …` | the trace, and `{"kind":"screen","value":"…"}` at the end |
| `greg events -json` | all controllers, events and problems |

```json
{"n":31,"cause":30,"time":"2026-12-31T20:22:10.954Z","kind":"state","name":"LoginFormController.Busy","from":"false","to":"true","by":"LoginFormController.OnSubmit","at":"components/loginform/login_form_controller.go:42"}
```

`cause` is the `n` of the record that led to this one, so the records form a tree. The [reference](reference/ui.md#tracerecord) lists all fields. In Go, `WindowOptions.Trace` receives them.

**A loop that works well for an agent:**

1. `greg events -check`, to see whether everything is connected.
2. `greg drive 'click "…"' …`, to reproduce the mistake. The exit code is 1 if a command fails, and the message says what is on screen instead.
3. Read who changed what, at which line. Change the code.
4. The same `greg drive` again, and then `greg test`.

New projects contain an `AGENTS.md` that says this, because many agents read it by themselves.

## Secrets

A trace can end up in a file or in a chat. So what the user types into a field with `Password: true` is not in it, and neither is what that changes. The same is true for states and fields whose name contains `Password`, `Secret`, `Token` or `Credential`. For
others, use the tag `trace:"-"`:

```go
type AccountController struct {
	ui.Controller
	Diagnosis ui.State[string] `trace:"-"` // is shown as (hidden)
}
```

Everything else is in the trace as it is: names, addresses, texts. Look at it before you give it to somebody.
