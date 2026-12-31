// Login shows how the logic of a component goes into a file of its own, a controller:
//
//   - login_form.go says what is on screen, and which method handles which event.
//   - login_form_controller.go has the state and the methods.
//   - When somebody has logged in, the form sends an event. The controller of the application catches it.
//
// Run it with a trace, and watch what happens in the terminal while you use it:
//
//	GOREACTGUI_TRACE=text go run ./examples/login
package main

import (
	"log"

	"github.com/mcisback/go-react-gui/ui"
)

func main() {
	if err := ui.Run(ui.WindowOptions{Title: "Login", Width: 420, Height: 380},
		App,
	); err != nil {
		log.Fatal(err)
	}
}
