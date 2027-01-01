package widgets

import (
	"math"
	"slices"
	"strconv"
	"strings"

	"github.com/mcisback/go-react-gui/icons"
	"github.com/mcisback/go-react-gui/internal/trace"
	"github.com/mcisback/go-react-gui/ui"
)

// FieldProps configures a Field.
type FieldProps struct {
	ID         string
	CSSClasses []string
	Label      string
	Required   bool   // marks the label
	Help       string // below the control
	Error      string // instead of Help
	Style      ui.Style
}

// Field adds a label and an explanation or problem to a control. Its name in stylesheets is
// "field"; its parts are label, required, help and error.
func Field(p FieldProps, control ui.Node) ui.Node {
	var label, note ui.Node
	if p.Label != "" {
		label = ui.RowWithProps(ui.StackProps{Gap: 3}, part("label", p.Label), when(p.Required, part("required", "*")))
	}
	if p.Error != "" {
		note = part("error", p.Error)
	} else if p.Help != "" {
		note = part("help", p.Help)
	}
	return ui.BoxWithProps(ui.BoxProps{Name: "field", ID: p.ID, CSSClasses: p.CSSClasses, Composite: true, Style: p.Style}, label, control, note)
}

// InputProps configures an Input.
type InputProps struct {
	ID         string
	CSSClasses []string

	Value    ui.Binding[string]
	Default  string
	OnChange func(string)
	OnSubmit func() // on Enter

	// Label, Help and Error are shown as by a Field. An Error also marks the input.
	Label, Help, Error string
	Required           bool

	Placeholder    string
	Icon           *icons.Icon // at the start
	Prefix, Suffix string      // such as a currency or unit
	Clearable      bool        // shows a button that empties it
	Password       bool        // shows dots, and a button that reveals the text
	MaxLength      int
	Counter        bool // shows how many characters of MaxLength are used
	Rows           int  // more than 1 makes it a text area

	ReadOnly, Disabled, AutoFocus bool
	Handle                        *ui.FocusHandle
	OnBlur                        func()
	// Style is that of the field. Its width, margin and Grow apply to the whole input.
	Style ui.Style
}

// Input is a text field with everything around it: label, help, icons and problems. For a bare
// field, use ui.TextField.
func Input(p InputProps) ui.Node { return ui.ComponentWithProps(input, p) }

func input(ctx ui.Context, p InputProps) ui.Node {
	v := ui.UseBinding(ctx, "value", p.Value, p.Default, p.OnChange)
	revealed := ui.UseState(ctx, "revealed", false)
	focus := ui.UseFocus(ctx, "focus")
	if p.Handle != nil {
		focus = p.Handle
	}
	var end []ui.Node
	if p.Suffix != "" {
		end = append(end, text("muted", p.Suffix))
	}
	if p.Clearable && v.Get() != "" && !p.ReadOnly && !p.Disabled {
		end = append(end, closeButton(func() { v.Set(""); focus.Focus() }))
	}
	if p.Password {
		eye, label := icons.Eye, "Show the password"
		if revealed.Get() {
			eye, label = icons.EyeOff, "Hide the password"
		}
		end = append(end, ui.ButtonWithProps(ui.ButtonProps{
			Variant: ui.Ghost, CSSClasses: []string{"icon-button", "close"}, Label: label, OnClick: func() { revealed.Set(!revealed.Get()) },
		}, icon(eye, 14)))
	}
	place, look := placement(p.Style)
	f := ui.TextFieldProps{
		Value: v.Get(), OnChange: v.Set, OnSubmit: p.OnSubmit, Placeholder: p.Placeholder, MaxLength: p.MaxLength,
		Password: p.Password && !revealed.Get(), Secret: p.Password, ReadOnly: p.ReadOnly, Disabled: p.Disabled, AutoFocus: p.AutoFocus,
		Invalid: p.Error != "", Handle: focus, OnBlur: p.OnBlur, Style: look,
		Prefix: ui.Fragment(icon(p.Icon, 16), when(p.Prefix != "", text("muted", p.Prefix))), Suffix: ui.Fragment(end...),
	}
	control := ui.TextField(f)
	if p.Rows > 1 {
		control = ui.TextArea(ui.TextAreaProps{Rows: p.Rows, TextFieldProps: f})
	}
	if p.Counter && p.MaxLength > 0 && p.Help == "" {
		p.Help = strconv.Itoa(len([]rune(v.Get()))) + " / " + strconv.Itoa(p.MaxLength)
	}
	return Field(FieldProps{ID: p.ID, CSSClasses: p.CSSClasses, Label: p.Label, Required: p.Required, Help: p.Help, Error: p.Error, Style: place}, control)
}

