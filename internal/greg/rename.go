package greg

import (
	"bytes"
	"errors"
	"fmt"
	"go/format"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

// renamed are the properties of GoReactGUI that got another name, with the version that did it. "greg upgrade" changes
// them in the code of an application.
var renamed = []struct{ from, to, version string }{
	{"Classes", "CSSClasses", "0.8.0"},
}

// unknownName matches the errors of the compiler for a property that does not exist (anymore).
var unknownName = regexp.MustCompile(`(?m)^(?:vet: )?(\S[^:\n]*\.go):(\d+):(\d+): (?:unknown field (\w+) in struct literal of type (.+)|.*\.(\w+) undefined \(type (.+) has no field or method \w+)`)

// ownType reports whether an error is about a type of the framework.
func ownType(name string) bool {
	name = strings.TrimLeft(name, "*[]")
	for _, p := range []string{"ui.", "widgets.", "files.", "charts."} {
		if strings.HasPrefix(name, p) {
			return true
		}
	}
	return strings.Contains(name, framework+"/")
}

// renameProperties changes old names of properties in the project in a folder. The errors of the compiler say where
// they are, so nothing else is touched. It returns the number of changes in each file.
func renameProperties(dir string, tags string, ours func(typ string) bool) (changed map[string]int, err error) {
	changed = map[string]int{}
	for range 200 { // each time, the compiler finds what the last changes have uncovered
		cmd := exec.Command("go", "test", "-count=1", "-run", "^$", "-gcflags=-e", "-tags", tags, "./...")
		cmd.Dir = dir
		out, runErr := cmd.CombinedOutput()
		if runErr != nil {
			var exit *exec.ExitError
			if !errors.As(runErr, &exit) {
				return changed, goError(runErr, "")
			}
		}
		type place struct{ line, column int }
		found := map[string]map[place]string{} // by file, with the new name
		for _, m := range unknownName.FindAllSubmatch(out, -1) {
			old, typ := string(m[4])+string(m[6]), string(m[5])+string(m[7])
			i := slices.IndexFunc(renamed, func(r struct{ from, to, version string }) bool { return r.from == old })
			if i < 0 || !ours(typ) {
				continue
			}
			line, _ := strconv.Atoi(string(m[2]))
			column, _ := strconv.Atoi(string(m[3]))
			file := filepath.Join(dir, filepath.FromSlash(string(m[1])))
			if found[file] == nil {
				found[file] = map[place]string{}
			}
			found[file][place{line, column}] = renamed[i].to
		}
		if len(found) == 0 {
			return changed, nil
		}
		for file, places := range found {
			data, err := os.ReadFile(file)
			if err != nil {
				return changed, err
			}
			lines := bytes.SplitAfter(data, []byte("\n"))
			// From the end of a line to its beginning, so that the columns stay right.
			order := slices.SortedFunc(maps.Keys(places), func(a, b place) int { return b.column - a.column })
			for _, p := range order {
				if p.line > len(lines) {
					continue
				}
				l := lines[p.line-1]
				for _, r := range renamed {
					if at := p.column - 1; places[p] == r.to && at < len(l) && bytes.HasPrefix(l[at:], []byte(r.from)) {
						lines[p.line-1] = slices.Concat(l[:at], []byte(r.to), l[at+len(r.from):])
						changed[file]++
					}
				}
			}
			if err := os.WriteFile(file, bytes.Join(lines, nil), 0o644); err != nil {
				return changed, err
			}
		}
	}
	return changed, errors.New("the names of properties could not be changed completely")
}

// renameHint explains errors of the compiler about properties that got another name. The command in it runs the greg
// of the project: an older one that is installed does not know the new names.
func renameHint(output string, p *project) string {
	for _, m := range unknownName.FindAllStringSubmatch(output, -1) {
		old, typ := m[4]+m[6], m[5]+m[7]
		for _, r := range renamed {
			if r.from == old && ownType(typ) {
				hint := fmt.Sprintf("%s is called %s since GoReactGUI %s.", r.from, r.to, r.version)
				if p.tool && !p.replaced {
					return hint + " This changes it in your code:\n\n    go tool greg upgrade " + p.framework + "\n"
				}
				return hint + fmt.Sprintf(" Replace %s: with %s: in these places.", r.from, r.to)
			}
		}
	}
	return ""
}

// updateCode changes the names of properties that the project still uses in the old way, and says where.
func (c *cli) updateCode(dir string) error {
	changed, err := renameProperties(dir, "dev", ownType)
	if err != nil {
		return err
	}
	for _, file := range slices.Sorted(maps.Keys(changed)) {
		// Names of another length change how gofmt puts things below each other.
		data, err := os.ReadFile(file)
		if err != nil {
			return err
		}
		if nice, err := format.Source(data); err == nil && !bytes.Equal(nice, data) {
			if err := os.WriteFile(file, nice, 0o644); err != nil {
				return err
			}
		}
		places := "1 place"
		if n := changed[file]; n > 1 {
			places = fmt.Sprint(n, " places")
		}
		c.done("changed", fmt.Sprintf("%s: new names of properties in %s", filepath.ToSlash(file), places))
	}
	return nil
}
