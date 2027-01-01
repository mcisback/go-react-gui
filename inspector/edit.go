//go:build goreactgui_inspector

package inspector

import (
	"errors"
	"fmt"
	"math"
	"regexp"
	"slices"
	"sort"
	"strconv"
	"strings"

	"github.com/mcisback/go-react-gui/icons"
	"github.com/mcisback/go-react-gui/internal/runtime"
	"github.com/mcisback/go-react-gui/internal/scene"
	"github.com/mcisback/go-react-gui/internal/stylecompiler"
	"github.com/mcisback/go-react-gui/style"
	"github.com/mcisback/go-react-gui/ui"
	"github.com/mcisback/go-react-gui/widgets"
)

// Everything in this file changes only the running application. No file is written, and the values in the code and in the
// stylesheets stay as they are: changes are a layer above them, which is gone when the application starts again.

func init() {
	ui.ParseColor = func(s string) (ui.Color, error) {
		decls, err := stylecompiler.Declarations("color: " + s)
		if err != nil || decls[0].Value.Kind != style.KindColor {
			return ui.Color{}, errors.New("write a color, such as #7c3aed or red")
		}
		c := decls[0].Value.RGBA
		return ui.Color{R: uint8(c >> 24), G: uint8(c >> 16), B: uint8(c >> 8), A: uint8(c)}, nil
	}
}

// changes knows everything that was changed, to take it back and to copy it.
type changes struct {
	rules  map[*style.Rule]ruleRef
	nodes  map[*scene.Node]string // how the element is called
	tokens map[tokenRef]string    // the value before
	props  map[*runtime.Instance]string
}

type ruleRef struct {
	theme                        *style.Theme
	element                      *style.Element
	selector, sheet, from, media string
}

type tokenRef struct {
	theme *style.Theme
	name  string
}

// editing is the value that the user changes at the moment.
type editing struct {
	key, text, err string
	apply          func(string) error
	undo           func() // back to what was there before
	once           bool   // something new, which is only complained about at the end
	hide           int    // how many declarations were there before, since the new ones are still in the field

	// For suggestions.
	suggest    bool
	property   string // whose value this is, or empty for a whole declaration
	tokens     []style.TokenInfo
	touched    bool   // the user has changed the text
	everything bool   // show all properties, although nothing was typed
	chosen     int    // the suggestion that the user went to, plus 1; 0 means the best one
	origin     string // what was typed before the user went through the suggestions
}

// changed draws both windows again.
func (m *model) changed() {
	m.app.Wake()
	m.draw()
}

func declName(d style.Decl) string {
	if d.Token != "" {
		return d.Token
	}
	return d.Prop.String()
}

// parse reads the value of one property.
func parse(name, text string) (style.Decl, error) {
	decls, err := stylecompiler.Declarations(name + ": " + text)
	if err != nil {
		return style.Decl{}, err
	}
	for _, d := range decls {
		if declName(d) == name {
			return d, nil
		}
	}
	return style.Decl{}, errors.New("this is not a value for " + name)
}

// same reports whether nothing in a list was changed.
func same(list []style.EditedDecl) bool {
	return !slices.ContainsFunc(list, func(d style.EditedDecl) bool { return d.Off || d.Added || d.Before != "" })
}

// put gives a declaration another value and remembers the one from the source.
func put(d *style.EditedDecl, to style.Decl) {
	if d.Before == "" && !d.Added {
		d.Before = d.Text()
	}
	if d.Decl = to; d.Text() == d.Before {
		d.Before = ""
	}
}

// target is a rule or an element whose declarations can be changed.
type target interface {
	key() string
	// list returns the declarations, and store replaces them.
	list() []style.EditedDecl
	store([]style.EditedDecl)
}

type ruleTarget struct {
	m    *model
	rule *style.Rule
	ruleRef
}

func (t ruleTarget) key() string              { return fmt.Sprintf("rule %p", t.rule) }
func (t ruleTarget) list() []style.EditedDecl { return t.theme.RuleDecls(t.rule) }
func (t ruleTarget) store(list []style.EditedDecl) {
	if same(list) {
		delete(t.m.edits.rules, t.rule)
		t.theme.EditRule(t.rule, nil)
	} else {
		t.m.edits.rules[t.rule] = t.ruleRef
		t.theme.EditRule(t.rule, list)
	}
	t.m.changed()
}

// nodeTarget is a single element. Its list contains what the code says as soon as that was changed.
type nodeTarget struct {
	m    *model
	node *scene.Node
	name string
	own  []style.MatchedDecl
}

