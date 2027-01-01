package ui

import (
	"cmp"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"runtime/debug"
	"slices"
	"strings"
	"sync"
	"time"
)

// ErrorReports keeps errors in a folder, so that the user of an application can send them to you. See OpenErrorReports.
type ErrorReports struct {
	folder, header string

	mu    sync.Mutex
	seen  map[string]bool
	crash string // the file for an error that ends this program
}

// ErrorReport is an error that was saved, in this run of the application or an earlier one.
type ErrorReport struct {
	// File is the path of the report.
	File string
	// Time is when it happened.
	Time time.Time
	// Crash tells that the error ended the application.
	Crash bool
	// Text contains the error with the lines of code, and the versions of the application, of Go and of the system. The
	// message of a panic can contain data of the user, so show the text before you send it anywhere.
	Text string
}

const (
	maxReports   = 50 // files in the folder
	reportTime   = "20060102-150405.000"
	reportHeader = "----------\n" // between the versions and the error
)

// OpenErrorReports begins to save errors as text files in a folder. Without a folder, it takes one for the application below
// os.UserConfigDir. Use Save as WindowOptions.OnError for the errors that the application survives. Those that end it, such
// as a panic in a goroutine of your own, are saved without further work. At the next start, All returns them.
//
// Nothing is sent anywhere. A program has one file for errors that end it, so call this once, at the beginning of main.
func OpenErrorReports(folder string) (*ErrorReports, error) {
	program, err := os.Executable()
	if err != nil {
		program = "application"
	}
	name := strings.TrimSuffix(filepath.Base(program), ".exe")
	if folder == "" {
		base, err := os.UserConfigDir()
		if err != nil {
			return nil, fmt.Errorf("ui: there is no folder for error reports: %w", err)
		}
		folder = filepath.Join(base, cmp.Or(packagedID, name), "reports")
	}
	if err := os.MkdirAll(folder, 0o700); err != nil {
		return nil, fmt.Errorf("ui: error reports cannot be saved: %w", err)
	}
	r := &ErrorReports{folder: folder, seen: map[string]bool{}}
	r.header = fmt.Sprintf("%s\n%s, %s/%s\n", name, runtime.Version(), runtime.GOOS, runtime.GOARCH)
	if b, ok := debug.ReadBuildInfo(); ok {
		for _, m := range append([]*debug.Module{&b.Main}, b.Deps...) {
			if m.Path == b.Main.Path || m.Path == "github.com/mcisback/go-react-gui" {
				r.header += m.Path + " " + m.Version + "\n"
			}
		}
	}
	r.tidy()
	file, err := r.create("crash", "")
	if err != nil {
		return nil, fmt.Errorf("ui: error reports cannot be saved: %w", err)
	}
	r.crash = file.Name()
	err = debug.SetCrashOutput(file, debug.CrashOptions{})
	if err = errors.Join(err, file.Close()); err != nil {
		os.Remove(r.crash)
		return nil, fmt.Errorf("ui: error reports cannot be saved: %w", err)
	}
	return r, nil
}

// create writes a new file, which stays open.
func (r *ErrorReports) create(kind, text string) (*os.File, error) {
	f, err := os.CreateTemp(r.folder, kind+"-"+time.Now().UTC().Format(reportTime)+"-*.txt")
	if err != nil {
		return nil, err
	}
	if _, err := f.WriteString(r.header + reportHeader + text); err != nil {
		f.Close()
		os.Remove(f.Name())
		return nil, err
	}
	return f, nil
}

// Save writes an error to the log and into a file. The same error is saved once in each run, since it can appear in every
// frame. It can be called from any goroutine.
func (r *ErrorReports) Save(err error) {
	if err == nil {
		return
	}
	logError(err)
	text := err.Error() + "\n"
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.seen[text] || len(r.seen) >= maxReports {
		return
	}
	r.seen[text] = true
	var ce *ComponentError
	if errors.As(err, &ce) {
		text += "\n" + string(ce.Stack)
	}
	f, problem := r.create("error", text)
	if problem == nil {
		problem = f.Close()
	}
	if problem != nil {
		logError(fmt.Errorf("the error report cannot be saved: %w", problem))
	}
}

// All returns the saved errors, the latest first.
func (r *ErrorReports) All() ([]ErrorReport, error) {
	files, err := os.ReadDir(r.folder)
	if err != nil {
		return nil, fmt.Errorf("ui: error reports cannot be read: %w", err)
	}
	var out []ErrorReport
	for _, f := range files {
		kind, at, ok := reportName(f.Name())
		if !ok {
			continue
		}
		path := filepath.Join(r.folder, f.Name())
		text, err := os.ReadFile(path)
		if errors.Is(err, os.ErrNotExist) {
			continue // removed in the meantime, if the application runs twice
		} else if err != nil {
			return nil, fmt.Errorf("ui: error reports cannot be read: %w", err)
		}
		// Each run prepares a file for its end, which stays without an error if all goes well.
		if _, problem, _ := strings.Cut(string(text), reportHeader); problem != "" {
			out = append(out, ErrorReport{File: path, Time: at, Crash: kind == "crash", Text: string(text)})
		}
	}
	slices.SortStableFunc(out, func(a, b ErrorReport) int { return b.Time.Compare(a.Time) })
	return out, nil
}

// reportName reads what the name of a file says. Other files in the folder are left alone.
func reportName(name string) (kind string, at time.Time, ok bool) {
	kind, rest, _ := strings.Cut(name, "-")
	if kind != "crash" && kind != "error" || !strings.HasSuffix(name, ".txt") || len(rest) < len(reportTime) {
		return "", at, false
	}
	at, err := time.Parse(reportTime, rest[:len(reportTime)])
	return kind, at.Local(), err == nil
}

// Clear deletes the reports that All returns, for example after the user has sent them. Errors can be saved again afterwards.
func (r *ErrorReports) Clear() error {
	all, err := r.All()
	if err != nil {
		return err
	}
	for _, e := range all {
		if e := os.Remove(e.File); e != nil && !errors.Is(e, os.ErrNotExist) {
			err = errors.Join(err, e)
		}
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	clear(r.seen)
	return err
}

// Close ends the saving of errors that end the program. Call it at the end of main, with defer.
func (r *ErrorReports) Close() {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.crash != "" {
		debug.SetCrashOutput(nil, debug.CrashOptions{})
		os.Remove(r.crash)
		r.crash = ""
	}
}

// tidy removes the oldest reports, and files that runs without Close have left. Those could still belong to a program that is
// running, unless they are old.
func (r *ErrorReports) tidy() {
	if all, err := r.All(); err == nil && len(all) > maxReports {
		for _, e := range all[maxReports:] {
			os.Remove(e.File)
		}
	}
	files, _ := os.ReadDir(r.folder)
	for _, f := range files {
		if kind, at, ok := reportName(f.Name()); ok && kind == "crash" && time.Since(at) > 30*24*time.Hour {
			os.Remove(filepath.Join(r.folder, f.Name()))
		}
	}
}
