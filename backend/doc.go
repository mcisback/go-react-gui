// Package backend defines the contract between the framework and the code that
// opens a window, reports input and draws. Applications do not need it, except
// to select a backend. See docs/backends.md for a guide to writing one.
//
// # Lifecycle
//
// Backend.Run opens the window and then calls the Application, always from the
// same goroutine, called the UI thread here:
//
//	Start(host)               once
//	Frame(input) → output     once per displayed frame while anything happens
//	Stop()                    once, also if the loop ended with an error
//
// The backend owns the loop. It may draw the most recent output whenever it
// likes, and has to draw it again if the window's contents were lost.
//
// # Threads
//
// All methods of Host are called on the UI thread, during Start, Frame or Stop.
// The exception is Wake, which may be called from any goroutine.
//
// # Coordinates
//
// The origin is the top-left corner of the window's content and y points down.
// Lengths are logical units; the backend multiplies them by the scale of the
// display. Colors are sRGB with straight alpha and are blended in sRGB space.
//
// # Ownership
//
// The Application owns the commands it returns: they stay valid and unchanged
// until the next call of Frame, and the backend must not modify them. It also owns
// textures, from CreateTexture to DestroyTexture. The backend owns all else:
// fonts, glyph caches, render targets and the GPU copy of each texture.
package backend
