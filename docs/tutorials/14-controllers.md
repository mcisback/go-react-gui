# 14. Keep it tidy: controllers

A login with everything that belongs to it: checks, a slow server, errors, and an application that changes when somebody is in. That is a lot of logic for one form. You put it into a file of its own, and then watch every step that it takes.

<img src="../images/tutorials/login-error.png" width="420" alt="A form with an error below the password">

You only need a form? [Tutorial 15](15-login-form.md) lets greg write it. Here, you build everything by hand, to see how it fits together.

You learn what a [controller](../controllers.md) is, how components talk to each other, and how to [find mistakes](../debugging.md). You should know [the first two tutorials](README.md).

- [Step 1: the project](#step-1-the-project)
- [Step 2: the view](#step-2-the-view)
- [Step 3: the logic](#step-3-the-logic)
- [Step 4: tell the application](#step-4-tell-the-application)
- [Step 5: watch it](#step-5-watch-it)
- [Step 6: test the logic](#step-6-test-the-logic)
- [If something does not work](#if-something-does-not-work)

## Step 1: the project

<!-- run -->
```sh
greg new Members -template blank
cd Members
greg make:component LoginForm -custom -controller
```

greg has made a folder for the component with two files, and tells you how to use them:

- `components/loginform/login_form.go` is the **view**: what is on screen.
- `components/loginform/login_form_controller.go` is the **controller**: what happens.

Look at both. The example counts clicks. The view says `c.OnClick`, and the controller has a method `OnClick`. That is the whole idea. At the end of the controller, there is a list with every event that exists, to copy from.

## Step 2: the view

Replace the view with a form:

<!-- file: components/loginform/login_form.go -->
```go
package loginform

import (
	"github.com/mcisback/go-react-gui/ui"
	"github.com/mcisback/go-react-gui/widgets"
)

// LoginForm asks for an address and a password.
func LoginForm(ctx ui.Context) ui.Node {
	c := ui.UseController(ctx, NewLoginFormController)

	emailField := widgets.Input(widgets.InputProps{
		Label:  "Email",
		Value:  c.Email.Bind(),
		Error:  c.EmailError.Get(),
		OnBlur: c.OnEmailBlur,
	})
	passwordField := widgets.Input(widgets.InputProps{
		Label:    "Password",
		Password: true,
		Value:    c.Password.Bind(),
		OnSubmit: c.OnSubmit,
	})
	problem := widgets.ErrorText(c.Problem.Get())
	loginButton := widgets.ActionButton(widgets.ActionButtonProps{
		Text:    "Log in",
		Loading: c.Busy.Get(),
		OnClick: c.OnSubmit,
	})

	return ui.ColumnWithProps(ui.StackProps{Gap: 12},
		emailField,
		passwordField,
		problem,
		loginButton,
	)
}
```

There is no logic in it, only names: the email comes from `c.Email`, leaving the field calls `c.OnEmailBlur`, and both Enter and the button call `c.OnSubmit`. Somebody who only wants to change how it looks finds everything here.

## Step 3: the logic

<!-- file: components/loginform/login_form_controller.go -->
```go
package loginform

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/mcisback/go-react-gui/ui"
)

// LoggedIn is sent when somebody has logged in.
type LoggedIn struct{ User string }

// LoginFormController is the logic of LoginForm: its state, and a method for each event.
type LoginFormController struct {
	ui.Controller
	Email, Password     ui.State[string]
	EmailError, Problem ui.State[string]
	Busy                ui.State[bool]

	// Ask asks the server. Tests replace it.
	Ask func(ctx context.Context, email, password string) (user string, err error)
}

// NewLoginFormController creates it.
func NewLoginFormController() *LoginFormController {
	return ui.NewController(&LoginFormController{Ask: ask})
}

// OnEmailBlur runs when the user leaves the field.
func (c *LoginFormController) OnEmailBlur() {
	if strings.Contains(c.Email.Get(), "@") {
		c.EmailError.Set("")
	} else {
		c.EmailError.Set("This is not an email address")
	}
}

// OnSubmit runs on a click on the button, and on Enter.
func (c *LoginFormController) OnSubmit() {
	if c.OnEmailBlur(); c.EmailError.Get() != "" || c.Busy.Get() {
		return
	}
	c.Busy.Set(true)
	c.Problem.Set("")
	email, password := c.Email.Get(), c.Password.Get()
	ui.Async(c, func(ctx context.Context) (string, error) {
		return c.Ask(ctx, email, password)
	}, c.finished)
}

// finished runs when the server has answered.
func (c *LoginFormController) finished(user string, err error) {
	c.Busy.Set(false)
	if err != nil {
		c.Problem.Set(err.Error())
		return
	}
	c.Emit(LoggedIn{user})
}

// ask stands for a request to a real server, which takes some time.
func ask(ctx context.Context, email, password string) (string, error) {
	select {
	case <-time.After(600 * time.Millisecond):
	case <-ctx.Done():
		return "", ctx.Err()
	}
	if password != "secret" {
		return "", errors.New("The password is wrong")
	}
	user, _, _ := strings.Cut(email, "@")
	return user, nil
}
```

Read it from top to bottom, it tells a story:

- **The fields** are what can change. A `ui.State` is like `ui.UseState`: when it changes, the view is evaluated again.
- **`OnSubmit`** checks first. Then it asks the server with **`ui.Async`**, which does it in the background, so the window does not freeze. When the answer is there, it calls `finished`.
- **`finished`** shows the error, or sends an event: `c.Emit(LoggedIn{user})`. The form does not know who is interested in that. It only says what has happened.

<!-- check: code -->

## Step 4: tell the application

The application shows the form, until it hears `LoggedIn`. It gets a controller, too:

<!-- file: app_controller.go -->
```go
package main

import (
	"github.com/mcisback/go-react-gui/ui"

	"members/components/loginform"
)

// AppController knows who has logged in.
type AppController struct {
	ui.Controller
	User ui.State[string]
}

// NewAppController creates it.
func NewAppController() *AppController { return ui.NewController(&AppController{}) }

// Events returns what it catches from the components inside.
func (c *AppController) Events() ui.Events {
	return ui.Events{ui.Catch(c.OnLoggedIn)}
}

// OnLoggedIn is called when the form has sent this event.
func (c *AppController) OnLoggedIn(e loginform.LoggedIn) { c.User.Set(e.User) }

// OnLogOut runs on a click on the button.
func (c *AppController) OnLogOut() { c.User.Set("") }
```

<!-- file: app.go -->
```go
package main

import (
	"github.com/mcisback/go-react-gui/ui"
	"github.com/mcisback/go-react-gui/widgets"

	"members/components/loginform"
)

// App shows the form, or who has logged in.
func App(ctx ui.Context) ui.Node {
	c := ui.UseController(ctx, NewAppController)

	content := ui.Component(loginform.LoginForm)
	if user := c.User.Get(); user != "" {
		content = ui.Fragment(
			widgets.Heading(2, "Hello "+user),
			ui.Button("Log out", c.OnLogOut),
		)
	}
	return ui.ColumnWithProps(ui.StackProps{CSSClasses: []string{"app"}, Grow: 1},
		content,
	)
}
```

`Events` lists what the controller catches. `ui.Catch(c.OnLoggedIn)` means: when an event of this type arrives, call this method. The type of its parameter says which one.

Start it with `greg dev`. Enter an address and a wrong password, then `secret`.

<!-- shot: login-error 420x380 click=200,60 type=ada@example.com key=Tab type=1234 key=Return wait=1200 -->

## Step 5: watch it

Stop `greg dev` with Ctrl+C, and start it like this:

```sh
greg dev -trace
```

Log in again, and look at the terminal. For each click, you see the method that handled it, what it changed, and at which line. The password is not there, only `(hidden)`.

Now make a mistake on purpose. Change `Events` in `app_controller.go`, so that it returns `nil`, save, and log in. The form does nothing. But the terminal says exactly why:

```text
nobody catches the event LoggedIn, which LoginFormController.finished sent at components/loginform/login_form_controller.go:61.
  Around it, from the inside to the outside: AppController, which catches nothing.
  To handle it, add ui.Catch(c.OnLoggedIn) to Events() of one of them.
```

`greg events -check` finds the same without starting anything. Undo the change.

There is also a way to use the application without a window, for example for scripts and coding agents:

```sh
greg drive 'fill "Email" "ada@example.com"' 'fill "Password" "secret"' 'click "Log in"' 'wait "Hello"'
```

[Finding mistakes](../debugging.md) shows everything that these tools can do.

## Step 6: test the logic

The controller does not need a window. So a test can call its methods, and look at the result:

<!-- file: components/loginform/login_form_controller_test.go -->
```go
package loginform

import (
	"context"
	"errors"
	"testing"
)

func TestLoginFormController(t *testing.T) {
	c := NewLoginFormController()
	answer := errors.New("no connection")
	c.Ask = func(ctx context.Context, email, password string) (string, error) { return "ada", answer }

	c.OnSubmit()
	if c.EmailError.Get() == "" {
		t.Error("an empty address was accepted")
	}

	c.Email.Set("ada@example.com")
	c.OnSubmit()
	if c.Problem.Get() != "no connection" || c.Busy.Get() {
		t.Errorf("problem %q, busy %v", c.Problem.Get(), c.Busy.Get())
	}

	answer = nil
	c.OnSubmit()
	if sent := c.Sent(); len(sent) != 1 || sent[0] != (LoggedIn{"ada"}) {
		t.Errorf("sent %v", sent)
	}
}
```

It takes no time, because `Ask` is replaced. `c.Sent()` returns the events that nobody was there to catch.

And one test for the whole application:

<!-- file: app_test.go -->
```go
package main

import (
	"strings"
	"testing"
	"time"

	"github.com/mcisback/go-react-gui/backend/headless"
	"github.com/mcisback/go-react-gui/ui"

	"members/styles"
)

func TestApp(t *testing.T) {
	b := headless.New(func(w *headless.Window) {
		w.Press(ui.KeyTab, 0)
		w.Type("ada@example.com")
		w.Press(ui.KeyTab, 0)
		w.Type("secret")
		w.Press(ui.KeyEnter, 0)
		for end := time.Now().Add(5 * time.Second); !strings.Contains(w.Text(), "Hello ada"); w.Frame() {
			if time.Now().After(end) {
				t.Fatalf("nobody has logged in:\n%s", w.Outline())
			}
			time.Sleep(10 * time.Millisecond)
		}
	})
	if err := ui.Run(ui.WindowOptions{
		Backend: b,
		Theme:   styles.Theme,
		Trace:   ui.TraceText(t.Output()),
	},
		App,
	); err != nil {
		t.Fatal(err)
	}
}
```

```sh
greg test
```

<!-- check -->

## If something does not work

- **`the controller is not complete`**: use `ui.NewController(&LoginFormController{…})` where you create it, not only `&LoginFormController{…}`.
- **`cannot use c.OnSubmit() … as func() value`**: write `c.OnSubmit` without the parentheses in the view. With them, it would be called immediately.
- **The field does not change while you type.** Is it `Value: c.Email.Bind()`, and is `Email` a `ui.State[string]`?
- **Nobody catches the event.** The one who catches it must be *around* the one who sends it, in a component that contains the other.

## Ideas to continue

- Put the logic of an earlier tutorial into a controller: `greg make:controller` helps. The [budget](05-budget-dashboard.md) is a good one.
- Add a page to sign up that sends `LoggedIn`, too. The application does not have to change for it.

Next: [A login form that greg writes](15-login-form.md). It does the same with less code of your own.
