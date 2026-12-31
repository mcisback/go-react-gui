package stylecompiler

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/mcisback/go-react-gui/geom"
	"github.com/mcisback/go-react-gui/style"
	"github.com/mcisback/go-react-gui/themes"
)

func TestDiagnostics(t *testing.T) {
	for _, c := range []struct{ src, want string }{
		{"a {\n  display: grid;\n}", "x.scss:2:3\n\nerror: Unsupported property \"display:grid\"\nThe current layout engine does not support CSS grid layout."},
		{"$c: red;\na {\n  .b { colr: $c; }\n}", "x.scss:3:8\n\nerror: Unsupported property \"colr\""},
		{"a { width: 10vw }", "unsupported unit \"vw\""},
		{"a { color: 5px }", "invalid value \"5px\" for color, which needs a color"},
		{"a { color: red !important }", "!important is not supported"},
		{"a::before { color: red }", "unsupported pseudo-element"},
		{"a:nth-child(2) { color: red }", "unsupported pseudo-class"},
		{"a + b { color: red }", "unsupported combinator"},
		{"a[href] { color: red }", "unsupported attribute selector"},
		{"@media (min-resolution: 2dppx) { a { color: red } }", "unsupported media feature"},
		{"@font-face { font-family: x }", "unsupported rule \"@font-face\""},
		{"a { transform: skewX(3deg) }", "unsupported transformation"},
		{"a { filter: grayscale(1) }", "Only blur() is supported"},
		{"a { box-shadow: inset 0 0 1px red }", "inset shadows"},
		{"a { transition: display 1s }", "cannot be animated"},
		{"a { width: calc(100% - 3px) }", "unsupported function calc()"},
		{"@keyframes x { from { display: none } }", "cannot be animated"},
		{"a { background-image: url(x.png) }", "unsupported background image"},
		{"a { color: $missing }", "ndefined variable"}, // from Sass itself
	} {
		_, err := Compile("x.scss", []byte(c.src), Options{})
		if err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s\n got %v\nwant %s", c.src, err, c.want)
		}
	}
}

func TestErrorsInImportedFiles(t *testing.T) {
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "_part.scss"), []byte("\n\nb { colour: red }"), 0o644)
	main := filepath.Join(dir, "main.scss")
	os.WriteFile(main, []byte("@use \"part\";\na { heigth: 1px }"), 0o644)
	_, err := CompileFile(main, Options{})
	if err == nil || !strings.Contains(err.Error(), "_part.scss:3:5") || !strings.Contains(err.Error(), "main.scss:2:5") {
		t.Errorf("%v", err)
	}
}

func decl(t *testing.T, value string) string {
	t.Helper()
	s, err := Compile("x.css", []byte("a { "+value+" }"), Options{})
	if err != nil {
		t.Fatalf("%s: %v", value, err)
	}
	code, err := Generate("p", "V", s)
	if err != nil {
		t.Fatal(err)
	}
	var lines []string
	for l := range strings.SplitSeq(string(code), "\n") {
		if strings.Contains(l, "Prop: style.") {
			lines = append(lines, strings.ReplaceAll(strings.TrimSpace(l), "style.", ""))
		}
	}
	return strings.Join(lines, "\n")
}

