// Package stylecompiler turns SCSS and CSS into the typed stylesheets of package style.
// It is used by the command line tool and during development, never by finished
// applications.
package stylecompiler

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"net/url"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"strings"

	sass "github.com/shyim/go-sass"

	"github.com/mcisback/go-react-gui/themes/scss"
)

// themePrefix is the path under which stylesheets import the built-in themes.
const themePrefix = "goreactgui/themes/"

// Options configures a compilation.
type Options struct {
	// Sass is the path of a Dart Sass executable to use instead of the included
	// compiler.
	Sass string
	// LoadPaths are searched for imported files.
	LoadPaths []string
}

// output is CSS with a source map.
type output struct {
	css string
	pos func(line, col int) Position // both from 0
}

// Position is a place in a source file, counted from 1.
type Position struct {
	File      string
	Line, Col int
}

func (p Position) String() string { return fmt.Sprintf("%s:%d:%d", p.File, p.Line, p.Col) }

// builtin reports whether the file belongs to the built-in themes.
func (p Position) builtin() bool { return strings.HasPrefix(p.File, themePrefix) }

func runSass(file string, src []byte, o Options) (*output, error) {
	if strings.HasSuffix(file, ".css") {
		return &output{string(src), func(l, c int) Position { return Position{file, l + 1, c + 1} }}, nil
	}
	if o.Sass != "" {
		return runDartSass(file, o)
	}
	opts := sass.NewOptions().WithCharset(false).WithURL(file)
	opts.Importer = &importer{files: sass.NewFsImporter(append([]string{filepath.Dir(file)}, o.LoadPaths...))}
	r, err := sass.CompileWithSourceMap(string(src), opts)
	if err != nil {
		var e *sass.Error
		if errors.As(err, &e) {
			return nil, errors.New(strings.TrimSpace(e.Error()))
		}
		return nil, err
	}
	pos, err := sourcePositions([]byte(r.SourceMap.ToJSON()), file)
	if err != nil {
		return nil, err
	}
	return &output{r.CSS, pos}, nil
}

// importer adds the built-in themes to the files on disk.
type importer struct{ files *sass.FsImporter }

// themeFile finds a theme's file by the rules of Sass.
func themeFile(name string) (string, []byte, bool) {
	name = strings.TrimSuffix(path.Clean(name), ".scss")
	dir, base := path.Split(name)
	for _, c := range []string{name + ".scss", dir + "_" + base + ".scss", name + "/_index.scss", name + "/index.scss"} {
		if b, err := fs.ReadFile(scss.Source, c); err == nil {
			return c, b, true
		}
	}
	return "", nil, false
}

const themeScheme = "goreactgui-theme:"

func (i *importer) Canonicalize(u string, ctx *sass.CanonicalizeContext) (sass.CanonicalURL, bool, error) {
	name, ok := strings.CutPrefix(u, themePrefix)
	if !ok {
		if name, ok = strings.CutPrefix(u, themeScheme); !ok {
			// Relative to a theme.
			if ctx != nil && ctx.ContainingURL != nil {
				if from, inTheme := strings.CutPrefix(ctx.ContainingURL.String(), themeScheme); inTheme {
					name, ok = path.Join(path.Dir(from), u), true
				}
			}
		}
	}
	if ok {
		if file, _, found := themeFile(name); found {
			return sass.NewCanonicalURL(themeScheme + file), true, nil
		}
		return sass.CanonicalURL{}, false, nil
	}
	return i.files.Canonicalize(u, ctx)
}

func (i *importer) Load(u sass.CanonicalURL) (*sass.ImporterResult, bool, error) {
	if name, ok := strings.CutPrefix(u.String(), themeScheme); ok {
		_, b, found := themeFile(name)
		return &sass.ImporterResult{Contents: string(b), SourceMapURL: u.String(), HasSourceMapURL: true}, found, nil
	}
	r, ok, err := i.files.Load(u)
	if r != nil {
		// Otherwise the source map has only the last part of the path.
		r.SourceMapURL, r.HasSourceMapURL = u.String(), true
	}
	return r, ok, err
}

