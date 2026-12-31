package devstyles

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/mcisback/go-react-gui/backend"
	"github.com/mcisback/go-react-gui/backend/headless"
	"github.com/mcisback/go-react-gui/internal/override"
	"github.com/mcisback/go-react-gui/internal/trace"
)

// "greg drive" starts the application with this variable. It contains the commands as JSON, or "-" if they come from the
// standard input.
const driveName = "GREG_DRIVE"

func init() {
	commands := os.Getenv(driveName)
	if commands == "" {
		return
	}
	asJSON := os.Getenv(driveName+"_JSON") != ""
	if asJSON {
		override.Trace = trace.JSON(os.Stdout)
	} else {
		override.Trace = trace.Text(os.Stdout, os.Getenv(driveName+"_COLOR") != "")
	}
	override.Backend = headless.New(func(w *headless.Window) {
		d := &driver{main: w, json: asJSON, out: os.Stdout}
		if !d.run(commands, os.Stdin) {
			os.Exit(1)
		}
	})
}

// driver uses an application like a person would.
type driver struct {
	main *headless.Window
	json bool
	out  io.Writer
}

func (d *driver) run(commands string, in io.Reader) (ok bool) {
	d.settle()
	if commands != "-" {
		var list []string
		if err := json.Unmarshal([]byte(commands), &list); err != nil {
			d.problem(err)
			return false
		}
		for _, line := range list {
			if err := d.do(line); err != nil {
				d.problem(fmt.Errorf("%s: %w", line, err))
				return false
			}
		}
		if len(list) == 0 || !strings.HasPrefix(list[len(list)-1], "screen") {
			d.screen()
		}
		return true
	}
	ok = true
	for lines := bufio.NewScanner(in); lines.Scan(); {
		line := strings.TrimSpace(lines.Text())
		if line == "quit" || line == "exit" {
			break
		}
		if err := d.do(line); err != nil {
			d.problem(err) // the user can try again
			ok = false
		} else {
			ok = true
		}
	}
	return ok
}

func (d *driver) say(kind, text string) {
	if d.json {
		json.NewEncoder(d.out).Encode(map[string]string{"kind": kind, "value": text})
		return
	}
	fmt.Fprintln(d.out, text)
}

func (d *driver) problem(err error) {
	if d.json {
		d.say("problem", err.Error())
		return
	}
	d.say("", "problem: "+err.Error())
}

// windows returns all open windows, the innermost popup first.
func (d *driver) windows() (out []*headless.Window) {
	var visit func(w *headless.Window)
	visit = func(w *headless.Window) {
		out = append(out, w)
		for _, c := range w.Windows {
			visit(c)
		}
	}
	visit(d.main)
	slices.Reverse(out)
	return out
}

func (d *driver) screen() {
	var b strings.Builder
	all := d.windows()
	slices.Reverse(all)
	for i, w := range all {
		switch {
		case w.Options.Popup:
		case i == 0:
			fmt.Fprintf(&b, "window %q\n", w.Title)
		default:
			fmt.Fprintf(&b, "another window %q\n", w.Title)
		}
		for line := range strings.Lines(w.Outline()) {
			b.WriteString("  " + line)
		}
	}
	for _, w := range all {
		for _, m := range w.Messages {
			fmt.Fprintf(&b, "message of the system %q %q; answer with: choose %q\n", m.Title, m.Text, m.Buttons)
		}
		for range w.Files {
			b.WriteString("dialog of the system for files; answer with: choose \"/path/to/file\"\n")
		}
	}
	d.say("screen", strings.TrimRight(b.String(), "\n"))
}

// settle shows frames until everything has happened that needs no waiting, and all animations have ended.
func (d *driver) settle() {
	for range 30 {
		d.main.Advance(200 * time.Millisecond)
		if !slices.ContainsFunc(d.windows(), (*headless.Window).Woken) {
			return
		}
	}
}

func (d *driver) find(text string) (w *headless.Window, x, y float64, err error) {
	for _, w := range d.windows() {
		if x, y, ok := w.Locate(text); ok {
			return w, x, y, nil
		}
	}
	return nil, 0, 0, fmt.Errorf("%q is not on screen. There is: %s", text, d.main.Text())
}

func (d *driver) visible(text string) bool { _, _, _, err := d.find(text); return err == nil }

const driveCommands = "click, double, right, hover, fill, type, key, drag, drop, choose, wait, gone, size, screen, quit"

