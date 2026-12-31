# 15. A login form: it works, or it fails

greg writes a complete form for you: fields, checks, buttons, and a controller for the logic. You only fill in what happens: when somebody logs in, when it works, and when it does not.

<img src="../images/tutorials/access-failed.png" width="420" alt="A login form with an error below the fields, and a message in the corner">

You learn how a form of greg is made, where "Login failed" comes from, and how to show messages. You should know [the first two tutorials](README.md). [Tutorial 14](14-controllers.md) builds a similar form by hand, and explains controllers from the beginning; you do not need it here.

- [Step 1: let greg write it](#step-1-let-greg-write-it)
- [Step 2: three methods](#step-2-three-methods)
- [Step 3: the view](#step-3-the-view)
- [Step 4: the application](#step-4-the-application)
- [Step 5: test it](#step-5-test-it)
- [If something does not work](#if-something-does-not-work)

## Step 1: let greg write it

<!-- run -->
```sh
greg new Access -template blank
cd Access
greg make:form Login username:text password:password -controller
```

If greg asks whether you want a stylesheet, press Enter. There is a new folder, `components/loginform`, with two files:

- `login_form.go` is the **view**: the fields and the buttons.
- `login_form_controller.go` is the **controller**: what happens.

`greg make:component LoginForm` leads to the same result. It recognizes the form, and asks for everything.

## Step 2: three methods

Open the controller. It has a type with your fields, `Login`, and four methods that the form calls:

| Method | When? |
| --- | --- |
| `Validate` | after every change. It says what is wrong with the values, such as an empty field |
| `OnSubmit` | on a click on the button, if `Validate` finds nothing. It does the work, in the background |
| `OnSuccess` | after `OnSubmit` has returned **no** error |
| `OnFailure` | after `OnSubmit` has returned an error |

Now fill them in. Replace the controller:

<!-- file: components/loginform/login_form_controller.go -->
```go
package loginform

import (
	"errors"
	"strings"
	"time"

	"github.com/mcisback/go-react-gui/ui"
	"github.com/mcisback/go-react-gui/widgets"
)

// Login contains the values of a LoginForm.
type Login struct {
	Username string
	Password string
}

// LoggedIn is sent when somebody has logged in.
type LoggedIn struct{ User string }

// LoginFormController is the logic of LoginForm: what the values must be like, and what happens with them.
type LoginFormController struct {
	ui.Controller
	Initial  Login          // what is in the fields at the beginning
	Toasts   widgets.Toasts // shows messages; the view sets it
	Attempts ui.State[int]  // how many were wrong
}

// NewLoginFormController creates it.
func NewLoginFormController() *LoginFormController {
	return ui.NewController(&LoginFormController{})
}

// Validate says what is wrong with the values. The keys are the names given to FormField.
func (c *LoginFormController) Validate(v Login) widgets.Problems {
	p := widgets.Problems{}
	if strings.TrimSpace(v.Username) == "" {
		p["username"] = "Fill in this field"
	}
	if v.Password == "" {
		p["password"] = "Fill in this field"
	}
	return p
}

// OnSubmit checks who it is. It runs in the background, so it may take its time.
func (c *LoginFormController) OnSubmit(v Login) (widgets.Problems, error) {
	time.Sleep(300 * time.Millisecond) // stands for a request to a server
	if v.Password != "secret" {
		return nil, errors.New("The user name or the password is wrong")
	}
	return nil, nil
}

// OnSuccess runs after OnSubmit has returned without an error.
func (c *LoginFormController) OnSuccess(v Login) {
	c.Toasts.Show(widgets.Toast{Tone: widgets.Success, Title: "Login success"})
	c.Emit(LoggedIn{v.Username})
}

// OnFailure runs after OnSubmit has returned an error.
func (c *LoginFormController) OnFailure(v Login, err error) {
	c.Attempts.Set(c.Attempts.Get() + 1)
	c.Toasts.Show(widgets.Toast{Tone: widgets.Danger, Title: "Login failed"})
}
```

- **An error means that it failed.** `return nil, errors.New("…")` leads to `OnFailure`, and the form shows the text below the fields. `return nil, nil` means that all is well, and leads to `OnSuccess`.
- **`Validate` is something else.** What it finds is shown at the fields. Nothing is submitted then, so neither `OnSuccess` nor `OnFailure` is called.
- **`c.Emit(LoggedIn{…})`** tells the application who is there. The form does not have to know what the application does with that.
- The first result of `OnSubmit` is for problems that belong to one field: `return widgets.Problems{"username": "Nobody has this name"}, nil` shows the text there. It counts as a failure, too.

You can delete the list `ALL EVENTS` at the end of the file, as here. It is only for copying.

## Step 3: the view

greg has written it already, and it would work as it is. Three small changes make it a login: the button says *Log in*, the controller gets the toasts, and there is a hint after three attempts.

<!-- file: components/loginform/login_form.go -->
```go
package loginform

import (
	"github.com/mcisback/go-react-gui/ui"
	"github.com/mcisback/go-react-gui/widgets"
)

// LoginForm lets the user enter a Login.
func LoginForm(ctx ui.Context) ui.Node {
	c := ui.UseController(ctx, NewLoginFormController)
	c.Toasts = widgets.UseToasts(ctx) // new

	form := widgets.UseForm(ctx, "form", widgets.FormOptions[Login]{
		Initial:   c.Initial,
		Validate:  c.Validate,
		Submit:    c.OnSubmit,
		OnSuccess: c.OnSuccess,
		OnFailure: c.OnFailure,
	})
	username := widgets.FormField(form, "username", func(v *Login) *string { return &v.Username })
	password := widgets.FormField(form, "password", func(v *Login) *string { return &v.Password })

	usernameField := widgets.Input(widgets.InputProps{
		Label:  "Username",
		Value:  username.Value,
		Error:  username.Error,
		OnBlur: username.Touch,
	})
	passwordField := widgets.Input(widgets.InputProps{
		Label:    "Password",
		Password: true,
		Value:    password.Value,
		Error:    password.Error,
		OnBlur:   password.Touch,
		OnSubmit: form.Submit, // on Enter
	})
	problem := widgets.ErrorText(form.Problem()) // the error of OnSubmit
	loginButton := widgets.ActionButton(widgets.ActionButtonProps{
		Text:    "Log in", // new
		Loading: form.Sending(),
		OnClick: form.Submit,
	})

	var hint ui.Node // new
	if c.Attempts.Get() >= 3 {
		hint = widgets.Caption("Have you forgotten your password?")
	}

	return ui.Column(ui.StackProps{CSSClasses: []string{"login-form"}, Gap: 14},
		usernameField,
		passwordField,
		problem,
		loginButton,
		hint,
	)
}
```

The form knows more than the error. `form.Sending()` is true while `OnSubmit` runs, so the button shows that something is going on. `form.Failed()` and `form.Succeeded()` say how the last attempt has ended, if you want to show more than a text; see [When it fails](../widgets/forms.md#when-it-fails).

## Step 4: the application

It shows the form, until somebody has logged in. And it contains the **`Toaster`**, which draws the messages. Without one, `Toasts.Show` does nothing.

<!-- file: app.go -->
```go
package main

import (
	"github.com/mcisback/go-react-gui/ui"
	"github.com/mcisback/go-react-gui/widgets"

	"access/components/loginform"
)

// AppController knows who has logged in.
type AppController struct {
	ui.Controller
	User ui.State[string]
}

// NewAppController creates it.
func NewAppController() *AppController { return ui.NewController(&AppController{}) }

// Events returns what it catches from the components inside.
func (c *AppController) Events() ui.Events { return ui.Events{ui.Catch(c.OnLoggedIn)} }

// OnLoggedIn is called when the form has sent this event.
func (c *AppController) OnLoggedIn(e loginform.LoggedIn) { c.User.Set(e.User) }

// App shows the form, or who has logged in.
func App(ctx ui.Context) ui.Node {
	c := ui.UseController(ctx, NewAppController)

	content := ui.Component(loginform.LoginForm)
	if user := c.User.Get(); user != "" {
		content = widgets.Heading(2, "Hello "+user)
	}

	return widgets.Toaster(widgets.ToasterProps{},
		ui.Column(ui.StackProps{CSSClasses: []string{"app"}, Grow: 1}, content),
	)
}
```

<!-- check: code -->
<!-- shot: access-failed 420x420 click=200,60 type=ada key=Tab type=1234 key=Return wait=1200 -->

Start it with `greg dev`, and try all three:

1. **Click on the button at once.** Both fields say *Fill in this field*. There is no message in the corner, because nothing was submitted.
2. **Enter a name and a wrong password.** The error appears below the fields, and *Login failed* in the corner. Do it three times, and the hint appears.
3. **Enter `secret`.** The application says hello.

## Step 5: test it

The controller works without a window. So a test can ask it directly:

<!-- file: components/loginform/login_form_controller_test.go -->
```go
package loginform

import "testing"

func TestLogin(t *testing.T) {
	c := NewLoginFormController()
	if p := c.Validate(Login{Username: "ada"}); p["password"] == "" || p["username"] != "" {
		t.Errorf("problems: %v", p)
	}

	wrong := Login{"ada", "1234"}
	_, err := c.OnSubmit(wrong)
	if err == nil {
		t.Fatal("a wrong password was accepted")
	}
	c.OnFailure(wrong, err)
	if c.Attempts.Get() != 1 {
		t.Errorf("%d attempts", c.Attempts.Get())
	}

	right := Login{"ada", "secret"}
	if _, err := c.OnSubmit(right); err != nil {
		t.Fatal(err)
	}
	c.OnSuccess(right)
	if sent := c.Sent(); len(sent) != 1 || sent[0] != (LoggedIn{"ada"}) {
		t.Errorf("sent %v", sent)
	}
}
```

And one for the whole application, which uses it like a person:

<!-- file: app_test.go -->
```go
package main

import (
	"strings"
	"testing"
	"time"

	"github.com/mcisback/go-react-gui/backend/headless"
	"github.com/mcisback/go-react-gui/ui"

	"access/styles"
)

func TestApp(t *testing.T) {
	b := headless.New(func(w *headless.Window) {
		wait := func(text string) {
			t.Helper()
			for end := time.Now().Add(5 * time.Second); !strings.Contains(w.Text(), text); w.Frame() {
				if time.Now().After(end) {
					t.Fatalf("%q does not appear:\n%s", text, w.Outline())
				}
				time.Sleep(10 * time.Millisecond)
			}
		}
		w.Click("Log in")
		wait("Fill in this field")

		w.Press(ui.KeyTab, 0) // from the button to the first field
		w.Type("ada")
		w.Press(ui.KeyTab, 0)
		w.Type("1234")
		w.Press(ui.KeyEnter, 0)
		wait("Login failed")

		for range "1234" {
			w.Press(ui.KeyBackspace, 0)
		}
		w.Type("secret")
		w.Press(ui.KeyEnter, 0)
		wait("Hello ada")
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

<!-- run -->
```sh
greg test
```

<!-- check -->

## If something does not work

- **No message appears in the corner.** There has to be a `widgets.Toaster` around everything in `app.go`, and the line `c.Toasts = widgets.UseToasts(ctx)` in the view.
- **`OnFailure` is not called.** Does `OnSubmit` return an error? If a field shows a message, `Validate` was not content, and `OnSubmit` was not even called.
- **You want to see what happens.** `greg dev -trace` shows every click and every change. Passwords are left out.
- **`cannot use c.OnSubmit() … as func`**: write `c.OnSubmit` without the parentheses. With them, it would be called immediately.

## What you have learned

- `greg make:form` writes a form with a controller. You fill in `OnSubmit`, `OnSuccess` and `OnFailure`.
- **An error of `OnSubmit` is a failure.** The form shows it, and `OnFailure` does everything else.
- What is wrong with a field is up to `Validate`, and is no failure.
- `Toaster` and `UseToasts` show messages in the corner.

## Ideas to continue

- Tell "no connection" apart from "wrong password": return different errors, and compare them in `OnFailure` with `errors.Is`.
- Disable the button for some time after five attempts.
- Give the form a [stylesheet of its own](../styling.md#components-with-their-own-stylesheet): create it with `-style`.
- Ask a real server, as in [Loading data](07-loading-data.md).

Back to the [list of tutorials](README.md).
