package greg

import (
	"bufio"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"

	"golang.org/x/term"
)

// gumVersion is the version of gum that greg installs. Go checks that it is the genuine one.
const gumVersion = "v0.17.1"

// promptsName is a variable of the environment. "plain" asks without gum, also if the answers come
// from a file, and "none" never asks.
const promptsName = "GREG_PROMPTS"

// errCanceled ends the tool because the user did not want to answer.
var errCanceled = errors.New("canceled; nothing was changed")

// prompter asks questions, with gum if possible.
type prompter struct {
	gum string // the program, or "" for simple questions
	in  *bufio.Reader
	c   *cli
}

// interactive reports whether somebody is there to answer questions.
func interactive() bool {
	switch os.Getenv(promptsName) {
	case "none":
		return false
	case "plain":
		return true
	}
	return term.IsTerminal(int(os.Stdin.Fd())) && term.IsTerminal(int(os.Stderr.Fd()))
}

// prompter returns what to ask with. It installs gum if it is missing.
func (c *cli) prompter() *prompter {
	if c.prompts != nil {
		return c.prompts
	}
	p := &prompter{in: bufio.NewReader(os.Stdin), c: c}
	if os.Getenv(promptsName) != "plain" {
		p.gum = c.findGum()
	}
	c.prompts = p
	return p
}

// findGum returns the path of gum, and installs it for the current user if necessary. Without it,
// questions are asked in a simpler way.
func (c *cli) findGum() string {
	if path, err := exec.LookPath("gum"); err == nil {
		return path
	}
	name := "gum" + suffix(runtime.GOOS)
	folder, err := goOutput(".", "env", "GOBIN")
	if err != nil {
		return ""
	}
	if folder == "" {
		paths, err := goOutput(".", "env", "GOPATH")
		if err != nil || paths == "" {
			return ""
		}
		folder = filepath.Join(filepath.SplitList(paths)[0], "bin")
	}
	file := filepath.Join(folder, name)
	if _, err := os.Stat(file); err == nil {
		return file // the folder is not in the PATH
	}
	fmt.Fprintf(c.errs, "%s\n", c.paint(c.errs, gray, "Installing gum, which greg uses for questions, in "+folder+" …"))
	install := exec.Command("go", "install", "github.com/charmbracelet/gum@"+gumVersion)
	for _, e := range os.Environ() {
		// It is for this computer, whatever is being built.
		if key, _, _ := strings.Cut(e, "="); key != "GOOS" && key != "GOARCH" && key != "GOFLAGS" {
			install.Env = append(install.Env, e)
		}
	}
	if out, err := install.CombinedOutput(); err != nil {
		fmt.Fprintf(c.errs, "%s\n", c.paint(c.errs, gray, "That did not work, so the questions look simpler. The reason: "+lastLine(string(out), err)))
		return ""
	}
	return file
}

func lastLine(out string, err error) string {
	lines := strings.Split(strings.TrimSpace(out), "\n")
	if s := lines[len(lines)-1]; s != "" {
		return s
	}
	return err.Error()
}

// run calls gum, which draws on the error output and writes the answer to the normal one.
func (p *prompter) run(args ...string) (answer string, code int, err error) {
	cmd := exec.Command(p.gum, args...)
	cmd.Stdin, cmd.Stderr = os.Stdin, os.Stderr
	out, err := cmd.Output()
	var exit *exec.ExitError
	if errors.As(err, &exit) {
		if exit.ExitCode() == 1 {
			return "", 1, nil
		}
		return "", exit.ExitCode(), errCanceled
	}
	return strings.TrimRight(string(out), "\r\n"), 0, err
}

// line reads an answer to a simple question.
func (p *prompter) line() (string, error) {
	s, err := p.in.ReadString('\n')
	if err != nil && s == "" {
		return "", errCanceled
	}
	return strings.TrimSpace(s), nil
}

