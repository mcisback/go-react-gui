// Reads the window of readertest through the accessibility API of macOS, as VoiceOver does, and uses it. See check.sh.
import ApplicationServices
import Foundation

let app = AXUIElementCreateApplication(pid_t(CommandLine.arguments[1])!)
let out = CommandLine.arguments[2]
var status: Int32 = 0

func check(_ what: String, _ ok: Bool, _ more: String = "") {
    print((ok ? "PASS: " : "FAIL: ") + what + (ok ? "" : " " + more))
    if !ok { status = 1 }
}
func until(_ seconds: Double = 8, _ fn: () -> Bool) -> Bool {
    let end = Date().addingTimeInterval(seconds)
    while !fn() {
        if Date() > end { return false }
        usleep(100_000)
    }
    return true
}
func get(_ e: AXUIElement, _ name: String) -> AnyObject? {
    var v: AnyObject?
    return AXUIElementCopyAttributeValue(e, name as CFString, &v) == .success ? v : nil
}
func text(_ e: AXUIElement, _ name: String) -> String { get(e, name).map { "\($0)" } ?? "" }
func title(_ e: AXUIElement) -> String {
    for name in [kAXTitleAttribute, kAXDescriptionAttribute] where text(e, name) != "" { return text(e, name) }
    return text(e, kAXRoleAttribute) == kAXStaticTextRole ? text(e, kAXValueAttribute) : ""
}
func every(_ e: AXUIElement, _ depth: Int = 0) -> [AXUIElement] {
    let inside = depth < 20 ? (get(e, kAXChildrenAttribute) as? [AXUIElement] ?? []) : []
    return [e] + inside.flatMap { every($0, depth + 1) }
}
func all() -> [AXUIElement] { (get(app, kAXWindowsAttribute) as? [AXUIElement] ?? []).flatMap { every($0) } }
func find(_ name: String, _ role: String? = nil) -> AXUIElement? {
    all().first { title($0) == name && (role == nil || text($0, kAXRoleAttribute) == role) }
}
func press(_ e: AXUIElement?) -> Bool { e != nil && AXUIElementPerformAction(e!, kAXPressAction as CFString) == .success }
func said(_ line: String) -> Bool {
    until { ((try? String(contentsOfFile: out, encoding: .utf8)) ?? "").split(separator: "\n").contains { $0 == line } }
}

if !AXIsProcessTrusted() {
    print("FAIL: this program may not use the accessibility API; allow it in the system settings")
    exit(1)
}
check("the window is there", until(20) { find("Save", kAXButtonRole) != nil })
for e in all() { print("   ", text(e, kAXRoleAttribute), title(e), "=", text(e, kAXValueAttribute)) }

check("a button is clicked", press(find("Save", kAXButtonRole)) && said("clicked: 1"))
check("a text that changed", until { find("Clicked 1 times") != nil })
if let name = find("Name", kAXTextFieldRole) {
    check("the content of a field", text(name, kAXValueAttribute) == "Ada Lovelace", text(name, kAXValueAttribute))
} else {
    check("a field", false)
}
check("a password is not read", !all().contains { text($0, kAXValueAttribute).contains("secret") })
check("a checkbox is off", find("Agree").map { text($0, kAXValueAttribute) } == "0")
check("it is turned on", press(find("Agree")) && said("agree: true"))
check("and says so", until { find("Agree").map { text($0, kAXValueAttribute) } == "1" })
if let volume = find("Volume", kAXSliderRole) {
    check("a slider", text(volume, kAXValueAttribute) == "30" && text(volume, kAXMaxValueAttribute) == "100", text(volume, kAXValueAttribute))
    AXUIElementPerformAction(volume, kAXIncrementAction as CFString)
    check("one step up", said("volume: 31"))
} else {
    check("a slider", false)
}
let fruit = all().first { title($0) == "Fruit" && text($0, kAXRoleAttribute) != kAXStaticTextRole }
check("a list opens", press(fruit) && until { find("Cherry") != nil })
check("the keyboard is at the chosen option", until { get(app, kAXFocusedUIElementAttribute).map { title($0 as! AXUIElement) } == "Apple" })
let cherry = all().first { title($0) == "Cherry" && text($0, kAXRoleAttribute) != kAXStaticTextRole }
check("one of them is chosen", press(cherry) && said("fruit: Cherry"))
exit(status)
