// Moves the mouse on macOS: mouse drag x1 y1 x2 y2, or mouse files x y file ...
import AppKit

func post(_ type: CGEventType, _ x: Double, _ y: Double) {
	CGEvent(mouseEventSource: nil, mouseType: type, mouseCursorPosition: CGPoint(x: x, y: y), mouseButton: .left)?.post(tap: .cghidEventTap)
	usleep(50_000)
}

func drag(_ x1: Double, _ y1: Double, _ x2: Double, _ y2: Double) {
	post(.mouseMoved, x1, y1)
	usleep(200_000)
	post(.leftMouseDown, x1, y1)
	usleep(200_000)
	for i in 1...12 { post(.leftMouseDragged, x1 + (x2 - x1) * Double(i) / 12, y1 + (y2 - y1) * Double(i) / 12) }
	usleep(500_000)
	post(.leftMouseUp, x2, y2)
}

class Source: NSView, NSDraggingSource {
	var files: [URL] = []
	var dragging = false
	override func acceptsFirstMouse(for event: NSEvent?) -> Bool { true }
	override func mouseDown(with event: NSEvent) {}
	override func mouseDragged(with event: NSEvent) {
		if dragging { return }
		dragging = true
		let items = files.map { url -> NSDraggingItem in
			let item = NSDraggingItem(pasteboardWriter: url as NSURL)
			item.setDraggingFrame(NSRect(x: 0, y: 0, width: 32, height: 32), contents: NSWorkspace.shared.icon(forFile: url.path))
			return item
		}
		beginDraggingSession(with: items, event: event, source: self)
	}
	func draggingSession(_ s: NSDraggingSession, sourceOperationMaskFor c: NSDraggingContext) -> NSDragOperation { .copy }
	func draggingSession(_ s: NSDraggingSession, endedAt p: NSPoint, operation: NSDragOperation) {
		print("the other application: \(operation.rawValue == 0 ? "not dropped" : "dropped")")
		DispatchQueue.main.asyncAfter(deadline: .now() + 0.5) { exit(0) }
	}
}

setbuf(stdout, nil)
let a = CommandLine.arguments
func number(_ i: Int) -> Double { Double(a[i])! }
print("may move the mouse: \(CGPreflightPostEventAccess())")
if a[1] == "drag" {
	drag(number(2), number(3), number(4), number(5))
	exit(0)
}
let app = NSApplication.shared
app.setActivationPolicy(.accessory)
let height = NSScreen.screens[0].frame.height
let window = NSWindow(contentRect: NSRect(x: 20, y: height - 140, width: 80, height: 40), styleMask: .borderless, backing: .buffered, defer: false)
let view = Source(frame: NSRect(x: 0, y: 0, width: 80, height: 40))
view.files = a[4...].map { URL(fileURLWithPath: $0) }
window.contentView = view
window.backgroundColor = .orange
window.level = .floating
window.orderFrontRegardless()
DispatchQueue.global().asyncAfter(deadline: .now() + 0.8) { drag(60, 120, number(2), number(3)) }
DispatchQueue.main.asyncAfter(deadline: .now() + 15) { print("the other application: gave up"); exit(0) }
app.run()
