// Greg is the command line tool of GoReactGUI. It creates projects, generates code, runs the
// application while you change it, and makes packages that can be installed:
//
//	go install github.com/mcisback/go-react-gui/greg@latest
//
//	greg new TodoList
//	cd TodoList
//	greg dev
//
// "greg help" lists all commands. See docs/greg.md.
package main

import (
	"os"

	"github.com/mcisback/go-react-gui/internal/greg"
)

func main() { os.Exit(greg.Main(os.Args[1:])) }
