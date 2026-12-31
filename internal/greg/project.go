package greg

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
)

// configName is the file that describes an application.
const configName = "greg.json"

// config is the content of greg.json. Everything is optional.
type config struct {
	Name    string `json:"name"`    // shown to users
	ID      string `json:"id"`      // identifies the application to systems
	Version string `json:"version"` // of the application
	Icon    string `json:"icon,omitempty"`
	Main    string `json:"main,omitempty"` // the folder of the main package
}

// project is the module in which the user works. Commands run in its folder.
type project struct {
	config
	root      string
	module    string
	framework string // the version, or "" if the module does not use it
	replaced  bool   // the framework comes from another folder
	tool      bool   // the module pins a version of greg
}

// open finds the project around the current folder and changes into it.
func (c *cli) open() (*project, error) {
	p, err := locate(c.from)
	if err != nil {
		return nil, err
	}
	c.root = p.root
	leaveWorkspace(p.root)
	return p, os.Chdir(p.root)
}

func locate(dir string) (*project, error) {
	root := dir
	for {
		if _, err := os.Stat(filepath.Join(root, "go.mod")); err == nil {
			break
		}
		up := filepath.Dir(root)
		if up == root {
			return nil, errors.New("there is no project here; create one with \"greg new MyApp\", or change into its folder")
		}
		root = up
	}
	p := &project{root: root}
	data, err := os.ReadFile(filepath.Join(root, configName))
	if err == nil {
		d := json.NewDecoder(bytes.NewReader(bytes.TrimPrefix(data, []byte("\ufeff")))) // some editors add it
		d.DisallowUnknownFields()
		if err := d.Decode(&p.config); err != nil {
			return nil, fmt.Errorf("%s: %w", filepath.Join(root, configName), err)
		}
	} else if !errors.Is(err, fs.ErrNotExist) {
		return nil, err
	}
	if p.Main == "" {
		p.Main = "."
	} else if !filepath.IsLocal(p.Main) {
		return nil, fmt.Errorf("%s: main must be a folder of the project", configName)
	} else if p.Main = "./" + filepath.ToSlash(filepath.Clean(p.Main)); p.Main == "./." {
		p.Main = "."
	}

	edit := exec.Command("go", "mod", "edit", "-json")
	edit.Dir = root
	var problems bytes.Buffer
	edit.Stderr = &problems
	out, err := edit.Output()
	if err != nil {
		return nil, goError(err, problems.String())
	}
	var mod struct {
		Module  struct{ Path string }
		Require []struct{ Path, Version string }
		Replace []struct{ Old struct{ Path string } }
		Tool    []struct{ Path string }
	}
	if err := json.Unmarshal(out, &mod); err != nil {
		return nil, err
	}
	p.module = mod.Module.Path
	if p.module == framework {
		p.framework, p.replaced = "development", true
	}
	for _, r := range mod.Require {
		if r.Path == framework {
			p.framework = r.Version
		}
	}
	for _, r := range mod.Replace {
		p.replaced = p.replaced || r.Old.Path == framework
	}
	for _, t := range mod.Tool {
		p.tool = p.tool || t.Path == toolPath
	}
	return p, nil
}

// workspace returns the go.work file around a folder if it does not include the module there. The go
// command then refuses to work in the module.
func workspace(root string) string {
	file, err := goOutput(root, "env", "GOWORK")
	if err != nil || file == "" || file == "off" {
		return ""
	}
	out, err := goOutput(root, "work", "edit", "-json", file)
	if err != nil {
		return ""
	}
	var work struct{ Use []struct{ DiskPath string } }
	if json.Unmarshal([]byte(out), &work) != nil {
		return ""
	}
	for _, u := range work.Use {
		dir := filepath.FromSlash(u.DiskPath)
		if !filepath.IsAbs(dir) {
			dir = filepath.Join(filepath.Dir(file), dir)
		}
		if real(dir) == real(root) {
			return ""
		}
	}
	return file
}

// leaveWorkspace lets the go commands of this process ignore a workspace without the project.
func leaveWorkspace(root string) {
	if workspace(root) != "" {
		os.Setenv("GOWORK", "off")
	}
}

// program is the name of the file of the application.
func (p *project) program() string {
	name := p.Name
	if name == "" {
		name = filepath.Base(p.root)
	}
	if name = kebab(name); name == "" {
		return "app"
	}
	return name
}

