# Dates and times

- [DatePicker](#datepicker) · [Calendar](#calendar) · [TimeInput](#timeinput) · [Other languages](#other-languages)

Dates are ordinary values of `time.Time` at midnight. `widgets.Day(time.Now())` is the current day. The zero value,
for which `IsZero()` is true, means that nothing is chosen.

## DatePicker

A field that opens a calendar.

<!-- show: datepicker 340x370 click=100,38 -->
<img src="../images/widgets/datepicker.png" width="340" alt="A field with an open calendar">

```go
due := ui.UseState(ctx, "due", time.Date(2027, 3, 12, 0, 0, 0, 0, time.Local))
return widgets.DatePicker(widgets.DatePickerProps{
	Value:   due.Bind(),
	Min:     time.Date(2027, 3, 5, 0, 0, 0, 0, time.Local),
	Blocked: func(d time.Time) bool { return d.Weekday() == time.Sunday },
})
```

`Min`, `Max` and `Blocked` say which days cannot be chosen. In the calendar, the arrow keys go through the days, Page Up and Page Down through
the months, and Enter chooses.

## Calendar

The calendar without the field. With `Range` instead of `Value`, the user chooses a first and a last day.

<!-- show: calendar 580x290 -->
<img src="../images/widgets/calendar.png" width="580" alt="Two calendars, one with a range of days">

```go
day := ui.UseState(ctx, "day", time.Date(2027, 3, 12, 0, 0, 0, 0, time.Local))
trip := ui.UseState(ctx, "trip", widgets.DateRange{
	From: time.Date(2027, 3, 9, 0, 0, 0, 0, time.Local),
	To:   time.Date(2027, 3, 18, 0, 0, 0, 0, time.Local),
})
return ui.Row(ui.StackProps{Gap: 24},
	widgets.Calendar(widgets.CalendarProps{Value: day.Bind()}),
	widgets.Calendar(widgets.CalendarProps{Range: trip.Bind()}),
)
```

## TimeInput

A time of day. The value is a `time.Duration` since midnight: half past nine is `9*time.Hour + 30*time.Minute`.

<!-- show: timeinput 300x70 -->
<img src="../images/widgets/timeinput.png" width="300" alt="A field with a time">

```go
start := ui.UseState(ctx, "start", 9*time.Hour+30*time.Minute)
return ui.Row(ui.StackProps{},
	widgets.TimeInput(widgets.TimeInputProps{
		Value: start.Bind(),
		Step:  15 * time.Minute,
	}),
)
```

`Hours12` shows a time like 9:30 PM. To combine date and time: `day.Add(start)`.

## Other languages

`Locale` contains all texts of the calendar. Copy the English one, and change what is different:

```go
var german = func() *widgets.DateLocale {
	l := *widgets.EnglishDates
	l.Months = [12]string{"Januar", "Februar", "März", "April", "Mai", "Juni", "Juli", "August", "September", "Oktober", "November", "Dezember"}
	l.Weekdays = [7]string{"So", "Mo", "Di", "Mi", "Do", "Fr", "Sa"} // beginning with Sunday
	l.Layout, l.Today, l.Clear, l.Undefined = "02.01.2006", "Heute", "Löschen", "Datum wählen"
	return &l
}()
```

Then pass it: `widgets.DatePickerProps{Locale: german}`. All options: [`DatePicker`](../reference/widgets.md#datepicker),
[`Calendar`](../reference/widgets.md#calendar), [`TimeInput`](../reference/widgets.md#timeinput),
[`DateLocale`](../reference/widgets.md#datelocale).
