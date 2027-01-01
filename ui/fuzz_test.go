package ui

import (
	"math"
	"strings"
	"testing"
	"time"
	"unicode/utf8"

	"github.com/mcisback/go-react-gui/backend"
	"github.com/mcisback/go-react-gui/backend/headless"
	"github.com/mcisback/go-react-gui/icons"
	"github.com/mcisback/go-react-gui/internal/stylecompiler"
)

// FuzzTextField types, selects, deletes, pastes and undoes in any order.
func FuzzTextField(f *testing.F) {
	f.Add("hello", false, []byte("typing and deleting"))
	f.Add("one\ntwo\n\nthree", true, []byte{0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25})
	f.Add("שלום e\u0301 👩‍👩‍👧", true, []byte{200, 7, 90, 3, 41, 5, 66, 77, 12, 13, 14})
	texts := []string{"a", " ", "word ", "\n", "é", "e\u0301", "👩‍👩‍👧", "שלום", "\t", "日本", "\r\n", "\x00", "\xff"}
	keys := []Key{KeyArrowLeft, KeyArrowRight, KeyArrowUp, KeyArrowDown, KeyHome, KeyEnd, KeyBackspace, KeyDelete, KeyEnter, KeyPageUp, KeyPageDown}
	letters := []Key{KeyA, KeyC, KeyX, KeyV, KeyZ}
	primary := ModControl
	if !primary.Primary() {
		primary = ModMeta
	}
	f.Fuzz(func(t *testing.T, value string, area bool, actions []byte) {
		if len(value) > 200 || len(actions) > 100 || !utf8.ValidString(value) {
			t.Skip()
		}
		const limit = 300
		var got string
		app := field(TextFieldProps{Value: value, AutoFocus: true, MaxLength: limit}, &got)
		if area {
			app = func(ctx Context) Node {
				s := UseState(ctx, "text", value)
				got = s.Get()
				return TextArea(TextAreaProps{TextFieldProps: TextFieldProps{Value: s.Get(), OnChange: s.Set, AutoFocus: true, MaxLength: limit}, Rows: 3})
			}
		}
		w := open(t, app)
		for _, a := range actions {
			n := int(a) / 5
			switch a % 5 {
			case 0:
				w.Type(texts[n%len(texts)])
			case 1:
				w.Press(keys[n%len(keys)], []Modifiers{0, ModShift, ModControl, ModAlt, primary | ModShift}[n/len(keys)%5])
			case 2:
				w.Press(letters[n%len(letters)], primary|Modifiers(n/len(letters)%2)*ModShift)
			case 3:
				w.ClickAt(float64(n*5), float64(n%8*12))
			case 4:
				w.Compose([]string{"か", "かん", "", "e\u0301", "two words"}[n%5])
			}
			w.Frame()
			if !utf8.ValidString(got) {
				t.Fatalf("broken characters: %q", got)
			}
			if c := utf8.RuneCountInString(got); c > limit && c > utf8.RuneCountInString(value) {
				t.Fatalf("%d characters of at most %d", c, limit)
			}
		}
	})
}

// FuzzStyles shows boxes with arbitrary declarations. What the compiler accepts must not end the application, use up the
// memory, or send something to the backend that is not a number.
func FuzzStyles(f *testing.F) {
	for _, s := range []string{
		"padding: 4px 8px; color: red", "transform: scale(1e30) rotate(1e30deg)", "font-size: 1e30px", "filter: blur(1e9px)", "backdrop-filter: blur(9px) refract(1e30px)", "width: 50%; aspect-ratio: 0", "animation: m 0s infinite",
		"transition: all 1e30s", "box-shadow: inset 0 0 99999px red", "background: linear-gradient(1e30deg, red, blue 1e30%)", "border: 1e9px solid red; border-radius: 1e38px", "line-height: 1e38", "flex-grow: 1e38; flex-basis: 50%",
		"position: absolute; left: 1e38px; top: -5%", "opacity: -1", "display: none", "gap: -1e38px", "letter-spacing: 3px", "overflow: auto; max-height: 20px", "font-weight: 99999", "border-image: linear-gradient(red, blue)", "isolation: isolate; opacity: .5",
	} {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, css string) {
		if len(css) > 300 || strings.ContainsAny(css, "{}@$#\\") {
			t.Skip()
		}
		sheet, err := stylecompiler.Compile("fuzz.scss", []byte(".a { "+css+" }\n@keyframes m { to { opacity: 0 } }"), stylecompiler.Options{})
		if err != nil {
			t.Skip()
		}
		on := false
		w := openThemed(t, headless.New(nil).Capabilities(), NewTheme("fuzz", sheet), func(ctx Context) Node {
			s := UseState(ctx, "on", true)
			on = s.Get()
			var classes []string
			if on {
				classes = []string{"a"}
			}
			return ColumnWithProps(StackProps{CSSClasses: classes},
				ButtonWithProps(ButtonProps{Text: "Change", CSSClasses: classes, OnClick: func() { s.Set(!on) }}),
				RowWithProps(StackProps{CSSClasses: classes}, TextWithProps(TextProps{CSSClasses: classes}, "Some text"), Icon(IconProps{Icon: icons.Check, Size: 16, CSSClasses: classes})))
		})
		for range 3 {
			w.Advance(70 * time.Millisecond)
			points := 0
			for _, c := range w.Output.Commands {
				for _, v := range []float64{c.Rect.X, c.Rect.Y, c.Rect.W, c.Rect.H, c.Radius, c.Width} {
					if math.IsNaN(v) {
						t.Fatalf("not a number: %+v", c)
					}
				}
				if c.Mesh != nil {
					points += len(c.Mesh.Vertices)
				}
			}
			if points > 200_000 {
				t.Fatalf("%d points", points)
			}
			w.Press(backend.KeyTab, 0)
			w.Press(backend.KeySpace, 0)
			w.Move(20, 20)
		}
	})
}