func (d *driver) do(line string) error {
	words, err := split(line)
	if err != nil || len(words) == 0 {
		return err
	}
	if d.json {
		d.say("command", line)
	} else {
		d.say("", "\n> "+line)
	}
	command, args := words[0], words[1:]
	need := func(n int, usage string) error {
		if len(args) < n {
			return errors.New("write it like this: " + usage)
		}
		return nil
	}
	text := strings.Join(args, " ")
	defer d.settle()
	at := func(text string, do func(w *headless.Window, x, y float64)) error {
		w, x, y, err := d.find(text)
		if err == nil {
			do(w, x, y)
		}
		return err
	}
	on := func(usage string, do func(w *headless.Window, x, y float64)) error {
		if err := need(1, usage); err != nil {
			return err
		}
		return at(text, do)
	}
	switch command {
	case "click":
		return on(`click "Save"`, func(w *headless.Window, x, y float64) { w.ClickAt(x, y) })
	case "double":
		return on(`double "Row"`, func(w *headless.Window, x, y float64) { w.ClickAt(x, y); w.ClickAt(x, y) })
	case "right":
		return on(`right "Row"`, func(w *headless.Window, x, y float64) {
			w.Move(x, y)
			w.Frame(backend.Event{Kind: backend.EventPointerButton, Button: backend.ButtonSecondary, Down: true})
			w.Frame(backend.Event{Kind: backend.EventPointerButton, Button: backend.ButtonSecondary})
		})
	case "hover":
		return on(`hover "Save"`, func(w *headless.Window, x, y float64) { w.Move(x, y) })
	case "fill":
		if err := need(2, `fill "Email" "ada@example.com"`); err != nil {
			return err
		}
		return at(args[0], func(w *headless.Window, x, y float64) {
			w.ClickAt(x, y)
			mod := backend.ModControl
			if !mod.Primary() {
				mod = backend.ModMeta
			}
			w.Press(backend.KeyA, mod)
			w.Type(strings.Join(args[1:], " "))
		})
	case "type":
		if err := need(1, `type "some text"`); err != nil {
			return err
		}
		d.focused().Type(text)
	case "key":
		if err := need(1, "key Ctrl+S"); err != nil {
			return err
		}
		for _, name := range args {
			k, mods, err := parseKey(name)
			if err != nil {
				return err
			}
			d.focused().Press(k, mods)
		}
	case "drag":
		i := slices.Index(args, "to")
		if i < 1 || i == len(args)-1 {
			return errors.New(`write it like this: drag "One" to "Two"`)
		}
		w, x, y, err := d.find(strings.Join(args[:i], " "))
		if err != nil {
			return err
		}
		_, x2, y2, err := d.find(strings.Join(args[i+1:], " "))
		if err != nil {
			return err
		}
		w.Drag(x, y, x2, y2)
	case "drop":
		i := slices.Index(args, "on")
		if i < 1 || i == len(args)-1 {
			return errors.New(`write it like this: drop "/tmp/a.png" on "Drop files here"`)
		}
		return at(strings.Join(args[i+1:], " "), func(w *headless.Window, x, y float64) { w.DropFiles(x, y, args[:i]...) })
	case "choose": // answers the dialogs of the system
		for _, w := range d.windows() {
			if len(w.Files) > 0 {
				w.Files[0].Done(args, nil)
				return nil
			}
			if len(w.Messages) > 0 {
				m := w.Messages[0]
				i := slices.Index(m.Buttons, text)
				if i < 0 && len(m.Buttons) > 0 {
					return fmt.Errorf("the buttons are %q", m.Buttons)
				}
				m.Done(max(i, 0), nil)
				return nil
			}
		}
		return errors.New("no dialog of the system is open")
	case "wait", "gone":
		if err := need(1, command+` "Saved" 5`); err != nil {
			return err
		}
		limit := 5.0
		if n := len(args); n > 1 {
			if s, err := strconv.ParseFloat(args[n-1], 64); err == nil {
				limit, args = s, args[:n-1]
			}
		}
		text = strings.Join(args, " ")
		for end := time.Now().Add(time.Duration(limit * float64(time.Second))); d.visible(text) == (command == "gone"); {
			if time.Now().After(end) {
				if command == "gone" {
					return fmt.Errorf("%q is still on screen after %v seconds", text, limit)
				}
				_, _, _, err := d.find(text)
				return fmt.Errorf("waited %v seconds: %w", limit, err)
			}
			time.Sleep(10 * time.Millisecond)
			d.settle()
		}
	case "size":
		w, err1 := strconv.Atoi(strings.Join(args[:min(1, len(args))], ""))
		h, err2 := strconv.Atoi(strings.Join(args[min(1, len(args)):], ""))
		if err1 != nil || err2 != nil {
			return errors.New("write it like this: size 800 600")
		}
		d.main.SetSize(w, h)
	case "screen":
		d.settle()
		d.screen()
	default:
		return fmt.Errorf("unknown command %q; there are: %s", command, driveCommands)
	}
	return nil
}

// focused returns the window that gets the keyboard: the innermost popup that is open, or else the last window.
func (d *driver) focused() *headless.Window {
	for _, w := range d.windows() {
		if !w.Options.Passive {
			return w
		}
	}
	return d.main
}

func parseKey(s string) (k backend.Key, mods backend.Modifiers, err error) {
	parts := strings.Split(s, "+")
	for _, p := range parts[:len(parts)-1] {
		switch strings.ToLower(p) {
		case "shift":
			mods |= backend.ModShift
		case "ctrl", "control":
			mods |= backend.ModControl
		case "alt", "option":
			mods |= backend.ModAlt
		case "meta", "cmd", "command", "win":
			mods |= backend.ModMeta
		case "primary": // Ctrl, or ⌘ on macOS
			if mods |= backend.ModControl; !mods.Primary() {
				mods = mods&^backend.ModControl | backend.ModMeta
			}
		default:
			return 0, 0, fmt.Errorf("there is no modifier %q", p)
		}
	}
	name := parts[len(parts)-1]
	if k = backend.KeyByName(name); k == backend.KeyUnknown {
		return 0, 0, fmt.Errorf("there is no key %q; examples are Enter, Escape, Tab, Left, F2, A and 1", name)
	}
	return k, mods, nil
}

// split separates words. Those with spaces are in quotes.
func split(line string) (words []string, err error) {
	for line = strings.TrimSpace(line); line != ""; line = strings.TrimSpace(line) {
		if q := line[0]; q == '"' || q == '\'' {
			end := strings.IndexByte(line[1:], q)
			if end < 0 {
				return nil, fmt.Errorf("a %c is missing at the end of %s", q, line)
			}
			words = append(words, line[1:end+1])
			line = line[end+2:]
			continue
		}
		word, rest, _ := strings.Cut(line, " ")
		words, line = append(words, word), rest
	}
	return words, nil
}
