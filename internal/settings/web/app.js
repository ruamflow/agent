const words = {
  title: ["ตั้งค่า RuamFlow Agent", "RuamFlow Agent settings"],
  general: ["ทั่วไป", "General"], printers: ["เครื่องพิมพ์", "Printers"], jobs: ["งานพิมพ์", "Print jobs"],
  drawer: ["ลิ้นชัก", "Cash drawer"], sites: ["เว็บที่จับคู่", "Paired sites"], card: ["บัตรประชาชน", "ID card"], help: ["ช่วยเหลือ", "Help"],
  closed: ["หน้านี้หมดอายุแล้ว เปิดใหม่โดยกดไอคอน RuamFlow Agent แล้วเลือก “ตั้งค่า…”", "This page has expired. Open it again from the RuamFlow Agent icon: “Settings…”."],
  saved: ["บันทึกแล้ว", "Saved"], save: ["บันทึก", "Save"], cancel: ["ยกเลิก", "Cancel"],
  language: ["ภาษา", "Language"], system: ["ตามระบบ", "Same as system"],
  autostart: ["เปิดเองเมื่อเข้าเครื่อง", "Start when I sign in"], checkUpdates: ["ตรวจหารุ่นใหม่วันละครั้ง", "Check for updates daily"],
  start: ["เริ่มใช้งาน", "Get started"],
  step1: ["จับคู่กับเว็บที่ใช้งาน", "Pair with your web app"], step2: ["เลือกเครื่องพิมพ์ให้เอกสารแต่ละชนิด", "Choose a printer for each document"],
  step3: ["พิมพ์ทดสอบ แล้ววัดด้วยไม้บรรทัด", "Print a test page and measure it"],
  documents: ["เอกสารแต่ละชนิดออกเครื่องไหน", "Which printer each document uses"],
  noDocuments: ["ยังไม่มีรายการ เว็บจะส่งชนิดเอกสารมาให้หลังจับคู่", "Nothing yet. The web app sends its documents after pairing."],
  notChosen: ["ยังไม่ได้เลือก", "Not chosen"], missing: ["ไม่พบเครื่องนี้", "Printer not found"],
  all: ["เครื่องพิมพ์ในเครื่องนี้", "Printers on this computer"], none: ["ไม่พบเครื่องพิมพ์ เพิ่มเครื่องพิมพ์ในระบบก่อน", "No printers found. Add one in your system settings first."],
  test: ["พิมพ์ทดสอบ", "Print test"], paper: ["ขนาดกระดาษ", "Paper size"],
  shift: ["ขยับตำแหน่ง (มม.)", "Move the print (mm)"], right: ["ไปทางขวา", "Right"], down: ["ลงล่าง", "Down"],
  shiftHint: ["กรอบบนใบทดสอบต้องห่างขอบกระดาษ 5 มม. ทุกด้าน ใส่ค่าติดลบเพื่อขยับไปทางซ้ายหรือขึ้นบน", "The frame on the test page must be 5 mm from every edge. Use a negative number to move left or up."],
  sent: ["ส่งพิมพ์แล้ว", "Sent to the printer"],
  noJobs: ["ไม่มีงานพิมพ์ใน 7 วันที่ผ่านมา", "No print jobs in the last 7 days"],
  resume: ["พิมพ์", "Print"], fromCopy: ["เริ่มจากชุดที่", "From copy"], drop: ["ทิ้งงาน", "Discard"],
  drawerPrinter: ["ต่อกับเครื่องพิมพ์", "Connected to"], noDrawer: ["ไม่มีลิ้นชัก", "No drawer"], pin: ["ขาที่ใช้", "Pin"],
  pinHint: ["ลองเปิดทีละขา ใช้ขาที่ลิ้นชักเด้งออก", "Try each pin and keep the one that opens the drawer."], tryOpen: ["ลองเปิด", "Try it"], opened: ["ส่งคำสั่งเปิดลิ้นชักแล้ว", "Sent the open command"],
  pair: ["จับคู่กับเว็บ…", "Pair a site…"], pairHint: ["ใส่รหัสนี้ในหน้าเว็บ ใช้ได้ถึง", "Enter this code in the web app before"],
  allow: ["ให้เว็บนี้ใช้", "Allow this site to use"], print: ["พิมพ์", "Print"], scan: ["สแกน", "Scan"], cardShort: ["อ่านบัตร", "Read ID cards"],
  paired: ["จับคู่แล้วกับ", "Paired with"], notYou: ["ถ้าไม่ใช่เว็บที่คุณใช้ ให้กดเลิกจับคู่ด้านล่าง", "If this is not your web app, remove it below."],
  tooMany: ["ใส่รหัสผิดหลายครั้ง กดจับคู่เพื่อขอรหัสใหม่", "Too many wrong codes. Start again for a new one."],
  unpair: ["เลิกจับคู่", "Remove"], unpairAsk: ["เลิกจับคู่กับ", "Remove"], lastUsed: ["ใช้ล่าสุด", "Last used"], noSites: ["ยังไม่ได้จับคู่กับเว็บใด", "No paired sites yet"],
  cardHint: ["เว็บขอได้เฉพาะข้อมูลที่เลือกไว้ โปรแกรมอ่านบัตรเฉพาะตอนที่หน้าเว็บเปิดรออยู่ และไม่เก็บข้อมูลไว้", "A site can only ask for what is ticked. Cards are read only while a page is waiting, and nothing is stored."],
  cid: ["เลขประจำตัวประชาชน", "ID number"], nameTh: ["ชื่อภาษาไทย", "Name in Thai"], nameEn: ["ชื่อภาษาอังกฤษ", "Name in English"], birthDate: ["วันเกิด", "Date of birth"],
  sex: ["เพศ", "Sex"], address: ["ที่อยู่", "Address"], issueDate: ["วันออกบัตร", "Issue date"], expireDate: ["วันบัตรหมดอายุ", "Expiry date"], photo: ["รูปถ่าย (อ่านช้าลง)", "Photo (slower to read)"],
  version: ["รุ่น", "Version"], latest: ["เป็นรุ่นล่าสุดที่รู้จัก", "No newer version known"], newer: ["มีรุ่นใหม่", "New version"], check: ["ตรวจตอนนี้", "Check now"],
  install: ["ติดตั้ง", "Install"], openPage: ["เปิดหน้าดาวน์โหลด", "Open the download page"], installing: ["กำลังดาวน์โหลด…", "Downloading…"],
  log: ["บันทึกการทำงาน", "Activity log"], logHint: ["14 วันล่าสุด ไม่มีเนื้อหาเอกสาร", "Last 14 days, without document content"], download: ["บันทึกเป็นไฟล์", "Save to a file"],
  addressOf: ["ที่อยู่ของโปรแกรม", "Agent address"],
}
const states = {
  ready: ["พร้อม", "Ready"], busy: ["กำลังพิมพ์", "Printing"], "paper-out": ["กระดาษหมด", "Out of paper"], "paper-jam": ["กระดาษติด", "Paper jam"],
  "door-open": ["ฝาเปิดอยู่", "Cover open"], offline: ["ปิดอยู่หรือไม่ได้ต่อ", "Offline"], paused: ["หยุดชั่วคราว", "Paused"], error: ["มีปัญหา", "Error"], unknown: ["ไม่ทราบสถานะ", "Unknown"],
}
const jobStates = {
  queued: ["รอพิมพ์", "Waiting"], printing: ["กำลังพิมพ์", "Printing"], held: ["ค้างอยู่ รอให้กดพิมพ์", "On hold"], done: ["ส่งพิมพ์แล้ว", "Sent"],
  failed: ["พิมพ์ไม่ออก", "Did not print"], unknown: ["ไม่รู้ว่าออกหรือไม่ ดูกระดาษก่อน", "Unknown. Check the paper first."], cancelled: ["ยกเลิกแล้ว", "Cancelled"],
}
const sizes = [[80, 50], [100, 75], [50.8, 25.4], [80, 200, true], [148, 210], [210, 297]]
const pages = ["printers", "jobs", "sites", "drawer", "card", "general", "help"]

