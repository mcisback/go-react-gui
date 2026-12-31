// Package likebutton contains a button that counts.
package likebutton

import (
	"fmt"

	"github.com/mcisback/go-react-gui/ui"
)

// LikeButton is the view: what is on screen, and which method handles which event.
func LikeButton(ctx ui.Context) ui.Node {
	c := ui.UseController(ctx, NewLikeButtonController)

	text := fmt.Sprintf("Like (%d)", c.Likes.Get())
	if c.Liked.Get() {
		text = fmt.Sprintf("You like this (%d)", c.Likes.Get())
	}
	return ui.Button(text, c.OnClick)
}
