// Every word of the example pages, in Thai and English.
const words = {
  site: ["เว็บตัวอย่าง", "Example site"], menu: ["เมนู", "Menu"], more: ["เพิ่มเติม", "More"], language: ["ภาษา", "Language"],
  devices: ["ทดลองอุปกรณ์", "Try the devices"], register: ["ลงทะเบียน", "Register"],

  pairTitle: ["1. จับคู่กับเครื่องนี้", "1. Pair with this computer"], pairHint: ["เปิดหน้าตั้งค่าของ RuamFlow Agent กด “จับคู่กับเว็บ…” แล้วนำรหัส 6 หลักมาใส่ที่นี่", "Open the RuamFlow Agent settings, press “Pair a site…” and enter the 6-digit code here."],
  code: ["รหัส 6 หลัก", "6-digit code"], pair: ["จับคู่", "Pair"], paired: ["จับคู่แล้ว", "Paired"], notPaired: ["ยังไม่ได้จับคู่", "Not paired yet"],
  pairDone: ["จับคู่แล้ว เลือกเครื่องพิมพ์ของฉลากยาในหน้าตั้งค่าของ agent แล้วลองพิมพ์", "Paired. Choose a printer for the drug label in the agent’s settings, then print."],
  printTitle: ["2. พิมพ์ฉลากยา 80 × 50 มม.", "2. Print a drug label, 80 × 50 mm"], label: ["ฉลากยาที่จะพิมพ์", "The drug label to print"], print: ["พิมพ์ฉลาก", "Print the label"], drawer: ["เปิดลิ้นชัก", "Open the drawer"],
  printing: ["กำลังพิมพ์…", "Printing…"], printed: ["ส่งพิมพ์แล้ว", "Sent to the printer"], notPrinted: ["ยังไม่ได้พิมพ์ ดูในหน้าตั้งค่าของ agent", "Not printed. See the agent’s settings."], drawerDone: ["สั่งเปิดลิ้นชักแล้ว", "Sent the open command"],
  cardTitle: ["3. อ่านบัตรประชาชน", "3. Read an ID card"], cardHint: ["แบบนี้กดปุ่มก่อน อีกแบบคือหน้าที่รอบัตรเองเมื่อเปิด:", "Here you press a button first. The other way is a page that waits by itself:"],
  wait: ["รอเสียบบัตร", "Wait for a card"], stop: ["หยุดรอ", "Stop waiting"], connecting: ["กำลังเชื่อมต่อ…", "Connecting…"], insert: ["เสียบบัตรได้เลย", "Insert a card"],
  reading: ["กำลังอ่าน อย่าเพิ่งดึงบัตรออก", "Reading. Keep the card in."], retry: ["ต่อไม่ได้ กำลังลองใหม่", "Cannot connect. Trying again."], read: ["อ่านแล้ว ดึงบัตรออกได้", "Card read. You can take it out."],
  cid: ["เลขประจำตัวประชาชน", "ID number"], name: ["ชื่อ-สกุล", "Name"], birthDate: ["วันเกิด", "Date of birth"],

  patient: ["ข้อมูลผู้ป่วย", "Patient"], patientHint: ["เสียบบัตรประชาชน หรือพิมพ์เอง", "Insert an ID card or type"], prefix: ["คำนำหน้า", "Title"], birthInput: ["วันเกิด (ปี ค.ศ.)", "Date of birth"], first: ["ชื่อ", "First name"], last: ["นามสกุล", "Last name"],
  clear: ["ล้างฟอร์ม", "Clear"], save: ["บันทึก", "Save"], saved: ["บันทึกแล้ว", "Saved"],
  readerOff: ["ยังไม่ได้เชื่อมต่อเครื่องอ่านบัตร พิมพ์ข้อมูลเองได้", "The card reader is not connected. You can type instead."], connect: ["เชื่อมต่อเครื่องอ่านบัตร", "Connect the card reader"],
  readerWait: ["กำลังเชื่อมต่อเครื่องอ่านบัตร…", "Connecting to the card reader…"], readerReady: ["พร้อมอ่านบัตร เสียบได้เลย", "Ready. Insert a card."], readDone: ["อ่านบัตรแล้ว ดึงบัตรออกได้", "Card read. You can take it out."],
  readerRetry: ["ต่อเครื่องอ่านบัตรไม่ได้ กำลังลองใหม่", "Cannot reach the card reader. Trying again."], typeIt: ["พิมพ์ข้อมูลเองได้", "You can type instead."],
  offer: ["อ่านบัตรของ", "Read the card of"], offerAsk: ["จะแทนข้อมูลในฟอร์มไหม", "Replace what is in the form?"], use: ["ใช้ข้อมูลจากบัตร", "Use the card"], keep: ["เก็บข้อมูลเดิม", "Keep the form"],

  bench: ["อุปกรณ์จำลอง", "Pretend devices"], benchHint: ["กดแทนการใช้เครื่องจริง", "Press instead of using real ones"], reader: ["เครื่องอ่านบัตร", "Card reader"], has: ["มีบัตรของ", "Holds the card of"], noCard: ["ยังไม่มีบัตร", "No card"],
  put: ["เสียบบัตร", "Insert"], take: ["ถอดบัตร", "Take the card out"], person1: ["นายทดสอบ", "Mr. Thotsop"], person2: ["น.ส.ตัวอย่าง", "Miss Tuayang"],
  papers: ["กระดาษที่พิมพ์ออกมา", "Printed paper"], latest: ["ใบล่าสุด", "The latest"], sheet: ["ใบที่", "Sheet"], mm: ["มม.", "mm"], nothing: ["ยังไม่มี", "Nothing yet"],
  drawerName: ["ลิ้นชัก", "Cash drawer"], opened: ["จำนวนครั้งที่เปิด:", "Times opened:"], shut: ["ปิดอยู่", "Closed"], settings: ["เปิดหน้าตั้งค่าของ agent", "Open the agent’s settings"],
}

const html = document.documentElement
const saved = () => { try { return localStorage.lang } catch { return undefined } } // storage may be off
html.lang = saved() ?? (navigator.language.startsWith("th") ? "th" : "en")

/** "th" or "en". The agent sends its own messages in both, as { th, en }. */
export const lang = () => html.lang
export const t = (key) => words[key][html.lang === "th" ? 0 : 1]
export const longDate = (date) => new Date(date).toLocaleDateString(html.lang === "th" ? "th-TH" : "en-GB", { dateStyle: "long", timeZone: "UTC" })

const drawn = new Map()
/** Draws into an element, now and again whenever the language changes. */
export function show(id, draw) {
  drawn.set(id, draw)
  document.getElementById(id).replaceChildren(...[draw()].flat().filter(Boolean))
}

/** Fills data-t, data-label and data-hint, then everything given to show(). */
export function speak(next) {
  if (next) {
    html.lang = next
    try { localStorage.lang = next } catch {}
  }
  for (const e of document.querySelectorAll("[data-t]")) e.textContent = t(e.dataset.t)
  for (const e of document.querySelectorAll("[data-label]")) e.setAttribute("aria-label", t(e.dataset.label))
  for (const [id, draw] of drawn) show(id, draw)
}
