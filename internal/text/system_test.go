package text

import (
	"math"
	"slices"
	"testing"
	"time"

	"github.com/go-text/typesetting/font"
	"golang.org/x/image/font/gofont/gobold"
	"golang.org/x/image/font/gofont/goregular"
)

// Package fonts cannot be used here, since it uses this one.
var builtin = []FontFile{{Data: goregular.TTF}, {Weight: 700, Data: gobold.TTF}}

func TestFamilies(t *testing.T) {
	for locale, want := range map[string]string{"": "Microsoft YaHei UI", "en_US": "Microsoft YaHei UI", "ja_JP": "Yu Gothic UI", "ko-KR": "Malgun Gothic", "zh_TW": "Microsoft JhengHei UI", "zh-Hant-HK": "Microsoft JhengHei UI", "zh_CN": "Microsoft YaHei UI"} {
		got := families(locale)
		if got[0] != want || got[len(got)-1] != "sans-serif" || len(got) != len(japanese)+len(korean)+len(simplified)+len(traditional)+1 {
			t.Errorf("%q: %q", locale, got)
		}
	}
	env := map[string]string{"LANG": "ja_JP.UTF-8"}
	if got := locale(func(s string) string { return env[s] }); got != "ja_JP" {
		t.Errorf("locale %q", got)
	}
}

func TestSearchable(t *testing.T) {
	for r, want := range map[rune]bool{'漢': true, '안': true, '→': true, ' ': false, '\n': false, '\u200d': false, '\ufe0f': false, '\ue000': false, '\U0010ffff': false} {
		if searchable(r) != want {
			t.Errorf("%U: %v", r, !want)
		}
	}
}

// waiting is a Fonts with a queue for the UI thread.
func waiting(t *testing.T) (f *Fonts, e *Engine, run func() bool, changes *int) {
	t.Helper()
	f, err := LoadFonts(builtin)
	if err != nil {
		t.Fatal(err)
	}
	e, changes = NewEngine(f), new(int)
	queue := make(chan func(), 100)
	f.UseSystem(func(fn func()) { queue <- fn }, func() { *changes++; e.Reset() })
	run = func() bool {
		select {
		case fn := <-queue:
			fn()
			return true
		case <-time.After(20 * time.Second):
			return false
		}
	}
	return f, e, run, changes
}

func TestFontsOfTheSystem(t *testing.T) {
	f, e, run, changes := waiting(t)
	own := len(f.Faces)
	sans := Font{Size: 14}
	e.Layout("Hello, wörld", sans, 0, math.Inf(1), 0)
	if len(f.fallback.pending) > 0 {
		t.Errorf("%v is looked for, although the built-in font has it", f.fallback.pending)
	}
	// Whether the system has these depends on the computer.
	text := "漢字かな안녕"
	e.Layout(text, sans, 0, math.Inf(1), 0)
	if !run() || !run() {
		t.Fatal("the search does not end")
	}
	found := len(f.Faces) - own
	t.Logf("%d fonts found", found)
	if (found > 0) != (*changes == 1) {
		t.Errorf("%d fonts, but %d changes", found, *changes)
	}
	l := e.Layout(text, sans, 0, math.Inf(1), 0)
	if found > 0 && !slices.ContainsFunc(l.Lines[0].Glyphs, func(g Glyph) bool { return int(g.Face) >= own }) {
		t.Error("the new fonts are not used")
	}
	// Nothing is looked for twice, whether it was found or not.
	if f.fallback.searching || len(f.fallback.pending) > 0 {
		t.Errorf("it is looked for again: %v", f.fallback.pending)
	}
	if g := e.Layout("Hello", sans, 0, math.Inf(1), 0).Lines[0].Glyphs; int(g[0].Face) >= own {
		t.Error("ordinary text uses another font now")
	}
}

func TestWithoutFontsOfTheSystem(t *testing.T) {
	f, err := LoadFonts(builtin)
	if err != nil {
		t.Fatal(err)
	}
	NewEngine(f).Layout("漢字", Font{Size: 14}, 0, math.Inf(1), 0)
	if len(f.fallback.pending) > 0 {
		t.Error("it looks for fonts, although nobody wants that")
	}
}

func TestAddFonts(t *testing.T) {
	f, _, _, _ := waiting(t)
	n := len(f.Faces)
	face := font.NewFace(f.Faces[0].Font)
	if !f.add([2][]*font.Face{{face}, nil}) || len(f.Faces) != n+1 {
		t.Error("it was not added")
	}
	if f.add([2][]*font.Face{{font.NewFace(face.Font)}, nil}) || len(f.Faces) != n+1 {
		t.Error("it was added twice")
	}
	normal, bold := f.match(Font{}), f.match(Font{Weight: 700})
	if !slices.Contains(normal.index, uint16(n)) || slices.Contains(bold.index, uint16(n)) {
		t.Errorf("normal %v, bold %v", normal.index, bold.index)
	}
}
