package greg

import (
	"bytes"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/mcisback/go-react-gui/internal/stylecompiler"
)

const stylesHelp = `
  build     compile .scss and .css files to Go; login-button.scss becomes the
            variable LoginButtonStyles in login_button_styles.go
  validate  report problems without writing anything
  watch     build, and build again after every change

Without files or folders, all stylesheets of the project are compiled. "greg dev", "greg run",
"greg build", "greg test" and "greg package" do that by themselves.

flags:
  -check          with build: write nothing, fail if generated files are out of date
  -sass path      use this Dart Sass executable instead of the included compiler
  -load-path dir  also search imported files here (can be repeated)`

type paths []string

func (p *paths) String() string     { return strings.Join(*p, ",") }
func (p *paths) Set(s string) error { *p = append(*p, s); return nil }

func (c *cli) styles(args []string) error {
	f := c.flags()
	check := f.Bool("check", false, "")
	var o stylecompiler.Options
	f.StringVar(&o.Sass, "sass", "", "")
	f.Var((*paths)(&o.LoadPaths), "load-path", "")
	args, err := parse(f, args)
	if err != nil {
		return err
	}
	if len(args) == 0 {
		return c.usagef("Say what to do: build, validate or watch.")
	}
	action, files := args[0], args[1:]
	if !c.former {
		if _, err := c.open(); err != nil {
			return err
		}
		for i := range files {
			files[i] = c.path(files[i])
		}
		for i := range o.LoadPaths {
			o.LoadPaths[i] = c.path(o.LoadPaths[i])
		}
	}
	if len(files) == 0 {
		files = []string{"."}
	}
	switch action {
	case "build":
		_, err := c.compile(files, o, *check, true)
		return err
	case "validate":
		_, err := c.compile(files, o, false, false)
		return err
	case "watch":
		return c.watchStyles(files, o)
	}
	return c.usagef("There is no \"styles %s\".", action)
}

var errNoStyles = errors.New("no stylesheets found")

// projectStyles compiles the stylesheets of the project, if there are any. It returns the
// stylesheets whose Go code changed.
func (c *cli) projectStyles() ([]string, error) {
	changed, err := c.compile([]string{"."}, stylecompiler.Options{}, false, true)
	if errors.Is(err, errNoStyles) {
		return nil, nil
	}
	return changed, err
}

// compile compiles all files, so that every problem is reported at once.
func (c *cli) compile(args []string, o stylecompiler.Options, check, write bool) (changed []string, err error) {
	files, err := stylecompiler.Find(args)
	if err != nil {
		return nil, err
	}
	if len(files) == 0 {
		return nil, errNoStyles
	}
	var errs []error
	for _, f := range files {
		sheet, err := stylecompiler.CompileFile(f, o)
		if err != nil {
			errs = append(errs, err)
			continue
		}
		if !write {
			fmt.Fprintf(c.out, "%s: ok, %d rules\n", f, len(sheet.Rules))
			continue
		}
		// The result must not depend on the folder in which the tool runs.
		sheet.Name = filepath.Base(f)
		t := stylecompiler.TargetOf(f)
		code, err := stylecompiler.Generate(t.Package, t.Variable, sheet)
		if err != nil {
			errs = append(errs, fmt.Errorf("%s: %w", f, err))
			continue
		}
		have, err := os.ReadFile(t.File)
		if err == nil && bytes.Equal(content(have), content(code)) {
			continue
		}
		if check {
			errs = append(errs, fmt.Errorf("%s is out of date; run \"greg styles build\"", t.File))
			continue
		}
		if err := os.WriteFile(t.File, code, 0o644); err != nil {
			errs = append(errs, err)
			continue
		}
		changed = append(changed, f)
		fmt.Fprintf(c.out, "%s -> %s\n", f, t.File)
	}
	return changed, errors.Join(errs...)
}

// content returns generated code without the first line, which names the tool. It says nothing
// about whether the code is up to date.
func content(code []byte) []byte {
	_, rest, _ := bytes.Cut(bytes.ReplaceAll(code, []byte("\r\n"), []byte("\n")), []byte("\n"))
	return rest
}

// watchStyles looks for changes a few times per second, which works on every file system.
func (c *cli) watchStyles(args []string, o stylecompiler.Options) error {
	var last string
	for {
		var state strings.Builder
		for _, root := range append(append([]string{}, args...), o.LoadPaths...) {
			filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
				if err == nil && !d.IsDir() && isStyle(p) {
					if i, err := d.Info(); err == nil {
						fmt.Fprintln(&state, p, i.ModTime().UnixNano(), i.Size())
					}
				}
				return nil
			})
		}
		if s := state.String(); s != last {
			last = s
			if _, err := c.compile(args, o, false, true); err != nil {
				fmt.Fprintln(c.errs, err)
			} else {
				fmt.Fprintln(c.out, time.Now().Format("15:04:05"), "styles are up to date")
			}
		}
		time.Sleep(300 * time.Millisecond)
	}
}

func isStyle(name string) bool {
	return strings.HasSuffix(name, ".scss") || strings.HasSuffix(name, ".css")
}
