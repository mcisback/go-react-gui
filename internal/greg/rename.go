package greg

import (
	"bytes"
	"errors"
	"fmt"
	"go/ast"
	"go/build"
	"go/format"
	"go/parser"
	"go/token"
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
	err = goFiles(dir, func(name string) error {
		data, err := os.ReadFile(name)
		if err != nil || !old.Match(data) && !splitCall.Match(data) {
			return err
		}
		base := filepath.Base(name)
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
		} else if old.Match(data) {
			left = append(left, name)
		}
		return nil
	})
	return list, left, err
}

// splitCall matches calls of split functions that begin with a variable, which can contain properties.
var splitCall = func() *regexp.Regexp {
	var names []string
	for _, s := range splitFunctions {
		names = append(names, s.name)
	}
	return regexp.MustCompile(`\.(` + strings.Join(names, "|") + `)\(\s*[*\w.\[\]]+\s*[,)]`)
}()

// goFiles visits the Go files of the module in a folder that people have written.
func goFiles(dir string, visit func(name string) error) error {
	return filepath.WalkDir(dir, func(name string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		base := d.Name()
		hidden := strings.HasPrefix(base, ".") || strings.HasPrefix(base, "_")
		if d.IsDir() {
			if name == dir {
				return nil
			}
			if _, err := os.Stat(filepath.Join(name, "go.mod")); err == nil || hidden || base == "vendor" || base == "testdata" || base == "node_modules" {
				return filepath.SkipDir
			}
			return nil
		}
		if hidden || !strings.HasSuffix(base, ".go") || strings.HasSuffix(base, "_styles.go") {
			return nil
		}
		return visit(name)
	})
}

// split is a function that took properties first and now has two forms: ui.Column(children…), and
// ui.ColumnWithProps(ui.StackProps{…}, children…).
type split struct{ pkg, name, props string }

// splitFunctions did that in version 0.10.0.
var splitFunctions = []split{
	{"ui", "Column", "StackProps"}, {"ui", "Row", "StackProps"}, {"ui", "Stack", "StackProps"}, {"ui", "Wrap", "StackProps"},
	{"ui", "Box", "BoxProps"}, {"ui", "Grid", "GridProps"}, {"ui", "ScrollView", "ScrollProps"},
	{"widgets", "Card", "CardProps"}, {"widgets", "Toaster", "ToasterProps"}, {"widgets", "SplitView", "SplitViewProps"},
}

const withProps = "WithProps"

// renamedFunctions are the functions that got another name. The former ones still exist, so the compiler does not
// complain, and nobody has to change anything at once.
var renamedFunctions = []struct{ pkg, from, to string }{
	{"ui", "ComponentWith", "ComponentWithProps"}, {"ui", "ButtonWith", "ButtonWithProps"}, {"ui", "TextWith", "TextWithProps"},
}

// edit replaces some bytes of a file.
type edit struct {
	at, length int
	text       string
}

// apply returns the code after the edits, which must not overlap.
func apply(code []byte, edits []edit) []byte {
	slices.SortFunc(edits, func(a, b edit) int { return b.at - a.at }) // from the end, so that the places stay right
	for _, e := range edits {
		code = slices.Concat(code[:e.at], []byte(e.text), code[e.at+e.length:])
	}
	return code
}

