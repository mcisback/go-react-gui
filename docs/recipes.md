# Recipes

Short answers to "How do I …?". Ready-made menus, dialogs, messages, dropdowns, tooltips and forms are in the
[widget guide](widgets/README.md); some recipes here show how such things work inside. If you are new, begin with the
[tutorials](tutorials/README.md).

- [Loading data](#loading-data)
- [Waiting for a pause while typing](#waiting-for-a-pause-while-typing)
- [Saving data](#saving-data)
- [Undo](#undo)
- [A form with validation](#a-form-with-validation)
- [Asking for confirmation](#asking-for-confirmation)
- [A message that disappears](#a-message-that-disappears)
- [A dropdown](#a-dropdown)
- [A tooltip](#a-tooltip)
- [Pages and navigation](#pages-and-navigation)
- [Sharing state in a larger application](#sharing-state-in-a-larger-application)
- [Opening a web page](#opening-a-web-page)
- [Letting the user choose the theme](#letting-the-user-choose-the-theme)
- [Error reports from your users](#error-reports-from-your-users)
- [Telling users about a new version](#telling-users-about-a-new-version)
- [Running only once](#running-only-once)
- [A notification of the system](#a-notification-of-the-system)

## Loading data

Three things are needed: a goroutine, a state for each outcome, and a way to give up when the
component is removed or something else is wanted.

<!-- given: type Customer struct{ Name string } -->
<!-- given: func fetchCustomer(ctx context.Context, id int) (Customer, error) { return Customer{}, nil } -->

```go
type loaded struct {
	customer Customer
	err      error
	done     bool
}

func CustomerPage(ctx ui.Context, id int) ui.Node {
	state := ui.UseState(ctx, "state", loaded{})

	ui.UseEffect(ctx, "load", func() func() {
		state.Set(loaded{})
		request, cancel := context.WithCancel(context.Background())
		go func() {
			c, err := fetchCustomer(request, id)
			if request.Err() == nil { // still wanted
				state.Set(loaded{c, err, true})
			}
		}()
		return cancel
	}, ui.On(id))

	switch s := state.Get(); {
	case !s.done:
		return ui.Text("Loading…")
	case s.err != nil:
		return ui.Text("Could not load the customer: " + s.err.Error())
	default:
		return ui.Text(s.customer.Name)
	}
}
```

One state with all fields is better than three separate ones: they can never contradict each other.

## Waiting for a pause while typing

The effect starts a timer after every change, and its cleanup stops the previous one:

<!-- given: func runSearch(q string) {} -->
<!-- given: var query ui.State[string] -->

```go
q := query.Get()
ui.UseEffect(ctx, "search", func() func() {
	timer := time.AfterFunc(300*time.Millisecond, func() { runSearch(q) })
	return func() { timer.Stop() }
}, ui.On(q))
```

`runSearch` is called on another goroutine there. That is fine for setting state.

## Saving data

Write to a temporary file first, so that a crash never leaves half a file:

```go
func saveJSON(file string, v any) error {
	b, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return err
	}
	if err := os.WriteFile(file+".new", b, 0o600); err != nil {
		return err
	}
	return os.Rename(file+".new", file)
}
```

Save in an effect that depends on a version, since documents usually contain slices and cannot be
compared:

<!-- given: type Document struct{ Version int; Lines []string } -->
<!-- given: var doc ui.State[Document] -->
<!-- given: var problem ui.State[string] -->

```go
d := doc.Get()
ui.UseEffect(ctx, "save", func() func() {
	if d.Version > 0 { // not directly after loading
		if err := saveJSON("document.json", d); err != nil {
			problem.Set("Not saved: " + err.Error())
		}
	}
	return nil
}, ui.On(d.Version))
```

`os.UserConfigDir` returns the right folder on each system. If the file cannot be read at the start,
say so and do not overwrite it. When decoding, use a fresh value: `json.Unmarshal` keeps old
values of fields that the file omits.

## Undo

If values are replaced and never modified, undo is a list of earlier values:

```go
type History[T any] struct {
	Now  T
	Past []T
}

func (h History[T]) Change(v T) History[T] {
	return History[T]{v, append(h.Past[:len(h.Past):len(h.Past)], h.Now)}
}

func (h History[T]) Undo() History[T] {
	n := len(h.Past)
	if n == 0 {
		return h
	}
	return History[T]{h.Past[n-1], h.Past[:n-1]}
}
```

The expression `s[:len(s):len(s)]` makes `append` copy instead of writing into an array that an
older value still uses.

[`examples/internal/kit`](../examples/internal/kit/kit.go) combines undo, saving and messages.

## A form with validation

For more than one field, use [`UseForm`](widgets/forms.md), or let greg write the form: `greg make:component LoginForm`. It also shows what went wrong while saving; see
[When it fails](widgets/forms.md#when-it-fails). With a single field, it is quickly done by hand:

Complain only after the first attempt to submit, and from then on immediately. Move the focus to
the first problem.

```go
func SignUp(ctx ui.Context, onDone func(email string)) ui.Node {
	email := ui.UseState(ctx, "email", "")
	tried := ui.UseState(ctx, "tried", false)
	field := ui.UseFocus(ctx, "field")

	problem := ""
	if !strings.Contains(email.Get(), "@") {
		problem = "Enter an email address"
	}
	submit := func() {
		tried.Set(true)
		if problem != "" {
			field.Focus()
			return
		}
		onDone(email.Get())
	}

	var note ui.Node
	if tried.Get() && problem != "" {
		note = ui.TextWithProps(ui.TextProps{CSSClasses: []string{"problem"}}, problem)
	}

	label := ui.Text("Email")
	emailField := ui.TextField(ui.TextFieldProps{
		Value:     email.Get(),
		OnChange:  email.Set,
		OnSubmit:  submit,
		Invalid:   note != nil,
		Handle:    field,
		AutoFocus: true,
	})
	signUpButton := ui.Button("Sign up", submit)

	return ui.ColumnWithProps(ui.StackProps{Gap: 8},
		label,
		emailField,
		note,
		signUpButton,
	)
}
```

## Asking for confirmation

Undo is usually better than a question. If you need one, this works with every backend: the button
turns into the question.

```go
type ConfirmProps struct {
	Text     string
	Question string
	OnYes    func()
}

func ConfirmButton(ctx ui.Context, p ConfirmProps) ui.Node {
	asking := ui.UseState(ctx, "asking", false)
	var question ui.Node
	if asking.Get() {
		question = ui.Popup(ui.PopupProps{
			CSSClasses: []string{"menu"},
			Gap:        4,
			OnDismiss:  func() { asking.Set(false) },
		},
			ui.ColumnWithProps(ui.StackProps{Gap: 8, Padding: 8},
				ui.Text(p.Question),
				ui.RowWithProps(ui.StackProps{Gap: 8, Justify: ui.JustifyEnd},
					ui.ButtonWithProps(ui.ButtonProps{
						Variant: ui.Ghost,
						Text:    "Cancel",
						OnClick: func() { asking.Set(false) },
					}),
					ui.ButtonWithProps(ui.ButtonProps{
						Variant: ui.Danger,
						Text:    p.Text,
						OnClick: func() { asking.Set(false); p.OnYes() },
					}),
				),
			),
		)
	}
	return ui.ButtonWithProps(ui.ButtonProps{
		Variant: ui.Secondary,
		Text:    p.Text,
		OnClick: func() { asking.Set(true) },
	},
		question,
	)
}
```

[`ShowMessage`](windows.md#native-dialogs) opens a dialog of the system instead, with the default backend.

## A message that disappears

The counter `ID` makes two equal messages in a row different, so that the timer starts again:

```go
type Message struct {
	ID   int
	Text string
}

func Toast(ctx ui.Context, message ui.State[Message]) ui.Node {
	m := message.Get()
	ui.UseEffect(ctx, "hide", func() func() {
		if m.Text == "" {
			return nil
		}
		t := time.AfterFunc(5*time.Second, func() {
			message.Update(func(now Message) Message {
				if now.ID == m.ID {
					now.Text = ""
				}
				return now
			})
		})
		return func() { t.Stop() }
	}, ui.On(m.ID))
	if m.Text == "" {
		return nil
	}
	return ui.Keyed(m.ID, ui.RowWithProps(ui.StackProps{CSSClasses: []string{"toast"}},
		ui.Text(m.Text),
	))
}
```

```scss
.toast {
  padding: 10px 14px;
  border-radius: var(--radius);
  background-color: var(--foreground);
  color: var(--background);
  animation: rise 180ms ease-out;
}

@keyframes rise {
  from { opacity: 0; transform: translateY(12px); }
}
```

Place it as the last child of the outer column, so that it appears at the bottom.

## A dropdown

```go
type DropdownProps struct {
	Options []string
	Value   string
	OnPick  func(string)
}

func Dropdown(ctx ui.Context, p DropdownProps) ui.Node {
	open := ui.UseState(ctx, "open", false)
	var menu ui.Node
	if open.Get() {
		var rows []ui.Node
		for _, o := range p.Options {
			var state ui.StyleState
			if o == p.Value {
				state = ui.StateSelected
			}
			rows = append(rows, ui.ButtonWithProps(ui.ButtonProps{
				Variant: ui.Ghost,
				Text:    o,
				State:   state,
				OnClick: func() { open.Set(false); p.OnPick(o) },
			}))
		}
		menu = ui.Popup(ui.PopupProps{
			CSSClasses: []string{"menu"},
			Gap:        4,
			MatchWidth: true,
			OnDismiss:  func() { open.Set(false) },
		}, rows...)
	}
	return ui.ButtonWithProps(ui.ButtonProps{
		Variant: ui.Outlined,
		Text:    p.Value + " ▼",
		OnClick: func() { open.Set(true) },
	},
		menu,
	)
}
```

The menu can be used with Tab and Enter. `Select` in
[`examples/internal/kit`](../examples/internal/kit/kit.go) adds the arrow keys.

## A tooltip

```go
type TooltipProps struct {
	Text  string
	Child ui.Node
}

func Tooltip(ctx ui.Context, p TooltipProps) ui.Node {
	over := ui.UseState(ctx, "over", false)
	var tip ui.Node
	if over.Get() {
		tip = ui.Popup(ui.PopupProps{
			CSSClasses: []string{"tooltip"},
			Placement:  ui.PlaceAbove,
			Gap:        6,
			Passive:    true,
		},
			ui.Text(p.Text),
		)
	}
	return ui.BoxWithProps(ui.BoxProps{
		OnPointerEnter: func(*ui.PointerEvent) { over.Set(true) },
		OnPointerLeave: func(*ui.PointerEvent) { over.Set(false) },
	},
		p.Child,
		tip,
	)
}
```

`Passive` matters: otherwise the tooltip would take the keyboard and the clicks.

## Pages and navigation

A page is a state and a `switch`:

<!-- given: func Inbox(ctx ui.Context) ui.Node { return nil } -->
<!-- given: func Archive(ctx ui.Context) ui.Node { return nil } -->

```go
page := ui.UseState(ctx, "page", "inbox")

var content ui.Node
switch page.Get() {
case "inbox":
	content = ui.Component(Inbox)
case "archive":
	content = ui.Component(Archive)
}
```

A page that is left loses its state, because it is removed. Keep what should survive, such as a
search text, in the component above.

## Sharing state in a larger application

Give the data a type with methods, hold it in one `State`, and pass that through context:

```go
type Store struct{ customers ui.State[[]Customer] }

func (s Store) All() []Customer { return s.customers.Get() }

func (s Store) Add(c Customer) {
	s.customers.Update(func(old []Customer) []Customer { return append(old[:len(old):len(old)], c) })
}

var storeContext = ui.NewContext("store", Store{})

func Root(ctx ui.Context) ui.Node {
	store := Store{ui.UseState(ctx, "customers", []Customer(nil))}
	return storeContext.Provide(store, ui.Component(CustomerList))
}

func CustomerList(ctx ui.Context) ui.Node {
	store := ui.UseContext(ctx, storeContext)
	var rows []ui.Node
	for _, c := range store.All() {
		rows = append(rows, ui.Text(c.Name))
	}
	return ui.Column(append(rows, ui.Button("Add", func() { store.Add(Customer{"Ada"}) }))...)
}
```

`Root` owns the state, so every change evaluates it and the components that it places. Use `Memo`
for the parts that do not depend on it. Keep the logic in functions without `ui`, like
[`examples/tasks/data.go`](../examples/tasks/data.go), and test them directly.

## Opening a web page

Every system has a program that opens addresses and files with the right application:

```go
// openWith opens a web address or a file with the program that the user prefers.
func openWith(target string) error {
	switch runtime.GOOS {
	case "darwin":
		return exec.Command("open", target).Start()
	case "windows":
		return exec.Command("rundll32", "url.dll,FileProtocolHandler", target).Start()
	}
	return exec.Command("xdg-open", target).Start()
}
```

```go
widgets.Link("Read the manual", func() { openWith("https://go.dev/doc") })
```

Only pass on what you trust. A text from the internet could be the path of a program.

## Letting the user choose the theme

Change the settings of one theme with its methods; that keeps it cheap:

```go
var theme = themes.Default()

func ModeSwitch(ctx ui.Context) ui.Node {
	return ui.Switch(ui.CheckProps{
		Label:   "Dark mode",
		Checked: ui.UseTheme(ctx).Dark,
		OnChange: func(dark bool) {
			if dark {
				theme.SetMode(ui.ThemeDark)
			} else {
				theme.SetMode(ui.ThemeLight)
			}
		},
	})
}
```

To change to an entirely different theme, make it once with `UseMemo` and wrap the application in a
`ThemeProvider`:

<!-- given: func App(ctx ui.Context) ui.Node { return nil } -->

```go
func Themed(ctx ui.Context) ui.Node {
	name := ui.UseState(ctx, "theme", "Default")
	current := ui.UseMemo(ctx, "current", func() *ui.Theme {
		for _, t := range themes.All() {
			if t.Name == name.Get() {
				return t.New()
			}
		}
		return themes.Default()
	}, ui.On(name.Get()))
	return ui.ThemeProvider(current,
		ui.BoxWithProps(ui.BoxProps{CSSClasses: []string{"window-background"}, Style: ui.Style{Grow: 1}}, ui.Component(App)),
	)
}
```

The window itself keeps the theme from `WindowOptions`. An element with the class `window-background` covers it with the
background of the current theme.

[`examples/internal/kit/look.go`](../examples/internal/kit/look.go) has a complete page of settings,
with a preview of each theme.

## Error reports from your users

On your computer, the terminal shows what went wrong. Your users start the application with a click, and nobody sees the message. `ui.OpenErrorReports` saves errors as text files instead, also those that end the application.

`reports.All` returns what was saved, also in earlier runs. So the application can ask after a crash, for example with a component like this:

```go
func LastErrors(ctx ui.Context, reports *ui.ErrorReports) ui.Node {
	list := ui.UseState(ctx, "list", []ui.ErrorReport(nil))
	ui.UseEffect(ctx, "read", func() func() {
		if all, err := reports.All(); err == nil {
			list.Set(all)
		}
		return nil
	}, ui.Once())
	window := ui.UseWindow(ctx)
	if len(list.Get()) == 0 {
		return nil
	}
	last := list.Get()[0]
	forget := func() {
		if err := reports.Clear(); err != nil {
			log.Print(err)
		}
		list.Set(nil)
	}
	return widgets.Card(
		ui.Text("Something went wrong on "+last.Time.Format("January 2 at 15:04")+". You can help to fix it."),
		widgets.SelectableText(last.Text),
		ui.Row(
			ui.Button("Copy", func() { window.WriteClipboard(last.Text) }),
			ui.Button("Delete", forget),
		),
	)
}
```

Open the reports at the beginning, and call this in `main`:

```go
func runWithReports() error {
	reports, err := ui.OpenErrorReports("") // a folder for this application; or name one
	if err != nil {
		log.Print(err) // the application works without reports, too
		return ui.Run(ui.WindowOptions{Title: "Notes"}, App)
	}
	defer reports.Close()
	return ui.Run(ui.WindowOptions{Title: "Notes", OnError: reports.Save}, func(ctx ui.Context) ui.Node {
		return ui.Column(ui.ComponentWithProps(LastErrors, reports), ui.Component(App))
	})
}
```

- **Nothing is sent.** What happens with a report is up to you and your users: they might copy it into an email, or you might send it to a server after they have agreed. Show it first, because the message of a panic can contain something private.
- `Crash` tells whether the error ended the application. A crash inside of the graphics driver, or a computer that is switched off, leaves no report.
- The same error is saved once in each run, and the folder keeps the latest 50.
- If you have an `OnError` already, call `reports.Save(err)` in it. It also writes to the log.

## Telling users about a new version

If you publish with GitHub, as in [the tutorial](tutorials/12-publishing.md#step-6-let-github-do-it), the application can ask there for the latest version. Put your own address and version here:

```go
const version = "1.0.0"

// newVersion returns the latest version and its page, or nothing if this is the latest one.
func newVersion() (name, page string, err error) {
	client := http.Client{Timeout: 10 * time.Second}
	r, err := client.Get("https://api.github.com/repos/you/notes/releases/latest")
	if err != nil {
		return "", "", err
	}
	defer r.Body.Close()
	if r.StatusCode != http.StatusOK {
		return "", "", fmt.Errorf("looking for a new version: %s", r.Status)
	}
	var latest struct {
		Tag  string `json:"tag_name"`
		Page string `json:"html_url"`
	}
	if err := json.NewDecoder(r.Body).Decode(&latest); err != nil {
		return "", "", err
	}
	if latest.Tag == "v"+version {
		return "", "", nil
	}
	return latest.Tag, latest.Page, nil
}

func NewVersion(ctx ui.Context) ui.Node {
	name, page := ui.UseState(ctx, "name", ""), ui.UseState(ctx, "page", "")
	ui.UseEffect(ctx, "look", func() func() {
		go func() {
			n, p, err := newVersion()
			if err != nil {
				log.Print(err) // no internet, for example; that is no reason to bother anybody
				return
			}
			page.Set(p)
			name.Set(n)
		}()
		return nil
	}, ui.Once())
	if name.Get() == "" {
		return nil
	}
	return ui.Row(
		ui.Text("Version "+name.Get()+" is available."),
		widgets.Link("Download", func() { openWith(page.Get()) }),
	)
}
```

Put `ui.Component(NewVersion)` at the top of your window. `openWith` is from [Opening a web page](#opening-a-web-page). The user downloads and installs the new version like the first one, and the data stays.

Some people do not want an application to use the internet by itself. You might ask first, or offer a button for it.

## Running only once

Some applications should not run twice, for example because both would write into the same file. With `OnStartedAgain`, a second start brings the window of the first one to the front, and ends at once:

<!-- given: func openFile(name string) {} -->

```go
func runOnlyOnce() error {
	return ui.Run(ui.WindowOptions{
		Title: "Notes",
		ID:    "com.example.notes", // the same as in greg.json
		OnStartedAgain: func(args []string) {
			if len(args) > 0 {
				openFile(args[0]) // such as: notes shopping.txt
			}
		},
	}, App)
}
```

The function gets the arguments of the second start, and may be empty. A file name without a folder refers to the folder of the second start, so it might not be found. It works for each user separately. `greg dev` starts your
application, too, so close an installed version of it before, or use another `ID` while you develop. With Wayland, the system may only mark the window as asking for attention, instead of showing it in front.

## A notification of the system

For something that the user should learn about while another application is in front. Inside of your window, [a toast](widgets/overlays.md) is better. Each system has a command for it:

```go
// notify shows a short message of the system.
func notify(title, text string) error {
	switch runtime.GOOS {
	case "darwin":
		return exec.Command("osascript", "-e", "on run a", "-e", "display notification (item 2 of a) with title (item 1 of a)", "-e", "end run", title, text).Run()
	case "windows":
		const script = `$t = [Windows.UI.Notifications.ToastNotificationManager, Windows.UI.Notifications, ContentType = WindowsRuntime]
$x = $t::GetTemplateContent(1)
$n = $x.GetElementsByTagName("text")
$n.Item(0).AppendChild($x.CreateTextNode($env:NOTIFY_TITLE)) > $null
$n.Item(1).AppendChild($x.CreateTextNode($env:NOTIFY_TEXT)) > $null
$app = "{1AC14E77-02E7-4E5D-B744-2EB1AE5198B7}\WindowsPowerShell\v1.0\powershell.exe"
$t::CreateToastNotifier($app).Show([Windows.UI.Notifications.ToastNotification]::new($x))`
		c := exec.Command("powershell", "-NoProfile", "-WindowStyle", "Hidden", "-Command", script)
		c.Env = append(os.Environ(), "NOTIFY_TITLE="+title, "NOTIFY_TEXT="+text)
		return c.Run()
	}
	return exec.Command("notify-send", "--", title, text).Run()
}
```

Call it in a goroutine, because it can take a second: `go notify("Backup", "All files are saved.")`. The message appears under the name of the program that shows it, such as *Script Editor* or *PowerShell*, and a click on it does not lead to your application. Notifications with your
own name and icon need an installed and signed application on macOS, and are not part of GoReactGUI.