let state, shown = "", page = "printers", lang = 0, testSize = 0
const t = (key) => words[key][lang]
const $ = (id) => document.getElementById(id)

function h(tag, props = {}, ...children) {
  const e = document.createElement(tag)
  for (const [k, v] of Object.entries(props)) {
    if (k.startsWith("on")) e.addEventListener(k.slice(2), v)
    else if (k in e) e[k] = v
    else e.setAttribute(k, v)
  }
  e.append(...children.flat().filter((c) => c !== null && c !== undefined && c !== false))
  return e
}

let toastTimer
function toast(text) {
  $("toast").textContent = text
  clearTimeout(toastTimer)
  toastTimer = setTimeout(() => ($("toast").textContent = ""), 4000)
}

async function call(method, path, body) {
  const res = await fetch("api/" + path, { method, headers: body ? { "Content-Type": "application/json" } : {}, body: body && JSON.stringify(body) })
  if (res.ok) return res.status === 204 ? null : res.json()
  const e = await res.json().catch(() => null)
  throw Object.assign(new Error(e?.message?.[lang ? "en" : "th"] ?? res.statusText), { code: e?.code })
}

async function act(method, path, body, done = t("saved")) {
  try {
    await call(method, path, body)
    toast(done)
  } catch (e) {
    toast(e.message)
  }
  await refresh(true)
}

