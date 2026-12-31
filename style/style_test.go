package style_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/mcisback/go-react-gui/internal/stylecompiler"
	"github.com/mcisback/go-react-gui/style"
)

func sheet(t testing.TB, src string) *style.Sheet {
	t.Helper()
	s, err := stylecompiler.Compile("test.scss", []byte(src), stylecompiler.Options{})
	if err != nil {
		t.Fatal(err)
	}
	return s
}

// tree builds elements from a path such as "window .sidebar#main button.primary:hover".
func tree(path string) *style.Element {
	var e *style.Element
	for part := range strings.FieldsSeq(path) {
		n := &style.Element{Parent: e}
		part, states, _ := strings.Cut(part, ":")
		for s := range strings.SplitSeq(states, ":") {
			n.State |= map[string]style.State{"hover": style.Hover, "active": style.Active, "disabled": style.Disabled, "checked": style.Checked}[s]
		}
		if i := strings.IndexAny(part, ".#"); i >= 0 {
			for rest := part[i:]; rest != ""; {
				kind := rest[0]
				rest = rest[1:]
				j := strings.IndexAny(rest, ".#")
				if j < 0 {
					j = len(rest)
				}
				if kind == '#' {
					n.ID = rest[:j]
				} else {
					n.Classes = append(n.Classes, rest[:j])
				}
				rest = rest[j:]
			}
			part = part[:i]
		}
		n.Name = part
		e = n
	}
	return e
}

func compute(t *style.Theme, e *style.Element, w style.Window) *style.Computed {
	parent := t.Root(w)
	if e.Parent != nil {
		parent = compute(t, e.Parent, w)
	}
	c, _, _ := t.Compute(e, w, parent)
	return c
}

func hex(c style.Color) string { return fmt.Sprintf("%02x%02x%02x%02x", c.R, c.G, c.B, c.A) }

func TestSelectors(t *testing.T) {
	for _, c := range []struct {
		selector, path string
		want           bool
	}{
		{"button", "window button", true},
		{"button", "window box", false},
		{"*", "window box", true},
		{".a", "box.a.b", true},
		{".a.b", "box.a", false},
		{"#x", "box#x", true},
		{"button.a#x", "button.a#x", true},
		{".side button", "box.side row button", true},
		{".side button", "box row button", false},
		{".side > button", "box.side button", true},
		{".side > button", "box.side row button", false},
		{".a .b .c", "box.a box.b box.b box.c", true},
		{".a > .b .c", "box.a box.x box.b box.c", false},
		{".a > .b .c", "box.a box.b box.x box.c", true},
		{"button:hover", "button:hover", true},
		{"button:hover", "button", false},
		{"button:hover:active", "button:hover", false},
		{"button:not(:disabled)", "button", true},
		{"button:not(:disabled)", "button:disabled", false},
		{"button:not(.a)", "button.a", false},
		{"button:enabled", "button:disabled", false},
		{"row:hover text", "row:hover text", true},
		{"row:hover text", "row text", false},
		{"a, button, b", "button", true},
	} {
		theme := style.NewTheme("t", sheet(t, c.selector+" { opacity: 0.5 }"))
		if got := compute(theme, tree(c.path), style.Window{}).Opacity == 0.5; got != c.want {
			t.Errorf("%q matches %q: %v", c.selector, c.path, got)
		}
	}
}

func TestSpecificityAndOrder(t *testing.T) {
	theme := style.NewTheme("t", sheet(t, `
		#x { color: #000001 }
		.a.b { color: #000002; background-color: #000002 }
		.a { color: #000003; background-color: #000003; border-color: #000003 }
		button { border-color: #000004; outline-color: #000004 }
		button { outline-color: #000005 }
	`))
	c := compute(theme, tree("button.a.b#x"), style.Window{})
	if got := hex(c.Text.Color) + hex(c.Background) + hex(c.BorderColor) + hex(c.OutlineColor); got != "000001ff000002ff000003ff000005ff" {
		t.Error(got)
	}
}

