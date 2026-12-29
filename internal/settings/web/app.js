import { ask, badge, empty, h, icon, notice, shell, toast } from "./ds/ui.js"

const words = {
  title: ["ตั้งค่า RuamFlow Agent", "RuamFlow Agent settings"], menu: ["เมนู", "Menu"], more: ["เพิ่มเติม", "More"], close: ["ปิด", "Close"],
  general: ["ทั่วไป", "General"], printers: ["เครื่องพิมพ์", "Printers"], jobs: ["งานพิมพ์", "Print jobs"],
  drawer: ["ลิ้นชัก", "Cash drawer"], sites: ["เว็บที่จับคู่", "Paired sites"], card: ["บัตรประชาชน", "ID card"], help: ["ช่วยเหลือ", "Help"],
  closed: ["หน้านี้หมดอายุแล้ว", "This page has expired"],
  closedHint: ["เปิดใหม่โดยกดไอคอน RuamFlow Agent ที่แถบเมนูหรือข้างนาฬิกา แล้วเลือก “ตั้งค่า…”", "Open it again from the RuamFlow Agent icon in the menu bar or next to the clock: “Settings…”."],
  saved: ["บันทึกแล้ว", "Saved"], save: ["บันทึก", "Save"], cancel: ["ยกเลิก", "Cancel"],
  language: ["ภาษา", "Language"], system: ["ตามระบบ", "Same as system"],
  autostart: ["เปิดเองเมื่อเข้าเครื่อง", "Start when I sign in"], checkUpdates: ["ตรวจหารุ่นใหม่วันละครั้ง", "Check for updates daily"],
  autostartHint: ["ไอคอนจะพร้อมใช้ทุกครั้งที่เปิดเครื่อง", "The icon is ready every time you turn the computer on"], checkUpdatesHint: ["แจ้งที่เมนูเมื่อมีรุ่นใหม่ ไม่ติดตั้งเอง", "The menu tells you about a new version. It never installs by itself."],
  start: ["เริ่มใช้งาน", "Get started"],
  step1: ["จับคู่กับเว็บที่ใช้งาน", "Pair with your web app"], step2: ["เลือกเครื่องพิมพ์ให้เอกสารแต่ละชนิด", "Choose a printer for each document"],
  step3: ["พิมพ์ทดสอบ แล้ววัดด้วยไม้บรรทัด", "Print a test page and measure it"],
  documents: ["เอกสารแต่ละชนิดออกเครื่องไหน", "Which printer each document uses"],
  noDocuments: ["ยังไม่มีเอกสาร", "No documents yet"], noDocumentsHint: ["เว็บจะส่งชนิดเอกสารมาให้หลังจับคู่ แล้วค่อยเลือกเครื่องพิมพ์ที่นี่", "The web app sends its documents after pairing. Then choose a printer for each one here."],
  notChosen: ["ยังไม่ได้เลือก", "Not chosen"], missing: ["ไม่พบเครื่องนี้", "Printer not found"],
  all: ["เครื่องพิมพ์ในเครื่องนี้", "Printers on this computer"], none: ["ไม่พบเครื่องพิมพ์", "No printers found"], noneHint: ["เพิ่มเครื่องพิมพ์ในหน้าตั้งค่าของระบบก่อน แล้วจะขึ้นที่นี่เอง", "Add one in your system settings and it shows up here."],
  test: ["พิมพ์ทดสอบ", "Print test"], paper: ["ขนาดที่ใช้ทดสอบ", "Test paper size"], main: ["เครื่องหลัก", "Default"],
  shift: ["ปรับตำแหน่ง…", "Adjust position…"], shiftOf: ["ปรับตำแหน่งพิมพ์ของ", "Adjust the print position of"], right: ["ไปทางขวา (มม.)", "Right (mm)"], down: ["ลงล่าง (มม.)", "Down (mm)"], toRight: ["ขยับขวา", "Moved right"], toLeft: ["ขยับซ้าย", "Moved left"], toBottom: ["ขยับลง", "Moved down"], toTop: ["ขยับขึ้น", "Moved up"],
  testHint: ["วัดด้วยไม้บรรทัด กรอบบนใบทดสอบต้องห่างขอบกระดาษ 5 มม. ทุกด้าน", "Measure it: the frame on the test page must be 5 mm from every edge."], shiftHint: ["ใส่ค่าติดลบเพื่อขยับไปทางซ้ายหรือขึ้นบน", "Use a negative number to move left or up."],
  sent: ["ส่งพิมพ์แล้ว", "Sent to the printer"],
  noJobs: ["ไม่มีงานพิมพ์ใน 7 วันที่ผ่านมา", "No print jobs in the last 7 days"], stuck: ["ต้องดูก่อน", "Needs attention"], recent: ["7 วันที่ผ่านมา", "Last 7 days"], sending: ["สั่งพิมพ์อีกครั้งแล้ว", "Printing again"], dropped: ["ทิ้งงานแล้ว", "Discarded"],
  resume: ["พิมพ์งานนี้", "Print it"], fromCopy: ["เริ่มจากชุดที่", "From copy"], drop: ["ทิ้งงาน…", "Discard…"], dropAsk: ["ทิ้งงานพิมพ์นี้ใช่ไหม", "Discard this print job?"], dropHint: ["งานนี้จะไม่ถูกพิมพ์ ถ้าต้องการอีกต้องสั่งจากหน้าเว็บใหม่", "It will not print. To get it again, send it from the web app."], dropYes: ["ทิ้งงาน", "Discard"],
  drawerPrinter: ["ต่อกับเครื่องพิมพ์", "Connected to"], noDrawer: ["ไม่มีลิ้นชัก", "No drawer"], pin: ["ขาที่ใช้", "Pin"],
  pinHint: ["ลองเปิดทีละขา ใช้ขาที่ลิ้นชักเด้งออก", "Try each pin and keep the one that opens the drawer."], drawerHint: ["ลิ้นชักส่วนใหญ่เสียบสายกับเครื่องพิมพ์ใบเสร็จ", "Most drawers are plugged into the receipt printer."], tryOpen: ["ลองเปิดลิ้นชัก", "Try to open it"], opened: ["ส่งคำสั่งเปิดลิ้นชักแล้ว", "Sent the open command"],
  pair: ["จับคู่กับเว็บ…", "Pair a site…"], pairHint: ["ใส่รหัสนี้ในหน้าเว็บ ใช้ได้ถึง", "Enter this code in the web app before"], pairTitle: ["เชื่อมหน้าเว็บกับเครื่องนี้", "Connect a web app to this computer"], pairWhat: ["เลือกสิ่งที่ให้เว็บใช้ กดขอรหัส 6 หลัก แล้วนำไปใส่ในหน้าเว็บที่ใช้งาน", "Choose what the site may use, get a 6-digit code, then enter it in your web app."],
  allow: ["ให้เว็บนี้ใช้", "Allow this site to use"], print: ["พิมพ์", "Print"], scan: ["สแกน", "Scan"], cardShort: ["อ่านบัตร", "Read ID cards"],
  paired: ["จับคู่แล้วกับ", "Paired with"], notYou: ["ถ้าไม่ใช่เว็บที่คุณใช้ ให้กดเลิกจับคู่ด้านล่าง", "If this is not your web app, remove it below."],
  tooMany: ["ใส่รหัสผิดหลายครั้ง กดจับคู่เพื่อขอรหัสใหม่", "Too many wrong codes. Start again for a new one."],
  unpair: ["เลิกจับคู่…", "Remove…"], unpairYes: ["เลิกจับคู่", "Remove"], unpairAsk: ["เลิกจับคู่กับ", "Remove"], unpairHint: ["เว็บนี้จะพิมพ์และอ่านบัตรผ่านเครื่องนี้ไม่ได้ จนกว่าจะจับคู่ใหม่", "It cannot print or read cards here until you pair it again."], lastUsed: ["ใช้ล่าสุด", "Last used"], noSites: ["ยังไม่ได้จับคู่กับเว็บใด", "No paired sites yet"], printHint: ["ฉลาก ใบเสร็จ และเอกสาร", "Labels, receipts and documents"], drawerAllow: ["เปิดลิ้นชัก", "Open the cash drawer"], cardAllowHint: ["เฉพาะตอนที่หน้าเว็บเปิดรออยู่", "Only while a page is waiting for a card"], scanHint: ["จากเครื่องสแกนที่ต่อไว้", "From a connected scanner"],
  cardHint: ["เว็บขอได้เฉพาะข้อมูลที่เลือกไว้ โปรแกรมอ่านบัตรเฉพาะตอนที่หน้าเว็บเปิดรอหรือกดลองอ่านที่นี่ และไม่เก็บข้อมูลไว้", "A site can only ask for what is ticked. Cards are read only while a page is waiting or you test here, and nothing is stored."],
  tryCard: ["ลองอ่านบัตร", "Test the card reader"], tryCardHint: ["ใช้ได้เลยโดยไม่ต้องจับคู่กับเว็บ แสดงเฉพาะข้อมูลที่เลือกไว้ด้านล่าง และหายไปเมื่อดึงบัตรออก", "Works without pairing a site. Shows only what is ticked below, and clears when you take the card out."],
  tryStart: ["เริ่มลองอ่าน", "Start"], tryStop: ["หยุด", "Stop"], connecting: ["กำลังเชื่อมต่อ…", "Connecting…"], insert: ["เสียบบัตรได้เลย", "Insert a card"], reading: ["กำลังอ่าน อย่าเพิ่งดึงบัตรออก", "Reading. Keep the card in."],
  read: ["อ่านได้แล้ว", "Card read"], readNothing: ["อ่านบัตรได้ แต่ยังไม่ได้เลือกข้อมูลที่จะแสดง", "The card was read, but no fields are ticked below."], blank: ["ไม่มีในบัตร", "Not on the card"], male: ["ชาย", "Male"], female: ["หญิง", "Female"], lifetime: ["ตลอดชีพ", "For life"], face: ["รูปถ่ายจากบัตร", "Photo from the card"],
  cardTitle: ["ข้อมูลที่เว็บขอได้", "What a site can ask for"], cid: ["เลขประจำตัวประชาชน", "ID number"], nameTh: ["ชื่อภาษาไทย", "Name in Thai"], nameEn: ["ชื่อภาษาอังกฤษ", "Name in English"], birthDate: ["วันเกิด", "Date of birth"],
  sex: ["เพศ", "Sex"], address: ["ที่อยู่", "Address"], issueDate: ["วันออกบัตร", "Issue date"], expireDate: ["วันบัตรหมดอายุ", "Expiry date"], photo: ["รูปถ่าย (อ่านช้าลง)", "Photo (slower to read)"],
  version: ["รุ่น", "Version"], latest: ["เป็นรุ่นล่าสุดที่รู้จัก", "No newer version known"], newer: ["มีรุ่นใหม่", "New version"], check: ["ตรวจตอนนี้", "Check now"], noNewer: ["ตรวจแล้ว ยังไม่มีรุ่นใหม่กว่านี้", "Checked. There is no newer version."],
  install: ["ติดตั้ง", "Install"], openPage: ["เปิดหน้าดาวน์โหลด", "Open the download page"], installing: ["กำลังดาวน์โหลด…", "Downloading…"],
  about: ["เกี่ยวกับโปรแกรม", "About"], log: ["บันทึกการทำงาน", "Activity log"], logHint: ["14 วันล่าสุด ไม่มีเนื้อหาเอกสาร", "Last 14 days, without document content"], download: ["บันทึกเป็นไฟล์", "Save to a file"],
  addressOf: ["ที่อยู่ของโปรแกรม", "Agent address"],
}
const states = {
  ready: ["พร้อม", "Ready", "success"], busy: ["กำลังพิมพ์", "Printing", "info"], "paper-out": ["กระดาษหมด", "Out of paper", "danger"], "paper-jam": ["กระดาษติด", "Paper jam", "danger"],
  "door-open": ["ฝาเปิดอยู่", "Cover open", "danger"], offline: ["ปิดอยู่หรือไม่ได้ต่อ", "Offline", "danger"], paused: ["หยุดชั่วคราว", "Paused", "warning"], error: ["มีปัญหา", "Error", "danger"], unknown: ["ไม่ทราบสถานะ", "Unknown", "unknown"],
}
const jobStates = {
  queued: ["รอพิมพ์", "Waiting", "info"], printing: ["กำลังพิมพ์", "Printing", "info"], held: ["ค้างอยู่ รอให้กดพิมพ์", "On hold", "warning"], done: ["ส่งพิมพ์แล้ว", "Sent", "success"],
  failed: ["พิมพ์ไม่ออก", "Did not print", "danger"], unknown: ["ไม่รู้ว่าออกหรือไม่ ดูกระดาษก่อน", "Unknown. Check the paper first.", "warning"], cancelled: ["ยกเลิกแล้ว", "Cancelled", ""],
}
const sizes = [[80, 50], [100, 75], [50.8, 25.4], [80, 200, true], [148, 210], [210, 297]]
const pages = [
  { id: "printers", icon: "print" }, { id: "jobs", icon: "queue" }, { id: "sites", icon: "link" }, { id: "drawer", icon: "cash-drawer" },
  { id: "card", icon: "card-reader" }, { id: "general", icon: "settings" }, { id: "help", icon: "help" },
]
const known = (id) => pages.some((p) => p.id === id)