const btn = (text, onclick, kind = "", more = {}) => h("button", { type: "button", className: "btn " + kind, onclick, ...more }, text)
const check = (text, checked, onchange) => h("label", { className: "check" }, h("input", { type: "checkbox", checked, onchange: (e) => onchange(e.target.checked) }), text)
const time = (v) => new Date(v).toLocaleString(lang ? "en-GB" : "th-TH", { dateStyle: "medium", timeStyle: "short" })
const mm = (z) => `${z.w} × ${z.h} ${lang ? "mm" : "มม."}`
const label = (z) => (z[2] ? `${z[0]} ${lang ? "mm roll" : "มม. (ม้วน)"}` : `${z[0]} × ${z[1]} ${lang ? "mm" : "มม."}`)
const printerName = (id) => state.printers.find((p) => p.ID === id)?.Name ?? id

function stateOf(id) {
  if (!id) return null
  const p = state.printers.find((x) => x.ID === id)
  if (!p) return h("small", { className: "bad" }, t("missing"))
  const ok = ["ready", "busy", "unknown"].includes(p.State)
  return h("small", { className: ok ? "" : "bad" }, states[p.State][lang])
}

function choosePrinter(value, name, none, onchange) {
  const known = state.printers.some((p) => p.ID === value)
  return h("select", { "aria-label": name, onchange: (e) => onchange(e.target.value) },
    h("option", { value: "", selected: !value }, none),
    value && !known && h("option", { value, selected: true }, value),
    state.printers.map((p) => h("option", { value: p.ID, selected: p.ID === value }, p.Name)))
}

const print = (printer, size) => act("POST", "test", { printer, size }, t("sent"))

