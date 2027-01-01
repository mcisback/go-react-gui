package greg

import (
	"errors"
	"fmt"
	"image"
	"os"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/mcisback/go-react-gui/icons"
	"github.com/mcisback/go-react-gui/internal/appicon"
	"github.com/mcisback/go-react-gui/internal/stylecompiler"
)

func (c *cli) themes(args []string) error {
	if len(args) > 0 {
		return c.usagef("Unknown argument %q.", args[0])
	}
	names, calls := 0, 0
	for _, t := range builtinThemes {
		names, calls = max(names, len(t.name)), max(calls, len("themes."+t.call))
	}
	for _, t := range builtinThemes {
		fmt.Fprintf(c.out, "  %s  %-*s  %s\n", c.paint(c.out, green, fmt.Sprintf("%-*s", names, t.name)), calls, "themes."+t.call, t.about)
	}
	c.note("\nChange it in styles/theme.go, or make your own with \"greg make:theme Midnight -base macos\".")
	return nil
}

func (c *cli) icons(args []string) error {
	count := 0
	for _, i := range icons.All() {
		match := true
		for _, a := range args {
			match = match && strings.Contains(strings.ToLower(i.Name), strings.ToLower(a))
		}
		if match {
			count++
			fmt.Fprintf(c.out, "  icons.%s\n", i.Name)
		}
	}
	if count == 0 {
		return errors.New("no icon has a name like that; \"greg icons\" lists all")
	}
	c.note("\nui.Icon(ui.IconProps{Icon: icons.Search, Size: 20})")
	return nil
}

const iconHelp = `
  greg icon ~/Pictures/logo.png

The image becomes icon.png next to main.go, from which the application and its packages take their
icon. PNG and JPEG are possible, best with 1024 x 1024 pixels. All other sizes are made from it.`

func (c *cli) icon(args []string) error {
	args, err := parse(c.flags(), args)
	if err != nil {
		return err
	}
	if len(args) != 1 {
		return c.usagef("Name one image.")
	}
	p, err := c.open()
	if err != nil {
		return err
	}
	data, err := os.ReadFile(c.path(args[0]))
	if err != nil {
		return err
	}
	img, err := appicon.Decode(data)
	if err != nil {
		return err
	}
	size := img.Bounds().Dx()
	if size > 1024 {
		img = appicon.Scale(img, 1024)
	}
	file := filepath.Join(p.Main, "icon.png")
	if p.Icon != "" {
		file = p.Icon
	}
	if err := os.WriteFile(file, appicon.PNG(img), 0o644); err != nil {
		return err
	}
	c.done("wrote", fmt.Sprintf("%s (%s)", file, dimensions(img)))
	if size < 512 {
		c.note("The image is small. On displays with a high resolution, the icon will look blurred.")
	}
	files, _ := filepath.Glob(filepath.Join(p.Main, "*.go"))
	for _, f := range files {
		if code, err := os.ReadFile(f); err == nil && strings.Contains(string(code), "icon.png") {
			return nil
		}
	}
	c.note("Packages use it. To see it with \"greg dev\", too, add it to main.go:\n\n    //go:embed icon.png\n    var icon []byte\n\nand Icon: icon to ui.WindowOptions.")
	return nil
}

func dimensions(img image.Image) string {
	return fmt.Sprintf("%d x %d", img.Bounds().Dx(), img.Bounds().Dy())
}

func (c *cli) printVersion([]string) error {
	fmt.Fprintf(c.out, "greg %s (%s, %s/%s)\n", c.version(), runtime.Version(), runtime.GOOS, runtime.GOARCH)
	if p, err := locate(c.from); err == nil && p.framework != "" {
		fmt.Fprintf(c.out, "GoReactGUI %s in this project\n", p.uses())
		if text := outdated(p, published()); text != "" {
			fmt.Fprintf(c.out, "\n%s\n", text)
			if text := misplaced(); text != "" {
				fmt.Fprintln(c.out, text)
			}
		}
	}
	return nil
}

func (p *project) uses() string {
	if p.replaced {
		return "from a local folder"
	}
	return p.framework
}