func TestValues(t *testing.T) {
	for in, want := range map[string]string{
		"color: rgb(255 255 255 / 15%)":              "{Prop: TextColor, Value: Value{Kind: KindColor, RGBA: 0xffffff26}},",
		"color: #ffffff26":                           "{Prop: TextColor, Value: Value{Kind: KindColor, RGBA: 0xffffff26}},",
		"color: hsl(210, 100%, 50%)":                 "{Prop: TextColor, Value: Value{Kind: KindColor, RGBA: 0x0080ffff}},",
		"color: rebeccapurple":                       "",
		"opacity: 0":                                 "{Prop: Opacity, Value: Value{Kind: KindNumber}},",
		"margin: 1px 2px 3px":                        "{Prop: MarginTop, Value: Value{Kind: KindPx, Num: 1}},\n{Prop: MarginRight, Value: Value{Kind: KindPx, Num: 2}},\n{Prop: MarginBottom, Value: Value{Kind: KindPx, Num: 3}},\n{Prop: MarginLeft, Value: Value{Kind: KindPx, Num: 2}},",
		"border: 2px solid red":                      "{Prop: BorderWidth, Value: Value{Kind: KindPx, Num: 2}},\n{Prop: BorderColor, Value: Value{Kind: KindColor, RGBA: 0xff0000ff}},\n{Prop: BorderImage},",
		"border: none":                               "{Prop: BorderWidth, Value: Value{Kind: KindPx}},",
		"flex: 1":                                    "{Prop: FlexGrow, Value: Value{Kind: KindNumber, Num: 1}},\n{Prop: FlexShrink, Value: Value{Kind: KindNumber, Num: 1}},\n{Prop: FlexBasis, Value: Value{Kind: KindPx}},",
		"width: 50%":                                 "{Prop: Width, Value: Value{Kind: KindPercent, Num: 50}},",
		"font-family: Inter, sans-serif":             "{Prop: FontFamily, Value: Value{Kind: KindString, Str: \"Inter\"}},",
		"font-weight: bold":                          "{Prop: FontWeight, Value: Value{Kind: KindNumber, Num: 700}},",
		"backdrop-filter: blur(4px)":                 "{Prop: BackdropFilter, Value: Value{Kind: KindPx, Num: 4}},\n{Prop: BackdropRefraction, Value: Value{Kind: KindPx}},",
		"backdrop-filter: refract(9px) blur(4px)":    "{Prop: BackdropFilter, Value: Value{Kind: KindPx, Num: 4}},\n{Prop: BackdropRefraction, Value: Value{Kind: KindPx, Num: 9}},",
		"backdrop-filter: blur(4px) blur(4px)":       "",
		"backdrop-filter: blur(4px) sepia(1)":        "",
		"filter: refract(4px)":                       "",
		"border-image: url(x.png) 3":                 "",
		"border-image: linear-gradient(red, lime) 1": "{Prop: BorderImage, Value: Value{Kind: KindGradient, More: &More{Gradient: &Gradient{Angle: 180, Stops: []Stop{{Color: Value{Kind: KindColor, RGBA: 0xff0000ff}}, {Color: Value{Kind: KindColor, RGBA: 0x00ff00ff}, At: 1}}}}}},",
		"background-image: linear-gradient(to right, red, lime 25%, blue)": "{Prop: BackgroundImage, Value: Value{Kind: KindGradient, More: &More{Gradient: &Gradient{Angle: 90, Stops: []Stop{{Color: Value{Kind: KindColor, RGBA: 0xff0000ff}}, {Color: Value{Kind: KindColor, RGBA: 0x00ff00ff}, At: 0.25}, {Color: Value{Kind: KindColor, RGBA: 0x0000ffff}, At: 1}}}}}},",
	} {
		if want == "" {
			if _, err := Compile("x.css", []byte("a { "+in+" }"), Options{}); err == nil {
				t.Errorf("%s was accepted", in)
			}
			continue
		}
		if got := decl(t, in); got != want {
			t.Errorf("%s\n got %s\nwant %s", in, got, want)
		}
	}
}

