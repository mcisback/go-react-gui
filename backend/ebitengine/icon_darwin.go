package ebitengine

import (
	"image"
	"runtime"

	"github.com/ebitengine/purego/objc"

	"github.com/mcisback/go-react-gui/internal/appicon"
)

// setIcon sets the icon in the Dock, which Ebitengine does not do. The application must be running.
func setIcon(scaled func(sizes ...int) []*image.NRGBA) {
	data := appicon.PNG(scaled(512)[0])
	runtime.LockOSThread() // for the pool
	defer runtime.UnlockOSThread()
	pool := objc.ID(objc.GetClass("NSAutoreleasePool")).Send(objc.RegisterName("new"))
	defer pool.Send(objc.RegisterName("release"))
	bytes := objc.ID(objc.GetClass("NSData")).Send(objc.RegisterName("dataWithBytes:length:"), &data[0], uint(len(data)))
	icon := objc.ID(objc.GetClass("NSImage")).Send(objc.RegisterName("alloc")).Send(objc.RegisterName("initWithData:"), bytes)
	if icon == 0 {
		return
	}
	app := objc.ID(objc.GetClass("NSApplication")).Send(objc.RegisterName("sharedApplication"))
	// The caller runs on another thread than the interface of macOS.
	app.Send(objc.RegisterName("performSelectorOnMainThread:withObject:waitUntilDone:"),
		objc.RegisterName("setApplicationIconImage:"), icon, false)
	icon.Send(objc.RegisterName("release")) // the message above holds it
}
