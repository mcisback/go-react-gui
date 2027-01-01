package ui

import (
	"cmp"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"time"

	"github.com/mcisback/go-react-gui/backend"
)

// A second start of an application reaches the first one through a socket in a folder of the user.

// errStarted tells that the application is running already, and knows about this start.
var errStarted = errors.New("the application is running already")

const againTimeout = 3 * time.Second

// runOnce returns a component that shows app and listens for further starts, or errStarted.
func runOnce(o *WindowOptions, app func(Context) Node) (once func(Context) Node, end func(), err error) {
	id := cmp.Or(o.ID, packagedID)
	if id == "" {
		return nil, nil, errors.New("WindowOptions.OnStartedAgain needs an ID, such as com.example.notes")
	}
	folder, err := os.UserCacheDir()
	if err != nil {
		return nil, nil, err
	}
	l, err := startOnce(filepath.Join(folder, "goreactgui"), id, os.Args[1:])
	if err != nil {
		return nil, nil, err
	}
	return func(ctx Context) Node {
		window := UseWindow(ctx)
		UseEffect(ctx, "started again", func() func() {
			v := window.handle.View()
			go serve(l, func(args []string) {
				v.Dispatch(func() {
					if r, ok := v.Host().(backend.Raiser); ok {
						r.Raise()
					}
					o.OnStartedAgain(args)
				})
			})
			return nil
		}, Once())
		return Component(app)
	}, func() { l.Close() }, nil
}

// startOnce makes this the only running application with an id. If there is one already, it gets the arguments, and the error is
// errStarted.
func startOnce(folder, id string, args []string) (net.Listener, error) {
	if err := os.MkdirAll(folder, 0o700); err != nil {
		return nil, err
	}
	// The path of a socket must be short.
	path := filepath.Join(folder, fmt.Sprintf("%x", sha256.Sum256([]byte(id)))[:12])
	// One after the other, or a start would remove what another one has just made.
	lock := path + "-lock"
	for end := time.Now().Add(2 * againTimeout); os.Mkdir(lock, 0o700) != nil; time.Sleep(10 * time.Millisecond) {
		if time.Now().After(end) {
			os.Remove(lock) // from a program that was ended at this moment
		}
	}
	defer os.Remove(lock)
	if tell(path, args) == nil {
		return nil, errStarted
	}
	os.Remove(path) // nobody answers, so it is left from a program that was ended
	return net.Listen("unix", path)
}

// tell passes the arguments on, and waits until they have arrived.
func tell(path string, args []string) error {
	c, err := net.DialTimeout("unix", path, againTimeout)
	if err != nil {
		return err
	}
	defer c.Close()
	c.SetDeadline(time.Now().Add(againTimeout))
	if err := json.NewEncoder(c).Encode(args); err != nil {
		return err
	}
	_, err = c.Read(make([]byte, 1))
	return err
}

// serve calls started for each further start, until the listener is closed.
func serve(l net.Listener, started func(args []string)) {
	for {
		c, err := l.Accept()
		if err != nil {
			return
		}
		go func() {
			defer c.Close()
			c.SetDeadline(time.Now().Add(againTimeout))
			var args []string
			if json.NewDecoder(c).Decode(&args) != nil {
				return
			}
			c.Write([]byte{1})
			started(args)
		}()
	}
}
