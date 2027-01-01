package text

import (
	"io"
	"log"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"time"
	"unicode"

	"github.com/go-text/typesetting/font"
	"github.com/go-text/typesetting/font/opentype"
	"github.com/go-text/typesetting/fontscan"
)

// Characters that are in none of the fonts of the application come from a font of the system. Everything else looks the same on
// each system. Looking for a font can take a while, so it happens in the background, and the text is laid out again afterwards.

// fallback is the part of Fonts for this. It is only used on the UI thread.
type fallback struct {
	dispatch  func(func()) // runs something on the UI thread; nil if system fonts are not wanted
	changed   func()
	asked     map[wanted]bool
	pending   []wanted
	searching bool
	faces     [2][]uint16 // in Fonts.Faces, for normal and bold text
}

// wanted is a character that no font contains.
type wanted struct {
	char rune
	bold bool
}

// searchDelay lets characters of the same text be looked for together.
const searchDelay = 10 * time.Millisecond

// UseSystem looks for missing characters in the fonts of the system. dispatch runs functions on the UI thread, and changed is
// called there when text has to be laid out again.
func (f *Fonts) UseSystem(dispatch func(func()), changed func()) {
	f.fallback.dispatch, f.fallback.changed, f.fallback.asked = dispatch, changed, map[wanted]bool{}
}

// miss notes a character that no font contains.
func (f *Fonts) miss(r rune, bold bool) {
	b, w := &f.fallback, wanted{r, bold}
	if b.dispatch == nil || b.asked[w] || !searchable(r) {
		return
	}
	b.asked[w] = true
	b.pending = append(b.pending, w)
	f.search()
}

// searchable leaves out what has no picture, and the private area, whose meaning only the application knows.
func searchable(r rune) bool {
	return unicode.IsGraphic(r) && !unicode.IsSpace(r) && !unicode.Is(unicode.Co, r) && !unicode.Is(unicode.Variation_Selector, r)
}

func (f *Fonts) search() {
	b := &f.fallback
	if b.searching || len(b.pending) == 0 {
		return
	}
	b.searching = true
	time.AfterFunc(searchDelay, func() {
		b.dispatch(func() {
			list := b.pending
			b.pending = nil
			go func() {
				found := findInSystem(list)
				b.dispatch(func() {
					b.searching = false
					if f.add(found) {
						b.changed()
					}
					f.search()
				})
			}()
		})
	})
}

// add makes fonts available for normal and bold text, and reports whether there is a new one.
func (f *Fonts) add(found [2][]*font.Face) (any bool) {
	for i, faces := range found {
		for _, face := range faces {
			if slices.ContainsFunc(f.fallback.faces[i], func(at uint16) bool { return f.Faces[at].Font == face.Font }) {
				continue
			}
			f.fallback.faces[i] = append(f.fallback.faces[i], uint16(len(f.Faces)))
			f.Faces = append(f.Faces, face)
			any = true
		}
	}
	if any {
		clear(f.matches)
	}
	return any
}

// system is shared by all windows, since the list of fonts is large.
var system struct {
	sync.Mutex
	tried bool
	fonts *fontscan.FontMap // nil if there are none
}

func findInSystem(list []wanted) (found [2][]*font.Face) {
	system.Lock()
	defer system.Unlock()
	if !system.tried {
		system.tried = true
		folder := ""
		if cache, err := os.UserCacheDir(); err == nil {
			folder = filepath.Join(cache, "goreactgui")
		}
		m := fontscan.NewFontMap(log.New(io.Discard, "", 0))
		// The list is saved for the next start. Without a place for it, it is made each time.
		err := m.UseSystemFonts(folder)
		if err != nil {
			err = m.UseSystemFonts("")
		}
		if err == nil {
			system.fonts = m
		}
	}
	if system.fonts == nil {
		return found
	}
	// Kana and Hangul tell which language a text has, so that the Chinese characters in it come from the same font.
	slices.SortStableFunc(list, func(a, b wanted) int { return telling(a.char) - telling(b.char) })
	families := families(locale(os.Getenv))
	for _, w := range list {
		i, q := 0, fontscan.Query{Families: families}
		if w.bold {
			i, q.Aspect.Weight = 1, font.WeightBold
		}
		if slices.ContainsFunc(found[i], func(f *font.Face) bool { return draws(f, w.char) }) {
			continue
		}
		if unicode.In(w.char, unicode.Hiragana, unicode.Katakana) {
			q.Families = append(slices.Clone(japanese), families...)
		}
		system.fonts.SetQuery(q)
		face := system.fonts.ResolveFace(w.char)
		if face == nil || !draws(face, w.char) {
			continue
		}
		// A face must not be used by two goroutines, but its font can.
		own := font.NewFace(face.Font)
		weight := float32(400)
		if w.bold {
			weight = 700
		}
		own.SetVariations([]font.Variation{{Tag: opentype.MustNewTag("wght"), Value: weight}})
		found[i] = append(found[i], own)
	}
	return found
}

func telling(r rune) int {
	if unicode.In(r, unicode.Hiragana, unicode.Katakana, unicode.Hangul) {
		return 0
	}
	return 1
}

// draws reports whether a font contains a character as an outline. Colored pictures cannot be drawn.
func draws(f *font.Face, r rune) bool {
	g, ok := f.NominalGlyph(r)
	if !ok {
		return false
	}
	o, ok := f.GlyphData(g).(font.GlyphOutline)
	return ok && len(o.Segments) > 0
}

// The usual fonts of Windows, macOS and Linux, for languages that share characters but write them differently.
var (
	japanese    = []string{"Yu Gothic UI", "Meiryo", "Hiragino Sans", "Hiragino Kaku Gothic ProN", "Noto Sans CJK JP", "Noto Sans JP"}
	korean      = []string{"Malgun Gothic", "Apple SD Gothic Neo", "Noto Sans CJK KR", "Noto Sans KR", "NanumGothic"}
	simplified  = []string{"Microsoft YaHei UI", "Microsoft YaHei", "PingFang SC", "Noto Sans CJK SC", "Noto Sans SC", "WenQuanYi Micro Hei"}
	traditional = []string{"Microsoft JhengHei UI", "Microsoft JhengHei", "PingFang TC", "Noto Sans CJK TC", "Noto Sans TC"}
)

// families returns the fonts to look at first in a language such as "ja_JP".
func families(locale string) []string {
	order := [][]string{simplified, traditional, japanese, korean}
	language, region, _ := strings.Cut(strings.ToLower(strings.ReplaceAll(locale, "-", "_")), "_")
	first := -1
	switch {
	case language == "ja":
		first = 2
	case language == "ko":
		first = 3
	case language == "zh" && (strings.Contains(region, "tw") || strings.Contains(region, "hk") || strings.Contains(region, "hant")):
		first = 1
	}
	var out []string
	if first >= 0 {
		out = append(out, order[first]...)
	}
	for i, list := range order {
		if i != first {
			out = append(out, list...)
		}
	}
	return append(out, "sans-serif")
}

// locale returns the language of the user, if the environment says it.
func locale(env func(string) string) string {
	for _, name := range []string{"LC_ALL", "LC_CTYPE", "LANG"} {
		if v := env(name); v != "" {
			v, _, _ = strings.Cut(v, ".")
			return v
		}
	}
	return ""
}
