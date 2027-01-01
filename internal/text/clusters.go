package text

import (
	"unicode"

	"github.com/go-text/typesetting/font"
	"github.com/go-text/typesetting/segmenter"
)

// What people see as one character can be several in Unicode: a letter with an accent, a flag, a family. The caret does not go
// inside of them.

// Next returns the end of the visible character that begins at i.
func Next(s []rune, i int) int {
	if i >= len(s) {
		return len(s)
	}
	if i+1 >= len(s) || simple(s[i+1]) && simple(s[i]) {
		return i + 1
	}
	_, to := cluster(s, i)
	return to
}

// Previous returns the beginning of the visible character that ends at i.
func Previous(s []rune, i int) int {
	if i <= 1 || i > len(s) {
		return max(0, min(i, len(s))-1)
	}
	if simple(s[i-1]) && simple(s[i-2]) {
		return i - 1
	}
	from, _ := cluster(s, i-1)
	return from
}

// Snap returns i, or the beginning of the visible character around it.
func Snap(s []rune, i int) int {
	if i <= 0 || i >= len(s) || simple(s[i]) {
		return i
	}
	from, _ := cluster(s, i)
	return from
}

// simple characters never belong to one before or after them.
func simple(r rune) bool { return r < 0x300 }

// cluster returns the visible character that contains position i.
func cluster(s []rune, i int) (from, to int) {
	// Only a part is looked at, since texts can be long. It begins after something simple.
	const most = 200
	first, last := i, i+1
	for first > 0 && i-first < most && !simple(s[first]) {
		first--
	}
	for last < len(s) && last-i < most && !simple(s[last]) {
		last++
	}
	var seg segmenter.Segmenter
	seg.Init(s[first:last])
	for it := seg.GraphemeIterator(); it.Next(); {
		g := it.Grapheme()
		if from, to = first+g.Offset, first+g.Offset+len(g.Text); i < to {
			return from, to
		}
	}
	return i, i + 1
}

// pictures reports whether a font has emoji with colors. Others can have bitmaps, too: black ones for old screens.
func pictures(f *font.Face) bool {
	return (f.COLR != nil || len(f.BitmapSizes()) > 0) && colored(f, '😀')
}

// emojiFont reports whether a font has emoji with colors and contains a character. That alone does not mean that the character has a
// picture: a digit has one only together with what follows.
func emojiFont(f *font.Face, r rune) bool {
	_, ok := f.NominalGlyph(r)
	return ok && pictures(f)
}

// colored reports whether a font has a colored picture of a character.
func colored(f *font.Face, r rune) bool {
	g, ok := f.NominalGlyph(r)
	if !ok {
		return false
	}
	if layered(f, g) {
		return true
	}
	b, ok := f.GlyphDataBitmap(g)
	return ok && (b.Format == font.PNG || b.Format == font.JPG)
}

// asPicture is a selector that asks for the colored picture of the character before it.
const asPicture = '\ufe0f'

// part is a section of a text. emoji ones have to be shown as colored pictures.
type part struct {
	from, to int
	emoji    bool
}

// parts separates characters that are followed by asPicture from the rest.
func parts(s []rune) (out []part) {
	at := 0
	for i := 1; i < len(s); i++ {
		if s[i] != asPicture {
			continue
		}
		from, to := cluster(s, i)
		if from >= i || from < at || unicode.IsSpace(s[from]) {
			continue
		}
		if from > at {
			out = append(out, part{at, from, false})
		}
		out = append(out, part{from, to, true})
		at, i = to, to-1
	}
	if at < len(s) {
		out = append(out, part{at, len(s), false})
	}
	return out
}

// emojimap prefers fonts with colored pictures. It implements shaping.Fontmap.
type emojimap struct{ *fontmap }

func (m emojimap) ResolveFace(r rune) *font.Face {
	for _, f := range m.faces {
		if emojiFont(f, r) {
			return f
		}
	}
	m.fonts.miss(wanted{r, m.bold, true})
	return m.fontmap.ResolveFace(r)
}