func TestExtendingATheme(t *testing.T) {
	src := `@use "goreactgui/themes/bootstrap4-blue" with ($primary: #7c3aed, $border-radius: 9px);
button { font-weight: 600; }`
	s, err := Compile("theme.scss", []byte(src), Options{})
	if err != nil {
		t.Fatal(err)
	}
	theme := style.NewTheme("mine", s)
	if c, _, _ := theme.Token("primary"); c != (style.Color{R: 0x7c, G: 0x3a, B: 0xed, A: 255}) {
		t.Errorf("primary is %v", c)
	}
	if _, r, _ := theme.Token("radius"); r != 9 {
		t.Errorf("radius is %v", r)
	}
	// The own rule wins over the more specific ones of the theme.
	w := style.Window{}
	button := &style.Element{Name: "button", Classes: []string{"primary"}, Parent: &style.Element{Name: "window"}}
	c, _, _ := theme.Compute(button, w, theme.Root(w))
	if c.Text.Weight != 600 || c.Radius != 9 || c.Background.R != 0x7c {
		t.Errorf("%+v", c)
	}
	layers := map[style.Layer]int{}
	for _, r := range s.Rules {
		layers[r.Layer]++
	}
	if layers[style.LayerApp] != 1 || layers[style.LayerTheme] < 50 {
		t.Errorf("rules per layer: %v", layers)
	}
}

// The generated files of the built-in themes must fit their sources.
func TestGeneratedThemes(t *testing.T) {
	files, err := Find([]string{"../../themes", "../../examples"})
	if err != nil || len(files) < 10 {
		t.Fatalf("%d files, %v", len(files), err)
	}
	for _, f := range files {
		s, err := CompileFile(f, Options{})
		if err != nil {
			t.Error(err)
			continue
		}
		s.Name = filepath.Base(f)
		target := TargetOf(f)
		code, err := Generate(target.Package, target.Variable, s)
		if err != nil {
			t.Error(err)
			continue
		}
		if have, _ := os.ReadFile(target.File); string(have) != string(code) {
			t.Errorf("%s is out of date; run go generate ./...", target.File)
		}
	}
}

// Every theme has to define the tokens that Go code and the other themes rely on.
func TestThemesAreComplete(t *testing.T) {
	for _, x := range themes.All() {
		for _, mode := range []style.Mode{style.Light, style.Dark} {
			theme := x.New().SetMode(mode)
			theme.Warn = func(s string) { t.Error(s) }
			for _, name := range strings.Fields("background foreground surface surface-hover border muted-foreground primary primary-hover primary-active primary-foreground danger danger-foreground radius spacing") {
				if _, _, ok := theme.Token(name); !ok {
					t.Errorf("%s: no token %s", x.Name, name)
				}
			}
			// Text must be readable, by the ratio of the accessibility guidelines.
			w := style.Window{Width: 800, Height: 600}
			background, _, _ := theme.Token("background")
			below := []style.Color{background}
			if c, _, _ := theme.Compute(&style.Element{Name: "window"}, w, theme.Root(w)); c.Gradient != nil {
				for _, s := range c.Gradient.Stops {
					below = append(below, s.Color)
				}
			}
			look := func(e *style.Element) string {
				c, _, _ := theme.Compute(e, w, theme.Root(w))
				s := fmt.Sprint(c.Background, c.Text.Color)
				if c.Gradient != nil {
					s += fmt.Sprint(*c.Gradient)
				}
				return s
			}
			if a, b := look(&style.Element{Name: "window"}), look(&style.Element{Name: "box", Classes: []string{"window-background"}}); a != b {
				t.Errorf("%s, mode %d: a window looks like %s, window-background like %s", x.Name, mode, a, b)
			}
			for _, pair := range [][2]string{{"background", "foreground"}, {"surface", "foreground"}, {"background", "muted-foreground"}} {
				a, _, _ := theme.Token(pair[0])
				b, _, _ := theme.Token(pair[1])
				for _, c := range below {
					if pair[0] != "background" {
						c = over(a, c)
					}
					if r := contrast(c, over(b, c)); r < 4.5 {
						t.Errorf("%s, mode %d: the contrast between %s (%v) and %s is only %.1f", x.Name, mode, pair[0], c, pair[1], r)
					}
				}
			}
			for _, name := range []string{"window", "button", "checkbox", "divider", "popup"} {
				theme.Compute(&style.Element{Name: name, Classes: []string{"primary", "menu"}}, w, theme.Root(w))
			}
		}
	}
}