// renameFunctions changes the names of functions in the project in a folder, and their calls if they were split. It does
// so only if the version of the framework that the project uses has the new ones. It returns the number of changes in each
// file.
func renameFunctions(dir string) (changed map[string]int, err error) {
	changed = map[string]int{}
	source, err := goOutput(dir, "list", "-m", "-f", "{{.Dir}}", framework)
	if err != nil {
		return nil, err
	}
	known := map[string]bool{}
	for _, pkg := range []string{"ui", "widgets"} {
		files, _ := filepath.Glob(filepath.Join(strings.TrimSpace(source), pkg, "*.go"))
		for _, f := range files {
			if code, err := os.ReadFile(f); err == nil && !strings.HasSuffix(f, "_test.go") {
				for _, name := range declared(f, code) {
					known[pkg+"."+name] = true
				}
			}
		}
	}
	return changed, goFiles(dir, func(name string) error {
		code, err := os.ReadFile(name)
		if err != nil || !bytes.Contains(code, []byte(framework+"/")) {
			return err
		}
		fset := token.NewFileSet()
		f, err := parser.ParseFile(fset, name, code, 0)
		if err != nil {
			return nil // it is being written; the compiler will tell
		}
		at := func(p token.Pos) int { return fset.Position(p).Offset }
		packages := importedFrom(f)
		var edits []edit
		ast.Inspect(f, func(n ast.Node) bool {
			switch n := n.(type) {
			case *ast.SelectorExpr:
				for _, r := range renamedFunctions {
					if n.Sel.Name == r.from && packages.of(n) == r.pkg && known[r.pkg+"."+r.to] {
						edits = append(edits, edit{at(n.Sel.Pos()), len(r.from), r.to})
					}
				}
			case *ast.CallExpr:
				called, ok := n.Fun.(*ast.SelectorExpr)
				if !ok || len(n.Args) == 0 {
					return true
				}
				props, ok := n.Args[0].(*ast.CompositeLit)
				if !ok {
					return true // the errors of the compiler tell more
				}
				typ, ok := props.Type.(*ast.SelectorExpr)
				for _, r := range splitFunctions {
					if !ok || called.Sel.Name != r.name || typ.Sel.Name != r.props || packages.of(called) != r.pkg || packages.of(typ) != r.pkg || !known[r.pkg+"."+r.name+withProps] {
						continue
					}
					if len(props.Elts) > 0 {
						edits = append(edits, edit{at(called.Sel.End()), 0, withProps})
						continue
					}
					// Without properties, there is only the content.
					from, to := at(props.Pos()), at(props.End())
					if comma := bytes.IndexByte(code[to:at(n.Rparen)], ','); comma >= 0 {
						to += comma + 1
						if len(n.Args) > 1 && (fset.Position(n.Args[1].Pos()).Line == fset.Position(props.End()).Line || fset.Position(props.Pos()).Line > fset.Position(n.Lparen).Line) {
							to = at(n.Args[1].Pos())
						}
					}
					edits = append(edits, edit{from, to - from, ""})
				}
			}
			return true
		})
		if len(edits) == 0 {
			return nil
		}
		changed[name] = len(edits)
		return os.WriteFile(name, apply(code, edits), 0o644)
	})
}

// imported are the packages of the framework by their names in a file.
type imported map[string]string

func importedFrom(f *ast.File) imported {
	packages := imported{}
	for _, i := range f.Imports {
		if p, ok := strings.CutPrefix(strings.Trim(i.Path.Value, "`\""), framework+"/"); ok {
			as := p[strings.LastIndex(p, "/")+1:]
			if i.Name != nil {
				as = i.Name.Name
			}
			packages[as] = p
		}
	}
	return packages
}

// of returns the package of ui.Row, or "" if it is something else.
func (m imported) of(s *ast.SelectorExpr) string {
	if x, ok := s.X.(*ast.Ident); ok && x.Obj == nil { // a variable that is called like the package has an Obj
		return m[x.Name]
	}
	return ""
}

// wrongCall matches the errors of the compiler for properties, usually in a variable, that are passed to a function which
// takes only content now.
var wrongCall = regexp.MustCompile(`(?m)^(?:vet: )?(\S[^:\n]*\.go):(\d+):(\d+): (?:cannot use .*\btype (\S+)\) as .* value in argument to \w+\.(\w+)\b.*|too many arguments in call to \w+\.(\w+)\n\s*have \(([^\s,)]+))`)

// splitOf returns what the error of a wrong call is about, or nil if it is about something else.
func splitOf(m []string) *split {
	name, typ := m[5]+m[6], m[4]+m[7]
	for i, r := range splitFunctions {
		if r.name == name && strings.HasSuffix(typ, "."+r.props) && ownType(typ) {
			return &splitFunctions[i]
		}
	}
	return nil
}

// callAt returns where the name of a function ends in the innermost call of it around a place, or -1.
func callAt(file string, code []byte, line, column int, r *split) int {
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, file, code, 0)
	if err != nil {
		return -1
	}
	end, packages := -1, importedFrom(f)
	place := fset.File(f.Pos()).LineStart(line) + token.Pos(column-1)
	ast.Inspect(f, func(n ast.Node) bool {
		if n == nil || place < n.Pos() || place > n.End() {
			return n == f
		}
		if call, ok := n.(*ast.CallExpr); ok && place > call.Lparen {
			if s, ok := call.Fun.(*ast.SelectorExpr); ok && s.Sel.Name == r.name && packages.of(s) == r.pkg {
				end = fset.Position(s.Sel.End()).Offset
			}
		}
		return true
	})
	return end
}