let wish = { print: true, drawer: true, card: false, scan: false } // what the next site may use
let state, shown = "", page = "printers", lang = 0, testSize = 0, problem = ""
const t = (key) => words[key][lang]
const $ = (id) => document.getElementById(id)

async function call(method, path, body) {
  const res = await fetch("api/" + path, { method, headers: body ? { "Content-Type": "application/json" } : {}, body: body && JSON.stringify(body) })
  if (res.ok) return res.status === 204 ? null : res.json()
  const e = await res.json().catch(() => null)
  throw Object.assign(new Error(e?.message?.[lang ? "en" : "th"] ?? res.statusText), { code: e?.code })
}

async function act(method, path, body, done = t("saved")) {
  try {
    await call(method, path, body)
    problem = ""
    toast(done)
  } catch (e) {
    problem = e.message // stays on the page until it is solved or closed
  }
  shown = ""
  await refresh(true)
}

const btn = (text, onclick, kind = "", more = {}) => h("button", { type: "button", className: "btn " + kind, onclick, ...more }, text)
const time = (v) => new Date(v).toLocaleString(lang ? "en-GB" : "th-TH", { dateStyle: "medium", timeStyle: "short" })
const mm = (z) => `${z.w} × ${z.h} ${lang ? "mm" : "มม."}`
const label = (z) => (z[2] ? `${z[0]} ${lang ? "mm roll" : "มม. (ม้วน)"}` : `${z[0]} × ${z[1]} ${lang ? "mm" : "มม."}`)
const printerName = (id) => state.printers.find((p) => p.ID === id)?.Name ?? id

