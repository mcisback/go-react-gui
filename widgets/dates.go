package widgets

import (
	"fmt"
	"strings"
	"time"

	"github.com/mcisback/go-react-gui/icons"
	"github.com/mcisback/go-react-gui/ui"
)

// Dates are times at midnight in their own location. The zero time means that there is none.

func date(y int, m time.Month, d int, l *time.Location) time.Time {
	return time.Date(y, m, d, 0, 0, 0, 0, l)
}

// Day returns the date of a time.
func Day(t time.Time) time.Time { return date(t.Year(), t.Month(), t.Day(), t.Location()) }

func sameDay(a, b time.Time) bool {
	return !a.IsZero() && !b.IsZero() && a.Year() == b.Year() && a.YearDay() == b.YearDay()
}

// DateLocale describes how dates are written.
type DateLocale struct {
	Months    [12]string
	Weekdays  [7]string // short, beginning with Sunday
	FirstDay  time.Weekday
	Layout    string // of a date, for time.Time.Format; must contain only numbers
	Today     string
	Clear     string
	Undefined string // shown while no date is chosen
}

// EnglishDates is used if no DateLocale is given. Weeks begin on Monday.
var EnglishDates = &DateLocale{
	Months: [12]string{"January", "February", "March", "April", "May", "June", "July", "August", "September",
		"October", "November", "December"},
	Weekdays: [7]string{"Su", "Mo", "Tu", "We", "Th", "Fr", "Sa"},
	FirstDay: time.Monday, Layout: "2006-01-02", Today: "Today", Clear: "Clear", Undefined: "Choose a date",
}

// DateRange is a time from one date to another, including both.
type DateRange struct{ From, To time.Time }

func (r DateRange) contains(t time.Time) bool {
	return !r.From.IsZero() && !r.To.IsZero() && !t.Before(r.From) && !t.After(r.To)
}

// CalendarProps configures a Calendar.
type CalendarProps struct {
	ID         string
	CSSClasses []string
	Value      ui.Binding[time.Time]
	Default    time.Time
	// Range chooses a period instead of a date if it is set.
	Range    ui.Binding[DateRange]
	Min, Max time.Time
	// Disabled says which dates cannot be chosen.
	Disabled func(time.Time) bool
	Locale   *DateLocale
	OnChange func(time.Time)
	// AutoFocus lets the arrow keys work at once.
	AutoFocus bool
}

// Calendar chooses a date from a month. The arrow keys move by days and weeks, Page Up and Page
// Down by months, Home and End within the month, and Enter chooses. Its name in stylesheets is
// "calendar"; its parts are header, weekday and day.
func Calendar(p CalendarProps) ui.Node { return ui.ComponentWithProps(calendar, p) }

