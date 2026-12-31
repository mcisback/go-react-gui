package loginform

import (
	"errors"
	"time"

	"github.com/mcisback/go-react-gui/ui"
	"github.com/mcisback/go-react-gui/widgets"
)

// Login contains what is entered.
type Login struct{ Username, Password string }

// LoggedIn is the event that the form sends when somebody has logged in.
type LoggedIn struct{ User string }

// LoginFormController is the logic of LoginForm.
type LoginFormController struct {
	ui.Controller
	Toasts widgets.Toasts // for messages in the corner
}

// NewLoginFormController creates it.
func NewLoginFormController() *LoginFormController {
	return ui.NewController(&LoginFormController{})
}

// Validate says what is wrong with the fields. Then nothing is submitted.
func (c *LoginFormController) Validate(v Login) widgets.Problems {
	p := widgets.Problems{}
	if v.Username == "" {
		p["username"] = "Enter your name"
	}
	if v.Password == "" {
		p["password"] = "Enter your password"
	}
	return p
}

// OnSubmit asks the server. It runs in the background, so the window does not freeze.
func (c *LoginFormController) OnSubmit(v Login) (widgets.Problems, error) {
	time.Sleep(300 * time.Millisecond) // stands for the server
	if v.Password != "secret" {
		return nil, errors.New("The user name or the password is wrong")
	}
	return nil, nil
}

// OnSuccess runs after OnSubmit has returned without an error.
func (c *LoginFormController) OnSuccess(v Login) {
	c.Toasts.Show(widgets.Toast{Tone: widgets.Success, Title: "Login success"})
	c.Emit(LoggedIn{v.Username}) // tells the application
}

// OnFailure runs after OnSubmit has returned an error. The form shows its text already.
func (c *LoginFormController) OnFailure(v Login, err error) {
	c.Toasts.Show(widgets.Toast{Tone: widgets.Danger, Title: "Login failed"})
}
