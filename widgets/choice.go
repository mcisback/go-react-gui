package widgets

import (
	"fmt"
	"math"
	"slices"
	"strings"
	"time"

	"github.com/mcisback/go-react-gui/icons"
	"github.com/mcisback/go-react-gui/internal/trace"
	"github.com/mcisback/go-react-gui/ui"
)

// Option is one of the choices of a Select, RadioGroup or similar component.
type Option[T comparable] struct {
	Value    T
	Label    string // by default Value as text
	Icon     *icons.Icon
	Hint     string // more information, shown muted
	Group    string // options of a group follow each other and get a common title
	Disabled bool
}

func (o Option[T]) label() string {
	if o.Label != "" {
		return o.Label
	}
	return fmt.Sprint(o.Value)
}

// Options makes options whose labels are their values.
func Options[T comparable](values ...T) []Option[T] {
	out := make([]Option[T], len(values))
	for i, v := range values {
		out[i].Value = v
	}
	return out
}

// SelectProps configures a Select.
type SelectProps[T comparable] struct {
	ID          string
	CSSClasses  []string
	Options     []Option[T]
	Value       ui.Binding[T]
	Default     T
	Placeholder string // shown if the value is not one of the options
	// Searchable shows a field for filtering above the options.
	Searchable bool
	Empty      string // shown if nothing matches; by default "Nothing found"
	Loading    bool
	Disabled   bool
	Invalid    bool
	OnChange   func(T)
}

// Select shows the current choice, and all of them after a click. The arrow keys, Enter and
// the first letters of an option work, too. Lists of any length are fine. Its name in
// stylesheets is "select"; its parts are value and icon.
func Select[T comparable](p SelectProps[T]) ui.Node { return ui.ComponentWithProps(selectOne[T], p) }

func selectOne[T comparable](ctx ui.Context, p SelectProps[T]) ui.Node {
	v := ui.UseBinding(ctx, "value", p.Value, p.Default, p.OnChange)
	open := ui.UseState(ctx, "open", false)
	i := slices.IndexFunc(p.Options, func(o Option[T]) bool { return o.Value == v.Get() })
	shown := part("placeholder", p.Placeholder)
	var mark ui.Node
	if i >= 0 {
		shown, mark = part("value", p.Options[i].label()), icon(p.Options[i].Icon, 16)
	}
	var popup ui.Node
	if open.Get() {
		popup = ui.ComponentWithProps(optionList[T], optionListProps[T]{
			options: p.Options, searchable: p.Searchable, empty: p.Empty, loading: p.Loading,
			selected: func(x T) bool { return i >= 0 && x == v.Get() },
			pick:     func(x T) { open.Set(false); v.Set(x) },
			close:    func() { open.Set(false) },
		})
	}
	return selectBox(p.ID, p.CSSClasses, p.Disabled, p.Invalid, open, mark, shown, popup)
}

// selectBox is what a Select looks like while it is closed.
func selectBox(id string, class []string, disabled, invalid bool, open ui.State[bool], content ...ui.Node) ui.Node {
	var st ui.StyleState
	if invalid {
		st = ui.StateInvalid
	}
	popup := content[len(content)-1]
	return ui.BoxWithProps(ui.BoxProps{
		Name: "select", ID: id, CSSClasses: class, State: st, Composite: true, Focusable: true, Disabled: disabled,
		OnClick: func(e *ui.PointerEvent) { e.StopPropagation(); open.Set(!open.Get()) },
		OnKeyDown: func(e *ui.KeyEvent) {
			if e.Key == ui.KeyArrowDown || e.Key == ui.KeyArrowUp {
				open.Set(true)
				e.StopPropagation()
			}
		},
	}, append(slices.Clone(content[:len(content)-1]), ui.Spacer(), icon(icons.ChevronDown, 14), popup)...)
}