// goError explains a failure of the go command.
func goError(err error, output string) error {
	if errors.Is(err, exec.ErrNotFound) {
		return errors.New("Go is not installed, or not in the PATH; get it from https://go.dev/dl")
	}
	if output = strings.TrimSpace(output); output != "" {
		return errors.New(output)
	}
	return err
}

// goRun runs the go command and shows its output.
func (c *cli) goRun(dir string, args ...string) error {
	cmd := exec.Command("go", args...)
	cmd.Dir, cmd.Stdout, cmd.Stderr = dir, c.out, c.errs
	if err := cmd.Run(); err != nil {
		return goError(err, "")
	}
	return nil
}

// goOutput runs the go command and returns its output.
func goOutput(dir string, args ...string) (string, error) {
	cmd := exec.Command("go", args...)
	cmd.Dir = dir
	var problems bytes.Buffer
	cmd.Stderr = &problems
	out, err := cmd.Output()
	if err != nil {
		return "", goError(err, problems.String())
	}
	return strings.TrimSpace(string(out)), nil
}

// foreground runs a program that takes over the terminal. Ctrl+C reaches both, and ends it.
func (c *cli) foreground(cmd *exec.Cmd) error {
	interrupted := make(chan os.Signal, 1)
	signal.Notify(interrupted, os.Interrupt)
	defer signal.Stop(interrupted)
	cmd.Stdin, cmd.Stdout, cmd.Stderr = os.Stdin, c.out, c.errs
	err := cmd.Run()
	var exit *exec.ExitError
	switch {
	case err == nil:
		return nil
	case !errors.As(err, &exit):
		return goError(err, "")
	case len(interrupted) > 0:
		return errDone
	}
	return exitError(max(exit.ExitCode(), 1))
}

// errDone ends the tool without an error.
var errDone = errors.New("done")

// delegated is set for the version of greg that a project pins.
const delegated = "GREG_DELEGATED"

// pinned runs the command with the version of the tool that belongs to the framework of the
// project, if it is another one. Then everybody who works on it gets the same results, whatever
// they have installed.
func (c *cli) pinned(cmd *command, args []string) error {
	if c.former || cmd.alone || os.Getenv(delegated) != "" {
		return nil
	}
	p, err := locate(c.from)
	if err != nil || !p.tool || p.module == framework || !p.replaced && p.framework == published() {
		return nil // the command reports errors
	}
	if text := handover(p, published()); text != "" {
		fmt.Fprintf(c.errs, "%s\n\n", c.paint(c.errs, bold, text)) // not in the output, which a program may read
	}
	leaveWorkspace(p.root)
	tool := exec.Command("go", append([]string{"tool", toolPath}, args...)...)
	tool.Env = append(os.Environ(), delegated+"=1")
	if err := c.foreground(tool); err != nil {
		return err
	}
	return errDone
}

// handover returns what to tell the user if the greg of the project is older than the installed one,
// and so does not know everything that they may expect.
func handover(p *project, installed string) string {
	if p.replaced || !newer(installed, p.framework) {
		return ""
	}
	return fmt.Sprintf("This project uses greg %s, which is older than the installed %s.\nTo use the new one here, too: greg upgrade %[2]s", p.framework, installed)
}

// newer reports whether version a comes after b. Both look like v1.2.3 or v1.2.3-pre.
func newer(a, b string) bool {
	parse := func(v string) (n [3]int, pre string, ok bool) {
		core, pre, _ := strings.Cut(strings.TrimPrefix(v, "v"), "-")
		parts := strings.Split(core, ".")
		if len(parts) != 3 {
			return n, "", false
		}
		for i, part := range parts {
			var err error
			if n[i], err = strconv.Atoi(part); err != nil {
				return n, "", false
			}
		}
		return n, pre, true
	}
	x, xPre, ok := parse(a)
	y, yPre, ok2 := parse(b)
	switch {
	case !ok || !ok2:
		return false
	case x != y:
		return slices.Compare(x[:], y[:]) > 0
	case xPre == "" || yPre == "":
		return xPre == "" && yPre != "" // a release comes after everything that leads to it
	}
	return xPre > yPre // times, in versions between releases
}

// path returns the path from the folder of the project to a file that the user named from
// where they are.
func (c *cli) path(name string) string {
	if !filepath.IsAbs(name) {
		name = filepath.Join(c.from, name)
	}
	if rel, err := filepath.Rel(c.root, name); err == nil && filepath.IsLocal(rel) {
		return rel
	}
	return name
}
