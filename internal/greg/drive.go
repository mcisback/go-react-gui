package greg

import (
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
)

// traceFlag is a flag that can stand alone: -trace, -trace=json or -trace=file.jsonl.
type traceFlag string

func (t *traceFlag) String() string   { return string(*t) }
func (t *traceFlag) IsBoolFlag() bool { return true }
func (t *traceFlag) Set(s string) error {
	switch s {
	case "true":
		s = "text"
	case "false":
		s = ""
	}
	*t = traceFlag(s)
	return nil
}

// env returns the environment for the application.
func (t traceFlag) env(c *cli) []string {
	v := string(t)
	switch v {
	case "":
		return nil
	case "json":
	case "text":
		if c.colored(c.errs) {
			v = "color"
		}
	default:
		if !filepath.IsAbs(v) {
			v = filepath.Join(c.from, v)
		}
	}
	return []string{"GOREACTGUI_TRACE=" + v}
}

const driveHelp = `
  greg drive                                   shows what is on screen at the beginning
  greg drive 'click "Log in"' 'wait "Hello"'   does this, and shows what is there then
  greg drive - < commands.txt                  one command per line, also from the keyboard

It starts the application without a window, so it also works where there is no screen. For each
command, it shows what happened: which function handled it, what that changed, and at which line.

commands:
  screen                          what is on screen, with captions, values and states
  click "Save"                    also: double, right, hover. It finds captions, labels and texts
  fill "Email" "ada@example.com"  replaces the text in a field
  type "text"                     enters text where the focus is
  key Ctrl+S                      also: Enter, Tab, Escape, Left, F2, Shift+Tab, Primary+Z
  drag "One" to "Two"             drop "/tmp/a.png" on "Drop files here"
  wait "Saved" 5                  waits until it appears, at most 5 seconds; gone, until it is gone
  choose "/tmp/a.png"             answers a dialog of the system, for files or with buttons
  size 800 600                    of the window

The application gets an empty home folder, so your own data is safe. The exit code is 1 if a command
fails.

flags:
  -json          lines of JSON, for programs
  -home folder   use this home folder, and keep it
  -own-data      use your own home folder. Commands then change your real data
  -tags list     more tags for go build`

func (c *cli) drive(args []string) error {
	f := c.flags()
	tags, home := f.String("tags", "", ""), f.String("home", "", "")
	asJSON, own := f.Bool("json", false, ""), f.Bool("own-data", false, "")
	args, err := parse(f, args)
	if err != nil {
		return err
	}
	if *home != "" && *own {
		return c.usagef("Choose either -home or -own-data.")
	}
	stdin := len(args) == 1 && args[0] == "-"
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

	// The application contains the commands through a package for development. It is added while compiling, so the
	// project does not have to know about it.
	extra := filepath.Join(temp, "drive.go")
	if err := os.WriteFile(extra, []byte("package main\n\nimport _ \""+framework+"/devstyles\"\n"), 0o644); err != nil {
		return err
	}
	overlay, err := json.Marshal(map[string]any{"Replace": map[string]string{filepath.Join(c.absolute(p.Main), "greg_drive.go"): extra}})
	if err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(temp, "overlay.json"), overlay, 0o644); err != nil {
		return err
	}
	file := filepath.Join(temp, p.program()+suffix(runtime.GOOS))
	build := exec.Command("go", "build", "-overlay", filepath.Join(temp, "overlay.json"), "-tags", strings.Trim("dev,"+*tags, ","), "-o", file, "--", p.Main)
	build.Stdout, build.Stderr = c.errs, c.errs
	if err := build.Run(); err != nil {
		return goError(errors.New("the application does not compile"), "")
	}

	commands := "-"
	if !stdin {
		if args == nil {
			args = []string{}
		}
		data, err := json.Marshal(args)
		if err != nil {
			return err
		}
		commands = string(data)
	}
	cmd := exec.Command(file)
	cmd.Env = append(os.Environ(), "GREG_DRIVE="+commands)
	if *asJSON {
		cmd.Env = append(cmd.Env, "GREG_DRIVE_JSON=1")
	} else if c.colored(c.out) {
		cmd.Env = append(cmd.Env, "GREG_DRIVE_COLOR=1")
	}
	if !*own {
		folder := filepath.Join(temp, "home")
		if *home != "" {
			folder = c.absolute(c.path(*home))
			if filepath.IsAbs(*home) {
				folder = *home
			}
		}
		env, err := makeHome(folder, runtime.GOOS)
		if err != nil {
			return err
		}
		cmd.Env = append(cmd.Env, env...)
	}
	return c.foreground(cmd)
}

// makeHome makes a home folder with the folders that applications expect in it, and returns the environment for it.
func makeHome(folder, goos string) (env []string, err error) {
	config, data, cache := "config", "data", "cache"
	if goos == "darwin" { // there, they always have these names
		config, data, cache = "Library/Application Support", "Library/Preferences", "Library/Caches"
	}
	for _, sub := range []string{config, data, cache, "Documents", "Downloads", "Desktop"} {
		if err := os.MkdirAll(filepath.Join(folder, filepath.FromSlash(sub)), 0o755); err != nil {
			return nil, err
		}
	}
	env = []string{"HOME=" + folder, "USERPROFILE=" + folder}
	if goos != "darwin" {
		env = append(env, "XDG_CONFIG_HOME="+filepath.Join(folder, config), "XDG_DATA_HOME="+filepath.Join(folder, data), "XDG_CACHE_HOME="+filepath.Join(folder, cache),
			"AppData="+filepath.Join(folder, config), "LocalAppData="+filepath.Join(folder, data))
	}
	return env, nil
}