const card = (title, ...inner) => h("section", { className: "card" }, title && h("header", {}, [title].flat()), h("div", { className: "in" }, inner))
const row = (name, hint, ...controls) =>
  h("div", { className: "row" }, h("div", { className: "what" }, h("p", { className: "name" }, name), hint && h("p", { className: "mute" }, hint)), h("div", { className: "do" }, controls))
const pick = (name, options, value, onchange) =>
  h("span", { className: "select" }, h("select", { "aria-label": name, onchange: (e) => onchange(e.target.value) },
    options.map(([v, text]) => h("option", { value: v, selected: v === value }, text))), icon("chevron-down"))
const toggle = (name, hint, checked, onchange) =>
  row(name, hint, h("input", { type: "checkbox", role: "switch", className: "switch", "aria-label": name, checked, onchange: (e) => onchange(e.target.checked) }))

function stateOf(id) {
  if (!id) return null
  const p = state.printers.find((x) => x.ID === id)
  if (!p) return badge("danger", t("missing"))
  return badge(states[p.State][2], states[p.State][lang])
}

function choosePrinter(value, name, none, onchange) {
  const gone = value && !state.printers.some((p) => p.ID === value)
  return pick(name, [["", none], ...(gone ? [[value, value]] : []), ...state.printers.map((p) => [p.ID, p.Name])], value ?? "", onchange)
}

