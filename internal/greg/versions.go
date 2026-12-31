package greg

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// Three versions can meet in a project: that of the framework, that of the greg which the project notes for it, and that
// of the greg which is installed. The first two are always the same.

// delegated is set for the version of greg that a project pins.
const delegated = "GREG_DELEGATED"

// pinned runs the command with the version of the tool that belongs to the framework of the
// project, if it is another one. Then everybody who works on it gets the same results, whatever
// they have installed. The command is nil if this version does not know it.
func (c *cli) pinned(cmd *command, args []string) error {
	if cmd != nil && cmd.alone {
		return nil
	}
	p := c.another()
	if p == nil {
		return nil
	}
	if text := handover(p, published()); text != "" {
		fmt.Fprintf(c.errs, "%s\n\n", c.paint(c.errs, bold, text)) // not in the output, which a program may read
	}
	return c.handOver(p, args)
}

// another returns the project if it has another version of the tool than this one, and nil otherwise.
func (c *cli) another() *project {
	if c.former || os.Getenv(delegated) != "" {
		return nil
	}
	p, err := locate(c.from)
	if err != nil || !p.tool || p.module == framework || !p.replaced && p.framework == published() {
		return nil // the command reports errors
	}
	return p
}

// handOver runs the tool of the project. It returns errDone if that worked.
func (c *cli) handOver(p *project, args []string) error {
	leaveWorkspace(p.root)
	tool := exec.Command("go", append([]string{"tool", toolPath}, args...)...)
	tool.Env = append(os.Environ(), delegated+"=1")
	if err := c.foreground(tool); err != nil {
		return err
	}
	return errDone
}

// commands lists the commands of the version that runs them here.
func (c *cli) commands(args []string) int {
	p := c.another()
	if p == nil || !errors.Is(c.handOver(p, args), errDone) {
		c.overview(c.out)
		return 0
	}
	for _, text := range []string{outdated(p, published()), handover(p, published())} {
		if text != "" {
			fmt.Fprintf(c.out, "\n%s\n", c.paint(c.out, bold, text))
		}
	}
	return 0
}

// handover returns what to tell the user if the greg of the project is older than the installed one,
// and so does not know everything that they may expect.
func handover(p *project, installed string) string {
	if p.replaced || !newer(installed, p.framework) {
		return ""
	}
	return fmt.Sprintf("This project uses greg %s, which is older than the installed %s.\nTo use the new one here, too: greg upgrade %[2]s", p.framework, installed)
}

// outdated returns what to tell the user if it is the other way round. Commands run with the version of the project, but
// the installed one still creates new projects and upgrades them.
func outdated(p *project, installed string) string {
	if p.replaced || !newer(p.framework, installed) {
		return ""
	}
	return fmt.Sprintf("The installed greg is %s, but this project uses %s. To update the installed one:\n  %s", installed, p.framework, installCommand(p.framework))
}

func installCommand(version string) string { return "go install " + toolPath + "@" + version }

// updateTool updates the installed greg if it is older than the project now, after asking.
func (c *cli) updateTool(p *project) error {
	text := outdated(p, published())
	if text == "" {
		return nil
	}
	if !interactive() {
		fmt.Fprintf(c.out, "\n%s\n", text)
	} else {
		yes, err := c.prompter().confirm(fmt.Sprintf("The installed greg is still %s. Do you want to update it, too?", published()), true)
		if err != nil {
			return err
		}
		if !yes {
			c.note("Later: %s", installCommand(p.framework))
			return nil
		}
		if err := c.goRun(".", "install", toolPath+"@"+p.framework); err != nil {
			return err
		}
		fmt.Fprintf(c.out, "greg %s -> %s\n", published(), p.framework)
	}
	if text := misplaced(); text != "" {
		fmt.Fprintf(c.out, "\n%s\n", text)
	}
	return nil
}

// misplaced says so if "go install" writes to another folder than the one this program is in. Then the terminal may
// find the old one again.
func misplaced() string {
	file, err := os.Executable()
	if err != nil || strings.Contains(file, "go-build") {
		return "" // from "go run" or "go tool"
	}
	folder, _ := goOutput(".", "env", "GOBIN")
	if folder = strings.TrimSpace(folder); folder == "" {
		paths, _ := goOutput(".", "env", "GOPATH")
		list := filepath.SplitList(strings.TrimSpace(paths))
		if len(list) == 0 {
			return ""
		}
		folder = filepath.Join(list[0], "bin")
	}
	return elsewhere(file, folder)
}

// elsewhere explains that a program is not in the folder.
func elsewhere(file, folder string) string {
	real := func(path string) string {
		if p, err := filepath.EvalSymlinks(path); err == nil {
			return p
		}
		return filepath.Clean(path)
	}
	if real(filepath.Dir(file)) == real(folder) || real(filepath.Join(folder, filepath.Base(file))) == real(file) {
		return ""
	}
	return fmt.Sprintf("The greg that runs now is %s, but go install writes to %s.\nDelete the old one, or put that folder first in your PATH.", file, folder)
}
