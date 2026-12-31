package files

import (
	"bytes"
	"errors"
	"image"
	_ "image/gif" // formats that Preview shows
	_ "image/jpeg"
	_ "image/png"
	"io"
	"os"
	"unicode/utf8"

	"github.com/mcisback/go-react-gui/icons"
	"github.com/mcisback/go-react-gui/ui"
	"github.com/mcisback/go-react-gui/widgets"
)

// Limits of a preview.
const (
	maxText   = 64 << 10 // bytes
	maxFile   = 40 << 20 // of a picture, in bytes
	maxPixels = 50_000_000
)

// Preview shows what is in a file: the beginning of a text, a picture (PNG, JPEG or GIF), or its
// size and date. The file is read in the background. Its name in stylesheets is "preview".
func Preview(e Entry) ui.Node {
	return ui.Keyed(e.Path, ui.ComponentWithProps(preview, e))
}

type content struct {
	done    bool
	err     error
	text    string
	cut     bool
	picture *ui.Bitmap
}

func preview(ctx ui.Context, e Entry) ui.Node {
	state := ui.UseState(ctx, "content", content{})
	ui.UseEffect(ctx, "read", func() func() {
		if e.Path == "" || e.Folder {
			state.Set(content{done: true})
			return nil
		}
		wanted := make(chan struct{})
		go func() {
			c := readContent(e)
			select {
			case <-wanted:
			default:
				state.Set(c)
			}
		}()
		return func() { close(wanted) }
	}, ui.On(e.Path, e.Size, e.Modified))

	c := state.Get()
	var body ui.Node
	switch {
	case e.Path == "":
		return widgets.EmptyState(widgets.EmptyStateProps{Icon: icons.File, Title: "No file selected"})
	case !c.done:
		body = widgets.SkeletonText(5)
	case c.err != nil:
		body = widgets.Alert(widgets.AlertProps{Tone: widgets.Danger, Text: message(c.err, "file")})
	case c.picture != nil:
		size := c.picture.Img.Bounds().Size()
		// Large pictures get the available width, small ones keep their size.
		style := ui.Style{MaxWidth: ui.Px(float64(size.X)), Width: ui.Percent(100), Aspect: float64(size.X) / float64(max(1, size.Y))}
		body = ui.Canvas(ui.BoxProps{Style: style}, func(p *ui.Painter) {
			p.Image(c.picture, ui.Rect{W: p.Width, H: p.Height})
		})
	case c.text != "":
		note := ui.Node(nil)
		if c.cut {
			note = widgets.Caption("Only the beginning is shown.")
		}
		body = ui.Fragment(ui.ColumnWithProps(ui.StackProps{CSSClasses: []string{"codeblock"}}, widgets.SelectableText(c.text)), note)
	}
	details := []widgets.Detail{{Label: "Kind", Value: kindOf(e)}, {Label: "Modified", Value: e.Modified.Format("2006-01-02 15:04")}}
	if !e.Folder {
		details = append(details, widgets.Detail{Label: "Size", Value: FormatSize(e.Size)})
	}
	return ui.ScrollViewWithProps(ui.ScrollProps{CSSClasses: []string{"preview"}, Gap: 12},
		ui.RowWithProps(ui.StackProps{Gap: 8, Align: ui.AlignCenter}, ui.Icon(ui.IconProps{Icon: IconFor(e), Size: 20}), widgets.Heading(4, e.Name)),
		body, widgets.DescriptionList(details...))
}

func readContent(e Entry) (c content) {
	c.done = true
	info, err := os.Stat(e.Path)
	if err != nil {
		c.err = err
		return c
	}
	if !info.Mode().IsRegular() {
		return c // reading a device or pipe could take forever
	}
	f, err := os.Open(e.Path)
	if err != nil {
		c.err = err
		return c
	}
	defer f.Close()
	head := make([]byte, maxText+1)
	n, err := io.ReadFull(f, head)
	if err != nil && !errors.Is(err, io.EOF) && !errors.Is(err, io.ErrUnexpectedEOF) {
		c.err = err
		return c
	}
	head = head[:n]
	if size, _, err := image.DecodeConfig(bytes.NewReader(head)); err == nil && info.Size() <= maxFile && size.Width*size.Height <= maxPixels {
		if _, err := f.Seek(0, io.SeekStart); err != nil {
			c.err = err
			return c
		}
		if img, _, err := image.Decode(f); err == nil {
			c.picture = ui.NewBitmap(img)
		}
		return c
	}
	if c.cut = n > maxText; c.cut {
		head = head[:maxText]
		for i := 0; i < utf8.UTFMax && !utf8.Valid(head); i++ {
			head = head[:len(head)-1] // the last character may be incomplete
		}
	}
	if utf8.Valid(head) && !bytes.ContainsRune(head, 0) {
		c.text = string(head)
	}
	return c
}
