#!/usr/bin/python3
"""Reads the window of readertest through AT-SPI, as Orca does, and uses it. See check.sh."""
import sys
import time

import gi

gi.require_version("Atspi", "2.0")
from gi.repository import Atspi, GLib  # noqa: E402

out = sys.argv[1]
status = 0
focused = []


def check(what, ok, more=""):
    global status
    print(("PASS: " if ok else "FAIL: ") + what + ("" if ok else f" {more}"), flush=True)
    status = status or not ok


def until(fn, seconds=8):
    """Waits until fn returns something, while events arrive."""
    end = time.time() + seconds
    while True:
        try:
            v = fn()
        except GLib.Error:
            v = None
        if v or time.time() > end:
            return v
        while GLib.MainContext.default().iteration(False):
            pass
        time.sleep(0.05)


def every(node):
    yield node
    for i in range(node.get_child_count()):
        child = node.get_child_at_index(i)
        if child:
            yield from every(child)


def window():
    desktop = Atspi.get_desktop(0)
    for i in range(desktop.get_child_count()):
        app = desktop.get_child_at_index(i)
        if app and app.get_child_count() and app.get_child_at_index(0).get_name() == "Reader test":
            return app.get_child_at_index(0)


def find(role, name):
    w = window()
    return w and next((n for n in every(w) if n.get_role_name() == role and n.get_name() == name), None)


def has(node, state):
    return node.get_state_set().contains(state)


def act(node):
    return node.get_action_iface().do_action(0)


def said(line):
    return until(lambda: line in open(out).read().splitlines())


Atspi.init()
listener = Atspi.EventListener.new(lambda e: focused.append(e.source.get_name()) if e.detail1 else None)
listener.register("object:state-changed:focused")

save = until(lambda: find("button", "Save") or find("push button", "Save"), 20)
check("the window is there", save)
if not save:
    w = window()
    print([(n.get_role_name(), n.get_name()) for n in every(w)] if w else "no window")
    sys.exit(1)
for n in every(window()):
    print("   ", n.get_role_name(), repr(n.get_name()))

act(save)
check("a button is clicked", said("clicked: 1"))
check("a text that changed", until(lambda: find("label", "Clicked 1 times")))

name = find("entry", "Name") or find("text", "Name")
text = name.get_text_iface()
check("the content of a field", Atspi.Text.get_text(text, 0, -1) == "Ada Lovelace", Atspi.Text.get_text(text, 0, -1))
word = Atspi.Text.get_string_at_offset(text, 5, Atspi.TextGranularity.WORD).content
check("a word of it", word.strip() == "Lovelace", repr(word))
secret = find("password text", "Password")
check("a password is not read", secret and "secret" not in Atspi.Text.get_text(secret.get_text_iface(), 0, -1))

agree = find("check box", "Agree")
check("a checkbox is off", not has(agree, Atspi.StateType.CHECKED))
act(agree)
check("it is turned on", said("agree: true"))
check("and says so", until(lambda: has(find("check box", "Agree"), Atspi.StateType.CHECKED)))

volume = find("slider", "Volume")
v = volume.get_value_iface()
check("a slider", [v.get_minimum_value(), v.get_current_value(), v.get_maximum_value()] == [0, 30, 100])

focused.clear()
find("combo box", "Fruit").get_component_iface().grab_focus()
check("the focus moves", until(lambda: "Fruit" in focused), focused)
act(find("combo box", "Fruit"))
cherry = until(lambda: find("list item", "Cherry"))
check("options of a list that opens", cherry)
check("the chosen one is announced", until(lambda: "Apple" in focused), focused)
if cherry:
    act(cherry)
    check("one of them is chosen", said("fruit: Cherry"))
    check("the list is gone", until(lambda: not find("list item", "Cherry")))

two = find("list item", "Two")
act(two)
check("a row is selected", said("row: [Two]"))
check("and announced", until(lambda: "Two" in focused), focused)
sys.exit(status)
