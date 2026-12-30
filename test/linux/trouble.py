"""The tray when things go wrong: a second start, a worker that hangs or keeps crashing,
and quitting while a job is on its way to the printer."""
import hashlib, json, os, signal, socket, struct, subprocess, threading, time, uuid, zlib
from desktop import Tray, agent, asked, call, check, env, healthy, home, items, opened, read, reply, until

READY, BROKEN, DRAINING = "พร้อมใช้งาน", "โปรแกรมหยุดทำงาน กดรีสตาร์ต", "รองานพิมพ์ให้เสร็จแล้วจะปิด…"
QUIT, RESTART = "ปิดโปรแกรม", "รีสตาร์ต"

def chunk(kind, data):
    return struct.pack(">I", len(data)) + kind + data + struct.pack(">I", zlib.crc32(kind + data))
# A blank label of 80 x 50 mm.
page = (b"\x89PNG\r\n\x1a\n" + chunk(b"IHDR", struct.pack(">IIBBBBB", 640, 400, 8, 0, 0, 0, 0))
        + chunk(b"IDAT", zlib.compress((b"\0" + b"\xff" * 640) * 400)) + chunk(b"IEND", b""))

# A site that is already paired.
token = "test-token"
with open(home + "/config.json", "w") as f:
    json.dump({"checkUpdates": False, "sites": [{
        "origin": "https://a.example", "name": "Test", "tokenHash": hashlib.sha256(token.encode()).hexdigest(),
        "allow": {"print": True}, "purposes": []}]}, f)
paired = {"Authorization": "Bearer " + token}

class Printer:
    """The label printer of run.sh. It takes a job and says nothing until finish()."""

    def __init__(self):
        self.jobs, self.done = 0, threading.Event()
        self.listener = socket.create_server(("127.0.0.1", 9101))
        threading.Thread(target=self.serve, daemon=True).start()

    def serve(self):
        while True:
            c, _ = self.listener.accept()
            self.jobs += 1
            threading.Thread(target=self.hold, args=(c, self.done), daemon=True).start()

    def hold(self, c, done):
        while c.recv(65536):
            pass
        done.wait()
        c.close()

    def finish(self):
        self.done.set()
        self.done = threading.Event()

printer = Printer()

def send():
    """Sends a job to the printer and returns the status and its number."""
    job, edge = str(uuid.uuid4()), "edge"
    parts = [("job", "application/json", json.dumps({"printer": "Label", "title": "RX-1", "size": {"w": 80, "h": 50}}).encode()),
             ("page", "image/png", page)]
    body = b"".join(f'--{edge}\r\nContent-Disposition: form-data; name="{n}"; filename="{n}"\r\nContent-Type: {m}\r\n\r\n'.encode() + d + b"\r\n"
                    for n, m, d in parts) + f"--{edge}--\r\n".encode()
    return call("PUT", "/v1/print-jobs/" + job, {**paired, "Content-Type": "multipart/form-data; boundary=" + edge}, body)[0], job

def state(job):
    return (call("GET", "/v1/print-jobs/" + job, paired)[1] or {}).get("state")

def printing():
    """Leaves one job on its way, and returns its number."""
    before = printer.jobs
    status, job = send()
    check("the job is accepted", status == 201)
    until("the job reaches the printer", lambda: printer.jobs == before + 1, 30)
    until("the tray knows about it", t.shows("กำลังพิมพ์ 1 งาน"))
    return job

print("--- a second start")
t = Tray()
until("ready", t.shows(READY))
ready, first = t.icon(), t.worker()
second = subprocess.run([agent], env=env, timeout=20)
check("a second start ends by itself", second.returncode == 0)
check("it opens the settings of the first", "page=printers" in read(opened))
os.remove(opened)
check("a quiet one opens nothing", subprocess.run([agent, "--quiet"], env=env, timeout=20).returncode == 0 and not read(opened))
check("there is still one icon and the same worker", len(items) == 1 and t.worker() == first and t.app.poll() is None)

print("--- a worker that hangs")
os.kill(first, signal.SIGSTOP)
check("it answers nobody", not healthy())
t.click(RESTART)
until("the menu says that it is starting", t.shows("กำลังเริ่ม…"))
until("restart replaces it", lambda: t.worker() not in (None, first) and healthy(), 30)
until("ready again", t.shows(READY))
check("the hung one is gone", not os.path.exists(f"/proc/{first}"))
check("the icon never left", len(items) == 1 and t.app.poll() is None)
check("the site is still paired", call("GET", "/v1/status", paired)[0] == 200)

print("--- a worker that keeps crashing")
def crash():
    w = t.worker()
    os.kill(w, signal.SIGKILL)
    return w
for n in (1, 2):
    w = crash()
    until(f"it comes back after crash {n}", lambda: t.worker() not in (None, w) and healthy())
crash()
until("the third one stops it", t.shows(BROKEN))
check("the icon changes", t.icon() != ready)
time.sleep(5)  # longer than the wait before any earlier start
check("it stays stopped", t.worker() is None and t.shows(BROKEN)())
t.click(RESTART)
until("restart brings it back", lambda: healthy() and t.shows(READY)())
check("and the icon", t.icon() == ready)
w = crash()
until("the count starts again", lambda: t.worker() not in (None, w) and healthy())
until("ready", t.shows(READY))

print("--- quit while printing: cancel, then wait")
job = printing()
t.click(QUIT)
until("it asks", lambda: read(asked))
question = read(asked)
for part in ("ยังมีงานพิมพ์ 1 งานที่ยังไม่เสร็จ", "--ok-label=รอให้เสร็จแล้วปิด", "--extra-button=ปิดเลย", "--cancel-label=ยกเลิก"):
    check("the dialog has " + part, part in question)
t.click(QUIT)
time.sleep(1)
check("it asks once, however often it is clicked", read(asked) == question)
reply("exit 1")
time.sleep(1)
check("cancel changes nothing", t.app.poll() is None and healthy() and state(job) == "printing")
t.click(QUIT)
until("it asks again", lambda: read(asked) != question)
reply("exit 0")
until("it says that it is finishing", t.shows(DRAINING))
check("new jobs are refused", send()[0] == 503)
time.sleep(2)
check("it waits for the printer", t.app.poll() is None and state(job) == "printing")
printer.finish()
t.ends()

print("--- quit now")
os.remove(asked)
t = Tray()
check("the job that it waited for is done", state(job) == "done")
until("ready", t.shows(READY))
job, before = printing(), printer.jobs
t.click(QUIT)
until("it asks", lambda: read(asked))
reply("echo ปิดเลย; exit 1")
t.ends(20)
t = Tray()
until("the cut-off job waits for a person", t.shows("งานพิมพ์ที่ค้าง (1)…"))
check("nobody knows whether it came out", state(job) == "unknown")
time.sleep(3)
check("and it is not printed again by itself", printer.jobs == before and state(job) == "unknown")
t.click(QUIT)
t.ends()
printer.finish()
