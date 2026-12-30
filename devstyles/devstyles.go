// Package devstyles applies changes of stylesheets to a running application. It is meant
// for development only, since it contains the Sass compiler. Keep it out of releases with
// a build tag:
//
//	//go:build dev
//
//	func init() {
//		watchStyles = func(theme *ui.Theme) {
//			devstyles.Watch(theme, map[string]*ui.Stylesheet{"theme.scss": ThemeStyles}, nil)
//		}
//	}
package devstyles

import (
	"log"
	"os"
	"path/filepath"
	"time"

	"github.com/mcisback/go-react-gui/internal/stylecompiler"
	"github.com/mcisback/go-react-gui/style"
)

// Watch compiles the given files again after every change in their folders and replaces the
// sheets in the theme. State, focus and everything else in the application remain. Sheets
// that belong to a component have to be registered with Theme.OverrideComponent or
// ReplaceComponent for that. Problems are passed to report, or logged if it is nil, and the
// last working version stays in use. stop ends watching.
func Watch(theme *style.Theme, files map[string]*style.Sheet, report func(error)) (stop func()) {
	if report == nil {
		report = func(err error) { log.Printf("devstyles: %v", err) }
	}
	current := map[string]*style.Sheet{}
	last := map[string]time.Time{}
	for file, sheet := range files {
		current[file], last[file] = sheet, newest(file)
	}
	done := make(chan struct{})
	go func() {
		tick := time.NewTicker(250 * time.Millisecond)
		defer tick.Stop()
		for {
			select {
			case <-done:
				return
			case <-tick.C:
			}
			for file := range files {
				t := newest(file)
				if t.Equal(last[file]) {
					continue
				}
				last[file] = t
				sheet, err := stylecompiler.CompileFile(file, stylecompiler.Options{})
				if err != nil {
					report(err)
					continue
				}
				theme.ReplaceSheet(current[file], sheet)
				current[file] = sheet
			}
		}
	}()
	return func() { close(done) }
}

// newest returns the time of the last change to a stylesheet in the folder of the file or
// below, because it may import any of them.
func newest(file string) (t time.Time) {
	filepath.WalkDir(filepath.Dir(file), func(p string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return nil
		}
		if e := filepath.Ext(p); e == ".scss" || e == ".css" {
			if i, err := d.Info(); err == nil && i.ModTime().After(t) {
				t = i.ModTime()
			}
		}
		return nil
	})
	return t
}
