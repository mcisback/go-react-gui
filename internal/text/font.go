package text

import (
	"bytes"
	"errors"
	"fmt"
	"slices"

	"github.com/go-text/typesetting/font"
	"github.com/go-text/typesetting/font/opentype"
)

// Font selects a face and size. The zero Family is the built-in sans-serif font.
type Font struct {
	Family string
	Size   float64 // logical units
	Weight int16   // 100 to 900; 0 means 400
	Italic bool
}

// FontFile is a TrueType or OpenType font.
type FontFile struct {
	Family string
	Weight int // 0 means 400
	Italic bool
	Data   []byte
	// Axes sets the axes of a variable font by their names, such as "wght" for the weight. Several
	// FontFiles with the same Data and other Axes give a family all its weights.
	Axes map[string]float64
}

// Fonts is a set of loaded fonts. A face is identified by its index.
type Fonts struct {
	files []FontFile
	Faces []*font.Face
	// matches caches the faces to search for a font, by everything but size.
	matches map[Font]*fontmap

	fallback fallback
}

// LoadFonts parses font files. Earlier files take precedence over later ones.
func LoadFonts(files []FontFile) (*Fonts, error) {
	if len(files) == 0 {
		return nil, errors.New("no fonts")
	}
	f := &Fonts{files: files, matches: map[Font]*fontmap{}}
	parsed := map[*byte]*font.Font{} // the weights of a variable font share their data
	for _, file := range files {
		if len(file.Data) == 0 {
			return nil, fmt.Errorf("font %q: it is empty", file.Family)
		}
		known := parsed[&file.Data[0]]
		if known == nil {
			face, err := font.ParseTTF(bytes.NewReader(file.Data))
			if err != nil {
				return nil, fmt.Errorf("font %q: %w", file.Family, err)
			}
			known = face.Font
			parsed[&file.Data[0]] = known
		}
		own := *known // text is measured per font.Font, and each weight has widths of its own
		face := font.NewFace(&own)
		var axes []font.Variation
		for name, v := range file.Axes {
			if len(name) != 4 {
				return nil, fmt.Errorf("font %q: the axis %q does not have four letters", file.Family, name)
			}
			axes = append(axes, font.Variation{Tag: opentype.MustNewTag(name), Value: float32(v)})
		}
		face.SetVariations(axes)
		f.Faces = append(f.Faces, face)
	}
	return f, nil
}

// fontmap finds a face for each character. It implements shaping.Fontmap.
type fontmap struct {
	faces []*font.Face // in order of preference
	index []uint16     // of these faces in Fonts.Faces
	fonts *Fonts
	bold  bool
}

func (m *fontmap) ResolveFace(r rune) *font.Face {
	for _, f := range m.faces {
		if _, ok := f.NominalGlyph(r); ok {
			return f
		}
	}
	m.fonts.miss(wanted{r, m.bold, false})
	return m.faces[0]
}

func (m *fontmap) indexOf(f *font.Face) uint16 { return m.index[slices.Index(m.faces, f)] }

func (f *Fonts) match(font Font) *fontmap {
	font.Size = 0
	if m := f.matches[font]; m != nil {
		return m
	}
	m := &fontmap{fonts: f, bold: normalWeight(int(font.Weight)) >= 600}
	for _, i := range matchFiles(f.files, font) {
		m.faces = append(m.faces, f.Faces[i])
		m.index = append(m.index, uint16(i))
	}
	i := 0
	if m.bold {
		i = 1
	}
	for _, at := range f.fallback.faces[i] {
		m.faces = append(m.faces, f.Faces[at])
		m.index = append(m.index, at)
	}
	f.matches[font] = m
	return m
}

// matchFiles returns the files to use for a font, at most one per family: the
// requested family first, then all others as listed. Within a family the slant
// matters more than the weight.
func matchFiles(files []FontFile, f Font) []int {
	score := func(i int) int {
		d := normalWeight(files[i].Weight) - normalWeight(int(f.Weight))
		d = max(d, -d)
		if files[i].Italic != f.Italic {
			d += 10000
		}
		return d
	}
	var out []int
	for i := range files {
		at := slices.IndexFunc(out, func(j int) bool { return files[j].Family == files[i].Family })
		if at < 0 {
			out = append(out, i)
		} else if score(i) < score(out[at]) {
			out[at] = i
		}
	}
	if at := slices.IndexFunc(out, func(j int) bool { return files[j].Family == f.Family }); at > 0 {
		wanted := out[at]
		copy(out[1:], out[:at])
		out[0] = wanted
	}
	return out
}

func normalWeight(w int) int {
	if w == 0 {
		return 400
	}
	return w
}
