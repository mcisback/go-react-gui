#!/usr/bin/env python3
"""Usage: measure.py <folder of build.sh> [runs]

Measures the applications of build.sh, each on its own on a virtual display (Xvfb):

  size    what has to be shipped, without what the system must have, such as a webview
  start   from starting the process until the content is visible; the median of all runs but the first
  memory  of all processes, five seconds later; memory that they share counts once (PSS)
"""
import glob, os, statistics, subprocess, sys, time

folder, runs = os.path.abspath(sys.argv[1]), int(sys.argv[2]) if len(sys.argv) > 2 else 10
display = ":89"
env = {k: v for k, v in os.environ.items() if k != "WAYLAND_DISPLAY"} | {"DISPLAY": display}


def family(pid):
    """The process and everything that it has started."""
    children = {}
    for name in glob.glob("/proc/[0-9]*/stat"):
        try:
            text = open(name).read()
        except OSError:
            continue
        parent = int(text[text.rindex(")") + 2:].split()[1])
        children.setdefault(parent, []).append(int(name.split("/")[2]))
    found, todo = [], [pid]
    while todo:
        found.append(todo.pop())
        todo += children.get(found[-1], [])
    return found


def memory(pids):
    total = 0
    for pid in pids:
        try:
            total += sum(int(line.split()[1]) for line in open(f"/proc/{pid}/smaps_rollup") if line.startswith("Pss:"))
        except OSError:
            pass
    return total * 1024 / 1e6


def kill(app):
    for pid in reversed(family(app.pid)):
        try:
            os.kill(pid, 9)
        except OSError:
            pass
    app.wait()


def size(path):
    files = [path] if os.path.isfile(path) else [os.path.join(d, f) for d, _, names in os.walk(path) for f in names]
    return sum(os.path.getsize(f) for f in files if not os.path.islink(f)) / 1e6


server = subprocess.Popen(["Xvfb", display, "-screen", "0", "1280x900x24", "-noreset"], stdout=subprocess.DEVNULL, stderr=subprocess.DEVNULL)
time.sleep(1)
try:
    print(f"{'':12}{'size':>10}{'start':>10}{'memory':>10}  processes")
    for name in ["goreactgui", "electron", "tauri", "wails", "fyne"]:
        place = os.path.join(folder, name)
        if not os.path.isdir(place):
            continue
        command = [place + "/counter"]
        shipped = size(command[0])
        if name == "electron":
            command = [place + "/dist/electron", "--no-sandbox", place + "/app"]
            shipped = size(place + "/dist") + size(place + "/app")
        starts, used, count = [], [], 0
        for run in range(runs):
            begin = time.time_ns()
            app = subprocess.Popen(command, env=env, stdout=subprocess.DEVNULL, stderr=subprocess.DEVNULL, start_new_session=True)
            try:
                shown = subprocess.run([folder + "/visible", str(begin)], env=env, capture_output=True, text=True)
                if shown.returncode != 0:
                    break
                starts.append(float(shown.stdout))
                if run >= runs - 3:
                    time.sleep(5)
                    pids = family(app.pid)
                    used.append(memory(pids))
                    count = len(pids)
            finally:
                kill(app)
            time.sleep(0.5)
        if len(starts) < runs:
            print(f"{name:12}  its window did not appear: {shown.stderr.strip()}", flush=True)
            continue
        print(f"{name:12}{shipped:7.1f} MB{statistics.median(starts[1:]):7.0f} ms{statistics.median(used):7.0f} MB  {count}", flush=True)
finally:
    server.kill()