func calendar(ctx ui.Context, p CalendarProps) ui.Node {
	v := ui.UseBinding(ctx, "value", p.Value, p.Default, p.OnChange)
	if p.Locale == nil {
		p.Locale = EnglishDates
	}
	today := Day(time.Now())
	start := today
	if !v.Get().IsZero() {
		start = Day(v.Get())
	} else if p.Range.IsSet() && !p.Range.Get().From.IsZero() {
		start = Day(p.Range.Get().From)
	}
	at := ui.UseState(ctx, "at", start) // the day that the keyboard is at
	pending := ui.UseState(ctx, "pending", time.Time{})
	focus := ui.UseFocus(ctx, "focus")
	ui.UseEffect(ctx, "autofocus", func() func() {
		if p.AutoFocus {
			focus.Focus()
		}
		return nil
	}, ui.Once())
	now := at.Get()

	blocked := func(d time.Time) bool {
		return !p.Min.IsZero() && d.Before(Day(p.Min)) || !p.Max.IsZero() && d.After(Day(p.Max)) || p.Disabled != nil && p.Disabled(d)
	}
	pick := func(d time.Time) {
		if blocked(d) {
			return
		}
		at.Set(d)
		if !p.Range.IsSet() {
			v.Set(d)
			return
		}
		if from := pending.Get(); from.IsZero() {
			pending.Set(d)
		} else {
			if d.Before(from) {
				from, d = d, from
			}
			pending.Set(time.Time{})
			p.Range.Set(DateRange{from, d})
		}
	}
	months := func(n int) time.Time {
		first := date(now.Year(), now.Month()+time.Month(n), 1, now.Location())
		last := date(first.Year(), first.Month()+1, 0, now.Location()).Day()
		return date(first.Year(), first.Month(), min(now.Day(), last), now.Location())
	}

	first := date(now.Year(), now.Month(), 1, now.Location())
	offset := (int(first.Weekday()) - int(p.Locale.FirstDay) + 7) % 7
	cells := make([]ui.Node, 0, 49)
	for i := range 7 {
		cells = append(cells, part("weekday", p.Locale.Weekdays[(int(p.Locale.FirstDay)+i)%7]))
	}
	period := DateRange{}
	if p.Range.IsSet() {
		period = p.Range.Get()
		if from := pending.Get(); !from.IsZero() {
			period = DateRange{from, now}
			if now.Before(from) {
				period = DateRange{now, from}
			}
		}
	}
	for i := range 42 {
		d := first.AddDate(0, 0, i-offset)
		class := ""
		if d.Month() != now.Month() {
			class += " outside"
		}
		if sameDay(d, today) {
			class += " today"
		}
		if period.contains(d) {
			class += " within"
		}
		st := selected(!p.Range.IsSet() && sameDay(d, v.Get()) || p.Range.IsSet() && (sameDay(d, period.From) || sameDay(d, period.To)))
		if sameDay(d, now) {
			class += " cursor"
		}
		cells = append(cells, ui.BoxWithProps(ui.BoxProps{
			Part: "day", CSSClasses: strings.Fields(class), State: st, Disabled: blocked(d), OnClick: func(*ui.PointerEvent) { pick(d) },
			OnPointerEnter: func(*ui.PointerEvent) {
				if !pending.Get().IsZero() && d.Month() == now.Month() {
					at.Set(d)
				}
			},
		}, ui.Text(fmt.Sprint(d.Day()))))
	}
	arrow := func(i *icons.Icon, n int) ui.Node {
		label := "Next"
		if n < 0 {
			label = "Previous"
		}
		return ui.ButtonWithProps(ui.ButtonProps{Variant: ui.Ghost, CSSClasses: []string{"icon-button", "sm"}, Label: label, OnClick: func() { at.Set(months(n)) }}, icon(i, 14))
	}
	return ui.BoxWithProps(ui.BoxProps{
		Name: "calendar", ID: p.ID, CSSClasses: p.CSSClasses, Composite: true, Focusable: true, Handle: focus,
		OnClick: func(e *ui.PointerEvent) { e.StopPropagation() },
		OnKeyDown: func(e *ui.KeyEvent) {
			switch e.Key {
			case ui.KeyArrowLeft:
				at.Set(now.AddDate(0, 0, -1))
			case ui.KeyArrowRight:
				at.Set(now.AddDate(0, 0, 1))
			case ui.KeyArrowUp:
				at.Set(now.AddDate(0, 0, -7))
			case ui.KeyArrowDown:
				at.Set(now.AddDate(0, 0, 7))
			case ui.KeyPageUp:
				at.Set(months(-1))
			case ui.KeyPageDown:
				at.Set(months(1))
			case ui.KeyHome:
				at.Set(first)
			case ui.KeyEnd:
				at.Set(first.AddDate(0, 1, -1))
			case ui.KeyEnter, ui.KeyNumpadEnter, ui.KeySpace:
				pick(now)
			default:
				return
			}
			e.StopPropagation()
		},
	},
		partOf("header", arrow(icons.ChevronLeft, -1), ui.Spacer(), part("title", fmt.Sprintf("%s %d", p.Locale.Months[now.Month()-1], now.Year())), ui.Spacer(), arrow(icons.ChevronRight, 1)),
		ui.GridWithProps(ui.GridProps{Columns: 7, CSSClasses: []string{"days"}}, cells...))
}

// DatePickerProps configures a DatePicker.
type DatePickerProps struct {
	ID         string
	CSSClasses []string
	Value      ui.Binding[time.Time]
	Default    time.Time
	Min, Max   time.Time
	Disabled   bool
	Invalid    bool
	// Blocked says which dates cannot be chosen.
	Blocked  func(time.Time) bool
	Locale   *DateLocale
	OnChange func(time.Time)
}

// DatePicker shows a date, and a Calendar after a click. In stylesheets it is a "select" with
// the class "date".
func DatePicker(p DatePickerProps) ui.Node { return ui.ComponentWithProps(datePicker, p) }

