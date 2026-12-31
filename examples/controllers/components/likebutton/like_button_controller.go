package likebutton

import "github.com/mcisback/go-react-gui/ui"

// LikeButtonController is the logic of LikeButton: its state, and a method for each event.
type LikeButtonController struct {
	ui.Controller
	Likes ui.State[int]
	Liked ui.State[bool]
}

// NewLikeButtonController creates it. States that should not begin empty are set here.
func NewLikeButtonController() *LikeButtonController {
	return ui.NewController(&LikeButtonController{Likes: ui.StateOf(41)})
}

// OnClick runs on a click on the button.
func (c *LikeButtonController) OnClick() {
	if c.Liked.Get() {
		c.Likes.Set(c.Likes.Get() - 1)
	} else {
		c.Likes.Set(c.Likes.Get() + 1)
	}
	c.Liked.Set(!c.Liked.Get())
}
