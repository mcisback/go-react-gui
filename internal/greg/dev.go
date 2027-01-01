package greg

import (
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"strings"
	"syscall"
	"time"

	"github.com/mcisback/go-react-gui/internal/packager"
	"github.com/mcisback/go-react-gui/internal/stylecompiler"
)

const devHelp = `
Starts the application and looks for changes:

  - Changes of the stylesheets listed in dev.go appear at once. The application keeps its state.
  - After changes of Go code and embedded files, it is compiled and started again, without taking
    the focus from your editor. If the code does not compile, the last version keeps running.

It ends when you close the window or press Ctrl+C. The build tag "dev" is set, so files that
begin with "//go:build dev" are only part of the application here. Arguments after -- are for
the application.

flags:
  -inspector   open a second window with all components and elements. Point at one in your
               application to see its box, and click to see everything about it and change it live
  -trace       show what happens while you use it: clicks, the functions that handle them, and
               what they change; -trace=json as lines of JSON, -trace=file.jsonl in a file
  -tags list   more tags for go build`

// restarted tells the application that "greg dev" started it again; see ui.Run.
const restarted = "GREG_RESTARTED"

// stamp changes when a file does.
type stamp struct {
	time time.Time
	size int64
}

// watcher notices changes in the project by looking at all files a few times per second, which
// works on every file system.
type watcher struct {
	embedded map[string]bool // files that are part of the application but no Go code
	files    map[string]stamp
}

// scan returns the current state of everything that matters.
func (w *watcher) scan() map[string]stamp {
	files := map[string]stamp{}
	filepath.WalkDir(".", func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return nil // removed at this moment
		}
		name := d.Name()
		if d.IsDir() {
			if path != "." && (strings.HasPrefix(name, ".") || name == "node_modules" || path == "bin" || path == "dist") {
				return filepath.SkipDir
			}
			return nil
		}
		code := strings.HasSuffix(name, ".go") && !strings.HasSuffix(name, "_test.go")
		if code || isStyle(name) || path == "go.mod" || path == "go.sum" || w.embedded[path] {
			if i, err := d.Info(); err == nil {
				files[path] = stamp{i.ModTime(), i.Size()}
			}
		}
		return nil
	})
	return files
}

// changes returns the files that are new, different or gone since the last call.
func (w *watcher) changes() []string {
	now := w.scan()
	if w.files != nil && !maps.Equal(now, w.files) {
		// Editors write in several steps. Wait until there is quiet.
		for {
			time.Sleep(60 * time.Millisecond)
			next := w.scan()
			if maps.Equal(next, now) {
				break
			}
			now = next
		}
	}
	var changed []string
	for path, s := range now {
		if old, ok := w.files[path]; !ok || old != s {
			changed = append(changed, path)
		}
	}
	for path := range w.files {
		if _, ok := now[path]; !ok {
			changed = append(changed, path)
		}
	}
	w.files = now
	slices.Sort(changed)
	return changed
}

// embeds finds the files that Go code includes with go:embed.
func (w *watcher) embeds(root string) {
	out, err := goOutput(".", "list", "-e", "-tags", "dev", "-f", "{{range .EmbedFiles}}{{$.Dir}}{{\"\\t\"}}{{.}}{{\"\\n\"}}{{end}}", "./...")
	if err != nil {
		return // reported when compiling
	}
	w.embedded = map[string]bool{}
	for line := range strings.Lines(out) {
		dir, name, _ := strings.Cut(strings.TrimSpace(line), "\t")
		for _, base := range []string{root, real(root)} {
			if path, err := filepath.Rel(base, filepath.Join(dir, name)); err == nil && filepath.IsLocal(path) {
				w.embedded[path] = true
			}
		}
	}
}

func real(path string) string {
	if r, err := filepath.EvalSymlinks(path); err == nil {
		return r
	}
	return path
}

// expect notes the current state of files that the tool wrote or just learned about. Changes that
// the user makes in the meantime are still noticed.
func (w *watcher) expect(files ...string) {
	for _, path := range files {
		if i, err := os.Stat(path); err == nil {
			w.files[path] = stamp{i.ModTime(), i.Size()}
		}
	}
}

var (
	devTag    = regexp.MustCompile(`(?m)^//go:build .*\bdev\b`)
	stylePath = regexp.MustCompile(`"([^"\n]+\.s?css)"`)
)

// live returns the stylesheets that the running application reloads by itself: those that a file
// with the build tag dev mentions.
func live(main string) map[string]bool {
	found := map[string]bool{}
	files, _ := filepath.Glob(filepath.Join(main, "*.go"))
	for _, f := range files {
		if data, err := os.ReadFile(f); err == nil && devTag.Match(data) {
			for _, m := range stylePath.FindAllSubmatch(data, -1) {
				found[filepath.FromSlash(string(m[1]))] = true
			}
		}
	}
	return found
}

// process is the running application.
type process struct {
	cmd    *exec.Cmd
	file   string
	ended  chan struct{}
	result error
}

