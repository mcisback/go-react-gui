package widgets

import (
	"fmt"

	"github.com/mcisback/go-react-gui/ui"
)

// Heading shows a heading of level 1, the largest, to 4. In stylesheets it is a text with
// the class h1 to h4.
func Heading(level int, s string) ui.Node { return text(fmt.Sprintf("h%d", max(1, min(4, level))), s) }

// Paragraph shows running text. Its class is "paragraph".
func Paragraph(s string) ui.Node { return text("paragraph", s) }

// Caption shows small, muted text. Its classes are "small" and "muted".
func Caption(s string) ui.Node { return text("small muted", s) }

// Label shows the title of a control. Its class is "label".
func Label(s string) ui.Node { return text("label", s) }

// ErrorText shows a problem next to where it occurred, and nothing if s is empty. Its class is
// "error".
func ErrorText(s string) ui.Node {
	if s == "" {
		return nil
	}
	return text("error small", s)
}

// Truncated shows at most some lines of a text, with an ellipsis if there is more.
func Truncated(s string, lines int) ui.Node {
	return ui.TextWithProps(ui.TextProps{MaxLines: max(1, lines)}, s)
}

// Code shows a short piece of code. Its name in stylesheets is "code".
func Code(s string) ui.Node { return ui.BoxWithProps(ui.BoxProps{Name: "code"}, ui.Text(s)) }

// CodeBlock shows lines of code that can be selected and copied. Its name in stylesheets is
// "codeblock". Long lines wrap.
func CodeBlock(s string) ui.Node { return ui.ComponentWithProps(codeBlock, s) }

func codeBlock(ctx ui.Context, s string) ui.Node {
	return ui.StackWithProps(ui.StackProps{CSSClasses: []string{"codeblock"}},
		SelectableText(s),
		ui.BoxWithProps(ui.BoxProps{Style: ui.Style{Absolute: true, Top: ui.Px(4), Right: ui.Px(4)}}, CopyButton(CopyButtonProps{Text: s})))
}

// SelectableText shows text of any length that the user can select and copy. In
// stylesheets it is a "textarea" with the class "plain".
func SelectableText(s string) ui.Node {
	rows := 1
	for _, r := range s {
		if r == '\n' {
			rows++
		}
	}
	return ui.TextArea(ui.TextAreaProps{Rows: rows, TextFieldProps: ui.TextFieldProps{Value: s, ReadOnly: true, CSSClasses: []string{"plain"}}})
}

// Quote shows a quotation. Its name in stylesheets is "quote".
func Quote(children ...ui.Node) ui.Node {
	return ui.BoxWithProps(ui.BoxProps{Name: "quote"}, children...)
}

// Kbd shows keys, for example Kbd("Ctrl", "K"). Each is a "kbd" in stylesheets.
func Kbd(keys ...string) ui.Node {
	var out []ui.Node
	for _, k := range keys {
		out = append(out, ui.BoxWithProps(ui.BoxProps{Name: "kbd"}, ui.Text(k)))
	}
	return ui.RowWithProps(ui.StackProps{Gap: 3, Align: ui.AlignCenter}, out...)
}

// Link shows text that can be clicked.
func Link(s string, onClick func()) ui.Node {
	return ui.ButtonWithProps(ui.ButtonProps{Variant: ui.Link, Text: s, OnClick: onClick})
}
