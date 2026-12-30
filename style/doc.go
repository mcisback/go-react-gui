// Package style contains compiled stylesheets and themes and computes the styles of
// elements from them.
//
// Stylesheets are written in SCSS or CSS and turned into Go code by the command
//
//	go run github.com/mcisback/go-react-gui/cmd/goreactgui styles build
//
// The generated code consists of the types in sheet.go. Applications rarely use them
// directly; they pass the generated sheets to a Theme or to ui.Scoped.
package style