// confirm asks a question that is answered with yes or no. usual is the answer if the user only presses Enter.
func (p *prompter) confirm(question string, usual bool) (bool, error) {
	if p.gum != "" {
		args := []string{"confirm", question}
		if !usual {
			args = []string{"confirm", "--default=false", question}
		}
		_, code, err := p.run(args...)
		return code == 0, err
	}
	choice := "Y/n"
	if !usual {
		choice = "y/N"
	}
	for {
		fmt.Fprintf(p.c.errs, "%s (%s) ", question, choice)
		s, err := p.line()
		if err != nil {
			return false, err
		}
		switch strings.ToLower(s) {
		case "":
			return usual, nil
		case "y", "yes":
			return true, nil
		case "n", "no":
			return false, nil
		}
	}
}

// choose lets the user select one of some options, and returns its index. In a long list, the
// user can search.
func (p *prompter) choose(title string, options []string) (int, error) {
	if p.gum != "" {
		args := []string{"choose", "--header", title, "--height", strconv.Itoa(min(len(options)+1, 15)), "--"}
		if len(options) > 15 {
			args = []string{"filter", "--header", title, "--placeholder", "Type to search …", "--height", "18", "--limit", "1", "--"}
		}
		answer, code, err := p.run(append(args, options...)...)
		if err != nil {
			return 0, err
		}
		for i, o := range options {
			if code == 0 && strings.TrimSpace(o) == strings.TrimSpace(answer) {
				return i, nil
			}
		}
		return 0, errCanceled
	}
	fmt.Fprintf(p.c.errs, "%s\n", title)
	for i, o := range options {
		fmt.Fprintf(p.c.errs, "  %2d  %s\n", i+1, o)
	}
	for {
		fmt.Fprintf(p.c.errs, "Number (1): ")
		s, err := p.line()
		if err != nil {
			return 0, err
		}
		if s == "" {
			return 0, nil
		}
		if n, err := strconv.Atoi(s); err == nil && n >= 1 && n <= len(options) {
			return n - 1, nil
		}
	}
}

// several lets the user select any number of options, and returns their indices.
func (p *prompter) several(title string, options []string) ([]int, error) {
	var answers []string
	if p.gum != "" {
		answer, code, err := p.run(append([]string{"choose", "--no-limit", "--header", title + " (space selects, enter accepts)", "--height", strconv.Itoa(len(options) + 1), "--"}, options...)...)
		if err != nil {
			return nil, err
		}
		if code != 0 || answer == "" {
			return nil, errCanceled
		}
		answers = strings.Split(answer, "\n")
	} else {
		fmt.Fprintf(p.c.errs, "%s\n", title)
		for i, o := range options {
			fmt.Fprintf(p.c.errs, "  %2d  %s\n", i+1, o)
		}
		fmt.Fprintf(p.c.errs, "Numbers, such as 1 3: ")
		s, err := p.line()
		if err != nil {
			return nil, err
		}
		for _, w := range strings.Fields(strings.ReplaceAll(s, ",", " ")) {
			if n, err := strconv.Atoi(w); err == nil && n >= 1 && n <= len(options) {
				answers = append(answers, options[n-1])
			}
		}
	}
	var chosen []int
	for i, o := range options {
		for _, a := range answers {
			if strings.TrimSpace(a) == strings.TrimSpace(o) {
				chosen = append(chosen, i)
			}
		}
	}
	if len(chosen) == 0 {
		return nil, errCanceled
	}
	return chosen, nil
}

// input asks for a text.
func (p *prompter) input(question, example string) (string, error) {
	if p.gum != "" {
		answer, code, err := p.run("input", "--header", question, "--placeholder", example)
		if err == nil && code != 0 {
			err = errCanceled
		}
		return strings.TrimSpace(answer), err
	}
	fmt.Fprintf(p.c.errs, "%s (such as %s): ", question, example)
	return p.line()
}