func (t nodeTarget) key() string { return fmt.Sprintf("node %p", t.node) }
func (t nodeTarget) list() (out []style.EditedDecl) {
	for _, d := range t.own {
		x := d.EditedDecl
		if x.Prop == style.PropNone { // not changed so far
			if p, err := parse(d.Name, d.Value); err == nil {
				x.Decl = p
			}
		}
		out = append(out, x)
	}
	return out
}

func (t nodeTarget) store(list []style.EditedDecl) {
	edits := slices.DeleteFunc(slices.Clone(list), func(d style.EditedDecl) bool { return !d.Off && !d.Added && d.Before == "" })
	if len(edits) == 0 {
		delete(t.m.edits.nodes, t.node)
	} else {
		t.m.edits.nodes[t.node] = t.name
	}
	t.node.Edit(edits)
	t.m.changed()
}

// begin turns a value into a field.
func (m *model) begin(e editing) {
	m.edit = &e
	m.draw()
}

// end closes the field. If the text does not mean anything, the last one that did stays.
func (m *model) end(e *editing) {
	if m.edit != e {
		return // another one is open already
	}
	if e.once && strings.TrimSpace(e.text) != "" {
		if err := e.apply(e.text); err != nil {
			e.undo()
			e.err = err.Error()
			m.draw()
			return
		}
	}
	m.edit = nil
	m.changed()
}

// leave closes the field when the user goes on with something else. What is not complete is dropped.
func (m *model) leave(e *editing) {
	if m.edit != e {
		return
	}
	if e.once {
		if err := e.apply(e.text); err != nil {
			e.undo()
		}
	}
	m.edit = nil
	m.changed()
}

var numberPattern = regexp.MustCompile(`-?\d*\.?\d+`)

// stepped changes the first number of a value.
func stepped(text string, by float64) string {
	at := numberPattern.FindStringIndex(text)
	if at == nil || strings.Contains(text[:at[0]], "#") {
		return text
	}
	v, err := strconv.ParseFloat(text[at[0]:at[1]], 64)
	if err != nil {
		return text
	}
	return text[:at[0]] + strconv.FormatFloat(math.Round((v+by)*1000)/1000, 'f', -1, 64) + text[at[1]:]
}

// value shows a text that becomes a field when it is clicked.
func (m *model) value(shown, text string, e editing) ui.Node {
	if m.edit == nil || m.edit.key != e.key {
		if shown == "" {
			shown = "(empty)"
		}
		return ui.BoxWithProps(ui.BoxProps{CSSClasses: css("value"), OnClick: func(*ui.PointerEvent) {
			e.text = text
			m.begin(e)
		}}, ui.Text(shown))
	}
	return ui.ComponentWithProps(valueField, fieldProps{m, m.edit, m.edit.text})
}

type fieldProps struct {
	*model
	*editing
	current string
}