// The example of the specification: layers win over specificity, and only for the
// properties that are set.
func TestLayers(t *testing.T) {
	component := sheet(t, `:host { background-color: green } text { opacity: 0.5 }`)
	theme := style.NewTheme("t",
		sheet(t, `button#id.a.b:hover { background-color: blue; color: white; border-radius: 8px }`),
		sheet(t, `text { opacity: 0.75 }`))
	def := &style.ScopeDef{Name: "LoginButton", Sheet: component}
	window := &style.Element{Name: "window"}
	button := &style.Element{Name: "button", ID: "id", Classes: []string{"a", "b"}, State: style.Hover, Parent: window, Scope: &style.Scope{Def: def}}
	label := &style.Element{Name: "text", Parent: button, Scope: button.Scope}
	other := &style.Element{Name: "text", Parent: window}

	c := compute(theme, button, style.Window{})
	if hex(c.Background) != "008000ff" || hex(c.Text.Color) != "ffffffff" || c.Radius != 8 {
		t.Errorf("background %s, color %s, radius %v", hex(c.Background), hex(c.Text.Color), c.Radius)
	}
	if o := compute(theme, label, style.Window{}).Opacity; o != 0.5 {
		t.Errorf("inside: %v", o)
	}
	if o := compute(theme, other, style.Window{}).Opacity; o != 0.75 {
		t.Errorf("the stylesheet of the component has an effect outside: %v", o)
	}

	theme.OverrideComponent("LoginButton", sheet(t, `:host(:hover) { border-radius: 24px }`))
	c = compute(theme, button, style.Window{})
	if hex(c.Background) != "008000ff" || c.Radius != 24 {
		t.Errorf("after the override: background %s, radius %v", hex(c.Background), c.Radius)
	}
	theme.ReplaceComponent("LoginButton", sheet(t, `:host { opacity: 0 }`))
	c = compute(theme, button, style.Window{})
	if hex(c.Background) != "0000ffff" || c.Opacity != 0 {
		t.Errorf("after replacing: background %s, opacity %v", hex(c.Background), c.Opacity)
	}
}

func TestNestedComponents(t *testing.T) {
	outer := &style.Scope{Def: &style.ScopeDef{Name: "Outer", Sheet: sheet(t, `
		button { gap: 1px }
		.x { gap: 2px }
		Inner { border-radius: 3px; background-color: red }
		Inner::part(icon) { gap: 4px }
		Inner text { gap: 5px }
	`)}}
	inner := &style.Scope{Def: &style.ScopeDef{Name: "Inner", Sheet: sheet(t, `:host { background-color: green; opacity: 0.5 } .x { gap: 9px }`)}, Parent: outer}
	theme := style.NewTheme("t")
	root := &style.Element{Name: "box", Parent: &style.Element{Name: "window"}, Scope: outer}
	host := &style.Element{Name: "button", Parent: root, Scope: inner}
	inside := &style.Element{Name: "button", Parent: host, Scope: inner}
	icon := &style.Element{Name: "box", Part: "icon", Parent: host, Scope: inner}
	class := &style.Element{Name: "box", Classes: []string{"x"}, Parent: host, Scope: inner}
	own := &style.Element{Name: "button", Parent: root, Scope: outer}

	c := compute(theme, host, style.Window{})
	if c.Layout.Gap != 0 || c.Radius != 3 || c.Opacity != 0.5 || hex(c.Background) != "ff0000ff" {
		t.Errorf("host of the inner component: gap %v, radius %v, background %s", c.Layout.Gap, c.Radius, hex(c.Background))
	}
	for name, want := range map[*style.Element]float64{inside: 0, icon: 4, class: 9, own: 1} {
		if got := compute(theme, name, style.Window{}).Layout.Gap; got != want {
			t.Errorf("%s %s%v: gap %v, want %v", name.Name, name.Part, name.Classes, got, want)
		}
	}
}

func TestInheritanceAndZeroValues(t *testing.T) {
	theme := style.NewTheme("t", sheet(t, `
		window { color: #112233; font-size: 20px; padding: 5px; line-height: 2 }
		row { font-size: 0.5em; padding: 1em; border: 2px solid currentColor }
		.zero { padding: 0; opacity: 0; border-width: 0 }
		.none { color: inherit }
	`))
	c := compute(theme, tree("window row box"), style.Window{})
	if hex(c.Text.Color) != "112233ff" || c.Text.Size != 10 || c.Text.LineHeight != 2 || c.Layout.Padding.Top != 0 {
		t.Errorf("%+v", c.Text)
	}
	c = compute(theme, tree("window row"), style.Window{})
	if c.Layout.Padding.Top != 10 || hex(c.BorderColor) != "112233ff" {
		t.Errorf("em: %v, currentColor: %s", c.Layout.Padding.Top, hex(c.BorderColor))
	}
	c = compute(theme, tree("window row.zero"), style.Window{})
	if c.Layout.Padding.Top != 0 || c.Opacity != 0 || c.Layout.Border != 0 {
		t.Errorf("explicit zeros are ignored: %+v", c.Layout)
	}
}