type optionListProps[T comparable] struct {
	options    []Option[T]
	selected   func(T) bool
	pick       func(T)
	close      func()
	searchable bool
	multi      bool
	loading    bool
	empty      string
}

const optionHeight, optionsVisible = 30.0, 8

// optionList is the popup with the options.
func optionList[T comparable](ctx ui.Context, p optionListProps[T]) ui.Node {
	query := ui.UseState(ctx, "query", "")
	handle, focus := ui.UseScroll(ctx, "scroll"), ui.UseFocus(ctx, "focus")
	typed := ui.UseRef(ctx, "typed", struct {
		text string
		at   time.Time
	}{})

	// Rows are options, or titles of groups with a negative index.
	type row struct {
		option int
		title  string
	}
	var rows []row
	words := strings.Fields(strings.ToLower(query.Get()))
	group := ""
next:
	for i, o := range p.options {
		for _, w := range words {
			if !strings.Contains(strings.ToLower(o.label()), w) {
				continue next
			}
		}
		if o.Group != group {
			group = o.Group
			rows = append(rows, row{-1, group})
		}
		rows = append(rows, row{i, ""})
	}
	skip := func(i int) bool { return rows[i].option < 0 || p.options[rows[i].option].Disabled }
	start := 0
	for i, r := range rows {
		if r.option >= 0 && p.selected(p.options[r.option].Value) {
			start = i
			break
		}
	}
	at := ui.UseState(ctx, "at", start)
	now := max(0, min(at.Get(), len(rows)-1))
	for len(words) > 0 && now < len(rows) && skip(now) && slices.ContainsFunc(rows[now:], func(r row) bool { return r.option >= 0 && !p.options[r.option].Disabled }) {
		now++
	}
	move := func(i int) {
		at.Set(i)
		handle.Reveal(float64(i)*optionHeight, float64(i+1)*optionHeight)
	}
	ui.UseEffect(ctx, "start", func() func() {
		handle.Reveal(float64(start-2)*optionHeight, float64(start+3)*optionHeight)
		if !p.searchable {
			focus.Focus()
		}
		return nil
	}, ui.Once())

	pick := func(i int) {
		if i < len(rows) && !skip(i) {
			p.pick(p.options[rows[i].option].Value)
		}
	}
	list := ui.VirtualList(ui.VirtualListProps{
		Count: len(rows), RowHeight: optionHeight, Handle: handle,
		Style: ui.Style{Height: ui.Px(float64(min(len(rows), optionsVisible)) * optionHeight)},
		Row: func(i int) ui.Node {
			r := rows[i]
			if r.option < 0 {
				return ui.BoxWithProps(ui.BoxProps{Name: "optiongroup"}, ui.Text(r.title))
			}
			o := p.options[r.option]
			on := p.selected(o.Value)
			b := ui.BoxProps{Name: "option", State: checked(on), Disabled: o.Disabled, OnClick: func(e *ui.PointerEvent) { e.StopPropagation(); pick(i) },
				OnPointerMove: func(*ui.PointerEvent) { at.Set(i) }}
			if i == now {
				b.State |= ui.StateSelected
			}
			var mark ui.Node
			if on || p.multi {
				mark = ui.Icon(ui.IconProps{Icon: icons.Check, Size: 14, CSSClasses: []string{"tick"}})
			}
			return ui.BoxWithProps(b, icon(o.Icon, 16), ui.TextWithProps(ui.TextProps{MaxLines: 1}, o.label()), ui.Spacer(),
				when(o.Hint != "", text("small muted", o.Hint)), mark)
		},
	})
	switch {
	case p.loading:
		list = ui.RowWithProps(ui.StackProps{Gap: 8, Padding: 8, Align: ui.AlignCenter}, Spinner(14), text("muted", "Loading…"))
	case len(rows) == 0:
		if p.empty == "" {
			p.empty = "Nothing found"
		}
		list = ui.BoxWithProps(ui.BoxProps{Style: ui.Style{Padding: ui.Insets(8)}}, text("muted", p.empty))
	}
	var search ui.Node
	if p.searchable {
		search = ui.TextField(ui.TextFieldProps{
			Value: query.Get(), Placeholder: "Search", AutoFocus: true, OnChange: func(s string) { query.Set(s); at.Set(0) },
			Prefix: icon(icons.Search, 14),
		})
	}
	return ui.Popup(ui.PopupProps{CSSClasses: []string{"menu", "options"}, Gap: 4, MatchWidth: true, OnDismiss: p.close},
		ui.BoxWithProps(ui.BoxProps{
			Style: ui.Style{Gap: 4}, Focusable: !p.searchable, Handle: focus,
			OnKeyDown: func(e *ui.KeyEvent) {
				if i, ok := step(e, now, len(rows), optionsVisible, skip); ok {
					move(i)
				} else if e.Key == ui.KeyEnter || e.Key == ui.KeyNumpadEnter || e.Key == ui.KeySpace && !p.searchable {
					pick(now)
				} else {
					return
				}
				e.StopPropagation()
			},
			OnText: func(e *ui.TextEvent) {
				if p.searchable || e.Text == " " {
					return
				}
				// Letters typed in quick succession belong together.
				if time.Since(typed.Current.at) > time.Second {
					typed.Current.text = ""
				}
				typed.Current.text += strings.ToLower(e.Text)
				typed.Current.at = time.Now()
				for i, r := range rows {
					if r.option >= 0 && !skip(i) && strings.HasPrefix(strings.ToLower(p.options[r.option].label()), typed.Current.text) {
						move(i)
						return
					}
				}
			},
		}, search, list))
}

