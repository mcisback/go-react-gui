# 7. Loading data

Data from the internet, from a database or from a large file takes time. This tutorial shows how to load it **without freezing the window**, what to show meanwhile, and what to do when it fails or when the user has
changed their mind. The application shows information about projects on GitHub.

<img src="../images/tutorials/github-found.png" width="620" alt="A search field above a card with the numbers of a project">

- [Step 1: the project](#step-1-the-project)
- [Step 2: ask the server](#step-2-ask-the-server)
- [Step 3: how not to do it](#step-3-how-not-to-do-it)
- [Step 4: in the background](#step-4-in-the-background)
- [Step 5: a test without the internet](#step-5-a-test-without-the-internet)
- [Step 6: other kinds of work](#step-6-other-kinds-of-work)

## Step 1: the project

<!-- run -->
```sh
greg new Projects -template blank
cd Projects
```

```sh
greg dev
```

## Step 2: ask the server

This is plain Go and has nothing to do with windows. Create `github.go`:

<!-- file: github.go -->
```go
package main

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
)

// server is a variable so that tests can use another one.
var server = "https://api.github.com"

// Project is what GitHub knows about a project.
type Project struct {
	Name        string `json:"full_name"`
	Description string `json:"description"`
	Language    string `json:"language"`
	Stars       int    `json:"stargazers_count"`
	Forks       int    `json:"forks_count"`
	Issues      int    `json:"open_issues_count"`
}

// fetch asks for a project such as "golang/go". It stops when the context is canceled.
func fetch(ctx context.Context, name string) (Project, error) {
	var p Project
	if strings.Count(name, "/") != 1 {
		return p, fmt.Errorf("%q must look like golang/go", name)
	}
	request, err := http.NewRequestWithContext(ctx, "GET", server+"/repos/"+name, nil)
	if err != nil {
		return p, err
	}
	response, err := http.DefaultClient.Do(request)
	if err != nil {
		return p, fmt.Errorf("the server cannot be reached: %w", err)
	}
	defer response.Body.Close()
	switch response.StatusCode {
	case http.StatusOK:
		return p, json.NewDecoder(response.Body).Decode(&p)
	case http.StatusNotFound:
		return p, fmt.Errorf("there is no project %s", name)
	}
	return p, fmt.Errorf("the server answered: %s", response.Status)
}
```

## Step 3: how not to do it

The first idea could be this:

<!-- given: type Project struct{} -->
<!-- given: func fetch(ctx context.Context, name string) (Project, error) { return Project{}, nil } -->
<!-- given: var project ui.State[Project] -->

```go
search := func() {
	p, _ := fetch(context.Background(), "golang/go") // takes a second, or ten
	project.Set(p)
}
```

It works, but as long as the server does not answer, **the window is frozen**: no button reacts, nothing moves. The reason is that everything about the interface happens one after the other, on the *UI thread*. While it
waits for the server, it cannot do anything else.

The rule: **whatever may take longer than a few milliseconds belongs on a goroutine.** In Go, that is one word: `go`.

## Step 4: in the background

Starting a goroutine is easy. The rest needs some thought. What if the user searches for something else before the answer has arrived? Then the old answer must not appear. An **effect** solves all of that at once. Replace `app.go`:

<!-- file: app.go -->
```go
package main

import (
	"context"
	"fmt"
	"strings"

	"github.com/mcisback/go-react-gui/icons"
	"github.com/mcisback/go-react-gui/ui"
	"github.com/mcisback/go-react-gui/widgets"
)

// answer is what we know about the project at the moment.
type answer struct {
	loading bool
	project Project
	err     error
}

// App is the whole content of the window.
func App(ctx ui.Context) ui.Node {
	text := ui.UseState(ctx, "text", "golang/go") // in the field
	name := ui.UseState(ctx, "name", "golang/go") // what to load
	attempt := ui.UseState(ctx, "attempt", 0)
	result := ui.UseState(ctx, "result", answer{loading: true})

	ui.UseEffect(ctx, "load", func() func() {
		c, cancel := context.WithCancel(context.Background())
		result.Set(answer{loading: true})
		go func() {
			p, err := fetch(c, name.Get())
			if c.Err() == nil { // still wanted
				result.Set(answer{project: p, err: err})
			}
		}()
		return cancel
	}, ui.On(name.Get(), attempt.Get()))

	search := func() { name.Set(strings.TrimSpace(text.Get())) }
	again := func() { attempt.Set(attempt.Get() + 1) }

	field := widgets.Input(widgets.InputProps{
		Value:     text.Bind(),
		OnSubmit:  search,
		Icon:      icons.Search,
		AutoFocus: true,
		Style:     ui.Style{Grow: 1},
	})
	showButton := ui.Button("Show", search)

	return ui.ColumnWithProps(ui.StackProps{CSSClasses: []string{"app"}, Grow: 1},
		ui.RowWithProps(ui.StackProps{Gap: 8}, field, showButton),
		show(result.Get(), again),
	)
}

// show turns the answer into a part of the interface.
func show(a answer, again func()) ui.Node {
	switch {
	case a.loading:
		return widgets.Card(
			widgets.Skeleton(ui.Px(180), 22),
			widgets.SkeletonText(3),
		)
	case a.err != nil:
		return widgets.Alert(widgets.AlertProps{
			Tone:  widgets.Danger,
			Title: "That did not work",
			Text:  a.err.Error(),
			Action: ui.ButtonWithProps(ui.ButtonProps{
				Text:    "Try again",
				Variant: ui.Outlined,
				OnClick: again,
			}),
		})
	}
	p := a.project

	description := widgets.Paragraph(p.Description)
	stars := widgets.StatCard(widgets.StatCardProps{
		Label: "Stars",
		Value: fmt.Sprint(p.Stars),
		Icon:  icons.Star,
	})
	forks := widgets.StatCard(widgets.StatCardProps{
		Label: "Forks",
		Value: fmt.Sprint(p.Forks),
		Icon:  icons.Copy,
	})
	issues := widgets.StatCard(widgets.StatCardProps{
		Label: "Open issues",
		Value: fmt.Sprint(p.Issues),
		Icon:  icons.AlertCircle,
	})

	return widgets.CardWithProps(widgets.CardProps{
		Title:       p.Name,
		Description: p.Language,
		Icon:        icons.Code,
	},
		description,
		ui.GridWithProps(ui.GridProps{Columns: 3, Gap: 12},
			stars,
			forks,
			issues,
		),
	)
}
```

<!-- file: styles/app.scss -->
```scss
.app { padding: 24px; gap: 16px; }
```

<!-- check: code -->
<!-- shot: github-found 620x380 wait=2500 -->

Read the effect slowly. It is a pattern that you can use again and again:

1. **When?** `ui.On(name.Get(), attempt.Get())` at the end: at the beginning, and whenever one of the two has changed. *Try again* only increases a number, and so starts it again.
2. **`go func() { … }()`** does the slow part on another goroutine. Meanwhile, the window works as usual.
3. **`result.Set(…)`** may be called from any goroutine. GoReactGUI takes care that everything is updated in the right place.
4. **`return cancel`**: what an effect returns is called *before it runs the next time*, and when the component disappears. Here, it cancels the request. An old answer therefore never replaces a newer one.

And **one state for everything**: loading, project and error are in one value, `answer`. With three separate states, there would be moments in which they contradict each other, such as an error next to an old project.

`show` has a branch for each of the three cases. Never leave out the one for errors: the network *will* fail one day.

## Step 5: a test without the internet

Tests should not depend on a real server. Go has a small one for tests:

<!-- file: app_test.go -->
```go
package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/mcisback/go-react-gui/backend/headless"
	"github.com/mcisback/go-react-gui/ui"

	"projects/styles"
)

func TestProjects(t *testing.T) {
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/repos/golang/go" {
			http.NotFound(w, r)
			return
		}
		fmt.Fprint(w, `{"full_name": "golang/go", "stargazers_count": 4711}`)
	}))
	defer s.Close()
	server = s.URL

	b := headless.New(func(w *headless.Window) {
		// The answer arrives at some time from another goroutine.
		waitFor := func(text string) {
			t.Helper()
			for end := time.Now().Add(5 * time.Second); time.Now().Before(end); time.Sleep(5 * time.Millisecond) {
				if w.Frame(); strings.Contains(w.Text(), text) {
					return
				}
			}
			t.Errorf("%q did not appear: %q", text, w.Text())
		}
		waitFor("4711")
		w.Type("nonsense") // replaces the text, which is selected
		w.Press(ui.KeyEnter, 0)
		waitFor("must look like golang/go")
	})
	if err := ui.Run(ui.WindowOptions{Backend: b, Theme: styles.Theme}, App); err != nil {
		t.Fatal(err)
	}
}
```

<!-- check -->

## Step 6: other kinds of work

**Something that a button starts.** Without an effect, because it should only happen once per click:

<!-- given: func upload() error { return nil } -->

```go
saving := ui.UseState(ctx, "saving", false)
toasts := widgets.UseToasts(ctx)

save := func() {
	saving.Set(true)
	go func() {
		err := upload()
		saving.Set(false)
		if err != nil {
			toasts.Show(widgets.Toast{Tone: widgets.Danger, Text: err.Error()})
		}
	}()
}
return widgets.ActionButton(widgets.ActionButtonProps{
	Text:    "Save",
	Loading: saving.Get(),
	OnClick: save,
})
```

`Loading` shows that something is going on, and prevents a second click.

**Progress.** Report it from the goroutine, but not a thousand times per second:

```go
progress := ui.UseState(ctx, "progress", 0.0)
work := func() {
	go func() {
		for i := range 100 {
			time.Sleep(20 * time.Millisecond) // a part of the work
			progress.Set(float64(i+1) / 100)
		}
	}()
}
return ui.ColumnWithProps(ui.StackProps{Gap: 8},
	ui.Button("Start", work),
	widgets.ProgressBar(widgets.ProgressBarProps{Value: progress.Get()}),
)
```

**Something regular**, such as a clock or new messages. The effect starts a ticker, and stops it at the end:

```go
now := ui.UseState(ctx, "now", time.Now())
ui.UseEffect(ctx, "clock", func() func() {
	ticker := time.NewTicker(time.Second)
	done := make(chan bool)
	go func() {
		for {
			select {
			case t := <-ticker.C:
				now.Set(t)
			case <-done:
				return
			}
		}
	}()
	return func() { ticker.Stop(); close(done) }
}, ui.Once())
return ui.Text(now.Get().Format("15:04:05"))
```

**Methods of the window**, such as `SetTitle`, belong to the UI thread. From a goroutine, use `ui.Dispatch(ctx, func() { … })`.

## What you have learned

- Slow work belongs on a **goroutine**. States can be set from there.
- An **effect** starts loading when something changes, and cancels it when it is no longer wanted.
- Loading, result and error belong together, in **one state**.
- `Skeleton`, `Alert` and `Loading` show what is going on.

More about it: [Goroutines](../components.md#goroutines) and the recipe [Loading data](../recipes.md#loading-data). Next: [Several windows](08-several-windows.md).
