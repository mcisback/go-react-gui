"""Moves the mouse on X11: mouse.py drag x1 y1 x2 y2, or mouse.py files x y file ..."""
import subprocess
import sys
import threading
import time


def do(*args):
    subprocess.run(["xdotool", *map(str, args)], check=True)


def drag(x1, y1, x2, y2):
    do("mousemove", x1, y1)
    time.sleep(0.2)
    do("mousedown", 1)
    for i in range(1, 13):
        do("mousemove", x1 + (x2 - x1) * i // 12, y1 + (y2 - y1) * i // 12)
        time.sleep(0.05)
    time.sleep(0.4)
    do("mouseup", 1)


def files(x, y, paths):
    import gi

    gi.require_version("Gtk", "3.0")
    gi.require_version("Gdk", "3.0")
    from gi.repository import Gdk, GLib, Gtk

    window = Gtk.Window(title="Other application")
    window.set_decorated(False)
    window.resize(80, 40)
    box = Gtk.EventBox()
    window.add(box)
    box.drag_source_set(Gdk.ModifierType.BUTTON1_MASK, [], Gdk.DragAction.COPY)
    box.drag_source_add_uri_targets()
    box.connect("drag-data-get", lambda *a: a[2].set_uris([GLib.filename_to_uri(p, None) for p in paths]))
    box.connect("drag-end", lambda *a: GLib.timeout_add(300, Gtk.main_quit))
    window.show_all()
    window.move(0, 0)

    def start():
        threading.Thread(target=drag, args=(40, 20, x, y), daemon=True).start()

    GLib.timeout_add(800, start)
    GLib.timeout_add(15000, Gtk.main_quit)
    Gtk.main()


numbers = [int(a) for a in sys.argv[2:6]] if sys.argv[1] == "drag" else [int(a) for a in sys.argv[2:4]]
if sys.argv[1] == "drag":
    drag(*numbers)
else:
    files(*numbers, sys.argv[4:])
