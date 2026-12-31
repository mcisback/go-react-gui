package greg

import (
	"bytes"
	"go/ast"
	"go/format"
	"go/parser"
	"go/token"
	"slices"
	"strings"
	"unicode/utf8"
)

// lineLimit is how long a line of generated code can be before it is spread over several ones.
const lineLimit = 90

// spread makes long lines of Go code easier to read: elements get a line for each property, and containers one for each
// child. gofmt does not do that. The code must be a complete file.
//
//	return ui.Row(ui.StackProps{Gap: 8},
//		label,
//		ui.ButtonWith(ui.ButtonProps{
//			Text:    "Save",
//			OnClick: c.Save,
//		}),
//	)
func spread(code []byte) ([]byte, error) {
	code, err := format.Source(code)
	for range 200 {
		var next []byte
		if err != nil {
			return nil, err
		}
		if next, err = spreadOnce(code); err != nil || next == nil {
			return code, err
		}
		code, err = format.Source(next)
	}
	return code, err
}

// spreadOnce breaks the outermost element in the first line that is too long. It returns nil if there is none.
func spreadOnce(code []byte) ([]byte, error) {
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, "", code, parser.ParseComments|parser.SkipObjectResolution)
	if err != nil {
		return nil, err
	}
	at := func(p token.Pos) int { return fset.Position(p).Offset }
	line := func(p token.Pos) int { return fset.Position(p).Line }
	long := map[int]bool{}
	for i, l := range bytes.Split(code, []byte("\n")) {
		text := string(l)
		if j := strings.Index(text, " // "); j >= 0 {
			text = text[:j] // comments may be longer
		}
		long[i+1] = utf8.RuneCountInString(strings.ReplaceAll(text, "\t", "    ")) > lineLimit
	}
	var breaks []int // where new lines begin
	comma := -1      // where one is missing at the end
	ast.Inspect(f, func(n ast.Node) bool {
		if n == nil || breaks != nil {
			return false
		}
		if !long[line(n.Pos())] && line(n.Pos()) == line(n.End()) {
			return false
		}
		// begins reports whether something is the first in its line.
		begins := func(p token.Pos) bool {
			before := code[:at(p)]
			return len(bytes.TrimSpace(before[bytes.LastIndexByte(before, '\n')+1:])) == 0
		}
		if c, ok := n.(*ast.CompositeLit); ok && line(c.Lbrace) != line(c.Rbrace) && len(c.Elts) > 1 {
			// It has several lines already. Then each property gets its own.
			if _, named := c.Elts[0].(*ast.KeyValueExpr); named {
				for _, e := range c.Elts {
					if !begins(e.Pos()) {
						breaks = append(breaks, at(e.Pos()))
					}
				}
				if last := c.Elts[len(c.Elts)-1]; line(last.End()) == line(c.Rbrace) {
					breaks, comma = append(breaks, at(c.Rbrace)), at(c.Rbrace)
				}
				if breaks != nil {
					return false
				}
			}
		}
		if c, ok := n.(*ast.CallExpr); ok && len(c.Args) > 1 && line(c.Lparen) != line(c.Rparen) && c.Ellipsis == token.NoPos && element(c) {
			// The children are below each other, so the bracket at the end is, too.
			if last := c.Args[len(c.Args)-1]; begins(last.Pos()) && line(last.End()) == line(c.Rparen) {
				breaks, comma = []int{at(c.Rparen)}, at(c.Rparen)
				return false
			}
		}
		var parts []ast.Expr
		var end token.Pos
		switch n := n.(type) {
		case *ast.CompositeLit:
			if len(n.Elts) == 0 || !long[line(n.Lbrace)] || line(n.Lbrace) != line(n.Rbrace) || at(n.Rbrace)-at(n.Pos()) < 40 {
				return true
			}
			if _, named := n.Elts[0].(*ast.KeyValueExpr); !named && !slices.ContainsFunc(n.Elts, big) {
				return true // a list of short values
			}
			parts, end = n.Elts, n.Rbrace
		case *ast.CallExpr:
			if len(n.Args) < 2 || !long[line(n.Lparen)] || line(n.Lparen) != line(n.Rparen) || n.Ellipsis != token.NoPos || at(n.Rparen)-at(n.Pos()) < 40 || !element(n) {
				return true
			}
			parts, end = n.Args, n.Rparen
			if _, props := n.Args[0].(*ast.CompositeLit); props {
				parts = parts[1:] // the properties stay behind the name
			}
		default:
			return true
		}
		for _, p := range parts {
			breaks = append(breaks, at(p.Pos()))
		}
		breaks = append(breaks, at(end))
		if last := bytes.TrimRight(code[:at(end)], " \t\n"); last[len(last)-1] != ',' {
			comma = at(end)
		}
		return false
	})
	if breaks == nil {
		return nil, nil
	}
	var out bytes.Buffer
	from := 0
	for _, b := range breaks {
		out.Write(bytes.TrimRight(code[from:b], " "))
		if b == comma {
			out.WriteByte(',')
		}
		out.WriteByte('\n')
		from = b
	}
	out.Write(code[from:])
	return out.Bytes(), nil
}

// element reports whether a call makes an element, such as ui.Row(…), whose arguments are its content.
func element(n *ast.CallExpr) bool {
	f := n.Fun
	if i, ok := f.(*ast.IndexExpr); ok {
		f = i.X
	}
	s, ok := f.(*ast.SelectorExpr)
	if !ok {
		return false
	}
	x, ok := s.X.(*ast.Ident)
	return ok && slices.Contains([]string{"ui", "widgets", "charts", "files"}, x.Name) && !strings.HasPrefix(s.Sel.Name, "Use")
}

// big reports whether a value of a list deserves a line of its own.
func big(e ast.Expr) bool {
	switch e := e.(type) {
	case *ast.CompositeLit:
		return true
	case *ast.CallExpr:
		return element(e)
	}
	return false
}
