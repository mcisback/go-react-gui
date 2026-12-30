// Package fonts embeds the built-in fonts, so that all backends show the same
// text in the same way.
package fonts

import (
	"golang.org/x/image/font/gofont/gobold"
	"golang.org/x/image/font/gofont/gobolditalic"
	"golang.org/x/image/font/gofont/goitalic"
	"golang.org/x/image/font/gofont/gomedium"
	"golang.org/x/image/font/gofont/gomediumitalic"
	"golang.org/x/image/font/gofont/gomono"
	"golang.org/x/image/font/gofont/gomonobold"
	"golang.org/x/image/font/gofont/gomonobolditalic"
	"golang.org/x/image/font/gofont/gomonoitalic"
	"golang.org/x/image/font/gofont/goregular"

	"github.com/mcisback/go-react-gui/internal/text"
)

// Monospace is the name of the built-in fixed-width family. The built-in
// sans-serif family has the empty name.
const Monospace = "monospace"

// Builtin returns the built-in fonts.
func Builtin() []text.FontFile {
	return []text.FontFile{
		{Weight: 400, Data: goregular.TTF},
		{Weight: 400, Italic: true, Data: goitalic.TTF},
		{Weight: 500, Data: gomedium.TTF},
		{Weight: 500, Italic: true, Data: gomediumitalic.TTF},
		{Weight: 700, Data: gobold.TTF},
		{Weight: 700, Italic: true, Data: gobolditalic.TTF},
		{Family: Monospace, Weight: 400, Data: gomono.TTF},
		{Family: Monospace, Weight: 400, Italic: true, Data: gomonoitalic.TTF},
		{Family: Monospace, Weight: 700, Data: gomonobold.TTF},
		{Family: Monospace, Weight: 700, Italic: true, Data: gomonobolditalic.TTF},
	}
}