func valueField(ctx ui.Context, p fieldProps) ui.Node {
	m, e := p.model, p.editing
	typed := e.text
	if e.chosen > 0 {
		typed = e.origin // the list stays the same while the user goes through it
	}
	var c completion
	at := -1
	if e.suggest {
		c = complete(typed, e.property, e.touched, e.everything, e.tokens)
		if at = c.at; e.chosen > 0 {
			at = e.chosen - 1
		}
		if at >= len(c.list) {
			at = -1
		}
	}
	set := func(text string) {
		e.text, e.err = text, ""
		if err := e.apply(text); err != nil {
			if e.once {
				e.undo() // not complete yet
			} else {
				e.err = err.Error()
			}
		}
		m.changed()
	}
	// take puts a suggestion into the text. It reports whether the value is complete then.
	take := func(i int) bool {
		text := c.with(typed, i)
		e.touched, e.chosen, e.everything = true, 0, false
		set(text)
		return !c.property && !strings.HasSuffix(text, "(")
	}
	// walk goes to another suggestion. Values are tried out at once.
	walk := func(by int) {
		if e.chosen == 0 {
			e.origin = e.text
		}
		n := len(c.list)
		next := (at + by + n) % n
		if at < 0 && by < 0 {
			next = n - 1
		}
		e.chosen = next + 1
		if c.property {
			m.draw()
			return
		}
		text := c.with(typed, next)
		if strings.HasSuffix(text, "(") {
			m.draw() // means nothing yet
			return
		}
		set(text)
	}
	keys := func(k *ui.KeyEvent) {
		if len(c.list) > 0 {
			switch k.Key {
			case ui.KeyArrowDown:
				walk(1)
				k.StopPropagation()
				return
			case ui.KeyArrowUp:
				walk(-1)
				k.StopPropagation()
				return
			case ui.KeyTab:
				if at >= 0 {
					take(at)
					k.StopPropagation()
					return
				}
			}
		} else if e.suggest && k.Key == ui.KeyArrowDown && e.property == "" && strings.TrimSpace(e.text) == "" {
			e.everything = true
			m.draw()
			k.StopPropagation()
			return
		}
		by := 1.0
		switch {
		case k.Mods.Has(ui.ModShift):
			by = 10
		case k.Mods.Has(ui.ModAlt):
			by = 0.1
		}
		switch k.Key {
		case ui.KeyEscape:
			if e.undo != nil {
				e.undo()
			}
			m.edit = nil
			m.changed()
		case ui.KeyArrowUp:
			set(stepped(e.text, by))
		case ui.KeyArrowDown:
			set(stepped(e.text, -by))
		default:
			return
		}
		k.StopPropagation()
	}
	placeholder := ""
	if e.once {
		placeholder = "padding: 12px"
	}
	var problem ui.Node
	if e.err != "" {
		problem = ui.TextWithProps(ui.TextProps{CSSClasses: css("error")}, e.err)
	}
	enter := func() {
		if len(c.list) > 0 && at >= 0 && (e.touched || e.chosen > 0) && !take(at) {
			return // the value follows, or the rest of the function
		}
		m.end(e)
	}
	change := func(text string) {
		e.touched, e.chosen, e.everything = true, 0, false
		set(text)
	}
	var popup ui.Node
	if len(c.list) > 0 {
		popup = ui.ComponentWithProps(suggestions, suggestionProps{c.list, at, func(i int) {
			if take(i) {
				m.end(e)
			}
		}})
	}
	return ui.BoxWithProps(ui.BoxProps{CSSClasses: css("editing"), OnKeyDown: keys},
		popup,
		ui.TextField(ui.TextFieldProps{
			Value: e.text, Placeholder: placeholder, OnChange: change, OnSubmit: enter, OnBlur: func() { m.leave(e) },
			AutoFocus: true, SelectAll: true, Invalid: e.err != "",
		}),
		problem,
	)
}

// declaration shows a declaration that can be changed, switched off and restored.
func (m *model) declaration(t target, i int, d style.MatchedDecl) ui.Node {
	key := fmt.Sprintf("%s %d %s", t.key(), i, d.Name)
	before := t.list()
	apply := func(text string) error {
		x, err := parse(d.Name, text)
		if err != nil {
			return err
		}
		list := t.list()
		if i >= len(list) {
			return errors.New("this declaration does not exist anymore")
		}
		put(&list[i], x)
		t.store(list)
		return nil
	}
	e := editing{key: key, apply: apply, undo: func() { t.store(before) }, suggest: true, property: d.Name, tokens: m.tokens}
	classes := css("property")
	if d.Overridden || d.Off {
		classes = append(classes, "overridden")
	}
	var swatch, result, back ui.Node
	if d.Color.IsSet() {
		swatch = ui.ComponentWithProps(colorButton, colorProps{d.Color, func(c ui.Color) { apply(style.ColorText(c)); m.changed() }})
	}
	if d.Resolved != "" {
		result = ui.TextWithProps(ui.TextProps{CSSClasses: css("muted")}, d.Resolved)
	}
	if d.Before != "" || d.Added || d.Off {
		classes = append(classes, "changed")
		back = m.back(func() {
			list := t.list()
			if i >= len(list) {
				return
			}
			if x := &list[i]; x.Added {
				list = slices.Delete(list, i, i+1)
			} else {
				if x.Before != "" {
					if was, err := parse(d.Name, x.Before); err == nil {
						x.Decl = was
					}
				}
				x.Before, x.Off = "", false
			}
			t.store(list)
		})
	}
	// Some values of the code have no counterpart in stylesheets.
	if _, err := parse(d.Name, d.Value); err != nil {
		return property(d.Name, d.Value, d.Resolved, d.Color, d.Overridden)
	}
	return ui.Keyed(key, ui.RowWithProps(ui.StackProps{CSSClasses: classes},
		ui.Checkbox(ui.CheckProps{CSSClasses: css("switch"), Checked: !d.Off, OnChange: func(on bool) {
			list := t.list()
			if i < len(list) {
				list[i].Off = !on
				t.store(list)
			}
		}}),
		ui.TextWithProps(ui.TextProps{CSSClasses: css("property-name")}, d.Name), swatch, m.value(d.Value, d.Value, e), result, back))
}

