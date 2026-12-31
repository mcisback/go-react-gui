package greg

import (
	"fmt"
	"runtime"
	"slices"
	"strings"
)

// target is a kind of computer for which applications can be made.
type target struct {
	name, about string
	goos        string
	arch        string // "universal" for both kinds of Macs
	also        string // other names
	rare        bool   // not part of "all"
}

var targets = []target{
	{name: "macos", about: "all Macs, in one application (Apple silicon and Intel)", goos: "darwin", arch: "universal", also: "mac osx darwin macos-universal darwin-universal universal"},
	{name: "macos-silicon", about: "Macs with Apple silicon (M1 and later)", goos: "darwin", arch: "arm64", also: "macos-arm64 macos-arm darwin-arm64 mac-silicon mac-arm64 silicon apple-silicon m1", rare: true},
	{name: "macos-intel", about: "Macs with an Intel processor", goos: "darwin", arch: "amd64", also: "macos-x86-64 macos-amd64 macos-x64 macos-x86 darwin-amd64 darwin-x86-64 mac-intel mac-x86-64", rare: true},
	{name: "windows", about: "Windows on usual computers (x86_64)", goos: "windows", arch: "amd64", also: "win windows-x86-64 windows-amd64 windows-x64 windows-64 win64"},
	{name: "windows-arm", about: "Windows on ARM", goos: "windows", arch: "arm64", also: "windows-arm64 win-arm64"},
	{name: "windows-x86", about: "old 32-bit Windows; one window, no file dialogs", goos: "windows", arch: "386", also: "windows-386 windows-32 windows-i386 win32", rare: true},
	{name: "linux", about: "Linux on usual computers (x86_64)", goos: "linux", arch: "amd64", also: "linux-x86-64 linux-amd64 linux-x64 linux-64"},
	{name: "linux-arm", about: "Linux on ARM (aarch64), such as the Raspberry Pi 4 and later", goos: "linux", arch: "arm64", also: "linux-arm64 linux-aarch64"},
	{name: "linux-x86", about: "old 32-bit Linux; one window, no file dialogs", goos: "linux", arch: "386", also: "linux-386 linux-32 linux-i386", rare: true},
}

const targetHelp = `  -target name    for which computers, separated by commas:
%s                    all             macos, windows, windows-arm, linux and linux-arm
                    choose          asks
                  The default is this computer. macos-arm64, windows-x86_64, linux/amd64 work, too`

func targetsHelp() string {
	var b strings.Builder
	for _, t := range targets {
		fmt.Fprintf(&b, "                    %-15s %s\n", t.name, t.about)
	}
	return fmt.Sprintf(targetHelp, b.String())
}

// findTarget returns the target with a name, in any of the usual notations.
func findTarget(name string) (target, bool) {
	name = strings.NewReplacer("/", "-", "_", "-", " ", "-").Replace(strings.ToLower(strings.TrimSpace(name)))
	for _, t := range targets {
		if t.name == name || slices.Contains(strings.Fields(t.also), name) {
			return t, true
		}
	}
	// Only a processor means this system.
	system := map[string]string{"darwin": "macos", "windows": "windows", "linux": "linux"}[runtime.GOOS]
	if system != "" && slices.Contains([]string{"x86-64", "amd64", "x64", "x86", "386", "i386", "arm", "arm64", "aarch64", "intel"}, name) {
		if name == "intel" && system != "macos" {
			name = "amd64"
		}
		return findTarget(system + "-" + name)
	}
	return target{}, false
}

// chosenTargets returns the targets for the value of the flag -target.
func (c *cli) chosenTargets(value string) ([]target, error) {
	switch strings.ToLower(value) {
	case "all":
		return slices.DeleteFunc(slices.Clone(targets), func(t target) bool { return t.rare }), nil
	case "choose", "ask":
		if !interactive() {
			return nil, fmt.Errorf("nobody is here to choose; name the targets, such as macos,windows,linux")
		}
		var options []string
		for _, t := range targets {
			options = append(options, fmt.Sprintf("%-14s %s", t.name, t.about))
		}
		chosen, err := c.prompter().several("For which computers?", options)
		if err != nil {
			return nil, err
		}
		var out []target
		for _, i := range chosen {
			out = append(out, targets[i])
		}
		return out, nil
	}
	var out []target
	for name := range strings.SplitSeq(value, ",") {
		if strings.TrimSpace(name) == "" {
			continue
		}
		t, ok := findTarget(name)
		if !ok {
			var names []string
			for _, t := range targets {
				names = append(names, t.name)
			}
			return nil, fmt.Errorf("there is no target %q; there are %s, and all", strings.TrimSpace(name), strings.Join(names, ", "))
		}
		if !slices.Contains(out, t) {
			out = append(out, t)
		}
	}
	if len(out) == 0 {
		return nil, fmt.Errorf("no target was given")
	}
	return out, nil
}
