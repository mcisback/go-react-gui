package greg

import (
	"cmp"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/mcisback/go-react-gui/internal/packager"
)

// goBuild compiles the application of the project.
func (c *cli) goBuild(p *project, to, tags, ldflags string, env ...string) error {
	args := []string{"build", "-tags", tags, "-o", to}
	if ldflags != "" {
		args = append(args, "-trimpath", "-ldflags", ldflags)
	}
	cmd := exec.Command("go", append(args, "--", p.Main)...)
	cmd.Env = append(os.Environ(), env...)
	cmd.Stdout, cmd.Stderr = c.errs, c.errs
	if err := cmd.Run(); err != nil {
		return goError(fmt.Errorf("the application does not compile"), "")
	}
	return nil
}

const runHelp = `
Compiles the stylesheets and starts the application once. Arguments after -- are for the
application: greg run -- -verbose

flags:
  -tags list   for go build`

func (c *cli) run(args []string) error {
	f := c.flags()
	tags := f.String("tags", "", "")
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
	if err := c.goBuild(p, file, *tags, ""); err != nil {
		return err
	}
	return c.foreground(exec.Command(file, program...))
}

func suffix(goos string) string {
	if goos == "windows" {
		return ".exe"
	}
	return ""
}

const buildHelp = `
The result is a single file in the folder bin. For an application with an icon that can be
installed, use "greg package".

flags:
  -os text        darwin (macOS), windows or linux; the default is this system
  -arch text      amd64 or arm64; the default is that of this computer
  -o file         where to put the result
  -tags list      for go build
  -ldflags text   additional ones for go build`

func (c *cli) build(args []string) error {
	f := c.flags()
	goos, arch := f.String("os", runtime.GOOS, ""), f.String("arch", runtime.GOARCH, "")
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
	if _, err := c.projectStyles(); err != nil {
		return err
	}
	file := filepath.Join("bin", p.program()+suffix(*goos))
	if *to != "" {
		file = c.path(*to)
	}
	all := "-s -w"
	if *goos == "windows" {
		all += " -H windowsgui" // no console
	}
	if err := c.goBuild(p, file, *tags, strings.TrimSpace(all+" "+*ldflags), packager.Target(*goos, *arch)...); err != nil {
		return err
	}
	info, err := os.Stat(file)
	if err != nil {
		return err
	}
	c.done("built", fmt.Sprintf("%s (%s/%s, %.1f MB)", file, *goos, *arch, float64(info.Size())/1e6))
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

const packageHelp = `
Makes an application with an icon: Name.app for macOS, Name.exe for Windows, or a folder with a
menu entry and install.sh for Linux. All of them can be made on any system. Name, identifier,
version and icon come from greg.json, unless they are given here.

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
  -ldflags text   additional ones for go build`

func (c *cli) pack(args []string) error {
	var o packager.Options
	f := c.flags()
	f.StringVar(&o.Name, "name", "", "")
	f.StringVar(&o.Icon, "icon", "", "")
	f.StringVar(&o.ID, "id", "", "")
	f.StringVar(&o.Version, "version", "", "")
	f.StringVar(&o.OS, "os", "", "")
	f.StringVar(&o.Arch, "arch", "", "")
	f.StringVar(&o.Output, "o", "", "")
	f.StringVar(&o.Tags, "tags", "", "")
	f.StringVar(&o.LDFlags, "ldflags", "", "")
	rest, err := parse(f, args)
	if err != nil {
		return err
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
	result, err := packager.Build(o)
	if err != nil {
		return err
	}
	fmt.Fprintln(c.out, result)
	return nil
}