// back is the button that takes a change back.
func (m *model) back(fn func()) ui.Node {
	return ui.BoxWithProps(ui.BoxProps{CSSClasses: css("back"), OnClick: func(*ui.PointerEvent) {
		m.edit = nil
		fn()
		m.changed()
	}}, symbol(icons.Undo, 12))
}

// adder is the line at the end of a rule for something new.
func (m *model) adder(t target) ui.Node {
	key := t.key() + " add"
	before := t.list()
	e := editing{key: key, once: true, hide: len(before), suggest: true, tokens: m.tokens, undo: func() { t.store(before) }, apply: func(text string) error {
		decls, err := stylecompiler.Declarations(text)
		if err != nil {
			return err
		}
		list := slices.Clone(before)
		for _, d := range decls {
			list = append(list, style.EditedDecl{Decl: d, Added: true})
		}
		t.store(list)
		return nil
	}}
	if m.edit != nil && m.edit.key == key {
		return ui.Keyed(key, ui.RowWithProps(ui.StackProps{CSSClasses: css("property")}, m.value("", "", e)))
	}
	return ui.Keyed(key, ui.BoxWithProps(ui.BoxProps{CSSClasses: css("adder"), OnClick: func(*ui.PointerEvent) { m.begin(e) }}, ui.Text("+ add")))
}

// token shows a variable, whose change affects everything that uses it.
func (m *model) token(theme *style.Theme, i style.TokenInfo) ui.Node {
	ref := tokenRef{theme, i.Name}
	key := fmt.Sprintf("token %p %s", theme, i.Name)
	back := func() {
		delete(m.edits.tokens, ref)
		theme.EditToken(i.Name, nil)
		m.changed()
	}
	apply := func(text string) error {
		d, err := parse(i.Name, text)
		if err != nil {
			return err
		}
		if _, known := m.edits.tokens[ref]; !known {
			m.edits.tokens[ref] = i.Value
		}
		theme.EditToken(i.Name, &d.Value)
		m.changed()
		return nil
	}
	undo := back
	if i.Changed {
		undo = func() { apply(i.Value) }
	}
	classes := css("property")
	var swatch, result, reset ui.Node
	if i.Color.IsSet() {
		swatch = ui.ComponentWithProps(colorButton, colorProps{i.Color, func(c ui.Color) { apply(style.ColorText(c)) }})
	}
	if i.Resolved != "" {
		result = ui.TextWithProps(ui.TextProps{CSSClasses: css("muted")}, i.Resolved)
	}
	if i.Changed {
		classes, reset = append(classes, "changed"), m.back(back)
	}
	return ui.Keyed(key, ui.RowWithProps(ui.StackProps{CSSClasses: classes},
		ui.TextWithProps(ui.TextProps{CSSClasses: css("property-name")}, i.Name), swatch, m.value(i.Value, i.Value, editing{key: key, apply: apply, undo: undo, suggest: true, property: i.Name, tokens: m.tokens}), result, reset))
}

// keptValue shows a property or a state of a component.
func (m *model) keptValue(i *runtime.Instance, component string, v ui.InspectedValue) ui.Node {
	name := strings.TrimSpace(v.Kind + " " + v.Name)
	if v.Edit == nil {
		return pair(name, v.Value, "")
	}
	apply := func(text string) error {
		err := v.Edit(text)
		if len(ui.EditedProps(i)) > 0 {
			m.edits.props[i] = component
		}
		m.changed()
		return err
	}
	var content, back ui.Node
	if v.Bool {
		content = ui.Checkbox(ui.CheckProps{CSSClasses: css("switch"), Label: v.Text, Checked: v.Text == "true", OnChange: func(on bool) { apply(strconv.FormatBool(on)) }})
	} else {
		before := v.Text
		undo := func() { apply(before) }
		if v.Reset == nil && v.Kind == "" {
			undo = func() { ui.EditProp(i, v.Name, nil); m.changed() }
		}
		content = m.value(v.Value, v.Text, editing{key: fmt.Sprintf("value %p %s", i, name), apply: apply, undo: undo})
	}
	classes := css("pair")
	if v.Reset != nil {
		classes, back = append(classes, "changed"), m.back(v.Reset)
	}
	return ui.Keyed(name, ui.RowWithProps(ui.StackProps{CSSClasses: classes},
		ui.TextWithProps(ui.TextProps{CSSClasses: css("pair-name")}, name),
		ui.ColumnWithProps(ui.StackProps{CSSClasses: css("pair-value")}, content), back))
}