const views = {
  printers() {
    const c = state.config
    const docs = c.sites.flatMap((s) => (s.purposes ?? []).map((p) => ({ site: s, p })))
    const chosen = docs.some((d) => d.p.printer)
    const tested = state.jobs.some((j) => j.origin === "settings" && j.state === "done")
    const steps = [c.sites.length > 0, chosen, tested]
    return [
      !steps.every(Boolean) && h("div", { className: "box" }, h("h2", {}, t("start")),
        h("ol", {}, steps.map((ok, i) => h("li", { className: ok ? "done" : "" }, t("step" + (i + 1))))),
        !steps[0] && h("div", { className: "line" }, btn(t("pair"), startPairing, "main"))),
      h("h2", {}, t("documents")),
      docs.length === 0 && h("p", { className: "hint" }, t("noDocuments")),
      docs.map(({ site, p }) => {
        const name = lang ? p.name.en : p.name.th
        return h("div", { className: "row" },
          h("div", { className: "name" }, name, h("small", {}, [p.size && mm(p.size), c.sites.length > 1 && (site.name || site.origin)].filter(Boolean).join(" · "))),
          h("div", {}, choosePrinter(p.printer, name, t("notChosen"), (v) => act("POST", "purpose", { origin: site.origin, id: p.id, printer: v })), stateOf(p.printer)),
          btn(t("test"), () => print(p.printer, p.size), "", { disabled: !p.printer || !p.size }))
      }),
      h("h2", {}, t("all")),
      state.printers.length === 0 ? h("p", { className: "hint" }, t("none")) : [
        h("p", { className: "hint" }, t("shiftHint")),
        h("label", { className: "line" }, t("paper"), h("span", {}, h("select", { onchange: (e) => (testSize = +e.target.value) },
          sizes.map((z, i) => h("option", { value: i, selected: i === testSize }, label(z)))))),
        state.printers.map((p) => {
          const o = c.offsets[p.ID] ?? { x: 0, y: 0 }
          const number = (key) => h("input", { type: "number", step: "0.5", min: "-50", max: "50", value: o[key] })
          const x = number("x"), y = number("y")
          return h("div", { className: "box" }, h("div", { className: "name" }, p.Name, stateOf(p.ID)),
            h("div", { className: "line" }, h("span", {}, t("shift")), h("label", {}, t("right"), " ", x), h("label", {}, t("down"), " ", y),
              btn(t("save"), () => act("POST", "offset", { printer: p.ID, x: +x.value, y: +y.value })),
              btn(t("test"), () => { const [w, ht, roll] = sizes[testSize]; print(p.ID, { w, h: ht, roll: !!roll }) })))
        }),
      ],
    ]
  },
  jobs() {
    if (state.jobs.length === 0) return [h("p", { className: "hint" }, t("noJobs"))]
    return state.jobs.map((j) => {
      const stuck = ["held", "failed", "unknown"].includes(j.state)
      const from = h("input", { type: "number", min: 1, max: j.copies, value: 1 })
      const send = (action, done) => act("POST", "job", { origin: j.origin, id: j.id, action, fromCopy: +from.value || 1 }, done)
      return h("div", { className: "row" },
        h("div", { className: "name" }, j.title, h("small", {}, `${printerName(j.printer)} · ${time(j.createdAt)}`)),
        h("div", { className: stuck ? "bad" : j.state === "done" ? "good" : "" }, jobStates[j.state][lang],
          j.error && j.state !== "unknown" && h("small", {}, lang ? j.error.message.en : j.error.message.th)),
        h("div", { className: "line" },
          stuck && j.copies > 1 && h("label", {}, t("fromCopy"), " ", from),
          stuck && btn(t("resume"), () => send("resume", t("saved")), "main"),
          (stuck || j.state === "queued") && btn(t("drop"), () => send("cancel", t("saved")))))
    })
  },
  sites() {
    const p = state.pairing, c = state.config
    const box = p.code
      ? h("div", { className: "box" }, h("p", {}, `${t("pairHint")} ${new Date(p.expires).toLocaleTimeString(lang ? "en-GB" : "th-TH", { timeStyle: "short" })}`),
          h("p", { className: "code" }, p.code.slice(0, 3) + " " + p.code.slice(3)), btn(t("cancel"), () => act("DELETE", "pair", null, "")))
      : h("div", {}, p.tooMany && h("p", { className: "bad" }, t("tooMany")),
          p.paired && h("div", { className: "box" }, h("p", { className: "good" }, `${t("paired")} ${p.paired}`), h("p", { className: "hint" }, t("notYou"))),
          btn(t("pair"), startPairing, "main"))
    return [box, c.sites.length === 0 && h("p", { className: "hint" }, t("noSites")), c.sites.map((s) => {
      const allow = (key, name) => check(name, s.allow[key], (on) => act("POST", "site", { origin: s.origin, allow: { ...s.allow, [key]: on } }))
      return h("div", { className: "box" }, h("div", { className: "name" }, h("b", {}, s.name || s.origin), h("small", {}, `${s.origin} · ${t("lastUsed")} ${time(s.lastUsed)}`)),
        h("div", { className: "line" }, h("span", {}, t("allow")), allow("print", t("print")), allow("drawer", t("drawer")), allow("card", t("cardShort")), allow("scan", t("scan"))),
        h("div", { className: "line" }, btn(t("unpair"), () => confirm(`${t("unpairAsk")} ${s.origin}?`) && act("DELETE", "site", { origin: s.origin }), "bad")))
    })]
  },
  drawer() {
    const d = state.config.drawer
    const save = (next) => act("POST", "drawer", { ...d, ...next })
    return [
      h("div", { className: "row" }, h("div", {}, t("drawerPrinter")), h("div", {}, choosePrinter(d.printer, t("drawerPrinter"), t("noDrawer"), (printer) => save({ printer })), stateOf(d.printer))),
      h("div", { className: "row" }, h("div", {}, t("pin"), h("small", {}, t("pinHint"))),
        h("select", { "aria-label": t("pin"), onchange: (e) => save({ pin: +e.target.value }) }, [2, 5].map((n) => h("option", { value: n, selected: d.pin === n }, n))),
        btn(t("tryOpen"), () => act("POST", "drawer/open", null, t("opened")), "", { disabled: !d.printer })),
    ]
  },
  card() {
    const on = state.config.cardFields ?? []
    return [h("p", { className: "hint" }, t("cardHint")), state.allFields.map((f) =>
      check(t(f), on.includes(f), (yes) => act("POST", "card", { fields: yes ? [...on, f] : on.filter((x) => x !== f) })))]
  },
  general() {
    const c = state.config
    const save = (next) => act("POST", "general", { language: c.language, autostart: c.autostart, checkUpdates: c.checkUpdates, ...next })
    return [
      h("div", { className: "row" }, h("div", {}, t("language")), h("select", { "aria-label": t("language"), onchange: (e) => save({ language: e.target.value }) },
        [["", t("system")], ["th", "ไทย"], ["en", "English"]].map(([v, n]) => h("option", { value: v, selected: c.language === v }, n)))),
      check(t("autostart"), c.autostart, (autostart) => save({ autostart })),
      check(t("checkUpdates"), c.checkUpdates, (checkUpdates) => save({ checkUpdates })),
    ]
  },
  help() {
    const u = state.update
    const install = async () => { toast(t("installing")); await act("POST", "update/install", null, "") }
    return [
      h("div", { className: "row" }, h("div", {}, t("version")), h("div", {}, state.version, h("small", {}, u.newest ? `${t("newer")} ${u.newest}` : t("latest"))),
        !u.newest ? btn(t("check"), () => act("POST", "update/check", null, "")) : u.canInstall ? btn(t("install"), install, "main")
          : h("a", { href: u.page, target: "_blank", rel: "noreferrer" }, t("openPage"))),
      h("div", { className: "row" }, h("div", {}, t("log"), h("small", {}, t("logHint"))), h("a", { href: "api/log" }, t("download"))),
      h("div", { className: "row" }, h("div", {}, t("addressOf")), h("div", {}, state.base)),
    ]
  },
}