const print = (printer, size) => act("POST", "test", { printer, size }, t("sent"))

async function adjust(p) {
  const o = state.config.offsets[p.ID] ?? { x: 0, y: 0 }
  const field = (id, name, value) => {
    const input = h("input", { id, type: "number", className: "input n num", step: "0.5", min: "-50", max: "50", required: true, value })
    return [input, h("div", { className: "field" }, h("label", { htmlFor: id }, name), input)]
  }
  const [x, right] = field("move-x", t("right"), o.x)
  const [y, down] = field("move-y", t("down"), o.y)
  const body = h("div", { className: "stack" }, h("p", { className: "mute" }, t("testHint"), " ", t("shiftHint")), h("div", { className: "line" }, right, down))
  if (await ask({ title: `${t("shiftOf")} ${p.Name}`, body, yes: t("save"), no: t("cancel") })) await act("POST", "offset", { printer: p.ID, x: +x.value, y: +y.value })
}

function movedBy(id) {
  const o = state.config.offsets[id]
  const by = (v, plus, minus) => v && `${t(v > 0 ? plus : minus)} ${Math.abs(v)} ${lang ? "mm" : "มม."}`
  return o ? [by(o.x, "toRight", "toLeft"), by(o.y, "toBottom", "toTop")].filter(Boolean).join(" · ") : ""
}