const doctorHelp = `
Checks the installation of Go, the libraries that windows need on Linux, and, inside of a project,
its settings, versions, stylesheets, icon and code. Nothing is changed.`

func (c *cli) doctor(args []string) error {
	if len(args) > 0 {
		return c.usagef("Unknown argument %q.", args[0])
	}
	failed := false
	report := func(color, what, format string, args ...any) {
		failed = failed || color == red
		fmt.Fprintf(c.out, "  %s %s\n", c.paint(c.out, color, fmt.Sprintf("%-8s", what)), fmt.Sprintf(format, args...))
	}
	ok := func(format string, args ...any) { report(green, "ok", format, args...) }
	warn := func(format string, args ...any) { report(amber, "warning", format, args...) }
	bad := func(format string, args ...any) { report(red, "problem", format, args...) }

	ok("greg %s", c.version())
	version, err := goOutput(".", "env", "GOVERSION")
	switch {
	case err != nil:
		bad("%v", err)
		return exitError(1)
	case olderThan(version, 25):
		bad("%s is installed, but GoReactGUI needs Go 1.25 or newer: https://go.dev/dl", version)
	default:
		ok("Go: %s", version)
	}
	if runtime.GOOS == "linux" {
		if missing := missingLibraries(); len(missing) > 0 {
			warn("windows may not open: %s not found\n           on Debian and Ubuntu: sudo apt-get install %s", strings.Join(missing, ", "), linuxPackages)
		} else {
			ok("graphics libraries")
		}
		if os.Getenv("DISPLAY") == "" && os.Getenv("WAYLAND_DISPLAY") == "" {
			warn("there is no display here, so windows cannot open; tests work without one")
		}
	}

	p, err := locate(c.from)
	if err != nil {
		if strings.Contains(err.Error(), "there is no project here") {
			c.note("\nThis is not the folder of a project, so there is nothing more to check.")
		} else {
			bad("%v", err)
		}
		return result(failed)
	}
	c.root = p.root
	if err := os.Chdir(p.root); err != nil {
		return err
	}
	switch {
	case p.framework == "":
		bad("the module %s does not use GoReactGUI: go get %s/ui", p.module, framework)
		return result(true)
	case p.tool || p.module == framework:
		ok("the project %s uses GoReactGUI %s", p.module, p.uses())
	default:
		ok("the project %s uses GoReactGUI %s", p.module, p.uses())
		if p.replaced || p.framework != published() {
			warn("the project does not say which version of greg it needs: greg upgrade")
		}
	}
	if text := outdated(p, published()); text != "" {
		warn("%s", strings.ReplaceAll(text, "\n", "\n         "))
		if text := misplaced(); text != "" {
			warn("%s", strings.ReplaceAll(text, "\n", "\n         "))
		}
	}
	if !p.replaced {
		if newer, err := goOutput(".", "list", "-m", "-u", "-f", "{{with .Update}}{{.Version}}{{end}}", framework); err == nil && newer != "" {
			warn("GoReactGUI %s is available: greg upgrade", newer)
		}
	}
	file := filepath.Join(p.Main, "icon.png")
	if p.Icon != "" {
		file = p.Icon
	}
	if data, err := os.ReadFile(file); err != nil {
		if p.Icon != "" {
			bad("the icon of greg.json: %v", err)
		} else {
			warn("there is no icon.png, so packages show the logo of GoReactGUI: greg icon my-icon.png")
		}
	} else if img, err := appicon.Decode(data); err != nil {
		bad("%s: %v", file, err)
	} else if img.Bounds().Dx() < 512 {
		warn("%s has only %s pixels", file, dimensions(img))
	} else {
		ok("icon")
	}
	if _, err := c.compile([]string{"."}, stylecompiler.Options{}, true, true); err == nil {
		ok("stylesheets")
	} else if !errors.Is(err, errNoStyles) {
		bad("%v", err)
	}
	if out, err := goOutput(".", "vet", "./..."); err != nil {
		bad("the code: %v%s", err, out)
	} else {
		ok("code")
	}
	return result(failed)
}