func runDartSass(file string, o Options) (*output, error) {
	tmp, err := os.MkdirTemp("", "goreactgui-sass-")
	if err != nil {
		return nil, err
	}
	defer os.RemoveAll(tmp)
	if err := os.CopyFS(filepath.Join(tmp, "goreactgui", "themes"), scss.Source); err != nil {
		return nil, err
	}
	out := filepath.Join(tmp, "out.css")
	args := []string{"--no-charset", "--source-map-urls=absolute", "--load-path=" + tmp}
	for _, p := range o.LoadPaths {
		args = append(args, "--load-path="+p)
	}
	cmd := exec.Command(o.Sass, append(args, file, out)...)
	if msg, err := cmd.CombinedOutput(); err != nil {
		return nil, fmt.Errorf("%s: %w\n%s", o.Sass, err, msg)
	}
	css, err := os.ReadFile(out)
	if err != nil {
		return nil, err
	}
	m, err := os.ReadFile(out + ".map")
	if err != nil {
		return nil, err
	}
	pos, err := sourcePositions(m, file)
	if err != nil {
		return nil, err
	}
	root, _ := filepath.EvalSymlinks(tmp)
	return &output{string(css), func(l, c int) Position {
		p := pos(l, c)
		for _, dir := range []string{tmp, root} {
			if rel, err := filepath.Rel(dir, p.File); err == nil && !strings.HasPrefix(rel, "..") {
				p.File = filepath.ToSlash(rel)
			}
		}
		if abs, err := filepath.Abs(file); err == nil && abs == p.File {
			p.File = file
		}
		return p
	}}, nil
}

// sourcePositions decodes a source map of version 3.
func sourcePositions(data []byte, main string) (func(line, col int) Position, error) {
	var m struct {
		Sources  []string
		Mappings string
	}
	if err := json.Unmarshal(data, &m); err != nil {
		return nil, fmt.Errorf("source map: %w", err)
	}
	for i, s := range m.Sources {
		if name, ok := strings.CutPrefix(s, themeScheme); ok {
			m.Sources[i] = themePrefix + name
		} else if u, err := url.Parse(s); err == nil && u.Scheme == "file" {
			m.Sources[i] = filepath.FromSlash(u.Path)
		}
	}
	type segment struct{ col, src, line, srcCol int }
	var lines [][]segment
	src, line, col := 0, 0, 0
	for l := range strings.SplitSeq(m.Mappings, ";") {
		var segs []segment
		out := 0
		for s := range strings.SplitSeq(l, ",") {
			f := vlq(s)
			if len(f) == 0 {
				continue
			}
			out += f[0]
			if len(f) >= 4 {
				src, line, col = src+f[1], line+f[2], col+f[3]
				segs = append(segs, segment{out, src, line, col})
			}
		}
		lines = append(lines, segs)
	}
	return func(l, c int) Position {
		// The closest mapping at or before the position; Sass maps at least
		// every selector and declaration.
		for ; l >= 0; l-- {
			if l < len(lines) {
				for i := len(lines[l]) - 1; i >= 0; i-- {
					if s := lines[l][i]; s.col <= c && s.src < len(m.Sources) {
						return Position{m.Sources[s.src], s.line + 1, s.srcCol + 1}
					}
				}
			}
			c = 1 << 30
		}
		return Position{main, 1, 1}
	}, nil
}

func vlq(s string) (out []int) {
	const digits = "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789+/"
	value, shift := 0, 0
	for _, r := range s {
		d := strings.IndexRune(digits, r)
		value |= (d & 31) << shift
		shift += 5
		if d&32 == 0 {
			if value&1 != 0 {
				value = -(value >> 1)
			} else {
				value >>= 1
			}
			out = append(out, value)
			value, shift = 0, 0
		}
	}
	return out
}
