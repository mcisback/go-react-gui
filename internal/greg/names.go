package greg

import (
	"go/token"
	"strings"
	"unicode"
)

// words splits a name in any notation: DesktopTODOList, desktop-todo-list and "Desktop todo list"
// have the same words, apart from capital letters.
func words(s string) []string {
	var out []string
	r := []rune(s)
	start := -1
	end := func(i int) {
		if start >= 0 {
			out = append(out, string(r[start:i]))
		}
		start = -1
	}
	for i, c := range r {
		if !unicode.IsLetter(c) && !unicode.IsDigit(c) {
			end(i)
			continue
		}
		if start >= 0 && unicode.IsUpper(c) {
			// Before the "L" in "TodoList", and before the "L" in "TODOList".
			if !unicode.IsUpper(r[i-1]) || i+1 < len(r) && unicode.IsLower(r[i+1]) {
				end(i)
			}
		}
		if start < 0 {
			start = i
		}
	}
	end(len(r))
	return out
}

func capital(s string) string {
	r := []rune(s)
	r[0] = unicode.ToUpper(r[0])
	return string(r)
}

// joined puts the words together, after changing each of them.
func joined(s, between string, change func(string) string) string {
	w := words(s)
	for i := range w {
		w[i] = change(w[i])
	}
	return strings.Join(w, between)
}

func title(s string) string    { return joined(s, " ", capital) }         // Desktop TODO List
func kebab(s string) string    { return joined(s, "-", strings.ToLower) } // desktop-todo-list
func snake(s string) string    { return joined(s, "_", strings.ToLower) } // desktop_todo_list
func exported(s string) string { return joined(s, "", capital) }          // DesktopTODOList

// private returns the name for something inside of a package: desktopTODOList.
func private(s string) string {
	w := words(s)
	name := strings.ToLower(w[0]) + exported(strings.Join(w[1:], " "))
	if token.IsKeyword(name) {
		name += "_"
	}
	return name
}

// identifier reports whether a name can be turned into one for Go.
func identifier(s string) bool {
	return len(words(s)) > 0 && token.IsIdentifier(exported(s)) && token.IsExported(exported(s))
}