func TestDartSass(t *testing.T) {
	sass := os.Getenv("GOREACTGUI_SASS")
	if sass == "" {
		if p, err := exec.LookPath("sass"); err == nil {
			sass = p
		} else {
			t.Skip("needs Dart Sass in the path or in GOREACTGUI_SASS")
		}
	}
	files, _ := Find([]string{"../../themes"})
	for _, f := range files {
		a, err := CompileFile(f, Options{})
		if err != nil {
			t.Fatal(err)
		}
		b, err := CompileFile(f, Options{Sass: sass})
		if err != nil {
			t.Fatal(err)
		}
		x, _ := Generate("p", "V", a)
		y, _ := Generate("p", "V", b)
		if string(x) != string(y) {
			t.Errorf("%s: the included compiler and Dart Sass differ", f)
		}
	}
}

// What a theme draws must not depend on whether somebody thought of a combination of states.
func TestStatesInEveryTheme(t *testing.T) {
	w := style.Window{Width: 800, Height: 600}
	card := &style.Element{Name: "column", Classes: []string{"card"}, Parent: &style.Element{Name: "window"}}
	for _, x := range themes.All() {
		if x.Name == "Blank" {
			continue
		}
		for _, mode := range []style.Mode{style.Light, style.Dark} {
			theme := x.New().SetMode(mode)
			compute := func(name string, state style.State, classes ...string) *style.Computed {
				c, _, _ := theme.Compute(&style.Element{Name: name, Classes: classes, State: state, Parent: card}, w, theme.Root(w))
				return c
			}
			danger, _, _ := theme.Token("danger")
			for _, name := range []string{"input", "textarea", "select"} {
				for state, what := range map[style.State]string{0: "", style.Hover: "hovered", style.Focus: "focused", style.Hover | style.Focus: "hovered and focused"} {
					c := compute(name, state|style.Invalid)
					if c.BorderColor != danger && c.SideColors[2] != danger {
						t.Errorf("%s, mode %d: an invalid %s %s has the border %v", x.Name, mode, what, name, c.BorderColor)
					}
				}
			}
			// Plain fields look like text, for example in a TagInput.
			for _, name := range []string{"input", "textarea"} {
				for _, state := range []style.State{0, style.Hover, style.Focus, style.Hover | style.Focus} {
					c := compute(name, state, "plain")
					if c.Background.A != 0 || c.Layout.Border != 0 || c.Layout.Sides != (geom.Edges{}) || c.OutlineWidth != 0 {
						t.Errorf("%s, mode %d, state %d: a plain %s has the background %v, borders of %v and %v, an outline of %v", x.Name, mode, state, name, c.Background, c.Layout.Border, c.Layout.Sides, c.OutlineWidth)
					}
				}
			}
			theme.SetHighContrast(true)
			foreground, _, _ := theme.Token("foreground")
			for _, e := range [][]string{{"input"}, {"textarea"}, {"select"}, {"column", "card"}, {"button", "primary"}, {"button", "secondary"}, {"button", "outline"}, {"button", "danger"}, {"column", "alert"}} {
				if c := compute(e[0], 0, e[1:]...); c.Layout.Border < 2 || c.BorderColor != foreground || c.BorderImage != nil {
					t.Errorf("%s, mode %d: with high contrast, %v has a border of %v in %v", x.Name, mode, e, c.Layout.Border, c.BorderColor)
				}
			}
		}
	}
}

func TestNone(t *testing.T) {
	for _, p := range []string{"box-shadow", "filter", "backdrop-filter", "transform", "transition", "animation", "background-image", "border-image", "background", "border", "outline"} {
		if _, err := Compile("t.scss", []byte("a { "+p+": none }"), Options{}); err != nil {
			t.Errorf("%s: %v", p, err)
		}
	}
}
