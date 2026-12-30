"""Clicks the tray menu the way a Linux desktop does, over D-Bus."""
import os
from desktop import Tray, check, healthy, opened, read, until

t = Tray()
until("the menu is in Thai and ready", t.shows("พร้อมใช้งาน"))
print("     menu:", [x for x in t.labels() if x])
check("a quiet start opens no browser", not os.path.exists(opened))
# The program starts with --quiet at every sign-in, and its menu must still work.
for label, page in [("ตั้งค่า…", "printers"), ("จับคู่กับเว็บ…", "sites"), ("พิมพ์ทดสอบ…", "printers")]:
    if os.path.exists(opened):
        os.remove(opened)
    t.click(label)
    url = until(label + " opens its page", lambda: read(opened).strip())
    assert url.endswith("page=" + page), url
t.click("หยุดรับงานชั่วคราว")
until("pause changes the menu", t.shows("รับงานต่อ"))
t.click("รับงานต่อ")
until("continue changes it back", t.shows("หยุดรับงานชั่วคราว"))
first = t.worker()
t.click("รีสตาร์ต")
until("restart replaces the worker", lambda: t.worker() not in (None, first) and healthy())
check("the icon stays", t.app.poll() is None)
t.click("ปิดโปรแกรม")
t.ends()