// renameProperties changes old names of properties, and calls of functions that were split, in the project in a folder.
// The errors of the compiler say where they are, so nothing else is touched. It returns the number of changes in each file.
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
		found := map[string][]edit{} // by file
		var failed error
		add := func(name, line, column string, change func(file string, code []byte, line, column int) (edit, bool)) {
			file := filepath.Join(dir, filepath.FromSlash(name))
			code, err := os.ReadFile(file)
			if err != nil {
				failed = err
				return
			}
			l, _ := strconv.Atoi(line)
			c, _ := strconv.Atoi(column)
			if e, ok := change(file, code, l, c); ok && !slices.Contains(found[file], e) { // tests compile a package twice
				found[file] = append(found[file], e)
			}
		}
		for _, m := range unknownName.FindAllStringSubmatch(string(out), -1) {
			old, typ := m[4]+m[6], m[5]+m[7]
			i := slices.IndexFunc(renamed, func(r struct{ from, to, version string }) bool { return r.from == old })
			if i < 0 || !ours(typ) {
				continue
			}
			add(m[1], m[2], m[3], func(_ string, code []byte, line, column int) (edit, bool) {
				at := column - 1
				for range line - 1 {
					at += bytes.IndexByte(code[at-column+1:], '\n') + 1
				}
				return edit{at, len(old), renamed[i].to}, at < len(code) && bytes.HasPrefix(code[at:], []byte(old))
			})
		}
		for _, m := range wrongCall.FindAllStringSubmatch(string(out), -1) {
			if r := splitOf(m); r != nil {
				add(m[1], m[2], m[3], func(file string, code []byte, line, column int) (edit, bool) {
					at := callAt(file, code, line, column, r)
					return edit{at, 0, withProps}, at >= 0
				})
			}
		}
		if failed != nil || len(found) == 0 {
			return changed, failed
		}
		for file, edits := range found {
			code, err := os.ReadFile(file)
			if err != nil {
				return changed, err
			}
			if err := os.WriteFile(file, apply(code, edits), 0o644); err != nil {
				return changed, err
			}
			changed[file] += len(edits)
		}
	}
	return changed, errors.New("the names of properties could not be changed completely")
}

// renameHint explains errors of the compiler about names that are different now. The command in it runs the greg of the
// project: an older one that is installed does not know them.
func renameHint(output string, p *project) string {
	explain := func(what, instead string) string {
		if p.tool && !p.replaced {
			return what + " This changes it in your code:\n\n    go tool greg upgrade " + p.framework + "\n"
		}
		return what + instead
	}
	for _, m := range unknownName.FindAllStringSubmatch(output, -1) {
		old, typ := m[4]+m[6], m[5]+m[7]
		for _, r := range renamed {
			if r.from == old && ownType(typ) {
				return explain(fmt.Sprintf("%s is called %s since GoReactGUI %s.", r.from, r.to, r.version), fmt.Sprintf(" Replace %s: with %s: in these places.", r.from, r.to))
			}
		}
	}
	for _, m := range wrongCall.FindAllStringSubmatch(output, -1) {
		if r := splitOf(m); r != nil {
			name := r.pkg + "." + r.name
			return explain(fmt.Sprintf("%s takes only its content since GoReactGUI 0.10.0. With properties, it is %[1]sWithProps(%s.%s{…}, …).", name, r.pkg, r.props), "")
		}
	}
	return ""
}

// updateCode changes the names of properties and functions that the project still uses in the old way, and says where.
func (c *cli) updateCode(dir string) error {
	list, left, err := variants(dir)
	if err != nil {
		return err
	}
	changed, err := renameFunctions(dir)
	if err != nil {
		return err
	}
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
		c.done("changed", fmt.Sprintf("%s: new names in %s", filepath.ToSlash(file), places))
	}
	for _, file := range left {
		fmt.Fprintf(c.out, "  %s %s: it is only compiled in special cases, and may contain old names\n", c.paint(c.out, bold, fmt.Sprintf("%-8s", "look at")), filepath.ToSlash(file))
	}
	return nil
}