func (c *cli) start(file string, again bool, args, env []string) (*process, error) {
	p := &process{cmd: exec.Command(file, args...), file: file, ended: make(chan struct{})}
	p.cmd.Stdin, p.cmd.Stdout, p.cmd.Stderr = os.Stdin, c.out, c.errs
	p.cmd.Env = append(os.Environ(), env...)
	if again {
		p.cmd.Env = append(p.cmd.Env, restarted+"=1")
	}
	if err := p.cmd.Start(); err != nil {
		return nil, err
	}
	go func() {
		p.result = p.cmd.Wait()
		close(p.ended)
	}()
	return p, nil
}

func (p *process) stop() {
	if p == nil {
		return
	}
	if runtime.GOOS == "windows" || p.cmd.Process.Signal(syscall.SIGTERM) != nil {
		p.cmd.Process.Kill()
	}
	select {
	case <-p.ended:
	case <-time.After(2 * time.Second):
		p.cmd.Process.Kill()
		<-p.ended
	}
	os.Remove(p.file)
}

func (c *cli) dev(args []string) error {
	f := c.flags()
	tags, inspect := f.String("tags", "", ""), f.Bool("inspector", false, "")
	var trace traceFlag
	f.Var(&trace, "trace", "")
	own, program, _ := cut(args)
	if rest, err := parse(f, own); err != nil {
		return err
	} else if len(rest) > 0 {
		return c.usagef("Put -- before the arguments of the application: greg dev -- %s", strings.Join(rest, " "))
	}
	p, err := c.open()
	if err != nil {
		return err
	}
	temp, err := os.MkdirTemp("", "greg-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(temp)
	interrupted := make(chan os.Signal, 1)
	signal.Notify(interrupted, os.Interrupt, syscall.SIGTERM)
	defer signal.Stop(interrupted)
	all, env, overlay := strings.Trim("dev,"+*tags, ","), trace.env(c), ""
	if *inspect {
		var more []string
		if overlay, more, err = c.inspector(p, temp); err != nil {
			return err
		}
		all, env = all+","+packager.InspectorTag, append(env, more...)
	} else if err := packager.CheckTags(all); err != nil {
		return err
	}

	var app *process
	defer func() { app.stop() }()
	w := &watcher{}
	number := 0
	update := func(first bool) {
		begin := time.Now()
		number++
		// A running program cannot be replaced on Windows.
		file := filepath.Join(temp, fmt.Sprint(number), p.program()+suffix(runtime.GOOS))
		if err := c.goBuildWith(p, file, all, "", overlay); err != nil {
			c.say(red, "%v; waiting for changes", err)
			return
		}
		app.stop()
		if app, err = c.start(file, !first, program, env); err != nil {
			c.say(red, "%v", err)
			app = nil
			return
		}
		what := "started"
		if !first {
			what = "started again"
		}
		c.say(green, "%s after %.1f s", what, time.Since(begin).Seconds())
	}

	broken := false  // the stylesheets have mistakes
	pending := false // code changed in the meantime
	w.embeds(c.root)
	if _, err := c.projectStyles(); err != nil {
		fmt.Fprintln(c.errs, err)
		c.say(red, "mistakes in stylesheets; waiting for changes")
		broken = true
	}
	w.changes()
	if !broken {
		update(true)
	}
	tick := time.NewTicker(250 * time.Millisecond)
	defer tick.Stop()
	for {
		var ended chan struct{}
		if app != nil {
			ended = app.ended
		}
		select {
		case <-interrupted:
			return nil
		case <-ended:
			result := app.result
			os.Remove(app.file)
			app = nil
			if result == nil {
				return nil // the user closed the window
			}
			var exit *exec.ExitError
			if errors.As(result, &exit) && exit.ExitCode() == 0 {
				return nil
			}
			c.say(red, "the application ended: %v; waiting for changes", result)
			continue
		case <-tick.C:
		}
		changed := w.changes()
		if len(changed) == 0 {
			continue
		}
		code, styles := false, false
		for _, path := range changed {
			if isStyle(path) {
				styles = true
			} else {
				code = true
			}
		}
		if styles || broken {
			sheets, err := c.projectStyles()
			if err != nil {
				fmt.Fprintln(c.errs, err)
				c.say(red, "mistakes in stylesheets; waiting for changes")
				broken, pending = true, pending || code
				continue
			}
			reloaded := live(p.Main)
			for _, s := range sheets {
				code = code || !reloaded[s]
				w.expect(stylecompiler.TargetOf(s).File)
			}
			code = code || pending || app == nil
			broken, pending = false, false
			if !code {
				c.say(green, "styles applied")
				continue
			}
		}
		if code {
			update(number == 0)
			before := w.embedded
			w.embeds(c.root)
			for path := range w.embedded {
				if !before[path] {
					w.expect(path)
				}
			}
		}
	}
}

// say prints a message with the time, to tell it from the output of the application.
func (c *cli) say(color, format string, args ...any) {
	fmt.Fprintf(c.out, "%s %s\n", c.paint(c.out, gray, time.Now().Format("15:04:05")), c.paint(c.out, color, fmt.Sprintf(format, args...)))
}
