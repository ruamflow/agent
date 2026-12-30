"""A Linux desktop for the tray tests: it shows the icon, clicks its menu over D-Bus,
and records what the agent opens and asks."""
import json, os, subprocess, sys, tempfile, time, urllib.error, urllib.request
import dbus, dbus.service
from dbus.mainloop.glib import DBusGMainLoop
from gi.repository import GLib

agent, home = sys.argv[1], tempfile.mkdtemp()
opened, asked, answer = home + "/opened", home + "/asked", home + "/answer"

def program(name, script):
    with open(f"{home}/bin/{name}", "w") as f:
        f.write("#!/bin/sh\n" + script)
    os.chmod(f"{home}/bin/{name}", 0o755)

os.mkdir(home + "/bin")
# A browser that only writes down what it was asked to open.
program("xdg-open", f'echo "$1" >> {opened}\n')
# A dialog that writes down its question and waits for reply() below. Like the real one, it
# prints the name of an extra button, and exits with 0 only for OK.
program("zenity", f"""printf '%s\\n' "$@" "" >> {asked}
while ! mv {answer} {answer}.taken 2>/dev/null; do sleep 0.05; done
. {answer}.taken
""")
env = dict(os.environ, RUAMFLOW_AGENT_HOME=home, LANG="th_TH.UTF-8", PATH=home + "/bin:" + os.environ["PATH"])
DBusGMainLoop(set_as_default=True)
bus = dbus.SessionBus()
items = []

class Watcher(dbus.service.Object):
    @dbus.service.method("org.kde.StatusNotifierWatcher", in_signature="s", sender_keyword="sender")
    def RegisterStatusNotifierItem(self, path, sender=None):
        items.append((sender, path if path.startswith("/") else "/StatusNotifierItem"))

name = dbus.service.BusName("org.kde.StatusNotifierWatcher", bus)
watcher = Watcher(bus, "/StatusNotifierWatcher")

def check(what, value):
    if not value:
        sys.exit("FAIL " + what)
    print("ok  ", what, flush=True)

def until(what, test, seconds=15):
    end = time.time() + seconds
    while time.time() < end:
        while GLib.MainContext.default().iteration(False):
            pass
        value = test()
        if value:
            check(what, True)
            return value
        time.sleep(0.05)
    sys.exit("FAIL " + what)

def read(path):
    try:
        with open(path) as f:
            return f.read()
    except FileNotFoundError:
        return ""

def reply(script):
    with open(answer + ".new", "w") as f:
        f.write(script + "\n")
    os.rename(answer + ".new", answer)

def port():
    try:
        return json.loads(read(home + "/running.json"))["port"]
    except ValueError:
        return None

def call(method, path, headers={}, body=None):
    """Returns the status and the answer, or None when the agent does not answer."""
    p = port()
    if p is None:
        return None, None  # the icon can show before the worker has written its port
    r = urllib.request.Request(f"http://127.0.0.1:{p}{path}", body, {"Origin": "https://a.example", **headers}, method=method)
    try:
        with urllib.request.urlopen(r, timeout=2) as a:
            return a.status, json.loads(a.read() or "null")
    except urllib.error.HTTPError as e:
        return e.code, json.loads(e.read() or "null")
    except OSError:
        return None, None

def healthy():
    return call("GET", "/v1/health")[0] == 200

class Tray:
    """One start of the program, with its icon and menu."""

    def __init__(self):
        items.clear()
        self.app = subprocess.Popen([agent, "--quiet"], env=env)
        owner, path = until("the icon registers", lambda: items and items[0])
        self.item = dbus.Interface(bus.get_object(owner, path), "org.freedesktop.DBus.Properties")
        menu = self.item.Get("org.kde.StatusNotifierItem", "Menu")
        self.menu = dbus.Interface(bus.get_object(owner, menu), "com.canonical.dbusmenu")
        until("the worker answers", healthy)

    def labels(self):
        _, (_, _, rows) = self.menu.GetLayout(0, -1, [])
        return {str(r[1].get("label", "")): int(r[0]) for r in rows if r[1].get("visible", True)}

    def shows(self, label):
        return lambda: label in self.labels()

    def click(self, label):
        self.menu.Event(self.labels()[label], "clicked", "", 0)

    def icon(self):
        return bytes(self.item.Get("org.kde.StatusNotifierItem", "IconPixmap")[0][2])

    def worker(self):
        out = subprocess.run(["pgrep", "-P", str(self.app.pid), "-f", agent + " worker"], capture_output=True, text=True).stdout.split()
        return int(out[0]) if out else None

    def ends(self, seconds=15):
        until("the program ends", lambda: self.app.poll() is not None, seconds)
        check("without an error", self.app.returncode == 0)
        until("nothing is left running", lambda: subprocess.run(["pgrep", "-f", agent + " worker"], capture_output=True).returncode == 1)