// The test of the card reader. Its parts stay the same through a redraw, and
// what was read lives only in them.
const reader = h("span", { className: "end", role: "status" }), readout = h("div"), tryButton = btn("", () => (source ? stopCard() : tryCard()))
let source, seen

function tryCard() {
  source?.close()
  source = new EventSource("api/card-events")
  const show = (event) => (e) => { seen = { event, data: e.data && JSON.parse(e.data) }; showCard() }
  for (const event of ["waiting", "reading", "card", "removed", "error"]) source.addEventListener(event, show(event))
  seen = { event: "connecting" }
  showCard()
}

function stopCard() {
  source?.close()
  source = seen = undefined
  showCard()
}

function showCard() {
  const tone = { connecting: "info", waiting: "info", removed: "info", reading: "warning", card: "success" }[seen?.event]
  const text = { connecting: "connecting", waiting: "insert", removed: "insert", reading: "reading", card: "read" }[seen?.event]
  // An "error" without data is the browser's own: the connection broke, and it tries again.
  const problem = seen?.event === "error" && seen.data?.message[lang ? "en" : "th"]
  reader.replaceChildren(...(problem ? [badge("danger", problem)] : seen ? [badge(tone ?? "info", t(text ?? "connecting"))] : []))
  readout.replaceChildren(...(seen?.event === "card" ? cardFacts(seen.data) : []))
  tryButton.textContent = t(source ? "tryStop" : "tryStart")
  tryButton.className = source ? "btn" : "btn main"
}

function cardFacts(c) {
  const day = (v) => {
    if (!v || v === "9999-12-31") return v && t("lifetime")
    const parts = { year: "numeric", ...(v.length > 4 && { month: "long" }), ...(v.length > 7 && { day: "numeric" }), timeZone: "UTC" }
    return new Date(v).toLocaleDateString(lang ? "en-GB" : "th-TH", parts)
  }
  const name = (n) => n && [n.prefix, n.first, n.middle, n.last].filter(Boolean).join(" ")
  const value = {
    cid: c.cid?.replace(/^(\d)(\d{4})(\d{5})(\d{2})(\d)$/, "$1-$2-$3-$4-$5"), nameTh: name(c.nameTh), nameEn: name(c.nameEn),
    birthDate: day(c.birthDate), sex: c.sex && t(c.sex), address: c.address && place(c.address),
    issueDate: day(c.issueDate), expireDate: day(c.expireDate),
  }
  const on = state.config.cardFields ?? [], fields = state.allFields.filter((f) => on.includes(f))
  if (fields.length === 0) return [h("p", {}, t("readNothing"))]
  return [h("dl", { className: "facts" }, fields.flatMap((f) =>
    [h("dt", {}, t(f === "photo" ? "face" : f)), h("dd", { className: "num" }, f === "photo" && c.photo ? face(c.photo) : value[f] || t("blank"))]))]
}

// The agent sends the names of places without the words in front of them.
function place(a) {
  const city = a.province === "กรุงเทพมหานคร"
  const part = (before, value) => value && before + value
  return [a.houseNo, part("หมู่ ", a.moo), part("ซอย", a.soi), a.road, part(city ? "แขวง" : "ตำบล", a.subdistrict),
    part(city ? "เขต" : "อำเภอ", a.district), part(city ? "" : "จังหวัด", a.province)].filter(Boolean).join(" ")
}

