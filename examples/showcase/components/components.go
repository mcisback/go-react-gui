// Package components contains a reusable component with a stylesheet of its own.
package components

import "github.com/mcisback/go-react-gui/ui"

//go:generate go run ../../../greg styles build .

// LoginButtonProps configures a LoginButton.
type LoginButtonProps struct {
	Label   string
	OnClick func()
}

// LoginButton looks the same in every application, unless its theme overrides the
// component "LoginButton".
func LoginButton(ctx ui.Context, p LoginButtonProps) ui.Node {
	return ui.Scoped(ui.ScopeProps{Name: "LoginButton", Styles: LoginButtonStyles},
		ui.ButtonWithProps(ui.ButtonProps{OnClick: p.OnClick},
			ui.BoxWithProps(ui.BoxProps{CSSClasses: []string{"icon"}, Part: "icon"}),
			ui.Text(p.Label),
		),
	)
}