func result(failed bool) error {
	if failed {
		return exitError(1)
	}
	return nil
}

// olderThan reports whether a version such as go1.26.1 is before Go 1.minor.
func olderThan(version string, minor int) bool {
	var have int
	if n, _ := fmt.Sscanf(version, "go1.%d", &have); n != 1 {
		return false // a development version
	}
	return have < minor
}

const linuxPackages = "libgl1 libegl1 libx11-6 libxcursor1 libxext6 libxi6 libxinerama1 libxrandr2 libxrender1 libxkbcommon0"

// missingLibraries looks for the libraries of the desktop where distributions put them.
func missingLibraries() (missing []string) {
	folders := []string{"/usr/lib", "/usr/lib64", "/lib", "/lib64", "/usr/local/lib"}
	more, _ := filepath.Glob("/usr/lib/*-linux-gnu*")
	folders = append(folders, more...)
	folders = append(folders, filepath.SplitList(os.Getenv("LD_LIBRARY_PATH"))...)
	has := func(names ...string) bool {
		for _, f := range folders {
			for _, n := range names {
				if _, err := os.Stat(filepath.Join(f, n)); err == nil {
					return true
				}
			}
		}
		return false
	}
	if !has("libGL.so.1", "libEGL.so.1") {
		missing = append(missing, "libGL.so.1")
	}
	if !has("libX11.so.6", "libwayland-client.so.0") {
		missing = append(missing, "libX11.so.6")
	}
	return missing
}

const upgradeHelp = `
  greg upgrade           to the latest version
  greg upgrade v0.14.0   to this one

Changes go.mod, and compiles the stylesheets with the new version. If something has a new name
there, it changes that in your code, too. The changelog tells what is new:
https://github.com/mcisback/go-react-gui/blob/main/CHANGELOG.md`

func (c *cli) upgrade(args []string) error {
	args, err := parse(c.flags(), args)
	if err != nil {
		return err
	}
	if len(args) > 1 {
		return c.usagef("Give one version.")
	}
	version := "upgrade" // the latest one, but never an older one than now
	if len(args) == 1 {
		version = args[0]
	}
	p, err := c.open()
	if err != nil {
		return err
	}
	switch {
	case p.module == framework:
		return fmt.Errorf("%s is the folder of GoReactGUI itself, not of an application.\nGo to the folder of your application first, for example: cd ../my-app", p.root)
	case p.framework == "":
		return fmt.Errorf("the module %s in %s does not use GoReactGUI", p.module, p.root)
	case p.replaced:
		return errors.New("the project uses GoReactGUI from a local folder; remove the replace line from go.mod first")
	}
	if err := c.goRun(".", "get", framework+"/ui@"+version); err != nil {
		return err
	}
	now, err := locate(p.root)
	if err != nil {
		return err
	}
	if now.framework != p.framework && p.tool || !p.tool {
		// Older versions of the framework have no greg.
		if err := c.goRun(".", "get", "-tool", toolPath+"@"+now.framework); err != nil {
			return err
		}
	}
	if err := c.goRun(".", "mod", "tidy"); err != nil {
		return err
	}
	// The new version compiles the stylesheets, not this one.
	if _, err := goOutput(".", "tool", toolPath, "styles", "build"); err != nil && !strings.Contains(err.Error(), errNoStyles.Error()) {
		return err
	}
	if newer(now.framework, published()) {
		// This version cannot know everything that has another name in a newer one.
		if err := c.handOver(now, []string{"upgrade", now.framework}); !errors.Is(err, errDone) {
			return err
		}
	} else if err := c.updateCode("."); err != nil {
		return err
	}
	if os.Getenv(delegated) != "" {
		return nil // the version that has asked reports the rest
	}
	if now.framework == p.framework {
		fmt.Fprintf(c.out, "The project uses GoReactGUI %s already.\n", p.framework)
	} else {
		fmt.Fprintf(c.out, "GoReactGUI %s -> %s\n", p.framework, now.framework)
	}
	return c.updateTool(now)
}
