import Cocoa
import ApplicationServices

let task = "AX smoke task"

func fail(_ message: String) -> Never {
    fputs("Accessibility smoke failed: \(message)\n", stderr)
    exit(1)
}

func stage(_ message: String) {
    fputs("Accessibility smoke: \(message)\n", stderr)
}

func attribute(_ element: AXUIElement, _ name: CFString) -> Any? {
    var value: CFTypeRef?
    let result = AXUIElementCopyAttributeValue(element, name, &value)
    guard result == .success else { return nil }
    return value
}

func stringAttribute(_ element: AXUIElement, _ name: CFString) -> String? {
    attribute(element, name) as? String
}

func name(of element: AXUIElement) -> String? {
    stringAttribute(element, kAXTitleAttribute as CFString)
        ?? stringAttribute(element, kAXDescriptionAttribute as CFString)
}

func descendants(_ element: AXUIElement) -> [AXUIElement] {
    let children = attribute(element, kAXChildrenAttribute as CFString) as? [AXUIElement] ?? []
    return children + children.flatMap(descendants)
}

func find(_ root: AXUIElement, _ expectedName: String) -> AXUIElement? {
    descendants(root).first { name(of: $0) == expectedName }
}

func require(_ element: AXUIElement?, _ message: String) -> AXUIElement {
    guard let element else { fail(message) }
    return element
}

func setAttribute(_ element: AXUIElement, _ name: CFString, _ value: CFTypeRef) {
    let result = AXUIElementSetAttributeValue(element, name, value)
    guard result == .success else { fail("set \(name): \(result.rawValue)") }
}

func press(_ element: AXUIElement) {
    let result = AXUIElementPerformAction(element, kAXPressAction as CFString)
    guard result == .success else { fail("press \(name(of: element) ?? "unknown"): \(result.rawValue)") }
}

func wait(_ seconds: TimeInterval = 0.3) {
    usleep(UInt32(seconds * 1_000_000))
}

guard AXIsProcessTrustedWithOptions([kAXTrustedCheckOptionPrompt.takeUnretainedValue() as String: true] as CFDictionary) else {
    fail("grant Accessibility permission to this smoke executable")
}
guard CommandLine.arguments.count == 2, let pid = pid_t(CommandLine.arguments[1]) else {
    fail("usage: accessibility-smoke <application-pid>")
}

let app = AXUIElementCreateApplication(pid)
let windows = attribute(app, kAXWindowsAttribute as CFString) as? [AXUIElement] ?? []
let root = require(windows.first, "Todo window not found")
_ = require(find(root, "VueDraw Todo"), "accessible title not found")

let input = require(find(root, "New task"), "New task input not found")
guard stringAttribute(input, kAXRoleAttribute as CFString) == "AXTextField" else {
    fail("New task has the wrong role")
}
stage("setting focus")
setAttribute(input, kAXFocusedAttribute as CFString, true as CFBoolean)
stage("focus setter returned")
wait()
stage("reading focus")
guard (attribute(input, kAXFocusedAttribute as CFString) as? NSNumber)?.boolValue == true else {
    fail("input did not receive native focus")
}
stage("setting value")
setAttribute(input, kAXValueAttribute as CFString, task as CFString)
wait()
guard stringAttribute(input, kAXValueAttribute as CFString) == task else {
    fail("input value did not update")
}

var selection = CFRange(location: 1, length: task.utf16.count - 2)
guard let selectionValue = AXValueCreate(.cfRange, &selection) else { fail("could not create selection") }
stage("setting selection")
setAttribute(input, kAXSelectedTextRangeAttribute as CFString, selectionValue)
wait()
guard stringAttribute(input, kAXSelectedTextAttribute as CFString) == String(task.dropFirst().dropLast()) else {
    fail("selected text did not update the input")
}
selection = CFRange(location: 0, length: task.utf16.count)
guard let documentSelection = AXValueCreate(.cfRange, &selection) else { fail("could not create document selection") }
setAttribute(input, kAXSelectedTextRangeAttribute as CFString, documentSelection)
wait()
guard stringAttribute(input, kAXSelectedTextAttribute as CFString) == task else {
    fail("document selection failed")
}

stage("pressing Add")
press(require(find(root, "Add"), "Add button not found"))
wait(0.5)
let checkbox = require(find(root, "Mark \(task) as completed"), "task was not added through accessibility")
stage("toggling checkbox")
press(checkbox)
wait()
guard (attribute(checkbox, kAXValueAttribute as CFString) as? NSNumber)?.intValue == 1 else {
    fail("checkbox did not turn on")
}
stage("deleting task")
press(require(find(root, "Delete \(task)"), "Delete button not found"))
wait(0.5)
guard find(root, "Mark \(task) as completed") == nil else {
    fail("task was not deleted through accessibility")
}

print("NSAccessibility Todo workflow passed: roles, focus, set value, text selection, add, toggle, and delete.")
