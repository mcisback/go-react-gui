// Package greg implements the command line tool of the same name.
package greg

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"runtime/debug"
	"slices"
	"strings"
)

const (
	framework = "github.com/mcisback/go-react-gui"
	toolPath  = framework + "/greg"
)

// cli is one call of the tool.
type cli struct {
	out, errs io.Writer
	name      string // of the program, for messages
	former    bool   // called by its former name: there is no project
	from      string // the folder in which the user called it
	root      string // that of the project, after open
	prompts   *prompter
}

// command is an entry of the help.
type command struct {
	name, args, about string
	details           string // for "greg help <command>"
	run               func(*cli, []string) error
	alone             bool // works outside of projects, or with any version of the framework
}

type group struct {
	title    string
	commands []*command
}

// errUsage asks for the help of the command. A message was printed already.
var errUsage = errors.New("usage")

// exitError ends the tool with the code of a program that it ran.
type exitError int

func (e exitError) Error() string { return fmt.Sprintf("exit status %d", int(e)) }

// Main runs the tool and returns its exit code.
func Main(args []string) int {
	return (&cli{out: os.Stdout, errs: os.Stderr, name: "greg"}).main(args)
}

// Former runs the tool as goreactgui, which knew fewer commands.
func Former(args []string) int {
	c := &cli{out: os.Stdout, errs: os.Stderr, name: "goreactgui", former: true}
	if len(args) == 0 || args[0] != "styles" && args[0] != "package" {
		fmt.Fprintf(c.errs, "usage:\n  goreactgui styles build|validate|watch [flags] [files or folders]\n  goreactgui package [flags] [package]\n\nThe tool is now called greg and can do more. To get it:\n  go install %s@latest\n", toolPath)
		return 2
	}
	return c.main(args)
}

func (c *cli) main(args []string) int {
	c.from, _ = os.Getwd()
	os.Unsetenv("GO111MODULE") // projects are modules, whatever was usual once
	if len(args) == 0 {
		return c.commands(args)
	}
	name, rest := args[0], args[1:]
	switch name {
	case "-h", "--help", "-help":
		name = "help"
	case "-v", "--version", "-version":
		name = "version"
	case "make", "list":
		// "greg make component X" is the same as "greg make:component X".
		if len(rest) > 0 && !strings.HasPrefix(rest[0], "-") {
			name, rest = name+":"+rest[0], rest[1:]
		}
	}
	if name == "help" || name == "list" {
		if len(rest) == 0 {
			return c.commands(args)
		}
		topic := rest[0]
		if (topic == "make" || topic == "list") && len(rest) > 1 {
			topic += ":" + rest[1]
		}
		if err := c.pinned(find(topic), args); err != nil {
			return c.result(err, nil)
		}
		return c.help(rest)
	}
	cmd := find(name)
	if cmd == nil {
		// Perhaps the project has a newer version, which knows it.
		if err := c.pinned(nil, args); err != nil {
			return c.result(err, nil)
		}
		fmt.Fprintf(c.errs, "%s has no command %q.%s\nRun \"%s help\" for a list.\n", c.name, name, suggest(name), c.name)
		return 2
	}
	if err := c.pinned(cmd, args); err != nil {
		return c.result(err, cmd)
	}
	before, _, _ := cut(rest)
	if slices.ContainsFunc(before, func(s string) bool { return s == "-h" || s == "--help" || s == "-help" }) {
		c.describe(c.out, cmd)
		return 0
	}
	return c.result(cmd.run(c, rest), cmd)
}

// result reports how a command ended, and returns the exit code.
func (c *cli) result(err error, cmd *command) int {
	var code exitError
	switch {
	case err == nil || errors.Is(err, errDone):
		return 0
	case errors.As(err, &code):
		return int(code)
	case errors.Is(err, errCanceled):
		fmt.Fprintf(c.errs, "%s\n", sentence(err.Error()))
		return 130
	case errors.Is(err, errUsage):
		c.describe(c.errs, cmd)
		return 2
	}
	fmt.Fprintf(c.errs, "%s %v\n", c.paint(c.errs, red, "error:"), err)
	return 1
}

func find(name string) *command {
	for _, g := range groups() {
		for _, cmd := range g.commands {
			if cmd.name == name {
				return cmd
			}
		}
	}
	return nil
}

func (c *cli) overview(w io.Writer) {
	fmt.Fprintf(w, "%s creates, runs and packages applications made with GoReactGUI.\n\nusage: greg <command> [arguments]\n", c.paint(w, bold, "greg "+c.version()))
	for _, g := range groups() {
		fmt.Fprintf(w, "\n%s\n", c.paint(w, bold, g.title))
		for _, cmd := range g.commands {
			fmt.Fprintf(w, "  %s %s\n", c.paint(w, green, fmt.Sprintf("%-16s", cmd.name)), cmd.about)
		}
	}
	fmt.Fprintf(w, "\n\"greg help <command>\" explains a command.\n")
}

func (c *cli) help(args []string) int {
	if len(args) == 0 {
		c.overview(c.out)
		return 0
	}
	name := args[0]
	if (name == "make" || name == "list") && len(args) > 1 {
		name += ":" + args[1]
	}
	cmd := find(name)
	if cmd == nil {
		fmt.Fprintf(c.errs, "%s has no command %q.%s\n", c.name, name, suggest(name))
		return 2
	}
	c.describe(c.out, cmd)
	return 0
}

func (c *cli) describe(w io.Writer, cmd *command) {
	fmt.Fprintf(w, "usage: %s\n\n%s\n", strings.TrimSpace(c.name+" "+cmd.name+" "+cmd.args), sentence(cmd.about))
	if cmd.details != "" {
		fmt.Fprintf(w, "\n%s\n", strings.Trim(cmd.details, "\n"))
	}
}

