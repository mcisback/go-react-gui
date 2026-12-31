package likebutton

import "testing"

func TestLikeButtonController(t *testing.T) {
	c := NewLikeButtonController()
	c.OnClick()
	if c.Likes.Get() != 42 || !c.Liked.Get() {
		t.Errorf("%d likes, liked: %v", c.Likes.Get(), c.Liked.Get())
	}
	c.OnClick()
	if c.Likes.Get() != 41 || c.Liked.Get() {
		t.Errorf("%d likes, liked: %v", c.Likes.Get(), c.Liked.Get())
	}
}
