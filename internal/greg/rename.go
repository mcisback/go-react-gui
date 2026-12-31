package greg

import (
	"bytes"
	"errors"
	"fmt"
	"go/build"
	"go/format"
	"io/fs"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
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

// variant is a way to compile the project. Some files belong only to some of them.
type variant struct{ goos, goarch, tags string }

func (v variant) context() build.Context {
	c := build.Default
	if v.goos != c.GOOS || v.goarch != c.GOARCH {
		c.CgoEnabled = false
	}
	c.GOOS, c.GOARCH, c.BuildTags = v.goos, v.goarch, strings.Fields(v.tags)
	return c
}

// variants returns those that are necessary to compile all files with an old name, and the files for which there is none.
func variants(dir string) (list []variant, left []string, err error) {
	var words []string
	for _, r := range renamed {
		words = append(words, r.from)
	}
	old := regexp.MustCompile(`\b(` + strings.Join(words, "|") + `)\b`)
	var all []variant
	for _, goos := range []string{runtime.GOOS, "windows", "darwin", "linux"} {
		for _, goarch := range []string{runtime.GOARCH, "amd64", "arm64"} {
			for _, tags := range []string{"dev", ""} {
				all = append(all, variant{goos, goarch, tags})
			}
		}
	}
	err = filepath.WalkDir(dir, func(name string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		base := d.Name()
		if d.IsDir() && name != dir {
			if _, err := os.Stat(filepath.Join(name, "go.mod")); err == nil || strings.HasPrefix(base, ".") || strings.HasPrefix(base, "_") || base == "vendor" || base == "testdata" || base == "node_modules" {
				return filepath.SkipDir
			}
		}
		if d.IsDir() || !strings.HasSuffix(base, ".go") || strings.HasSuffix(base, "_styles.go") {
			return nil
		}
		if data, err := os.ReadFile(name); err != nil || !old.Match(data) {
			return err
		}
		compiles := func(v variant) bool {
			c := v.context()
			ok, err := c.MatchFile(filepath.Dir(name), base)
			return ok && err == nil
		}
		if slices.ContainsFunc(list, compiles) {
			return nil
		}
		if i := slices.IndexFunc(all, compiles); i >= 0 {
			list = append(list, all[i])
		} else if !strings.HasPrefix(base, ".") && !strings.HasPrefix(base, "_") {
			left = append(left, name)
		}
		return nil
	})
	return list, left, err
}

// renameProperties changes old names of properties in the project in a folder. The errors of the compiler say where
// they are, so nothing else is touched. It returns the number of changes in each file.
func renameProperties(dir string, v variant, ours func(typ string) bool) (changed map[string]int, err error) {
	changed = map[string]int{}
	for range 200 { // each time, the compiler finds what the last changes have uncovered
		// This compiles everything, also tests, but starts nothing.
		cmd := exec.Command("go", "list", "-test", "-export", "-gcflags=-e", "-tags", v.tags, "./...")
		cmd.Dir = dir
		cmd.Env = append(os.Environ(), "GOOS="+v.goos, "GOARCH="+v.goarch)
		if v.goos != runtime.GOOS || v.goarch != runtime.GOARCH {
			cmd.Env = append(cmd.Env, "CGO_ENABLED=0")
		}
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
	list, left, err := variants(dir)
	if err != nil {
		return err
	}
	changed := map[string]int{}
	for _, v := range list {
		more, err := renameProperties(dir, v, ownType)
		if err != nil {
			return err
		}
		for file, n := range more {
			changed[file] += n
		}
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
	for _, file := range left {
		fmt.Fprintf(c.out, "  %s %s: it is only compiled in special cases, and may contain old names\n", c.paint(c.out, bold, fmt.Sprintf("%-8s", "look at")), filepath.ToSlash(file))
	}
	return nil
}