// forget drops what does not exist anymore, for example because a stylesheet was loaded again.
func (m *model) forget() {
	for r, ref := range m.edits.rules {
		if !ref.theme.HasRule(r, ref.element) {
			ref.theme.EditRule(r, nil)
			delete(m.edits.rules, r)
		}
	}
	for n := range m.edits.nodes {
		if n.Scene() == nil {
			delete(m.edits.nodes, n)
		}
	}
	for i := range m.edits.props {
		if !i.Mounted() || len(ui.EditedProps(i)) == 0 {
			for name := range ui.EditedProps(i) {
				ui.EditProp(i, name, nil)
			}
			delete(m.edits.props, i)
		}
	}
}

// count returns how many values are different from the source.
func (m *model) count() (n int) {
	add := func(list []style.EditedDecl) {
		for _, d := range list {
			if d.Off || d.Added || d.Before != "" {
				n++
			}
		}
	}
	for r, ref := range m.edits.rules {
		add(ref.theme.RuleDecls(r))
	}
	for e := range m.edits.nodes {
		add(e.Edits())
	}
	n += len(m.edits.tokens)
	for i := range m.edits.props {
		n += len(ui.EditedProps(i))
	}
	return n
}

// undoAll takes all changes back, except for states, which the application itself may have changed since.
func (m *model) undoAll() {
	m.edit = nil
	for r, ref := range m.edits.rules {
		ref.theme.EditRule(r, nil)
	}
	for n := range m.edits.nodes {
		n.Edit(nil)
	}
	for t := range m.edits.tokens {
		t.theme.EditToken(t.name, nil)
	}
	for i := range m.edits.props {
		for name := range ui.EditedProps(i) {
			ui.EditProp(i, name, nil)
		}
	}
	m.edits = newChanges()
	m.changed()
}

func newChanges() changes {
	return changes{map[*style.Rule]ruleRef{}, map[*scene.Node]string{}, map[tokenRef]string{}, map[*runtime.Instance]string{}}
}

// summary writes all changes as a stylesheet, to take them over into the source.
func (m *model) summary() string {
	var blocks []string
	lines := func(list []style.EditedDecl, indent string) (out string) {
		for _, d := range list {
			name, value := declName(d.Decl), d.Text()
			switch {
			case d.Off:
				if d.Before != "" {
					value = d.Before
				}
				if !d.Added {
					out += fmt.Sprintf("%s/* without %s: %s; */\n", indent, name, value)
				}
			case d.Added:
				out += fmt.Sprintf("%s%s: %s;\n", indent, name, value)
			case d.Before != "":
				out += fmt.Sprintf("%s%s: %s; /* was %s */\n", indent, name, value, d.Before)
			}
		}
		return out
	}
	for r, ref := range m.edits.rules {
		where := ref.sheet
		if ref.from == "theme" {
			where = "the theme " + strings.TrimSuffix(ref.sheet, ".scss") + "; write this into a stylesheet of your own"
		}
		block := ref.selector + " {\n" + lines(ref.theme.RuleDecls(r), "  ") + "}\n"
		if ref.media != "" {
			block = "@media " + ref.media + " {\n" + block + "}\n"
		}
		blocks = append(blocks, "/* "+where+" */\n"+block)
	}
	if len(m.edits.tokens) > 0 {
		var all []string
		for t, before := range m.edits.tokens {
			for _, i := range t.theme.Tokens(style.Window{}, []style.MatchedRule{{Decls: []style.MatchedDecl{{Raw: style.Value{Kind: style.KindToken, Str: t.name}}}}}) {
				if i.Name == t.name {
					all = append(all, fmt.Sprintf("  %s: %s; /* was %s */\n", i.Name, i.Value, before))
				}
			}
		}
		sort.Strings(all)
		blocks = append(blocks, "/* variables */\n:root {\n"+strings.Join(all, "")+"}\n")
	}
	for n, name := range m.edits.nodes {
		blocks = append(blocks, "/* only this element: "+name+"; give it a class or an ID, or write it into ui.Style */\n"+n.Selector()+" {\n"+lines(n.Edits(), "  ")+"}\n")
	}
	for i, name := range m.edits.props {
		var all []string
		for prop, text := range ui.EditedProps(i) {
			all = append(all, fmt.Sprintf("  %s: %s\n", prop, text))
		}
		sort.Strings(all)
		blocks = append(blocks, "/* properties of "+name+", in the Go code\n"+strings.Join(all, "")+"*/\n")
	}
	sort.Strings(blocks)
	return strings.Join(blocks, "\n")
}