func sentence(s string) string { return strings.ToUpper(s[:1]) + s[1:] + "." }

// synonyms are names of commands in other tools.
var synonyms = map[string]string{
	"start": "dev", "serve": "dev", "watch": "dev", "init": "new", "create": "new", "create-app": "new", "compile": "build",
	"bundle": "package", "dist": "package", "update": "upgrade", "generate": "make:component", "scaffold": "make:component",
	"check": "doctor", "make": "make:component", "make:widget": "make:component", "make:button": "make:component --button", "widgets": "list:widgets", "components": "list:components",
}

// suggest returns a hint if name looks like a mistyped command.
func suggest(name string) string {
	if s := synonyms[name]; s != "" {
		return fmt.Sprintf(" Did you mean %q?", s)
	}
	best, distance := "", 3
	for _, g := range groups() {
		for _, cmd := range g.commands {
			d := edits(name, cmd.name)
			if _, short, ok := strings.Cut(cmd.name, ":"); ok {
				d = min(d, edits(name, short))
			}
			if d < distance {
				best, distance = cmd.name, d
			}
		}
	}
	if best == "" {
		return ""
	}
	return fmt.Sprintf(" Did you mean %q?", best)
}

// edits counts the letters to change, add or remove between a and b.
func edits(a, b string) int {
	row := make([]int, len(b)+1)
	for j := range row {
		row[j] = j
	}
	for i := range len(a) {
		last := row[0]
		row[0] = i + 1
		for j := range len(b) {
			cost := last
			if a[i] != b[j] {
				cost = 1 + min(last, row[j], row[j+1])
			}
			last, row[j+1] = row[j+1], cost
		}
	}
	return row[len(b)]
}

// flags returns an empty set of flags for a command.
func (c *cli) flags() *flag.FlagSet {
	f := flag.NewFlagSet(c.name, flag.ContinueOnError)
	f.SetOutput(c.errs)
	f.Usage = func() {}
	return f
}

// parse reads flags before, between and after the other arguments, which it returns.
func parse(f *flag.FlagSet, args []string) ([]string, error) {
	var rest []string
	for {
		if err := f.Parse(args); err != nil {
			fmt.Fprintln(f.Output())
			return nil, errUsage // flag has printed the problem
		}
		if args = f.Args(); len(args) == 0 {
			return rest, nil
		}
		rest, args = append(rest, args[0]), args[1:]
	}
}

// cut separates the arguments for a program that the tool runs: greg run -- -verbose.
func cut(args []string) (own, program []string, found bool) {
	if i := slices.Index(args, "--"); i >= 0 {
		return args[:i], args[i+1:], true
	}
	return args, nil, false
}

// usagef reports a wrong call and shows the help of the command.
func (c *cli) usagef(format string, args ...any) error {
	fmt.Fprintf(c.errs, format+"\n\n", args...)
	return errUsage
}

const (
	bold  = "1"
	red   = "31"
	green = "32"
	amber = "33"
	gray  = "90"
)

// paint colors a text if w is a terminal.
func (c *cli) paint(w io.Writer, color, s string) string {
	if !c.colored(w) {
		return s
	}
	return "\x1b[" + color + "m" + s + "\x1b[0m"
}

// colored reports whether w is a terminal that shows colors.
func (c *cli) colored(w io.Writer) bool {
	f, ok := w.(*os.File)
	if !ok || os.Getenv("NO_COLOR") != "" || os.Getenv("TERM") == "dumb" || !plainTerminal() {
		return false
	}
	i, err := f.Stat()
	return err == nil && i.Mode()&os.ModeCharDevice != 0
}

// done reports a file or folder that was made.
func (c *cli) done(what, name string) {
	fmt.Fprintf(c.out, "  %s %s\n", c.paint(c.out, green, fmt.Sprintf("%-8s", what)), name)
}

func (c *cli) note(format string, args ...any) {
	fmt.Fprintf(c.out, "%s\n", c.paint(c.out, gray, fmt.Sprintf(format, args...)))
}

// release is the version of downloaded programs. The linker sets it.
var release string

// version returns the version of the tool, or "development" if it was built from changed or
// unpublished sources.
func (c *cli) version() string {
	if v := published(); v != "" {
		return v
	}
	return "development"
}

// published returns the version of the framework that belongs to this tool, or "" if it cannot
// be downloaded.
func published() string {
	if release != "" {
		return release
	}
	info, ok := debug.ReadBuildInfo()
	if !ok || info.Main.Path != framework || info.Main.Replace != nil {
		return ""
	}
	local := slices.ContainsFunc(info.Settings, func(s debug.BuildSetting) bool { return strings.HasPrefix(s.Key, "vcs") })
	return publishedVersion(info.Main.Version, local)
}

func publishedVersion(v string, local bool) string {
	switch {
	case !strings.HasPrefix(v, "v") || strings.Contains(v, "+"):
		return ""
	case local && strings.Contains(v, "-"):
		return "" // between two releases, and perhaps never pushed
	}
	return v
}

// Reference returns the help of all commands as Markdown.
func Reference() string {
	var b strings.Builder
	c := &cli{name: "greg"}
	for _, g := range groups() {
		fmt.Fprintf(&b, "## %s\n\n", g.title)
		for _, cmd := range g.commands {
			fmt.Fprintf(&b, "### greg %s\n\n```text\n", cmd.name)
			c.describe(&b, cmd)
			fmt.Fprintf(&b, "```\n\n")
		}
	}
	return strings.TrimRight(b.String(), "\n") + "\n"
}
