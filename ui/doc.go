// Package ui is a declarative, component-based toolkit for desktop interfaces.
//
// An interface is described by ordinary functions that return nodes. The
// framework keeps the tree of components alive between evaluations, evaluates
// only the components whose state changed, and draws the result on the GPU.
//
//	func Counter(ctx ui.Context) ui.Node {
//		count := ui.UseState(ctx, "count", 0)
//		return ui.ColumnWithProps(ui.StackProps{Gap: 16, Padding: 24},
//			ui.Text(fmt.Sprintf("Count: %d", count.Get())),
//			ui.Button("Increment", func() {
//				count.Update(func(n int) int { return n + 1 })
//			}),
//		)
//	}
//
//	func main() {
//		if err := ui.Run(ui.WindowOptions{Title: "Counter"}, Counter); err != nil {
//			log.Fatal(err)
//		}
//	}
//
// # Components
//
// A component is a function taking a Context and, optionally, props. Place one
// inside another with Component or ComponentWithProps rather than calling it
// directly: a direct call works, but shares the caller's identity and hooks.
//
// # Threads
//
// Components, effects and event handlers all run on the UI thread. State
// values, and Dispatch, may be used from any goroutine.
package ui
