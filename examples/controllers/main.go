// Controllers shows three components with their logic in a file of its own:
//
//   - likebutton is simple: two states, and one method for the click.
//   - loginform checks what is entered, asks a server, and tells what happens when it works or fails.
//   - contactsearch is more complex: it searches while the user types, cancels older searches, can be repeated after an
//     error, and brings back what was deleted.
//
// The controller of the application, in app_controller.go, catches what the components tell it. Run it with a trace, and
// watch in the terminal what happens while you use it:
//
//	GOREACTGUI_TRACE=text go run ./examples/controllers
package main

import (
	"log"

	"github.com/mcisback/go-react-gui/ui"
)

func main() {
	if err := ui.Run(ui.WindowOptions{Title: "Controllers", Width: 520, Height: 560},
		App,
	); err != nil {
		log.Fatal(err)
	}
}