// MultiSelectProps configures a MultiSelect.
type MultiSelectProps[T comparable] struct {
	ID          string
	CSSClasses  []string
	Options     []Option[T]
	Value       ui.Binding[[]T] // in the order in which they were chosen
	Default     []T
	Placeholder string
	Searchable  bool
	Disabled    bool
	Invalid     bool
	OnChange    func([]T)
}

// MultiSelect is a Select for several values, which are shown as chips. Its name in
// stylesheets is "select", with the class "multi".
func MultiSelect[T comparable](p MultiSelectProps[T]) ui.Node {
	return ui.ComponentWithProps(selectMany[T], p)
}

func selectMany[T comparable](ctx ui.Context, p MultiSelectProps[T]) ui.Node {
	v := ui.UseBinding(ctx, "value", p.Value, p.Default, p.OnChange)
	open := ui.UseState(ctx, "open", false)
	toggle := func(x T) {
		old := v.Get()
		if i := slices.Index(old, x); i >= 0 {
			v.Set(slices.Delete(slices.Clone(old), i, i+1))
		} else {
			v.Set(append(slices.Clone(old), x))
		}
	}
	var chips []ui.Node
	for _, x := range v.Get() {
		label := fmt.Sprint(x)
		if i := slices.IndexFunc(p.Options, func(o Option[T]) bool { return o.Value == x }); i >= 0 {
			label = p.Options[i].label()
		}
		chips = append(chips, ui.Keyed(x, Chip(ChipProps{Text: label, OnRemove: func() { toggle(x) }})))
	}
	shown := ui.WrapWithProps(ui.StackProps{Gap: 4, Style: ui.Style{Grow: 1000, Shrink: 1, Basis: ui.Px(0)}}, chips...)
	if len(chips) == 0 {
		shown = part("placeholder", p.Placeholder)
	}
	var popup ui.Node
	if open.Get() {
		popup = ui.ComponentWithProps(optionList[T], optionListProps[T]{
			options: p.Options, searchable: p.Searchable, multi: true, pick: toggle,
			selected: func(x T) bool { return slices.Contains(v.Get(), x) },
			close:    func() { open.Set(false) },
		})
	}
	return selectBox(p.ID, classes("multi", p.CSSClasses), p.Disabled, p.Invalid, open, shown, popup)
}

