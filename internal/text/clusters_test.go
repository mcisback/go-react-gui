package text

import (
	"fmt"
	"slices"
	"strings"
	"testing"
)

func TestVisibleCharacters(t *testing.T) {
	for _, s := range []string{
		"a|b|c", "a|e\u0301|b", "👨‍👩‍👧|🇮🇹|🇩🇪|👍🏽|!", "1️⃣|2", "안|녕", "❤️|x|❤️", "\n|\t|a", strings.Repeat("漢|", 500) + "字", "", "x",
	} {
		chars := strings.Split(s, "|")
		runes := []rune(strings.Join(chars, ""))
		var want []int
		at := 0
		for _, c := range chars {
			want = append(want, at)
			at += len([]rune(c))
		}
		if s == "" {
			want = nil
		}
		var forward, back []int
		for i := 0; i < len(runes); i = Next(runes, i) {
			forward = append(forward, i)
		}
		for i := len(runes); i > 0; {
			i = Previous(runes, i)
			back = append(back, i)
		}
		slices.Reverse(back)
		if !slices.Equal(forward, want) || !slices.Equal(back, want) {
			t.Errorf("%.30q: forward %v, back %v, want %v", s, forward, back, want)
		}
		for i := range runes {
			if got := Snap(runes, i); !slices.Contains(want, got) || got > i || Next(runes, got) <= i {
				t.Errorf("%.30q: %d snaps to %d", s, i, got)
			}
		}
	}
	if Next(nil, 0) != 0 || Previous(nil, 0) != 0 || Snap(nil, 0) != 0 || Previous([]rune("ab"), 9) != 1 || Next([]rune("ab"), 9) != 2 {
		t.Error("positions outside of the text")
	}
}

func TestPartsWithPictures(t *testing.T) {
	for s, want := range map[string]string{
		"abc":       "[{0 3 false}]",
		"a ❤️ b":    "[{0 2 false} {2 4 true} {4 6 false}]",
		"1️⃣":       "[{0 3 true}]",
		"❤️❤️":      "[{0 2 true} {2 4 true}]",
		"\ufe0fx":   "[{0 2 false}]",
		" \ufe0f":   "[{0 2 false}]",
		"👩🏾‍❤️‍👩 x": "[{0 7 true} {7 9 false}]",
	} {
		if got := fmt.Sprint(parts([]rune(s))); got != want {
			t.Errorf("%+q: %s, want %s", s, got, want)
		}
	}
}
