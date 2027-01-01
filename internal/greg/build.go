package greg

import (
	"bytes"
	"cmp"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/mcisback/go-react-gui/internal/packager"
)

// goBuild compiles the application of the project.
func (c *cli) goBuild(p *project, to, tags, ldflags string, env ...string) error {
	if err := packager.CheckTags(tags); err != nil {
		return err
	}
	return c.goBuildWith(p, to, tags, ldflags, "", env...)
}

// goBuildWith is like goBuild, but takes an overlay of addPackage.
func (c *cli) goBuildWith(p *project, to, tags, ldflags, overlay string, env ...string) error {
	args := []string{"build", "-tags", tags, "-o", to}
	if overlay != "" {
		args = append(args, "-overlay", overlay)
	}
	if ldflags != "" {
		args = append(args, "-trimpath", "-ldflags", ldflags)
	}
	cmd := exec.Command("go", append(args, "--", p.Main)...)
	cmd.Env = append(os.Environ(), env...)
	var problems bytes.Buffer
	cmd.Stdout = io.MultiWriter(c.errs, &problems)
	cmd.Stderr = cmd.Stdout
	if err := cmd.Run(); err != nil {
		if hint := renameHint(problems.String(), p); hint != "" {
			fmt.Fprintf(c.errs, "\n%s\n", hint)
		}
		return goError(fmt.Errorf("the application does not compile"), "")
	}
	return nil
}

const runHelp = `
Compiles the stylesheets and starts the application once. Arguments after -- are for the
application: greg run -- -verbose

flags:
  -inspector   open a second window with all components and elements. Point at one in your
               application to see its box, and click to see everything about it and change it live
  -trace       show what happens while you use it: clicks, the functions that handle them, and
               what they change; -trace=json as lines of JSON, -trace=file.jsonl in a file
  -tags list   for go build`

func (c *cli) run(args []string) error {
	f := c.flags()
	tags, inspect := f.String("tags", "", ""), f.Bool("inspector", false, "")
	var trace traceFlag
	f.Var(&trace, "trace", "")
	own, program, _ := cut(args)
	if rest, err := parse(f, own); err != nil {
		return err
	} else if len(rest) > 0 {
		return c.usagef("Put -- before the arguments of the application: greg run -- %s", strings.Join(rest, " "))
	}
	p, err := c.open()
	if err != nil {
		return err
	}
	if _, err := c.projectStyles(); err != nil {
		return err
	}
	temp, err := os.MkdirTemp("", "greg-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(temp)
	file := filepath.Join(temp, p.program()+suffix(runtime.GOOS))
	all, env, overlay := *tags, trace.env(c), ""
	if *inspect {
		var more []string
		if overlay, more, err = c.inspector(p, temp); err != nil {
			return err
		}
		all, env = strings.Trim(all+","+packager.InspectorTag, ","), append(env, more...)
	} else if err := packager.CheckTags(all); err != nil {
		return err
	}
	if err := c.goBuildWith(p, file, all, "", overlay); err != nil {
		return err
	}
	cmd := exec.Command(file, program...)
	cmd.Env = append(os.Environ(), env...)
	return c.foreground(cmd)
}

func suffix(goos string) string {
	if goos == "windows" {
		return ".exe"
	}
	return ""
}

var buildHelp = `
  greg build                                   for this computer, in bin/
  greg build -target windows                   for another one, in bin/windows/
  greg build -target macos,windows,linux       for several

The result is a single file. For an application with an icon that can be installed, use
"greg package".

flags:
` + targetsHelp() + `
  -o file         where to put the result; a folder if there are several targets
  -tags list      for go build
  -ldflags text   additional ones for go build
  -os, -arch      a target in the words of Go, such as -os linux -arch arm64`

// product is what to make for a target, and where.
type product struct {
	name string // of the target, or "" for the one that -os and -arch say
	goos string
	arch string
}

// outputs returns what the flags -target, -os and -arch ask for.
func (c *cli) outputs(names, goos, arch string) ([]product, error) {
	if names == "" {
		return []product{{"", cmp.Or(goos, runtime.GOOS), cmp.Or(arch, runtime.GOARCH)}}, nil
	}
	if goos != "" || arch != "" {
		return nil, c.usagef("Use either -target, or -os and -arch.")
	}
	chosen, err := c.chosenTargets(names)
	var out []product
	for _, t := range chosen {
		out = append(out, product{t.name, t.goos, t.arch})
	}
	return out, err
}

func (c *cli) build(args []string) error {
	f := c.flags()
	names, goos, arch := f.String("target", "", ""), f.String("os", "", ""), f.String("arch", "", "")
	to, tags, ldflags := f.String("o", "", ""), f.String("tags", "", ""), f.String("ldflags", "", "")
	if rest, err := parse(f, args); err != nil {
		return err
	} else if len(rest) > 0 {
		return c.usagef("Unknown argument %q.", rest[0])
	}
	p, err := c.open()
	if err != nil {
		return err
	}
	outputs, err := c.outputs(*names, *goos, *arch)
	if err != nil {
		return err
	}
	if _, err := c.projectStyles(); err != nil {
		return err
	}
	for _, o := range outputs {
		program := p.program() + suffix(o.goos)
		file := filepath.Join("bin", o.name, program)
		if *to != "" {
			if file = c.path(*to); len(outputs) > 1 {
				file = filepath.Join(file, o.name, program)
			}
		}
		all := "-s -w"
		if o.goos == "windows" {
			all += " -H windowsgui" // no console
		}
		if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
			return err
		}
		if err := packager.Compile(o.goos, o.arch, file, func(to string, env []string) error {
			return c.goBuild(p, to, *tags, strings.TrimSpace(all+" "+*ldflags), env...)
		}); err != nil {
			return err
		}
		info, err := os.Stat(file)
		if err != nil {
			return err
		}
		c.done("built", fmt.Sprintf("%s (%s/%s, %.1f MB)", file, o.goos, o.arch, float64(info.Size())/1e6))
	}
	return nil
}