// GroupProps configures a RadioGroup, CheckboxGroup or Segmented.
type GroupProps[T comparable] struct {
	ID         string
	CSSClasses []string
	Options    []Option[T]
	Value      ui.Binding[T]
	Default    T
	Horizontal bool
	Disabled   bool
	OnChange   func(T)
}

// RadioGroup shows all choices at once. The arrow keys move between them. Its name in
// stylesheets is "radiogroup".
func RadioGroup[T comparable](p GroupProps[T]) ui.Node {
	return ui.ComponentWithProps(radioGroup[T], p)
}

func radioGroup[T comparable](ctx ui.Context, p GroupProps[T]) ui.Node {
	v := ui.UseBinding(ctx, "value", p.Value, p.Default, p.OnChange)
	var out []ui.Node
	for _, o := range p.Options {
		out = append(out, ui.Radio(ui.RadioProps{
			Label: o.label(), Checked: v.Get() == o.Value, Disabled: p.Disabled || o.Disabled, OnSelect: func() { v.Set(o.Value) },
		}))
	}
	style := ui.Style{}
	if p.Horizontal {
		style.Direction, style.Gap, style.Wrap = ui.DirectionRow, 16, true
	}
	return ui.BoxWithProps(ui.BoxProps{Name: "radiogroup", ID: p.ID, CSSClasses: p.CSSClasses, Style: style, OnKeyDown: arrows(p.Options, v)}, out...)
}

// arrows changes the value of a group with the arrow keys.
func arrows[T comparable](options []Option[T], v ui.Binding[T]) func(*ui.KeyEvent) {
	return func(e *ui.KeyEvent) {
		dir := 0
		switch e.Key {
		case ui.KeyArrowLeft, ui.KeyArrowUp:
			dir = -1
		case ui.KeyArrowRight, ui.KeyArrowDown:
			dir = 1
		default:
			return
		}
		e.StopPropagation()
		at := slices.IndexFunc(options, func(o Option[T]) bool { return o.Value == v.Get() })
		for i := at + dir; i >= 0 && i < len(options); i += dir {
			if !options[i].Disabled {
				v.Set(options[i].Value)
				return
			}
		}
	}
}

// CheckboxGroupProps configures a CheckboxGroup.
type CheckboxGroupProps[T comparable] struct {
	ID         string
	CSSClasses []string
	Options    []Option[T]
	Value      ui.Binding[[]T]
	Default    []T
	All        string // label of a box for all options; empty leaves it out
	Disabled   bool
	OnChange   func([]T)
}

// CheckboxGroup shows options of which any number can be chosen. Its name in stylesheets is
// "checkboxgroup".
func CheckboxGroup[T comparable](p CheckboxGroupProps[T]) ui.Node {
	return ui.ComponentWithProps(checkboxGroup[T], p)
}

func checkboxGroup[T comparable](ctx ui.Context, p CheckboxGroupProps[T]) ui.Node {
	v := ui.UseBinding(ctx, "value", p.Value, p.Default, p.OnChange)
	// The value is always in the order of the options.
	set := func(on func(Option[T]) bool) {
		next := []T{}
		for _, o := range p.Options {
			if on(o) {
				next = append(next, o.Value)
			}
		}
		v.Set(next)
	}
	has := func(o Option[T]) bool { return slices.Contains(v.Get(), o.Value) }
	var out []ui.Node
	if p.All != "" {
		n := 0
		for _, o := range p.Options {
			if has(o) {
				n++
			}
		}
		out = append(out, ui.Checkbox(ui.CheckProps{
			Label: p.All, Checked: n == len(p.Options) && n > 0, Indeterminate: n > 0 && n < len(p.Options), Disabled: p.Disabled,
			OnChange: func(bool) {
				all := n < len(p.Options)
				set(func(o Option[T]) bool { return all && !o.Disabled || has(o) && o.Disabled })
			},
		}))
	}
	for _, o := range p.Options {
		out = append(out, ui.Checkbox(ui.CheckProps{Label: o.label(), Checked: has(o), Disabled: p.Disabled || o.Disabled, OnChange: func(on bool) {
			set(func(x Option[T]) bool { return x.Value == o.Value && on || x.Value != o.Value && has(x) })
		}}))
	}
	return ui.BoxWithProps(ui.BoxProps{Name: "checkboxgroup", ID: p.ID, CSSClasses: p.CSSClasses}, out...)
}

