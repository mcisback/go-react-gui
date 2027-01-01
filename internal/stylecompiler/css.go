package stylecompiler

import (
	"strings"
)

// This file splits CSS into rules and values. Sass has already checked the syntax and
// resolved everything beyond plain CSS, so it only has to deal with regular input.

type tokenKind uint8

const (
	tokIdent  tokenKind = iota
	tokFunc             // text is the name; the arguments follow up to the matching ")"
	tokHash             // text without "#"
	tokNumber           // text includes the unit
	tokString
	tokPunct
	tokSpace
)

type token struct {
	kind tokenKind
	text string
	at   int
}

func isIdentStart(c byte) bool {
	return c == '_' || c == '-' || c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= 0x80 || c == '\\'
}

func isDigit(c byte) bool { return c >= '0' && c <= '9' }

// tokenize splits s, whose first byte is at the given offset of the file.
func tokenize(s string, at int) (out []token) {
	for i := 0; i < len(s); {
		start := i
		add := func(k tokenKind, text string) { out = append(out, token{k, text, at + start}) }
		c := s[i]
		switch {
		case strings.HasPrefix(s[i:], "/*"):
			if n := strings.Index(s[i+2:], "*/"); n >= 0 {
				i += n + 4
			} else {
				i = len(s)
			}
		case c == ' ' || c == '\t' || c == '\n' || c == '\r':
			for i < len(s) && strings.IndexByte(" \t\n\r", s[i]) >= 0 {
				i++
			}
			add(tokSpace, " ")
		case c == '"' || c == '\'':
			i++
			var b strings.Builder
			for i < len(s) && s[i] != c {
				if s[i] == '\\' && i+1 < len(s) {
					i++
				}
				b.WriteByte(s[i])
				i++
			}
			i++
			add(tokString, b.String())
		case c == '#':
			i++
			for i < len(s) && (isIdentStart(s[i]) || isDigit(s[i])) {
				i++
			}
			add(tokHash, s[start+1:i])
		case isDigit(c) || (c == '.' || c == '-' || c == '+') && i+1 < len(s) && (isDigit(s[i+1]) || s[i+1] == '.' && i+2 < len(s) && isDigit(s[i+2])):
			i++
			for i < len(s) && (isDigit(s[i]) || s[i] == '.') {
				i++
			}
			if i+1 < len(s) && (s[i] == 'e' || s[i] == 'E') && (isDigit(s[i+1]) || s[i+1] == '-' && i+2 < len(s) && isDigit(s[i+2])) {
				for i += 2; i < len(s) && isDigit(s[i]); i++ {
				}
			}
			for i < len(s) && (s[i] == '%' || s[i] >= 'a' && s[i] <= 'z' || s[i] >= 'A' && s[i] <= 'Z') {
				i++
			}
			add(tokNumber, s[start:i])
		case isIdentStart(c):
			for i < len(s) && (isIdentStart(s[i]) || isDigit(s[i])) {
				i++
			}
			if i < len(s) && s[i] == '(' {
				i++
				add(tokFunc, strings.ToLower(s[start:i-1]))
			} else {
				add(tokIdent, s[start:i])
			}
		default:
			i++
			add(tokPunct, s[start:i])
		}
	}
	return out
}

// block is a rule or at-rule. Positions are offsets in the CSS.
type block struct {
	prelude string
	at      int
	decls   []declaration
	blocks  []block
}

type declaration struct {
	name, value string
	at, valueAt int
}

// parseBlocks parses the content of a file or block, starting at i. It returns the
// position after the closing brace.
func parseBlocks(s string, i int, b *block) int {
	start := i
	for i < len(s) {
		switch s[i] {
		case '/':
			if strings.HasPrefix(s[i:], "/*") {
				n := strings.Index(s[i:], "*/")
				if n < 0 {
					return len(s)
				}
				if strings.TrimSpace(s[start:i]) == "" {
					start = i + n + 2
				}
				i += n + 2
				continue
			}
		case '"', '\'':
			q := s[i]
			for i++; i < len(s) && s[i] != q; i++ {
				if s[i] == '\\' {
					i++
				}
			}
			if i >= len(s) { // it has no end
				i = len(s)
				continue
			}
		case '(':
			depth := 1
			for i++; i < len(s) && depth > 0; i++ {
				if s[i] == '(' {
					depth++
				} else if s[i] == ')' {
					depth--
				}
			}
			continue
		case ';':
			b.add(s, start, i)
			start = i + 1
		case '{':
			at := start + len(s[start:i]) - len(strings.TrimLeft(s[start:i], " \t\r\n"))
			child := block{prelude: strings.TrimSpace(s[start:i]), at: at}
			i = parseBlocks(s, i+1, &child)
			b.blocks = append(b.blocks, child)
			start = i
			continue
		case '}':
			b.add(s, start, i)
			return i + 1
		}
		i++
	}
	b.add(s, start, i)
	return i
}

func (b *block) add(s string, from, to int) {
	text := s[from:to]
	if strings.TrimSpace(text) == "" {
		return
	}
	at := from + len(text) - len(strings.TrimLeft(text, " \t\r\n"))
	name, value, ok := strings.Cut(s[at:to], ":")
	if !ok {
		b.decls = append(b.decls, declaration{strings.TrimSpace(s[at:to]), "", at, at})
		return
	}
	valueAt := at + len(name) + 1
	valueAt += len(value) - len(strings.TrimLeft(value, " \t\r\n"))
	b.decls = append(b.decls, declaration{strings.TrimSpace(name), strings.TrimSpace(value), at, valueAt})
}
