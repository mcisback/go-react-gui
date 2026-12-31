package trace

import (
	"encoding/json"
	"fmt"
	"io"
	"strings"
	"unicode/utf8"
)

// JSON writes each record as a line of JSON.
func JSON(w io.Writer) func(Record) {
	e := json.NewEncoder(w)
	e.SetEscapeHTML(false)
	return func(r Record) { e.Encode(r) }
}

// Text writes records for people: one line for each, below what caused it.
func Text(w io.Writer, color bool) func(Record) {
	depth := map[int]int{}
	paint := func(code, s string) string {
		if !color || s == "" {
			return s
		}
		return "\x1b[" + code + "m" + s + "\x1b[0m"
	}
	const gray = "90"
	colors := map[string]string{Input: "1", Call: "36", State: "33", Emit: "35", Async: "34", Problem: "31;1"}
	return func(r Record) {
		level := 0
		if r.Cause > 0 {
			level = depth[r.Cause] + 1
		}
		depth[r.N] = level
		delete(depth, r.N-2000) // nothing goes on for so long
		start := "            "
		if r.Cause == 0 {
			start = r.Time.Format("15:04:05.000")
		}
		text := r.Name
		if r.Target != "" {
			text += " " + r.Target
		}
		switch {
		case r.Kind == State:
			text += " " + r.From + " → " + r.To
		case r.Value != "":
			text += " " + r.Value
		}
		if r.Prop != "" {
			text += " (" + r.Prop + ")"
		}
		if r.Took > 0 {
			text += fmt.Sprintf(" after %.0f ms", r.Took)
		}
		if r.Note != "" {
			text += ": " + r.Note
		}
		where := r.Path
		if r.At != "" {
			if where = r.At; r.By != "" {
				where += " " + r.By
			}
		}
		kind := r.Kind + strings.Repeat(" ", max(0, 8-len(r.Kind)))
		line := strings.Repeat("  ", min(level, 8)) + text
		gap := strings.Repeat(" ", max(2, 78-utf8.RuneCountInString(line)))
		if where == "" {
			gap = ""
		}
		fmt.Fprintf(w, "%s  %s%s%s%s\n", paint(gray, start), paint(colors[r.Kind], kind), line, gap, paint(gray, where))
	}
}