const testHelp = `
Compiles the stylesheets and runs "go test" for the whole project. The arguments are those of
go test: greg test -v -run Counter`

func (c *cli) test(args []string) error {
	if _, err := c.open(); err != nil {
		return err
	}
	if _, err := c.projectStyles(); err != nil {
		return err
	}
	packages := false
	for _, a := range args {
		packages = packages || strings.HasPrefix(a, "./") || a == "."
	}
	all := append([]string{"test"}, args...)
	if !packages {
		all = append(all, "./...")
	}
	return c.foreground(exec.Command("go", all...))
}

var packageHelp = `
  greg package                                 for this computer, in dist/
  greg package -target macos,windows,linux     for others, in dist/macos/ and so on

Makes an application with an icon: Name.app for macOS, Name.exe for Windows, or a folder with a
menu entry and install.sh for Linux. All of them can be made on any system. Name, identifier,
version and icon come from greg.json, unless they are given here.

flags:
` + targetsHelp() + `
  -name text      the name that users see, such as "My Notes"
  -icon file      a PNG or JPEG image, best with 1024 x 1024 pixels; the default is icon.png in
                  the folder of the program, or else the logo of GoReactGUI
  -id text        identifies the application, such as com.example.notes; it should never change
  -version text   up to three numbers; the default is 1.0.0
  -installer      make an installer, too: a setup program for Windows, which needs the free
                  program NSIS, or a .deb for Linux. There is none for macOS
  -keep           with -installer: use the package that is there already, such as a signed one
  -o folder       where to put the result; the default is dist
  -tags list      for go build
  -ldflags text   additional ones for go build
  -os, -arch      a target in the words of Go, such as -os linux -arch arm64`

func (c *cli) pack(args []string) error {
	var o packager.Options
	f := c.flags()
	f.StringVar(&o.Name, "name", "", "")
	f.StringVar(&o.Icon, "icon", "", "")
	f.StringVar(&o.ID, "id", "", "")
	f.StringVar(&o.Version, "version", "", "")
	names := f.String("target", "", "")
	f.StringVar(&o.OS, "os", "", "")
	f.StringVar(&o.Arch, "arch", "", "")
	f.StringVar(&o.Output, "o", "", "")
	f.StringVar(&o.Tags, "tags", "", "")
	f.StringVar(&o.LDFlags, "ldflags", "", "")
	installer, keep := f.Bool("installer", false, ""), f.Bool("keep", false, "")
	rest, err := parse(f, args)
	if err != nil {
		return err
	}
	if *keep && !*installer {
		return c.usagef("-keep is only for -installer.")
	}
	if len(rest) > 1 {
		return c.usagef("Only one application can be packaged at a time.")
	}
	if !c.former {
		p, err := c.open()
		if err != nil {
			return err
		}
		for _, file := range []*string{&o.Icon, &o.Output} {
			if *file != "" {
				*file = c.path(*file)
			}
		}
		o.Package = p.Main
		if len(rest) == 1 {
			o.Package = "./" + filepath.ToSlash(c.path(rest[0]))
		} else {
			o.Name, o.ID = cmp.Or(o.Name, p.Name), cmp.Or(o.ID, p.ID)
			o.Version, o.Icon = cmp.Or(o.Version, p.Version), cmp.Or(o.Icon, p.Icon)
		}
		if _, err := c.projectStyles(); err != nil {
			return err
		}
	} else if o.Package = "."; len(rest) == 1 {
		o.Package = rest[0]
	}
	outputs, err := c.outputs(*names, o.OS, o.Arch)
	if err != nil {
		return err
	}
	folder := cmp.Or(o.Output, "dist")
	for _, t := range outputs {
		o.OS, o.Arch, o.Output = t.goos, t.arch, filepath.Join(folder, t.name)
		if !*keep {
			result, err := packager.Build(o)
			if err != nil {
				return err
			}
			fmt.Fprintln(c.out, result)
		}
		if *installer && (o.OS != "darwin" || len(outputs) == 1) {
			result, err := packager.Installer(o)
			if err != nil {
				return err
			}
			fmt.Fprintln(c.out, result)
		}
	}
	return nil
}