func TestTokens(t *testing.T) {
	theme := style.NewTheme("t", sheet(t, `
		:root { --a: #ff0000; --b: var(--a); --r: 4px; --shadow: 0 2px 4px var(--a) }
		:root.compact { --r: 2px }
		@media (prefers-color-scheme: dark) { :root { --a: #00ff00 } }
		button { background-color: var(--b); border-radius: var(--r); box-shadow: var(--shadow); color: var(--no, #123456); opacity: var(--missing) }
		.scoped { --a: #0000ff; --b: var(--a) }
	`))
	var warnings []string
	theme.Warn = func(s string) { warnings = append(warnings, s) }
	check := func(path, want string, radius float64) {
		t.Helper()
		c := compute(theme, tree(path), style.Window{})
		if hex(c.Background) != want || c.Radius != radius || hex(c.Text.Color) != "123456ff" || c.Opacity != 1 {
			t.Errorf("%s: %s, %v, %s", path, hex(c.Background), c.Radius, hex(c.Text.Color))
		}
	}
	check("window button", "ff0000ff", 4)
	check("box.scoped button", "0000ffff", 4)
	theme.SetMode(style.Dark)
	check("window button", "00ff00ff", 4)
	theme.SetDensity("compact")
	check("window button", "00ff00ff", 2)
	theme.SetColor("a", style.Color{R: 1, A: 255}).SetLength("--r", 7)
	check("window button", "010000ff", 7)
	theme.ResetToken("a").SetMode(style.System)
	check("window button", "ff0000ff", 7)
	theme.SetSystemMode(style.Dark)
	check("window button", "00ff00ff", 7)
	if c, _, ok := theme.Token("b"); !ok || hex(c) != "00ff00ff" {
		t.Errorf("Token: %s, %v", hex(c), ok)
	}
	if len(warnings) == 0 || !strings.Contains(warnings[0], "--missing") {
		t.Errorf("warnings: %q", warnings)
	}
}

// A color that is changed while the application runs brings its shades along.
func TestShadesFollowTheirColor(t *testing.T) {
	theme := style.NewTheme("t", sheet(t, `:root {
		--foreground: #000000;
		--primary: #0000ff; --primary-hover: #0000cc; --primary-active: #0000aa; --primary-foreground: #ffffff;
		--surface: #eeeeee; --surface-hover: #dddddd;
	}`))
	check := func(token, want string) {
		t.Helper()
		c, _, ok := theme.Token(token)
		if got := hex(c); !ok && want != "" || ok && got != want {
			t.Errorf("--%s is %s, want %s", token, got, want)
		}
	}
	theme.SetColor("primary", style.Color{R: 200, A: 255}).SetColor("surface", style.Color{G: 100, A: 255})
	// White text needs darker shades, black text lighter ones.
	check("primary-hover", "b00000ff")
	check("primary-active", "9c0000ff")
	check("surface-hover", "1f771fff")
	check("surface-active", "") // the theme does not have it
	theme.SetColor("primary-hover", style.Color{B: 9, A: 255})
	check("primary-hover", "000009ff")
	theme.ResetToken("primary-hover").ResetToken("primary")
	check("primary-hover", "0000ccff")
}

func TestMedia(t *testing.T) {
	theme := style.NewTheme("t", sheet(t, `
		box { gap: 1px }
		@media (max-width: 900px) { box { gap: 2px } }
		@media (min-width: 400px) and (max-height: 300px), (min-width: 2000px) { box { gap: 3px } }
		@media (orientation: portrait) { box { opacity: 0.5 } }
		@media print { box { gap: 9px } }
		@media (prefers-reduced-motion: reduce) { box { border-radius: 1px } }
	`))
	for _, c := range []struct{ w, h, gap, opacity float64 }{
		{1000, 800, 1, 1}, {900, 800, 2, 1}, {500, 300, 3, 1}, {300, 300, 2, 0.5}, {2500, 800, 3, 1},
	} {
		s := compute(theme, tree("box"), style.Window{Width: c.w, Height: c.h})
		if s.Layout.Gap != c.gap || s.Opacity != c.opacity {
			t.Errorf("%v by %v: gap %v, opacity %v", c.w, c.h, s.Layout.Gap, s.Opacity)
		}
	}
	if !theme.SameMedia(style.Window{Width: 1000, Height: 800}, style.Window{Width: 1100, Height: 700}) ||
		theme.SameMedia(style.Window{Width: 1000, Height: 800}, style.Window{Width: 890, Height: 800}) {
		t.Error("SameMedia is wrong")
	}
	theme.SetReducedMotion(true)
	if compute(theme, tree("box"), style.Window{}).Radius != 1 {
		t.Error("reduced motion has no effect")
	}
}

