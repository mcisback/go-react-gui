// Goreactgui is the former name of greg, for projects that use it already. It has only the
// commands of that time:
//
//	goreactgui styles build|validate|watch [flags] [files or folders]
//	goreactgui package [flags] [package]
//
// New projects should use github.com/mcisback/go-react-gui/greg, which can do the same and more.
package main

import (
	"os"

	"github.com/mcisback/go-react-gui/internal/greg"
)

func main() { os.Exit(greg.Former(os.Args[1:])) }