// placement splits a style into what concerns the place among other elements, and the rest.
func placement(s ui.Style) (place, look ui.Style) {
	place = ui.Style{
		Width: s.Width, MinWidth: s.MinWidth, MaxWidth: s.MaxWidth, Margin: s.Margin, AlignSelf: s.AlignSelf,
		Basis: s.Basis, Grow: s.Grow, Shrink: s.Shrink, Span: s.Span,
	}
	var none ui.Dimension
	s.Width, s.MinWidth, s.MaxWidth, s.Margin, s.AlignSelf = none, none, none, ui.Edges{}, ui.AlignAuto
	s.Basis, s.Grow, s.Shrink, s.Span = none, 0, 0, 0
	return place, s
}

// SearchInput is an Input with a magnifying glass and a button that empties it.
func SearchInput(p InputProps) ui.Node {
	p.Icon, p.Clearable = icons.Search, true
	p.CSSClasses = append(slices.Clone(p.CSSClasses), "search")
	if p.Placeholder == "" {
		p.Placeholder = "Search"
	}
	return Input(p)
}

// NumberInputProps configures a NumberInput.
type NumberInputProps struct {
	ID         string
	CSSClasses []string
	Value      ui.Binding[float64]
	Default    float64
	Min, Max   float64 // 0 and 0 mean no limits
	Step       float64 // of the buttons and arrow keys; 0 means 1
	Decimals   int     // digits after the point
	Prefix     string
	Suffix     string
	Disabled   bool
	Invalid    bool
	OnChange   func(float64)
}

// NumberInput is a field for a number, with buttons for making it smaller and larger. The
// arrow keys do the same. What the user types counts when it is complete: on Enter, or when
// the focus leaves the field. Anything that is not a number is then replaced by the last one.
// Its name in stylesheets is "numberinput".
func NumberInput(p NumberInputProps) ui.Node { return ui.ComponentWithProps(numberInput, p) }

func numberInput(ctx ui.Context, p NumberInputProps) ui.Node {
	v := ui.UseBinding(ctx, "value", p.Value, p.Default, p.OnChange)
	if p.Step == 0 {
		p.Step = 1
	}
	format := func(x float64) string { return strconv.FormatFloat(x, 'f', p.Decimals, 64) }
	draft := ui.UseState(ctx, "draft", format(v.Get()))
	shown := format(v.Get())
	ui.UseEffect(ctx, "changed", func() func() { draft.Set(shown); return nil }, ui.On(shown))
	set := func(x float64) {
		if p.Min != 0 || p.Max != 0 {
			x = max(p.Min, min(p.Max, x))
		}
		k := math.Pow(10, float64(p.Decimals))
		x = math.Round(x*k) / k
		draft.Set(format(x))
		if x != v.Get() {
			v.Set(x)
		}
	}
	current := func() float64 {
		if x, err := strconv.ParseFloat(strings.ReplaceAll(strings.TrimSpace(draft.Get()), ",", "."), 64); err == nil && !math.IsNaN(x) && !math.IsInf(x, 0) {
			return x
		}
		return v.Get()
	}
	add := func(d float64) func() { return func() { set(current() + d) } }
	button := func(i *icons.Icon, label string, fn func()) ui.Node {
		return ui.ButtonWithProps(ui.ButtonProps{Variant: ui.Ghost, CSSClasses: []string{"icon-button", "close"}, Label: label, Disabled: p.Disabled, OnClick: fn}, icon(i, 12))
	}
	return ui.BoxWithProps(ui.BoxProps{Name: "numberinput", ID: p.ID, CSSClasses: p.CSSClasses, OnKeyDown: func(e *ui.KeyEvent) {
		switch e.Key {
		case ui.KeyArrowUp:
			add(p.Step)()
		case ui.KeyArrowDown:
			add(-p.Step)()
		case ui.KeyPageUp:
			add(10 * p.Step)()
		case ui.KeyPageDown:
			add(-10 * p.Step)()
		default:
			return
		}
		e.StopPropagation()
	}}, ui.TextField(ui.TextFieldProps{
		Value: draft.Get(), OnChange: func(s string) {
			if strings.Trim(s, "0123456789.,-+") == "" {
				draft.Set(s)
			}
		}, OnSubmit: func() { set(current()) }, OnBlur: func() { set(current()) },
		Disabled: p.Disabled, Invalid: p.Invalid,
		Prefix: when(p.Prefix != "", text("muted", p.Prefix)),
		Suffix: ui.Fragment(when(p.Suffix != "", text("muted", p.Suffix)), button(icons.Minus, "Less", add(-p.Step)), button(icons.Plus, "More", add(p.Step))),
	}))
}

// TagInputProps configures a TagInput.
type TagInputProps struct {
	ID          string
	CSSClasses  []string
	Value       ui.Binding[[]string]
	Default     []string
	Placeholder string
	Max         int // of tags; 0 means no limit
	Disabled    bool
	OnChange    func([]string)
}