func TestStylesAreShared(t *testing.T) {
	theme := style.NewTheme("t", sheet(t, `button { gap: 1px } button:hover { gap: 2px } .unused { gap: 3px }`))
	a, b := compute(theme, tree("window button"), style.Window{}), compute(theme, tree("window button"), style.Window{})
	if a != b {
		t.Error("equal elements have different style objects")
	}
	if a == compute(theme, tree("window button:hover"), style.Window{}) {
		t.Error("different states share a style")
	}
}

func TestDependencies(t *testing.T) {
	theme := style.NewTheme("t", sheet(t, `button:hover { gap: 1px } row:active text { gap: 1px } checkbox:checked::part(x) { gap: 1px }`))
	for _, c := range []struct {
		path       string
		own, inner style.State
	}{
		{"button", style.Hover, 0}, {"row", 0, style.Active}, {"checkbox", 0, style.Checked}, {"text", 0, 0},
	} {
		_, own, inner := theme.Compute(tree(c.path), style.Window{}, theme.Root(style.Window{}))
		if own != c.own || inner != c.inner {
			t.Errorf("%s: own %b, inner %b", c.path, own, inner)
		}
	}
}

func TestMix(t *testing.T) {
	theme := style.NewTheme("t", sheet(t, `
		.a { opacity: 0; background-color: rgba(255, 0, 0, 0); transform: translateX(10px) rotate(90deg); box-shadow: 0 0 10px red; width: 100px }
		.b { opacity: 1; background-color: rgba(0, 0, 255, 1); transform: scale(3); width: 200px }
	`))
	a, b := compute(theme, tree("box.a"), style.Window{}), compute(theme, tree("box.b"), style.Window{})
	c := *a
	for _, p := range style.Animatable {
		style.Mix(&c, a, b, p, 0.5)
	}
	if c.Opacity != 0.5 || hex(c.Background) != "0000ff80" {
		t.Errorf("opacity %v, background %s", c.Opacity, hex(c.Background))
	}
	if c.Transform != (style.Transform{X: 5, ScaleX: 1, ScaleY: 1, Rotate: 45}) {
		t.Errorf("transform %+v", c.Transform)
	}
	if len(c.Shadows) != 1 || c.Shadows[0].Blur != 5 || c.Shadows[0].Color.A != 128 {
		t.Errorf("shadows %+v", c.Shadows)
	}
	if fmt.Sprint(c.Layout.Width) != "{150 1}" {
		t.Errorf("width %v", c.Layout.Width)
	}
}

func TestEasing(t *testing.T) {
	ease := style.Easing{X1: .25, Y1: .1, X2: .25, Y2: 1}
	for x, want := range map[float64]float64{0: 0, 0.25: 0.4085, 0.5: 0.8024, 1: 1, -1: 0, 2: 1} {
		if got := ease.At(x); got < want-0.001 || got > want+0.001 {
			t.Errorf("ease(%v) = %v, want %v", x, got, want)
		}
	}
	if (style.Easing{}).At(0.3) != 0.3 {
		t.Error("linear is not linear")
	}
}

func benchTheme(b *testing.B) *style.Theme {
	var src strings.Builder
	for i := range 300 { // rules that do not apply
		fmt.Fprintf(&src, ".unused-%d button.x:hover { gap: 1px }\n", i)
	}
	src.WriteString("button { padding: 4px 8px; background-color: #123 } button:hover { background-color: #234 } .side button { gap: 1px }")
	return style.NewTheme("bench", sheet(b, src.String()))
}

func BenchmarkComputeCached(b *testing.B) {
	theme := benchTheme(b)
	e := tree("window box.side button.primary")
	w := style.Window{Width: 800, Height: 600}
	root := theme.Root(w)
	b.ReportAllocs()
	for b.Loop() {
		theme.Compute(e, w, root)
	}
}

func BenchmarkComputeAfterThemeChange(b *testing.B) {
	theme := benchTheme(b)
	e := tree("window box.side button.primary")
	w := style.Window{Width: 800, Height: 600}
	b.ReportAllocs()
	for b.Loop() {
		theme.SetLength("x", 1)
		theme.Compute(e, w, theme.Root(w))
	}
}