// Drawn on a canvas, because the page's own policy allows no data: pictures.
function face(photo) {
  const canvas = h("canvas", { className: "face", role: "img", "aria-label": t("face") })
  const bytes = Uint8Array.from(atob(photo.replace(/^data:[^,]*,/, "")), (x) => x.charCodeAt(0))
  createImageBitmap(new Blob([bytes])).then((image) => {
    canvas.width = image.width
    canvas.height = image.height
    canvas.getContext("2d").drawImage(image, 0, 0)
  }, () => canvas.replaceWith(t("blank")))
  return canvas
}

const views = {
  printers() {
    const c = state.config
    const docs = c.sites.flatMap((s) => (s.purposes ?? []).map((p) => ({ site: s, p })))
    const steps = [c.sites.length > 0, docs.some((d) => d.p.printer), state.jobs.some((j) => j.origin === "settings" && j.state === "done")]
    const now = steps.indexOf(false)
    return [
      now >= 0 && card(h("h2", {}, t("start")),
        h("ol", { className: "steps" }, steps.map((ok, i) => h("li", { className: ok ? "done" : "", "aria-current": i === now ? "step" : undefined },
          h("span", {}, ok ? icon("check") : i + 1), h("span", {}, t("step" + (i + 1)))))),
        now === 0 && h("p", {}, btn(t("pair"), startPairing, "main"))),
      card(h("h2", {}, t("documents")),
        docs.length === 0 ? empty(icon("file"), t("noDocuments"), t("noDocumentsHint")) : docs.map(({ site, p }) => {
          const name = lang ? p.name.en : p.name.th
          return row(name, [p.size && mm(p.size), c.sites.length > 1 && (site.name || site.origin)].filter(Boolean).join(" · "),
            stateOf(p.printer),
            choosePrinter(p.printer, name, t("notChosen"), (v) => act("POST", "purpose", { origin: site.origin, id: p.id, printer: v })),
            btn(t("test"), () => print(p.printer, p.size), "", { disabled: !p.printer || !p.size }))
        })),
      state.printers.length === 0 ? card(h("h2", {}, t("all")), empty(icon("print"), t("none"), t("noneHint"))) :
        card([h("h2", {}, t("all")), h("div", { className: "end" }, h("span", { className: "mute small" }, t("paper")),
          pick(t("paper"), sizes.map((z, i) => [String(i), label(z)]), String(testSize), (v) => (testSize = +v)))],
        h("p", { className: "mute" }, t("testHint")),
        h("div", {}, state.printers.map((p) => row(p.Name, movedBy(p.ID), p.Default && badge("", t("main")), stateOf(p.ID),
          btn(t("shift"), () => adjust(p)),
          btn(t("test"), () => { const [w, ht, roll] = sizes[testSize]; print(p.ID, { w, h: ht, roll: !!roll }) }))))),
    ]
  },
  jobs() {
    if (state.jobs.length === 0) return [card(null, empty(icon("print"), t("noJobs")))]
    const stuck = (j) => ["held", "failed", "unknown"].includes(j.state)
    const line = (j) => {
      const from = h("input", { type: "number", className: "input n num", min: 1, max: j.copies, value: 1, "aria-label": t("fromCopy") })
      const send = (action, done) => act("POST", "job", { origin: j.origin, id: j.id, action, fromCopy: +from.value || 1 }, done)
      const drop = async () => { if (await ask({ title: t("dropAsk"), body: h("p", {}, `${j.title} · ${t("dropHint")}`), yes: t("dropYes"), no: t("cancel"), danger: true })) await send("cancel", t("dropped")) }
      const why = j.error && j.state !== "unknown" && (lang ? j.error.message.en : j.error.message.th)
      return row(j.title, [printerName(j.printer), time(j.createdAt), why].filter(Boolean).join(" · "),
        badge(jobStates[j.state][2], jobStates[j.state][lang]),
        stuck(j) && j.copies > 1 && [h("span", { className: "mute" }, t("fromCopy")), from],
        stuck(j) && btn(t("resume"), () => send("resume", t("sending"))),
        (stuck(j) || j.state === "queued") && btn(t("drop"), drop, "bad"))
    }
    const waiting = state.jobs.filter(stuck), rest = state.jobs.filter((j) => !stuck(j))
    return [waiting.length > 0 && card(h("h2", {}, t("stuck")), waiting.map(line)), rest.length > 0 && card(h("h2", {}, t("recent")), rest.map(line))]
  },
  sites() {
    const p = state.pairing, c = state.config
    return [
      p.paired && notice("success", [h("p", { className: "name" }, `${t("paired")} ${p.paired}`), t("notYou")]),
      p.tooMany && notice("danger", t("tooMany")),
      card(h("h2", {}, t("pairTitle")), p.code
        ? [h("p", {}, `${t("pairHint")} ${new Date(p.expires).toLocaleTimeString(lang ? "en-GB" : "th-TH", { timeStyle: "short" })}`),
            h("p", { className: "code" }, p.code.slice(0, 3) + " " + p.code.slice(3)), h("p", {}, btn(t("cancel"), () => act("DELETE", "pair", null, "")))]
        : [h("p", { className: "mute" }, t("pairWhat")),
            h("div", { className: "checks" }, [["print", t("print")], ["drawer", t("drawerAllow")], ["card", t("cardShort")], ["scan", t("scan")]].map(([key, name]) =>
              h("label", { className: "check" }, h("input", { type: "checkbox", checked: wish[key], onchange: (e) => (wish = { ...wish, [key]: e.target.checked }) }), name))),
            h("p", {}, btn(t("pair"), startPairing, "main"))]),
      c.sites.length === 0 && card(null, empty(icon("globe"), t("noSites"))),
      c.sites.map((s) => {
        const allow = (key, name, hint) => toggle(name, hint, s.allow[key], (on) => act("POST", "site", { origin: s.origin, allow: { ...s.allow, [key]: on } }))
        const remove = async () => { if (await ask({ title: `${t("unpairAsk")} ${s.name || s.origin}?`, body: h("p", {}, t("unpairHint")), yes: t("unpairYes"), no: t("cancel"), danger: true })) await act("DELETE", "site", { origin: s.origin }) }
        const box = card([h("h2", {}, s.name || s.origin), h("span", { className: "mute small" }, `${s.origin} · ${t("lastUsed")} ${time(s.lastUsed)}`)],
          h("p", { className: "mute" }, t("allow")),
          h("div", {}, allow("print", t("print"), t("printHint")), allow("drawer", t("drawerAllow"), ""), allow("card", t("cardShort"), t("cardAllowHint")), allow("scan", t("scan"), t("scanHint"))))
        box.append(h("footer", {}, btn(t("unpair"), remove, "bad")))
        return box
      }),
    ]
  },
  drawer() {
    const d = state.config.drawer
    const save = (next) => act("POST", "drawer", { ...d, ...next })
    return [card(null,
      row(t("drawerPrinter"), t("drawerHint"), stateOf(d.printer), choosePrinter(d.printer, t("drawerPrinter"), t("noDrawer"), (printer) => save({ printer }))),
      row(t("pin"), t("pinHint"), pick(t("pin"), [["2", "2"], ["5", "5"]], String(d.pin), (v) => save({ pin: +v })),
        btn(t("tryOpen"), () => act("POST", "drawer/open", null, t("opened")), "", { disabled: !d.printer })))]
  },
  card() {
    const on = state.config.cardFields ?? []
    const choose = async (fields) => { await act("POST", "card", { fields }); if (source) tryCard() }
    showCard()
    return [card([h("h2", {}, t("tryCard")), reader], h("p", { className: "mute" }, t("tryCardHint")), readout, h("p", {}, tryButton)),
      card(h("h2", {}, t("cardTitle")), h("p", { className: "mute" }, t("cardHint")), h("div", { className: "checks" }, state.allFields.map((f) =>
      h("label", { className: "check" }, h("input", { type: "checkbox", checked: on.includes(f),
        onchange: (e) => choose(e.target.checked ? [...on, f] : on.filter((x) => x !== f)) }), t(f)))))]
  },
  general() {
    const c = state.config
    const save = (next) => act("POST", "general", { language: c.language, autostart: c.autostart, checkUpdates: c.checkUpdates, ...next })
    return [card(null,
      row(t("language"), "", pick(t("language"), [["", t("system")], ["th", "ไทย"], ["en", "English"]], c.language ?? "", (language) => save({ language }))),
      toggle(t("autostart"), t("autostartHint"), c.autostart, (autostart) => save({ autostart })),
      toggle(t("checkUpdates"), t("checkUpdatesHint"), c.checkUpdates, (checkUpdates) => save({ checkUpdates })))]
  },
  help() {
    const u = state.update
    const install = async () => { toast(t("installing")); await act("POST", "update/install", null, "") }
    const check = async () => {
      await act("POST", "update/check", null, "")
      if (!problem && !state.update.newest) toast(t("noNewer"))
    }
    return [card(h("h2", {}, t("about")),
      row(`${t("version")} ${state.version}`, u.newest ? `${t("newer")} ${u.newest}` : t("latest"),
        !u.newest ? btn(t("check"), check) : u.canInstall ? btn(t("install"), install, "main")
          : h("a", { className: "btn", href: u.page, target: "_blank", rel: "noreferrer" }, t("openPage"), icon("external-link"))),
      row(t("log"), t("logHint"), h("a", { className: "btn", href: "api/log" }, icon("download"), t("download"))),
      row(t("addressOf"), state.base))]
  },
}

