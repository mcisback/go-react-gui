package sdl

import "testing"

func TestComposed(t *testing.T) {
	for _, c := range []struct {
		s             string
		start, length int32
		from, to      int
	}{{"かんじ", -1, -1, 3, 3}, {"かんじ", 1, 2, 1, 3}, {"かんじ", 0, 0, 0, 0}, {"かんじ", 2, 9, 2, 3}, {"か", 5, 0, 1, 1}, {"", 0, 0, 0, 0}, {"かんじ", 1, -1, 1, 1}} {
		if from, to := composed(c.s, c.start, c.length); from != c.from || to != c.to {
			t.Errorf("%q, %d, %d: %d to %d, want %d to %d", c.s, c.start, c.length, from, to, c.from, c.to)
		}
	}
}