// TagInput collects words. Enter or a comma adds one, and Backspace in the empty field removes
// the last. Its name in stylesheets is "taginput".
func TagInput(p TagInputProps) ui.Node { return ui.ComponentWithProps(tagInput, p) }

func tagInput(ctx ui.Context, p TagInputProps) ui.Node {
	v := ui.UseBinding(ctx, "value", p.Value, p.Default, p.OnChange)
	draft := ui.UseState(ctx, "draft", "")
	add := func(s string) {
		next := slices.Clone(v.Get())
		for _, t := range strings.Split(s, ",") {
			if t = strings.TrimSpace(t); t != "" && !slices.Contains(next, t) && (p.Max == 0 || len(next) < p.Max) {
				next = append(next, t)
			}
		}
		if len(next) != len(v.Get()) {
			v.Set(next)
		}
		draft.Set("")
	}
	remove := func(i int) { v.Set(slices.Delete(slices.Clone(v.Get()), i, i+1)) }
	var chips []ui.Node
	for i, t := range v.Get() {
		chips = append(chips, ui.Keyed(t, Chip(ChipProps{Text: t, OnRemove: func() { remove(i) }})))
	}
	placeholder := p.Placeholder
	if len(chips) > 0 {
		placeholder = ""
	}
	chips = append(chips, ui.Keyed("", ui.TextField(ui.TextFieldProps{
		Value: draft.Get(), Placeholder: placeholder, Disabled: p.Disabled, CSSClasses: []string{"plain"}, Style: ui.Style{Grow: 1},
		OnSubmit: func() { add(draft.Get()) }, OnBlur: func() { add(draft.Get()) },
		OnChange: func(s string) {
			if strings.Contains(s, ",") {
				add(s)
			} else {
				draft.Set(s)
			}
		},
	})))
	return ui.BoxWithProps(ui.BoxProps{Name: "taginput", ID: p.ID, CSSClasses: p.CSSClasses, Disabled: p.Disabled, OnKeyDown: func(e *ui.KeyEvent) {
		if e.Key == ui.KeyBackspace && draft.Get() == "" && len(v.Get()) > 0 {
			remove(len(v.Get()) - 1)
			e.StopPropagation()
		}
	}}, chips...)
}

// PinInputProps configures a PinInput.
type PinInputProps struct {
	ID         string
	CSSClasses []string
	Length     int // 0 means 6
	Value      ui.Binding[string]
	Disabled   bool
	Invalid    bool
	Secret     bool // shows dots
	OnChange   func(string)
	OnComplete func(string)
}

// PinInput is a field for a code with a fixed number of digits, each in a box of its own. Its
// name in stylesheets is "pininput"; its part is digit.
func PinInput(p PinInputProps) ui.Node { return ui.ComponentWithProps(pinInput, p) }

func pinInput(ctx ui.Context, p PinInputProps) ui.Node {
	v := ui.UseBinding(ctx, "value", p.Value, "", p.OnChange)
	window := ui.UseWindow(ctx)
	if p.Length == 0 {
		p.Length = 6
	}
	code := v.Get()
	add := func(s string) {
		next := code
		for _, r := range s {
			if r >= '0' && r <= '9' && len(next) < p.Length {
				next += string(r)
			}
		}
		if next == code {
			return
		}
		v.Set(next)
		if len(next) == p.Length && p.OnComplete != nil {
			trace.Called("OnComplete", p.OnComplete)(next)
		}
	}
	var st ui.StyleState
	if p.Invalid {
		st = ui.StateInvalid
	}
	var cells []ui.Node
	for i := range p.Length {
		s := ""
		if i < len(code) {
			if s = code[i : i+1]; p.Secret {
				s = "•"
			}
		}
		cells = append(cells, ui.BoxWithProps(ui.BoxProps{Part: "digit", State: selected(i == min(len(code), p.Length-1)) | st}, ui.Text(s)))
	}
	return ui.BoxWithProps(ui.BoxProps{
		Name: "pininput", ID: p.ID, CSSClasses: p.CSSClasses, Composite: true, Focusable: true, Disabled: p.Disabled, State: st, Cursor: ui.CursorText,
		OnText: func(e *ui.TextEvent) { add(e.Text); e.StopPropagation() },
		OnKeyDown: func(e *ui.KeyEvent) {
			switch {
			case e.Key == ui.KeyBackspace && code != "":
				v.Set(code[:len(code)-1])
			case e.Key == ui.KeyV && e.Mods.Primary():
				if s, err := window.ReadClipboard(); err == nil {
					add(s)
				}
			default:
				return
			}
			e.StopPropagation()
		},
	}, cells...)
}