async function startPairing() {
  go("sites")
  await act("POST", "pair", wish, "")
}

function go(next) {
  page = known(next) ? next : "printers"
  stopCard()
  history.replaceState(null, "", "#" + page)
  problem = ""
  shown = ""
  draw()
  scrollTo(0, 0)
}

function draw() {
  if (!state) return
  lang = state.language === "th" ? 0 : 1
  document.documentElement.lang = lang ? "en" : "th"
  document.title = `${t(page)} · RuamFlow Agent`
  const stuck = state.jobs.filter((j) => ["held", "failed", "unknown"].includes(j.state)).length
  shell({ name: "RuamFlow Agent", end: `${t("version")} ${state.version}`, current: page, words: { menu: t("menu"), more: t("more") },
    nav: pages.map((p) => ({ ...p, label: t(p.id), href: "#" + p.id, count: p.id === "jobs" ? stuck : 0 })) })
  $("panel").replaceChildren(h("h1", {}, t(page)),
    ...(problem ? [notice("danger", problem, btn(t("close"), () => { problem = ""; draw() }))] : []),
    ...views[page]().flat(2).filter(Boolean))
}

async function refresh(force) {
  try {
    const next = await call("GET", "state")
    const text = JSON.stringify(next)
    if (text === shown) return
    // Redrawing would take away what the user is typing or choosing.
    const editing = $("panel").contains(document.activeElement) && document.activeElement.matches("input[type=number], select")
    if (editing && !force) return
    state = next
    const controls = () => [...$("panel").querySelectorAll("button, select, input, a")]
    const focus = controls().indexOf(document.activeElement)
    draw()
    shown = text
    if (focus >= 0) controls()[focus]?.focus()
  } catch (e) {
    if (e.code === "unpaired" || e instanceof TypeError) {
      clearInterval(timer)
      source?.close()
      if (!state) lang = navigator.language.startsWith("th") ? 0 : 1
      document.querySelectorAll("dialog").forEach((d) => d.close())
      shell({ name: "RuamFlow Agent", end: state ? `${t("version")} ${state.version}` : "", nav: [], words: { menu: t("menu"), more: t("more") } })
      $("panel").replaceChildren(h("h1", { className: "sr" }, "RuamFlow Agent"), card(null, empty(icon("lock"), t("closed"), t("closedHint"))))
    } else {
      problem = e.message
      draw()
    }
  }
}

page = known(location.hash.slice(1)) ? location.hash.slice(1) : page
// A card must not show up in a tab nobody is looking at.
document.addEventListener("visibilitychange", () => document.hidden && source && stopCard())
addEventListener("hashchange", () => location.hash.slice(1) !== page && go(location.hash.slice(1)))
const timer = setInterval(refresh, 2000)
refresh()