// Segmented shows a few choices side by side, as one control. Its name in stylesheets is
// "segmented"; each choice is a "segment".
func Segmented[T comparable](p GroupProps[T]) ui.Node { return ui.ComponentWithProps(segmented[T], p) }

func segmented[T comparable](ctx ui.Context, p GroupProps[T]) ui.Node {
	v := ui.UseBinding(ctx, "value", p.Value, p.Default, p.OnChange)
	var out []ui.Node
	for _, o := range p.Options {
		out = append(out, ui.BoxWithProps(ui.BoxProps{
			Name: "segment", State: selected(v.Get() == o.Value), Disabled: o.Disabled,
			OnClick: func(*ui.PointerEvent) { v.Set(o.Value) },
		}, icon(o.Icon, 16), when(o.Label != "" || o.Icon == nil, ui.Text(o.label()))))
	}
	return ui.BoxWithProps(ui.BoxProps{
		Name: "segmented", ID: p.ID, CSSClasses: p.CSSClasses, Focusable: true, Disabled: p.Disabled, OnKeyDown: arrows(p.Options, v),
	}, out...)
}

// SliderProps configures a Slider.
type SliderProps struct {
	ID         string
	CSSClasses []string
	Value      ui.Binding[float64]
	Default    float64
	Min, Max   float64 // 0 and 0 mean 0 to 100
	Step       float64 // 0 means 1
	Disabled   bool
	// Format shows the value next to the slider.
	Format   func(float64) string
	OnChange func(float64)
	// OnCommit is called when the user lets go, for changes that are expensive.
	OnCommit func(float64)
}

func (p *SliderProps) limits() {
	if p.Min == 0 && p.Max == 0 {
		p.Max = 100
	}
	if p.Step <= 0 {
		p.Step = 1
	}
}

func (p *SliderProps) round(v float64) float64 {
	v = p.Min + math.Round((v-p.Min)/p.Step)*p.Step
	// Without the noise of adding decimal fractions.
	return max(p.Min, min(p.Max, math.Round(v*1e9)/1e9))
}

// Slider chooses a number by dragging, or with the arrow keys, Page Up, Page Down, Home and
// End. Its name in stylesheets is "slider"; its parts are track, range, thumb and value.
func Slider(p SliderProps) ui.Node { return ui.ComponentWithProps(slider, p) }

func slider(ctx ui.Context, p SliderProps) ui.Node {
	p.limits()
	v := ui.UseBinding(ctx, "value", p.Value, p.Default, p.OnChange)
	return sliderBox(ctx, p, []float64{v.Get()}, func(_ int, x float64) {
		if x != v.Get() {
			v.Set(x)
		}
	}, func() {
		if p.OnCommit != nil {
			trace.Called("OnCommit", p.OnCommit)(v.Get())
		}
	})
}

// Range is a pair of numbers.
type Range struct{ From, To float64 }

// RangeSliderProps configures a RangeSlider.
type RangeSliderProps struct {
	ID         string
	CSSClasses []string
	Value      ui.Binding[Range]
	Default    Range
	Min, Max   float64
	Step       float64
	Disabled   bool
	Format     func(float64) string
	OnChange   func(Range)
}

