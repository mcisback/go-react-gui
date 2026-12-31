package ebitengine

import (
	"context"
	"errors"
	"fmt"
	"runtime"
	"slices"
	"strings"
	"time"

	"golang.design/x/clipboard"
)

// Ebitengine has no clipboard functions, so this uses a separate library. It
// needs neither CGO nor helper programs.

// clipboardTimeout bounds how long the window can freeze. On Linux, reading means
// asking the application that owns the content, which may not respond.
const clipboardTimeout = time.Second

// maxClipboardX11 is what fits into a single X11 request. The library does not
// implement the protocol for transferring more in several parts (INCR).
const maxClipboardX11 = 256_000

var (
	errClipboardSize  = errors.New("the text is too large")
	errClipboardParts = errors.New("the text is empty or too large")
)

// mayUseX11 is true wherever the library may choose X11. It does not tell whether
// it uses Wayland instead, so the limit applies there too.
const mayUseX11 = runtime.GOOS != "windows" && runtime.GOOS != "darwin"

// isTransferInParts recognizes the announcement of a transfer in parts, which the
// library returns as if it were the text: a 32-bit size. Up to 16 MB, its last
// byte is zero, which does not occur in text.
func isTransferInParts(b []byte) bool { return len(b) == 4 && b[3] == 0 }

// ReadClipboard implements backend.Clipboard.
func (h *host) ReadClipboard() (string, error) {
	text, err := withTimeout(func(ctx context.Context) ([]byte, error) {
		text, err := clipboard.Read(ctx, clipboard.FmtText)
		if !mayUseX11 {
			return text, err
		}
		if errors.Is(err, clipboard.ErrNoData) {
			// Some applications announce a transfer in parts without a size.
			if formats, _ := clipboard.Formats(ctx); slices.Contains(formats, clipboard.FmtText) {
				return nil, errClipboardParts
			}
		}
		if isTransferInParts(text) {
			return nil, errClipboardParts
		}
		return text, err
	})
	if errors.Is(err, clipboard.ErrNoData) {
		return "", nil
	}
	if err != nil {
		return "", fmt.Errorf("read clipboard: %w", err)
	}
	// Windows stores line breaks as "\r\n".
	return strings.ReplaceAll(string(text), "\r\n", "\n"), nil
}

// WriteClipboard implements backend.Clipboard.
func (h *host) WriteClipboard(text string) error {
	if mayUseX11 && len(text) > maxClipboardX11 {
		return fmt.Errorf("write clipboard: %w", errClipboardSize)
	}
	_, err := withTimeout(func(ctx context.Context) (struct{}, error) {
		_, err := clipboard.Write(ctx, clipboard.FmtText, []byte(text))
		return struct{}{}, err
	})
	if err != nil {
		return fmt.Errorf("write clipboard: %w", err)
	}
	return nil
}

// withTimeout runs an operation of the library, which is initialized on first use.
func withTimeout[T any](fn func(context.Context) (T, error)) (T, error) {
	return abandonAfter(clipboardTimeout, func(ctx context.Context) (v T, err error) {
		if err = clipboard.Init(); err != nil {
			return v, err
		}
		return fn(ctx)
	})
}

// abandonAfter stops waiting for fn if it takes too long. The library does not
// honor the context everywhere, so relying on fn to return would not be enough.
func abandonAfter[T any](limit time.Duration, fn func(context.Context) (T, error)) (T, error) {
	type result struct {
		value T
		err   error
	}
	ctx, cancel := context.WithTimeout(context.Background(), limit)
	defer cancel()
	done := make(chan result, 1)
	go func() {
		v, err := fn(ctx)
		done <- result{v, err}
	}()
	select {
	case r := <-done:
		return r.value, r.err
	case <-ctx.Done():
		var zero T
		return zero, errors.New("no response from the clipboard")
	}
}