func datePicker(ctx ui.Context, p DatePickerProps) ui.Node {
	v := ui.UseBinding(ctx, "value", p.Value, p.Default, p.OnChange)
	open := ui.UseState(ctx, "open", false)
	if p.Locale == nil {
		p.Locale = EnglishDates
	}
	shown := part("placeholder", p.Locale.Undefined)
	if !v.Get().IsZero() {
		shown = part("value", v.Get().Format(p.Locale.Layout))
	}
	var popup ui.Node
	if open.Get() {
		choose := func(t time.Time) { open.Set(false); v.Set(t) }
		popup = ui.Popup(ui.PopupProps{CSSClasses: []string{"popover"}, Gap: 4, OnDismiss: func() { open.Set(false) }},
			Calendar(CalendarProps{Value: ui.Bind(v.Get(), choose), Min: p.Min, Max: p.Max, Disabled: p.Blocked, Locale: p.Locale, AutoFocus: true}),
			ui.RowWithProps(ui.StackProps{Gap: 6},
				ui.ButtonWithProps(ui.ButtonProps{Variant: ui.Ghost, CSSClasses: []string{"sm"}, Text: p.Locale.Today, OnClick: func() { choose(Day(time.Now())) }}), ui.Spacer(),
				ui.ButtonWithProps(ui.ButtonProps{Variant: ui.Ghost, CSSClasses: []string{"sm"}, Text: p.Locale.Clear, OnClick: func() { choose(time.Time{}) }})))
	}
	return selectBox(p.ID, classes("date", p.CSSClasses), p.Disabled, p.Invalid, open, icon(icons.Calendar, 14), shown, popup)
}

// TimeInputProps configures a TimeInput.
type TimeInputProps struct {
	ID         string
	CSSClasses []string
	// Value is the time since midnight.
	Value    ui.Binding[time.Duration]
	Default  time.Duration
	Step     time.Duration // of the arrow keys; 0 means 5 minutes
	Hours12  bool          // shows AM and PM
	Disabled bool
	OnChange func(time.Duration)
}

// TimeInput is a field for a time of day. It understands "9", "930", "9:30" and "9:30 pm", and
// the arrow keys change it. Its name in stylesheets is "timeinput".
func TimeInput(p TimeInputProps) ui.Node { return ui.ComponentWithProps(timeInput, p) }

func formatTime(d time.Duration, hours12 bool) string {
	t := time.Date(2000, 1, 1, 0, 0, 0, 0, time.UTC).Add(d)
	if hours12 {
		return t.Format("3:04 PM")
	}
	return t.Format("15:04")
}

func parseTime(s string) (time.Duration, bool) {
	s = strings.ToLower(strings.ReplaceAll(s, " ", ""))
	pm, am := strings.HasSuffix(s, "pm"), strings.HasSuffix(s, "am")
	s = strings.TrimSuffix(strings.TrimSuffix(s, "pm"), "am")
	h, m, separated := strings.Cut(strings.ReplaceAll(s, ".", ":"), ":")
	if !separated && len(h) > 2 {
		h, m = h[:len(h)-2], h[len(h)-2:]
	}
	number := func(s string) (n int, ok bool) {
		for _, r := range s {
			if r < '0' || r > '9' || len(s) > 2 {
				return 0, false
			}
			n = n*10 + int(r-'0')
		}
		return n, true
	}
	hours, ok1 := number(h)
	minutes, ok2 := number(m)
	if h == "" || !ok1 || !ok2 || hours > 23 || minutes > 59 || (am || pm) && (hours == 0 || hours > 12) {
		return 0, false
	}
	if pm && hours < 12 {
		hours += 12
	} else if am && hours == 12 {
		hours = 0
	}
	return time.Duration(hours)*time.Hour + time.Duration(minutes)*time.Minute, true
}

func timeInput(ctx ui.Context, p TimeInputProps) ui.Node {
	v := ui.UseBinding(ctx, "value", p.Value, p.Default, p.OnChange)
	if p.Step == 0 {
		p.Step = 5 * time.Minute
	}
	shown := formatTime(v.Get(), p.Hours12)
	draft := ui.UseState(ctx, "draft", shown)
	ui.UseEffect(ctx, "changed", func() func() { draft.Set(shown); return nil }, ui.On(shown))
	set := func(d time.Duration) {
		const day = 24 * time.Hour
		d = (d%day + day) % day
		draft.Set(formatTime(d, p.Hours12))
		if d != v.Get() {
			v.Set(d)
		}
	}
	commit := func() {
		if d, ok := parseTime(draft.Get()); ok {
			set(d)
		} else {
			draft.Set(shown)
		}
	}
	return ui.BoxWithProps(ui.BoxProps{Name: "timeinput", ID: p.ID, CSSClasses: p.CSSClasses, OnKeyDown: func(e *ui.KeyEvent) {
		d := p.Step
		switch e.Key {
		case ui.KeyArrowUp:
		case ui.KeyArrowDown:
			d = -d
		case ui.KeyPageUp:
			d = time.Hour
		case ui.KeyPageDown:
			d = -time.Hour
		default:
			return
		}
		e.StopPropagation()
		base, ok := parseTime(draft.Get())
		if !ok {
			base = v.Get()
		}
		set(base + d)
	}}, ui.TextField(ui.TextFieldProps{
		Value: draft.Get(), OnChange: draft.Set, OnSubmit: commit, OnBlur: commit, Disabled: p.Disabled, MaxLength: 8, Prefix: icon(icons.Clock, 14),
	}))
}