// RangeSlider chooses two numbers. It looks and works like a Slider with two thumbs; the
// keyboard moves the one that was used last.
func RangeSlider(p RangeSliderProps) ui.Node { return ui.ComponentWithProps(rangeSlider, p) }

func rangeSlider(ctx ui.Context, p RangeSliderProps) ui.Node {
	s := SliderProps{ID: p.ID, CSSClasses: p.CSSClasses, Min: p.Min, Max: p.Max, Step: p.Step, Disabled: p.Disabled, Format: p.Format}
	s.limits()
	if p.Default == (Range{}) {
		p.Default = Range{s.Min, s.Max}
	}
	v := ui.UseBinding(ctx, "value", p.Value, p.Default, p.OnChange)
	return sliderBox(ctx, s, []float64{v.Get().From, v.Get().To}, func(i int, x float64) {
		r := v.Get()
		if i == 0 {
			r.From = min(x, r.To)
		} else {
			r.To = max(x, r.From)
		}
		if r != v.Get() {
			v.Set(r)
		}
	}, func() {})
}

func sliderBox(ctx ui.Context, p SliderProps, values []float64, set func(int, float64), done func()) ui.Node {
	active := ui.UseRef(ctx, "active", len(values)-1)
	dragging := ui.UseRef(ctx, "dragging", false)
	const thumb = 16.0
	at := func(e *ui.PointerEvent) float64 {
		return p.round(p.Min + max(0, min(1, (e.X-thumb/2)/max(1, e.Width-thumb)))*(p.Max-p.Min))
	}
	share := func(v float64) float64 {
		if p.Max <= p.Min {
			return 0
		}
		return max(0, min(1, (v-p.Min)/(p.Max-p.Min)))
	}
	from := 0.0
	if len(values) > 1 {
		from = share(values[0])
	}
	to := share(values[len(values)-1])
	// The thumbs stay inside of the track, whose width only the layout knows, so growing
	// boxes put them into place.
	space := func(share float64) ui.Node {
		return ui.BoxWithProps(ui.BoxProps{Part: "rest", Style: ui.Style{Grow: share, Basis: ui.Px(0)}})
	}
	knob := partOf("thumb")
	line := []ui.Node{space(from + 1e-6)}
	if len(values) > 1 {
		line = append(line, knob, ui.BoxWithProps(ui.BoxProps{Part: "range", Style: ui.Style{Grow: to - from + 1e-6, Basis: ui.Px(0)}}), knob, space(1-to+1e-6))
	} else {
		line = []ui.Node{ui.BoxWithProps(ui.BoxProps{Part: "range", Style: ui.Style{Grow: to + 1e-6, Basis: ui.Px(0)}}), knob, space(1 - to + 1e-6)}
	}

	var label ui.Node
	if p.Format != nil {
		s := p.Format(values[len(values)-1])
		if len(values) > 1 {
			s = p.Format(values[0]) + " – " + s
		}
		label = part("value", s)
	}
	text := strings.Trim(strings.ReplaceAll(fmt.Sprint(values), " ", " – "), "[]")
	return ui.BoxWithProps(ui.BoxProps{
		Name: "slider", Value: text, Min: p.Min, Max: p.Max, ID: p.ID, CSSClasses: p.CSSClasses, Composite: true, Focusable: true, Disabled: p.Disabled,
		OnKeyDown: func(e *ui.KeyEvent) {
			i := active.Current
			v := values[i]
			switch e.Key {
			case ui.KeyArrowLeft, ui.KeyArrowDown:
				v -= p.Step
			case ui.KeyArrowRight, ui.KeyArrowUp:
				v += p.Step
			case ui.KeyPageDown:
				v -= max(p.Step, (p.Max-p.Min)/10)
			case ui.KeyPageUp:
				v += max(p.Step, (p.Max-p.Min)/10)
			case ui.KeyHome:
				v = p.Min
			case ui.KeyEnd:
				v = p.Max
			default:
				return
			}
			e.StopPropagation()
			set(i, p.round(v))
			done()
		},
	},
		ui.BoxWithProps(ui.BoxProps{
			Part: "track",
			OnPointerDown: func(e *ui.PointerEvent) {
				if e.Button != ui.ButtonPrimary {
					return
				}
				x := at(e)
				active.Current = 0
				if len(values) > 1 && (math.Abs(x-values[1]) < math.Abs(x-values[0]) || x > values[1]) {
					active.Current = 1
				}
				dragging.Current = true
				set(active.Current, x)
			},
			OnPointerMove: func(e *ui.PointerEvent) {
				if dragging.Current {
					set(active.Current, at(e))
				}
			},
			OnPointerUp: func(*ui.PointerEvent) {
				if dragging.Current {
					dragging.Current = false
					done()
				}
			},
		}, line...), label)
}

