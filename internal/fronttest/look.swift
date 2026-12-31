import AppKit
let list = CGWindowListCopyWindowInfo([.optionOnScreenOnly, .excludeDesktopElements], kCGNullWindowID) as? [[String: Any]] ?? []
let windows = list.filter { ($0[kCGWindowLayer as String] as? Int) == 0 }.map { "\($0[kCGWindowOwnerName as String] ?? "?")" }
print("focus:", NSWorkspace.shared.frontmostApplication?.localizedName ?? "nothing")
print("front:", windows.first ?? "nothing")
print("all from front to back:", windows)