async function startPairing() {
  go("sites")
  await act("POST", "pair", { print: true, drawer: true, card: false, scan: false }, "")
}

function go(next) {
  page = pages.includes(next) ? next : "printers"
  history.replaceState(null, "", "#" + page)
  shown = ""
  draw()
}

function draw() {
  if (!state) return
  lang = state.language === "th" ? 0 : 1
  document.documentElement.lang = lang ? "en" : "th"
  document.title = $("title").textContent = t("title")
  const stuck = state.jobs.filter((j) => ["held", "failed", "unknown"].includes(j.state)).length
  $("tabs").replaceChildren(...pages.map((p) => h("button", { type: "button", role: "tab", id: "tab-" + p, "aria-selected": String(p === page), tabIndex: p === page ? 0 : -1, onclick: () => { go(p); $("tab-" + p).focus() } },
    t(p) + (p === "jobs" && stuck ? ` (${stuck})` : ""))))
  $("panel").setAttribute("aria-labelledby", "tab-" + page)
  $("panel").replaceChildren(...views[page]().flat(2).filter(Boolean))
}

$("tabs").addEventListener("keydown", (e) => {
  const step = { ArrowRight: 1, ArrowLeft: -1 }[e.key]
  if (!step) return
  go(pages[(pages.indexOf(page) + step + pages.length) % pages.length])
  $("tab-" + page).focus()
})

async function refresh(force) {
  try {
    const next = await call("GET", "state")
    const text = JSON.stringify(next)
    if (text === shown) return
    // Redrawing would take away what the user is typing or choosing.
    const editing = $("panel").contains(document.activeElement) && document.activeElement.matches("input[type=number], select")
    if (editing && !force) return
    state = next
    const focus = [...$("panel").querySelectorAll("button, select, input")].indexOf(document.activeElement)
    draw()
    shown = text
    if (focus >= 0) $("panel").querySelectorAll("button, select, input")[focus]?.focus()
  } catch (e) {
    if (e.code === "unpaired" || e instanceof TypeError) {
      clearInterval(timer)
      if (!state) lang = navigator.language.startsWith("th") ? 0 : 1
      $("tabs").replaceChildren()
      $("panel").replaceChildren(h("p", {}, t("closed")))
    } else toast(e.message)
  }
}

page = pages.includes(location.hash.slice(1)) ? location.hash.slice(1) : page
addEventListener("hashchange", () => go(location.hash.slice(1)))
const timer = setInterval(refresh, 2000)
refresh()