// RatingProps configures a Rating.
type RatingProps struct {
	ID         string
	CSSClasses []string
	Value      ui.Binding[int]
	Default    int
	Max        int // 0 means 5
	ReadOnly   bool
	OnChange   func(int)
}

// Rating chooses a number of stars. Clicking the current one again removes the rating. Its
// name in stylesheets is "rating"; its part is star.
func Rating(p RatingProps) ui.Node { return ui.ComponentWithProps(rating, p) }

func rating(ctx ui.Context, p RatingProps) ui.Node {
	v := ui.UseBinding(ctx, "value", p.Value, p.Default, p.OnChange)
	if p.Max == 0 {
		p.Max = 5
	}
	set := func(n int) {
		if !p.ReadOnly {
			v.Set(max(0, min(p.Max, n)))
		}
	}
	var stars []ui.Node
	for i := 1; i <= p.Max; i++ {
		stars = append(stars, ui.BoxWithProps(ui.BoxProps{Part: "star", State: checked(i <= v.Get()), OnClick: func(*ui.PointerEvent) {
			if i == v.Get() {
				i = 0
			}
			set(i)
		}}, ui.Icon(ui.IconProps{Icon: icons.Star, Size: 18})))
	}
	return ui.BoxWithProps(ui.BoxProps{Name: "rating", Value: fmt.Sprintf("%d of %d", v.Get(), p.Max), ID: p.ID, CSSClasses: p.CSSClasses, Composite: true, Focusable: !p.ReadOnly, OnKeyDown: func(e *ui.KeyEvent) {
		switch e.Key {
		case ui.KeyArrowRight, ui.KeyArrowUp:
			set(v.Get() + 1)
		case ui.KeyArrowLeft, ui.KeyArrowDown:
			set(v.Get() - 1)
		default:
			return
		}
		e.StopPropagation()
	}}, stars...)
}

// SwatchesProps configures ColorSwatches.
type SwatchesProps struct {
	ID         string
	CSSClasses []string
	Colors     []ui.Color
	Value      ui.Binding[ui.Color]
	Default    ui.Color
	OnChange   func(ui.Color)
}

// ColorSwatches chooses one of some colors. Its name in stylesheets is "swatches"; each color
// is a part, swatch.
func ColorSwatches(p SwatchesProps) ui.Node { return ui.ComponentWithProps(swatches, p) }

func swatches(ctx ui.Context, p SwatchesProps) ui.Node {
	v := ui.UseBinding(ctx, "value", p.Value, p.Default, p.OnChange)
	var out []ui.Node
	for _, c := range p.Colors {
		out = append(out, ui.BoxWithProps(ui.BoxProps{
			Part: "swatch", State: selected(c == v.Get()), Style: ui.Style{Background: c}, OnClick: func(*ui.PointerEvent) { v.Set(c) },
		}))
	}
	options := Options(p.Colors...)
	return ui.BoxWithProps(ui.BoxProps{Name: "swatches", ID: p.ID, CSSClasses: p.CSSClasses, Composite: true, Focusable: true, OnKeyDown: arrows(options, v)}, out...)
}