// changeBar says that something is different from the source.
func (m *model) changeBar(win ui.Window) ui.Node {
	n := m.count()
	if n == 0 {
		return nil
	}
	text := "1 change, only in the running application"
	if n > 1 {
		text = fmt.Sprintf("%d changes, only in the running application", n)
	}
	return ui.RowWithProps(ui.StackProps{ID: "changes", CSSClasses: css("change-bar")},
		ui.Text(text), ui.Spacer(),
		ui.ButtonWithProps(ui.ButtonProps{CSSClasses: css("sm"), Variant: ui.Outlined, Text: "Copy as CSS", OnClick: func() {
			if err := win.WriteClipboard(m.summary()); err != nil {
				fmt.Print(m.summary())
			}
		}}),
		ui.ButtonWithProps(ui.ButtonProps{CSSClasses: css("sm"), Variant: ui.Outlined, Text: "Undo all", OnClick: m.undoAll}),
	)
}

// colorButton shows a color. A click opens sliders for it.
type colorProps struct {
	color ui.Color
	set   func(ui.Color)
}

func colorButton(ctx ui.Context, p colorProps) ui.Node {
	return widgets.Popover(widgets.PopoverProps{
		Trigger: func(toggle func()) ui.Node {
			return ui.BoxWithProps(ui.BoxProps{CSSClasses: css("swatch"), Style: ui.Style{Background: p.color}, OnClick: func(*ui.PointerEvent) { toggle() }})
		},
		Content: func(func()) ui.Node { return ui.ComponentWithProps(colorSliders, p) },
	})
}

func colorSliders(ctx ui.Context, p colorProps) ui.Node {
	h, s, l := toHSL(p.color)
	now := ui.UseState(ctx, "color", [4]float64{h, s, l, float64(p.color.A) / 255 * 100})
	v := now.Get()
	slider := func(i int, label string, most float64) ui.Node {
		return ui.RowWithProps(ui.StackProps{Gap: 8, Align: ui.AlignCenter},
			ui.TextWithProps(ui.TextProps{CSSClasses: css("slider-name")}, label),
			ui.BoxWithProps(ui.BoxProps{Style: ui.Style{Grow: 1}}, widgets.Slider(widgets.SliderProps{ID: label, Max: most, Value: ui.Bind(v[i], func(x float64) {
				next := now.Get()
				next[i] = x
				now.Set(next)
				p.set(fromHSL(next[0], next[1], next[2]).WithAlpha(next[3] / 100))
			})})),
		)
	}
	return ui.ColumnWithProps(ui.StackProps{CSSClasses: css("color-sliders")},
		ui.BoxWithProps(ui.BoxProps{CSSClasses: css("color-preview"), Style: ui.Style{Background: p.color}}),
		slider(0, "Hue", 360), slider(1, "Saturation", 100), slider(2, "Lightness", 100), slider(3, "Opacity", 100),
	)
}

// toHSL returns the hue from 0 to 360 and the others from 0 to 100.
func toHSL(c ui.Color) (h, s, l float64) {
	r, g, b := float64(c.R)/255, float64(c.G)/255, float64(c.B)/255
	hi, lo := max(r, g, b), min(r, g, b)
	l = (hi + lo) / 2
	if d := hi - lo; d > 0 {
		s = d / (1 - math.Abs(2*l-1))
		switch hi {
		case r:
			h = math.Mod((g-b)/d+6, 6)
		case g:
			h = (b-r)/d + 2
		default:
			h = (r-g)/d + 4
		}
	}
	return math.Round(h * 60), math.Round(s * 100), math.Round(l * 100)
}

func fromHSL(h, s, l float64) ui.Color {
	s, l = s/100, l/100
	part := func(n float64) uint8 {
		k := math.Mod(n+h/30, 12)
		return uint8(math.Round(255 * (l - s*min(l, 1-l)*max(-1, min(k-3, 9-k, 1)))))
	}
	return ui.Color{R: part(0), G: part(8), B: part(4), A: 255}
}
