// Package tutorial follows the instructions of a tutorial like a reader does. Comments, which are not
// visible to readers, say what a block of code is for:
//
//	<!-- run -->                    the commands below are typed into a terminal
//	<!-- file: app.go -->           the code below is the new content of this file
//	<!-- check -->                  here, everything has to compile and all tests have to pass
//	<!-- check: code -->            here, everything has to compile
//	<!-- shot: name 600x400 -->     here, a picture is taken
package tutorial

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
)

// Shot is a picture of the application at some point of the tutorial.
type Shot struct{ Name, Width, Height, Actions string }

// Options says how to follow a tutorial.
type Options struct {
	Greg      string // the program
	Framework string // the folder with the source code of GoReactGUI
	Folder    string // where to work
	// Check is called instead of running the tests, if it is set.
	Check func(dir string) error
	// Take takes a picture of the project in the folder.
	Take func(dir string, s Shot) error
}

var steps = regexp.MustCompile("(?ms)^<!-- (run|file|check|shot)(?:: (.*?))? -->\\n(?:```(\\w+)\\n(.*?)^```)?")

// Follow does what a tutorial says.
func Follow(page string, o Options) error {
	page = strings.ReplaceAll(page, "\r\n", "\n")
	dir := o.Folder
	run := func(name string, args ...string) error {
		cmd := exec.Command(name, args...)
		cmd.Dir = dir
		cmd.Env = append(os.Environ(), "NO_COLOR=1")
		if out, err := cmd.CombinedOutput(); err != nil {
			return fmt.Errorf("%s %s: %w\n%s", filepath.Base(name), strings.Join(args, " "), err, out)
		}
		return nil
	}
	check := func(tests bool) error {
		if o.Check != nil {
			return o.Check(dir)
		}
		if out, err := exec.Command("gofmt", "-l", dir).CombinedOutput(); err != nil || len(out) > 0 {
			return fmt.Errorf("not formatted: %v %s", err, out)
		}
		if err := errors.Join(run(o.Greg, "styles", "build"), run("go", "vet", "./..."), run("go", "vet", "-tags", "dev", ".")); err != nil || !tests {
			return err
		}
		return run(o.Greg, "test")
	}
	for i, m := range steps.FindAllStringSubmatch(page, -1) {
		kind, argument, code := m[1], m[2], m[4]
		fail := func(err error) error { return fmt.Errorf("step %d (%s %s): %w", i+1, kind, argument, err) }
		switch kind {
		case "run":
			for line := range strings.Lines(code) {
				line, _, _ = strings.Cut(line, "#")
				words := strings.Fields(line)
				if len(words) == 0 {
					continue
				}
				switch words[0] {
				case "cd":
					dir = filepath.Join(dir, words[1])
				case "greg":
					args := words[1:]
					if args[0] == "new" {
						args = append(args, "-framework", o.Framework, "-no-git")
					}
					if err := run(o.Greg, args...); err != nil {
						return fail(err)
					}
				default:
					return fail(fmt.Errorf("unknown command %s", words[0]))
				}
			}
		case "file":
			if code == "" {
				return fail(errors.New("no code below"))
			}
			file := filepath.Join(dir, filepath.FromSlash(argument))
			if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
				return fail(err)
			}
			if err := os.WriteFile(file, []byte(code), 0o644); err != nil {
				return fail(err)
			}
		case "check":
			if err := check(argument != "code"); err != nil {
				return fail(err)
			}
		case "shot":
			if o.Take == nil {
				continue
			}
			name, rest, _ := strings.Cut(argument, " ")
			size, actions, _ := strings.Cut(rest, " ")
			width, height, _ := strings.Cut(size, "x")
			if err := o.Take(dir, Shot{name, width, height, actions}); err != nil {
				return fail(err)
			}
		}
	}
	return nil
}
