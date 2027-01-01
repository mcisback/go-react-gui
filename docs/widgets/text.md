# Text, icons and images

- [Text](#text) · [Heading, Paragraph, Caption, Label](#heading-paragraph-caption-label) · [ErrorText](#errortext) ·
  [Truncated](#truncated) · [SelectableText](#selectabletext) · [Link](#link)
- [Code, CodeBlock, Kbd](#code-codeblock-kbd) · [Quote](#quote)
- [Icon](#icon) · [Image](#image)

<!-- given: func open() {} -->

## Text

`ui.Text` shows plain text. `ui.TextWithProps` adds classes for a stylesheet, and `ui.StyledText` sets the appearance in Go.

<!-- show: text 420x130 -->
<img src="../images/widgets/text.png" width="420" alt="Three texts in different styles">

```go
return ui.ColumnWithProps(ui.StackProps{Gap: 8},
	ui.Text("Plain text"),
	ui.TextWithProps(ui.TextProps{
		CSSClasses: []string{"muted"},
	}, "Muted, a class of the built-in themes"),
	ui.StyledText(ui.TextStyle{
		Size:   24,
		Weight: ui.WeightBold,
		Color:  ui.Hex("#2563eb"),
	},
		"Styled in Go",
	),
)
```

Text continues on the next line when there is no more room, and at `\n`. What a `TextStyle` leaves out comes from the
surroundings: `Family`, `Size`, `Weight`, `Italic`, `LineHeight`, `Color`, `Align` and `MaxLines`.

A text has one style. To mix several on a line, put them into a `Row`.

**Your own font.** Two families are built in: a sans-serif one, with the empty name, and `ui.FamilyMonospace`. Add others
when the window opens. Text looks the same everywhere, because it does not use the fonts of the system. Only characters that are in none of your fonts come from there, such as Chinese, Japanese, Korean, Arabic or Thai in an
application with the built-in fonts. They appear a moment later, since a font has to be found first. If the system has none, you see a box. To be sure, add a font of your own.

**Emoji** work in every text, in color: `ui.Text("Done 🎉")`. They also come from the system, so they look different on Windows, macOS and Linux. For the same ones everywhere, add a font such as Noto Color Emoji to `Fonts`. In tests
without a window, they are boxes.

```go
//go:embed Inter-Regular.ttf
var inter []byte

var options = ui.WindowOptions{
	Title: "App",
	Fonts: []ui.FontFile{{Family: "Inter", Data: inter}},
}
```

All options: [`Text`](../reference/ui.md#text), [`TextWithProps`](../reference/ui.md#textwithprops),
[`StyledText`](../reference/ui.md#styledtext), [`TextStyle`](../reference/ui.md#textstyle).

## Heading, Paragraph, Caption, Label

Ready-made styles for the usual kinds of text. A `Heading` has a level from 1 to 4.

<!-- show: typography 460x250 -->
<img src="../images/widgets/typography.png" width="460" alt="Headings, a paragraph, a caption and a label">

```go
return ui.ColumnWithProps(ui.StackProps{Gap: 8},
	widgets.Heading(1, "Heading 1"),
	widgets.Heading(2, "Heading 2"),
	widgets.Heading(3, "Heading 3"),
	widgets.Paragraph("A paragraph has more space between its lines, so that longer texts are easy to read."),
	widgets.Caption("A caption is small and muted."),
	widgets.Label("A label names a control"),
)
```

## ErrorText

A message about a mistake. An empty text shows nothing, so you need no condition around it.

<!-- show: errortext 360x60 -->
<img src="../images/widgets/errortext.png" width="360" alt="A red message">

```go
return widgets.ErrorText("This name is taken already")
```

Inputs have a property `Error` for the same purpose; see [Input](inputs.md#input).

## Truncated

Cuts a text off after a number of lines, with an ellipsis.

<!-- show: truncated 320x80 -->
<img src="../images/widgets/truncated.png" width="320" alt="A text that ends with an ellipsis">

```go
return widgets.Truncated("A long description that would take up many lines in a small card, if it was not cut off somewhere.", 2)
```

## SelectableText

Text that the user can select with the mouse and copy, such as an address or a serial number. Ordinary text cannot be
selected.

<!-- show: selectabletext 360x70 -->
<img src="../images/widgets/selectabletext.png" width="360" alt="Text to select">

```go
return widgets.SelectableText("Serial number: 4711-0815")
```

## Link

A text that does something when it is clicked. To open a web page, call the program of the system for it; there is a
[recipe](../recipes.md#opening-a-web-page).

<!-- show: link 300x60 -->
<img src="../images/widgets/link.png" width="300" alt="A link">

```go
return ui.Row(widgets.Link("Read the manual", open))
```

## Code, CodeBlock, Kbd

`Code` is for a few words inside of a line, `CodeBlock` for several lines, and `Kbd` shows keys. `CodeBlock` does not
color the code.

<!-- show: code 420x170 -->
<img src="../images/widgets/code.png" width="420" alt="Code and keys">

```go
return ui.ColumnWithProps(ui.StackProps{Gap: 12},
	ui.RowWithProps(ui.StackProps{Gap: 8, Align: ui.AlignCenter},
		ui.Text("Run"),
		widgets.Code("greg dev"),
		ui.Text("or press"),
		widgets.Kbd("Ctrl", "K"),
	),
	widgets.CodeBlock("func main() {\n    fmt.Println(\"Hello\")\n}"),
)
```

## Quote

<!-- show: quote 360x90 -->
<img src="../images/widgets/quote.png" width="360" alt="A quotation with its author">

```go
return widgets.Quote(
	ui.Text("Simplicity is complicated."),
	widgets.Caption("Rob Pike"),
)
```

## Icon

An icon has the color of the text around it, and is sharp at every size. Package `icons` contains about 90, which
`greg icons` lists; `greg icons arrow` finds some of them.

<!-- show: icon 300x70 -->
<img src="../images/widgets/icon.png" width="300" alt="Five icons">

```go
return ui.RowWithProps(ui.StackProps{Gap: 14, Align: ui.AlignCenter},
	ui.Icon(ui.IconProps{Icon: icons.Search}),
	ui.Icon(ui.IconProps{Icon: icons.Heart, Size: 24}),
	ui.Icon(ui.IconProps{Icon: icons.Globe, Size: 24}),
	ui.Icon(ui.IconProps{Icon: icons.Zap, Size: 24}),
	ui.Icon(ui.IconProps{Icon: icons.Settings, Size: 32}),
)
```

**Your own icon** is a path in the notation of SVG, in a square of 24 units:

```go
var diamond = &icons.Icon{D: "M12 3l9 9-9 9-9-9z"}
```

All options: [`Icon`](../reference/ui.md#icon), [the list of icons](../reference/icons.md).

## Image

Shows a picture. Decode it once, and keep the result: its copy on the graphics card is made when it is first visible, and
freed when nothing shows it anymore.

```go
func load(file string) (*ui.Bitmap, error) {
	f, err := os.Open(file)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	img, err := png.Decode(f)
	if err != nil {
		return nil, err
	}
	return ui.NewBitmap(img), nil
}
```

<!-- given: func gradientImage() image.Image { img := image.NewRGBA(image.Rect(0, 0, 240, 150)); for y := range 150 { for x := range 240 { img.Set(x, y, color.RGBA{uint8(x), uint8(90 + y), 200, 255}) } }; return img } -->

<!-- given: var photo = ui.NewBitmap(gradientImage()) -->

<!-- show: image 300x140 -->
<img src="../images/widgets/image.png" width="300" alt="A picture">

```go
return ui.Image(photo, ui.ImageProps{Width: ui.Px(160)}) // the height follows from the proportions
```

For JPEG files, import `_ "image/jpeg"` and use `image.Decode`. Do not change the image afterwards; make another bitmap. Its
sides can have up to 8190 pixels. A large file takes time to decode: do it on a
[goroutine](../components.md#goroutines).

All options: [`Image`](../reference/ui.md#image).
