// Goreactgui is the development tool of GoReactGUI. It packages applications with their icon:
//
//	goreactgui package [flags] [package]    build an application that can be installed
//
// and compiles stylesheets to Go code:
//
//	goreactgui styles build [paths]      compile; the default path is "."
//	goreactgui styles build --check      fail if the generated files are out of date
//	goreactgui styles validate [paths]   only report problems
//	goreactgui styles watch [paths]      compile again after every change
//
// Finished applications do not need it.
package main

import (
	"bytes"
	"errors"
	"flag"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/mcisback/go-react-gui/internal/packager"
	"github.com/mcisback/go-react-gui/internal/stylecompiler"
)

const stylesUsage = `usage: goreactgui styles build|validate|watch [flags] [files or folders]

  build     compile .scss and .css files to Go; login-button.scss becomes the
            variable LoginButtonStyles in login_button_styles.go
  validate  report problems without writing anything
  watch     build, and build again after every change

flags:
  -check          with build: write nothing, fail if generated files are out of date
  -sass path      use this Dart Sass executable instead of the included compiler
  -load-path dir  also search imported files here (can be repeated)
`

const packageUsage = `usage: goreactgui package [flags] [package]

Builds the program in the current folder, or in the given one, as an application with an icon:
Name.app for macOS, Name.exe for Windows, or a folder with a menu entry and install.sh for Linux.

flags:
  -name text      the name that users see, such as "My Notes"
  -icon file      a PNG or JPEG image, best with 1024 x 1024 pixels; the default is icon.png in
                  the folder of the program, or else the logo of GoReactGUI
  -id text        identifies the application, such as com.example.notes; it should never change
  -version text   up to three numbers; the default is 1.0.0
  -os text        darwin (macOS), windows or linux; the default is this system
  -arch text      amd64 or arm64; the default is that of this computer
  -o folder       where to put the result; the default is dist
  -tags list      for go build
  -ldflags text   additional ones for go build
`

const usage = stylesUsage + "\n" + packageUsage

type paths []string

func (p *paths) String() string     { return strings.Join(*p, ",") }
func (p *paths) Set(s string) error { *p = append(*p, s); return nil }

func main() {
	if len(os.Args) > 1 && os.Args[1] == "package" {
		pack(os.Args[2:])
		return
	}
	if len(os.Args) < 3 || os.Args[1] != "styles" {
		fmt.Fprint(os.Stderr, usage)
		os.Exit(2)
	}
	flags := flag.NewFlagSet("styles", flag.ExitOnError)
	flags.Usage = func() { fmt.Fprint(os.Stderr, stylesUsage) }
	check := flags.Bool("check", false, "")
	var o stylecompiler.Options
	flags.StringVar(&o.Sass, "sass", "", "")
	flags.Var((*paths)(&o.LoadPaths), "load-path", "")
	flags.Parse(os.Args[3:])
	args := flags.Args()
	if len(args) == 0 {
		args = []string{"."}
	}

	var err error
	switch os.Args[2] {
	case "build":
		err = build(args, o, *check, true)
	case "validate":
		err = build(args, o, false, false)
	case "watch":
		err = watch(args, o)
	default:
		fmt.Fprint(os.Stderr, usage)
		os.Exit(2)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

// pack builds an application that can be installed.
func pack(args []string) {
	var o packager.Options
	flags := flag.NewFlagSet("package", flag.ExitOnError)
	flags.Usage = func() { fmt.Fprint(os.Stderr, packageUsage) }
	flags.StringVar(&o.Name, "name", "", "")
	flags.StringVar(&o.Icon, "icon", "", "")
	flags.StringVar(&o.ID, "id", "", "")
	flags.StringVar(&o.Version, "version", "", "")
	flags.StringVar(&o.OS, "os", "", "")
	flags.StringVar(&o.Arch, "arch", "", "")
	flags.StringVar(&o.Output, "o", "", "")
	flags.StringVar(&o.Tags, "tags", "", "")
	flags.StringVar(&o.LDFlags, "ldflags", "", "")
	flags.Parse(args)
	if flags.NArg() > 1 {
		flags.Usage() // probably a flag after the package
		os.Exit(2)
	}
	if o.Package = flags.Arg(0); o.Package == "" {
		o.Package = "."
	}
	result, err := packager.Build(o)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	fmt.Println(result)
}

// build compiles all files, so that every problem is reported at once.
func build(args []string, o stylecompiler.Options, check, write bool) error {
	files, err := stylecompiler.Find(args)
	if err != nil {
		return err
	}
	if len(files) == 0 {
		return errors.New("no stylesheets found")
	}
	var errs []error
	for _, f := range files {
		sheet, err := stylecompiler.CompileFile(f, o)
		if err != nil {
			errs = append(errs, err)
			continue
		}
		if !write {
			fmt.Printf("%s: ok, %d rules\n", f, len(sheet.Rules))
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
		if err == nil && bytes.Equal(have, code) {
			continue
		}
		if check {
			errs = append(errs, fmt.Errorf("%s is out of date; run \"goreactgui styles build\"", t.File))
			continue
		}
		if err := os.WriteFile(t.File, code, 0o644); err != nil {
			errs = append(errs, err)
			continue
		}
		fmt.Printf("%s -> %s\n", f, t.File)
	}
	return errors.Join(errs...)
}

// watch looks for changes a few times per second, which works on every file system.
func watch(args []string, o stylecompiler.Options) error {
	var last string
	for {
		var state strings.Builder
		for _, root := range append(append([]string{}, args...), o.LoadPaths...) {
			filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
				if err == nil && !d.IsDir() && (strings.HasSuffix(p, ".scss") || strings.HasSuffix(p, ".css")) {
					if i, err := d.Info(); err == nil {
						fmt.Fprintln(&state, p, i.ModTime().UnixNano(), i.Size())
					}
				}
				return nil
			})
		}
		if s := state.String(); s != last {
			last = s
			if err := build(args, o, false, true); err != nil {
				fmt.Fprintln(os.Stderr, err)
			} else {
				fmt.Println(time.Now().Format("15:04:05"), "styles are up to date")
			}
		}
		time.Sleep(300 * time.Millisecond)
	}
}
