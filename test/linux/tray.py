"""Clicks the tray menu the way a Linux desktop does, over D-Bus."""
import json, os, subprocess, sys, tempfile, time, urllib.request
import dbus, dbus.service
from dbus.mainloop.glib import DBusGMainLoop
from gi.repository import GLib

agent, home = sys.argv[1], tempfile.mkdtemp()
# A browser that only writes down what it was asked to open.
opened = home + "/opened"
os.mkdir(home + "/bin")
with open(home + "/bin/xdg-open", "w") as f:
    f.write(f'#!/bin/sh\necho "$1" >> {opened}\n')
os.chmod(home + "/bin/xdg-open", 0o755)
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

def until(what, check):
    end = time.time() + 15
    while time.time() < end:
        while GLib.MainContext.default().iteration(False):
            pass
        value = check()
        if value:
            print("ok  ", what)
            return value
        time.sleep(0.05)
    sys.exit("FAIL " + what)

def port():
    try:
        return json.load(open(home + "/running.json"))["port"]
    except (OSError, ValueError):
        return None

def healthy():
    p = port()
    if p is None:
        return False  # the icon can show before the worker has written its port
    try:
        r = urllib.request.Request(f"http://127.0.0.1:{p}/v1/health", headers={"Origin": "https://a.example"})
        return urllib.request.urlopen(r, timeout=2).status == 200
    except OSError:
        return False

def worker():
    out = subprocess.run(["pgrep", "-P", str(app.pid)], capture_output=True, text=True).stdout.split()
    return out[0] if out else None

app = subprocess.Popen([agent, "--quiet"], env=env)
owner, path = until("the icon registers", lambda: items and items[0])
item = dbus.Interface(bus.get_object(owner, path), "org.freedesktop.DBus.Properties")
menu_path = item.Get("org.kde.StatusNotifierItem", "Menu")
menu = dbus.Interface(bus.get_object(owner, menu_path), "com.canonical.dbusmenu")

def labels():
    _, (_, _, rows) = menu.GetLayout(0, -1, [])
    return {str(r[1].get("label", "")): int(r[0]) for r in rows if r[1].get("visible", True)}

def click(label):
    menu.Event(labels()[label], "clicked", "", 0)

until("the worker answers", healthy)
until("the menu is in Thai and ready", lambda: "พร้อมใช้งาน" in labels())
print("     menu:", [x for x in labels() if x])
assert not os.path.exists(opened), "a quiet start must not open a browser"
# The program starts with --quiet at every sign-in, and its menu must still work.
for label, page in [("ตั้งค่า…", "printers"), ("จับคู่กับเว็บ…", "sites"), ("พิมพ์ทดสอบ…", "printers")]:
    if os.path.exists(opened):
        os.remove(opened)
    click(label)
    url = until(label + " opens its page", lambda: os.path.exists(opened) and open(opened).read().strip())
    assert url.endswith("page=" + page), url
click("หยุดรับงานชั่วคราว")
until("pause changes the menu", lambda: "รับงานต่อ" in labels())
click("รับงานต่อ")
until("continue changes it back", lambda: "หยุดรับงานชั่วคราว" in labels())
first = worker()
click("รีสตาร์ต")
until("restart replaces the worker", lambda: worker() not in (None, first) and healthy())
assert app.poll() is None, "the icon must stay"
click("ปิดโปรแกรม")
until("quit ends the program", lambda: app.poll() is not None)
assert app.returncode == 0, app.returncode
until("nothing is left running", lambda: subprocess.run(["pgrep", "-f", agent + " worker"], capture_output=True).returncode == 1)
