// Clicks every control of the settings page and the example pages in Chrome,
// against the demo agent. Usage: node run.mjs <agent-demo> [folder for pictures]
import { spawn } from "node:child_process"
import { existsSync, mkdirSync, mkdtempSync, readFileSync, rmSync } from "node:fs"
import { createRequire } from "node:module"
import { tmpdir } from "node:os"
import { join, resolve } from "node:path"
import { chromium } from "playwright-core"

const [program, pictures] = process.argv.slice(2).map((p) => resolve(p))
const axe = readFileSync(createRequire(import.meta.url).resolve("axe-core/axe.min.js"), "utf8")
const home = mkdtempSync(join(tmpdir(), "agent-ui-"))
const port = 18700 + (process.pid % 200), web = `http://localhost:${port}`
if (pictures) mkdirSync(pictures, { recursive: true })

let failed = 0
const ok = (good, what) => {
  console.log(good ? "ok  " : "FAIL", what)
  if (!good) failed++
}
const until = async (what, check) => {
  for (let i = 0; i < 200; i++) {
    if (await check()) return ok(true, what)
    await new Promise((r) => setTimeout(r, 50))
  }
  throw new Error("timed out: " + what)
}
const config = () => JSON.parse(readFileSync(join(home, "config.json"), "utf8"))

let agent
const start = async () => {
  agent = spawn(program, ["-no-open", "-port", String(port), home], { stdio: ["ignore", "ignore", "pipe"] })
  let log = ""
  agent.stderr.on("data", (d) => (log += d))
  agent.on("exit", (code) => code && console.log(log))
  await until("the demo starts", async () => existsSync(join(home, "running.json")) && (await fetch(web + "/demo/state").catch(() => null))?.ok)
}
const stop = () => new Promise((r) => { agent.once("exit", r); agent.kill() })

await start()
const browser = await chromium.launch({ channel: "chrome" })
try {
  const context = await browser.newContext({ viewport: { width: 1280, height: 860 }, locale: "th-TH", timezoneId: "Asia/Bangkok" })
  const s = await context.newPage(), p = await context.newPage()
  for (const page of [s, p]) {
    page.setDefaultTimeout(8000)
    page.on("pageerror", (e) => ok(false, "page error: " + e.message))
    page.on("console", (m) => m.type() === "error" && !looking && !/Failed to load resource/.test(m.text()) && ok(false, "console: " + m.text()))
  }
  const button = (page, name) => page.getByRole("button", { name, exact: true })
  const tab = async (name) => { await s.locator(".rail a", { hasText: name }).click(); await s.locator("h1", { hasText: name }).waitFor() }
  const saved = () => s.locator(".toast", { hasText: /บันทึกแล้ว|Saved/ }).waitFor()
  let looking = false // axe and the screenshots add styles that the page's own policy refuses
  const look = async (page, name) => {
    looking = true
    for (const mode of ["light", "dark"]) {
      await page.emulateMedia({ colorScheme: mode })
      for (const [size, width] of [["wide", 1280], ["middle", 800], ["phone", 375]]) {
        await page.setViewportSize({ width, height: 860 })
        await page.waitForTimeout(150)
        const over = await page.evaluate(() => document.documentElement.scrollWidth - innerWidth)
        const blank = await page.evaluate(() => [...document.querySelectorAll("svg.icon use")].filter((u) => document.querySelector(u.getAttribute("href"))?.tagName !== "symbol").length)
        if (blank) ok(false, `${name} ${size}: ${blank} icons are missing`)
        if (over > 0) ok(false, `${name} ${size}: ${over}px too wide`)
        if (pictures) await page.screenshot({ path: join(pictures, `${name}-${mode}-${size}.png`), fullPage: size === "phone" })
      }
      const bad = await page.evaluate(`${axe}; axe.run().then((r) => r.violations.map((v) => v.id + ": " + v.nodes[0].html.slice(0, 160)))`)
      ok(bad.length === 0, `${name} ${mode} is accessible ${bad.join(" | ")}`)
    }
    await page.emulateMedia({ colorScheme: "light" })
    await page.setViewportSize({ width: 1280, height: 860 })
    looking = false
  }

  // Settings, before anything is paired. The language follows the computer, so choose Thai first.
  await s.goto(web + "/demo/settings?page=general")
  await s.locator(".row select").first().selectOption("th")
  await until("choosing Thai is saved", () => config().language === "th")
  await s.locator("h1", { hasText: "ทั่วไป" }).waitFor()
  await saved()
  for (const [name, key] of [["เปิดเองเมื่อเข้าเครื่อง", "autostart"], ["ตรวจหารุ่นใหม่วันละครั้ง", "checkUpdates"]]) {
    const was = config()[key]
    await s.getByRole("switch", { name }).click()
    await until(`the switch “${name}” is saved`, () => config()[key] === !was)
    await s.getByRole("switch", { name }).click()
    await until("and back", () => config()[key] === was)
  }
  await look(s, "general")
  await tab("เครื่องพิมพ์")
  await look(s, "printers-first")
  await button(s, "จับคู่กับเว็บ…").click()
  await s.locator(".code").waitFor()
  ok(true, "“จับคู่กับเว็บ…” on the first step shows a code")
  await look(s, "pairing")
  await button(s, "ยกเลิก").click()
  await s.locator(".code").waitFor({ state: "detached" })
  ok(true, "“ยกเลิก” takes the code away")

  // The register page of a browser that was never paired.
  await p.goto(web + "/register.html")
  await p.getByText("ยังไม่ได้เชื่อมต่อเครื่องอ่านบัตร").waitFor()
  await p.getByRole("link", { name: "เชื่อมต่อเครื่องอ่านบัตร" }).click()
  await p.locator("h1", { hasText: "ทดลองอุปกรณ์" }).waitFor()
  ok(true, "register, never paired: the link leads to pairing")
  await button(p, "พิมพ์ฉลาก").click()
  await p.locator("#problem .notice").waitFor()
  ok(true, "printing before pairing says why not: " + (await p.locator("#problem").innerText()))
  await p.locator("#code").fill("000 000")
  await button(p, "จับคู่").click()
  await until("a wrong code is refused in words", async () => /รหัส/.test(await p.locator("#problem").innerText()))

  // Pair, with the card allowed while asking for the code.
  await s.getByLabel("อ่านบัตร").check()
  await button(s, "จับคู่กับเว็บ…").click()
  const code = await s.locator(".code").innerText()
  await p.locator("#code").fill(code)
  await button(p, "จับคู่").click()
  await p.locator("#paired", { hasText: "จับคู่แล้ว" }).waitFor()
  await s.locator(".notice.success", { hasText: "จับคู่แล้วกับ" }).waitFor()
  ok(config().sites[0].allow.card && !config().sites[0].allow.scan, "paired with exactly what was ticked")
  await look(s, "sites")

  // Permissions
  for (const [name, key] of [["พิมพ์", "print"], ["เปิดลิ้นชัก", "drawer"], ["อ่านบัตร", "card"], ["สแกน", "scan"]]) {
    const was = config().sites[0].allow[key]
    await s.getByRole("switch", { name, exact: true }).click()
    await until(`the switch “${name}” is saved`, () => config().sites[0].allow[key] === !was)
    await s.getByRole("switch", { name, exact: true }).click()
    await until("and back", () => config().sites[0].allow[key] === was)
  }

  // Printers
  await tab("เครื่องพิมพ์")
  const row = (name) => s.locator(".row", { has: s.locator(".name", { hasText: name }) })
  ok(await row("ฉลากยา").getByRole("button").isDisabled(), "a document without a printer cannot be tested")
  await row("ฉลากยา").locator("select").selectOption("Demo_Label")
  await until("choosing a printer is saved", () => config().sites[0].purposes[0].printer === "Demo_Label")
  const papers = async () => (await (await fetch(web + "/demo/state")).json()).papers
  await row("ฉลากยา").getByRole("button", { name: "พิมพ์ทดสอบ" }).click()
  await until("“พิมพ์ทดสอบ” of a document prints 80 × 50", async () => (await papers()).at(-1)?.w === 80)
  await s.getByLabel("ขนาดที่ใช้ทดสอบ").selectOption("5")
  await row("Demo A4").getByRole("button", { name: "พิมพ์ทดสอบ" }).click()
  await until("“พิมพ์ทดสอบ” of a printer prints the chosen A4", async () => (await papers()).at(-1)?.w === 210)
  await row("Demo Label").getByRole("button", { name: "ปรับตำแหน่ง…" }).click()
  await s.getByLabel("ไปทางขวา (มม.)").fill("1.5")
  if (pictures) await s.screenshot({ path: join(pictures, "adjust.png") })
  await button(s, "ยกเลิก").click()
  ok(!config().offsets.Demo_Label, "cancel in the dialog changes nothing")
  await row("Demo Label").getByRole("button", { name: "ปรับตำแหน่ง…" }).click()
  await s.getByLabel("ไปทางขวา (มม.)").fill("1.5")
  await s.getByLabel("ลงล่าง (มม.)").fill("-2")
  await button(s, "บันทึก").click()
  await until("“ปรับตำแหน่ง…” is saved", () => config().offsets.Demo_Label?.x === 1.5 && config().offsets.Demo_Label?.y === -2)
  await look(s, "printers")

  // Drawer
  await tab("ลิ้นชัก")
  ok(await button(s, "ลองเปิดลิ้นชัก").isDisabled(), "no drawer, nothing to open")
  await s.getByLabel("ต่อกับเครื่องพิมพ์").selectOption("Demo_Receipt")
  await until("choosing the drawer's printer is saved", () => config().drawer.printer === "Demo_Receipt")
  await s.getByLabel("ขาที่ใช้").selectOption("5")
  await until("choosing the pin is saved", () => config().drawer.pin === 5)
  await button(s, "ลองเปิดลิ้นชัก").click()
  await until("“ลองเปิดลิ้นชัก” opens it", async () => (await (await fetch(web + "/demo/state")).json()).opened === 1)
  await look(s, "drawer")

  // Card fields
  await tab("บัตรประชาชน")
  for (const label of await s.locator(".checks .check").allInnerTexts()) {
    const before = config().cardFields.length, box = s.getByLabel(label, { exact: true })
    await box.click()
    await until(`the tick “${label}” is saved`, () => config().cardFields.length !== before)
    await box.click()
    await until("and back", () => config().cardFields.length === before)
  }
  const insert = (cid) => fetch(web + "/demo/card", { method: "POST", body: cid })
  await button(s, "เริ่มลองอ่าน").click()
  await s.locator(".badge", { hasText: "เสียบบัตรได้เลย" }).waitFor()
  await insert("0000000000001")
  await s.locator(".facts", { hasText: "นาย ทดสอบ ระบบดี" }).waitFor()
  const facts = await s.locator(".facts").innerText()
  ok(/0-0000-00000-00-1/.test(facts) && /12 มีนาคม 2527/.test(facts) && /99\/1 หมู่ 4 ซอยตัวอย่าง ถนนทดสอบ ตำบลในเมือง อำเภอเมือง จังหวัดขอนแก่น/.test(facts) && /ตลอดชีพ/.test(facts) && /ชาย/.test(facts), "“เริ่มลองอ่าน” shows the card without a site")
  ok((await s.locator("canvas.face").count()) === 0, "a photo that is not ticked is not shown")
  await s.getByLabel("รูปถ่าย (อ่านช้าลง)").click()
  await until("ticking the photo reads and draws it", () => s.evaluate(() => document.querySelector("canvas.face")?.width === 100))
  await look(s, "card")
  await insert("")
  await s.locator(".facts").waitFor({ state: "detached" })
  ok(true, "taking the card out clears the page")
  await insert("0000000000002")
  await s.locator(".facts", { hasText: "ใจดี" }).waitFor()
  await button(s, "หยุด").click()
  ok((await s.locator(".facts").count()) === 0 && (await button(s, "เริ่มลองอ่าน").isVisible()), "“หยุด” clears the page")
  await button(s, "เริ่มลองอ่าน").click()
  await s.locator(".facts").waitFor()
  await tab("ช่วยเหลือ")
  await tab("บัตรประชาชน")
  ok((await s.locator(".facts").count()) === 0 && (await button(s, "เริ่มลองอ่าน").isVisible()), "leaving the page stops the test")
  await s.getByLabel("รูปถ่าย (อ่านช้าลง)").click()
  await until("the photo is off again", () => !config().cardFields.includes("photo"))
  await insert("")

  // Help
  await tab("ช่วยเหลือ")
  const file = s.waitForEvent("download")
  await s.getByRole("link", { name: "บันทึกเป็นไฟล์" }).click()
  ok((await file).suggestedFilename() === "ruamflow-agent-log.txt", "“บันทึกเป็นไฟล์” saves the log")
  await button(s, "ตรวจตอนนี้").click()
  // Offline, GitHub's limit and "nothing newer" are all fine here, as long as it says which.
  const answer = s.locator(".notice.danger, .toast", { hasText: /ยังไม่มีรุ่นใหม่กว่านี้|อินเทอร์เน็ต|ลองอีกครั้งภายหลัง/ }).first()
  await answer.or(s.getByText("มีรุ่นใหม่").first()).first().waitFor()
  ok(true, "“ตรวจตอนนี้” answers in words: " + (await answer.innerText().catch(() => "a newer version")))
  await look(s, "help")

  // The example page
  await button(p, "พิมพ์ฉลาก").click()
  await p.locator("#job", { hasText: "ส่งพิมพ์แล้ว" }).waitFor()
  ok((await papers()).at(-1).title === "RX-0001", "“พิมพ์ฉลาก” prints the label")
  await p.locator("#bench img.paper").waitFor()
  await button(p, "เปิดลิ้นชัก").click()
  await until("“เปิดลิ้นชัก” opens it", async () => (await (await fetch(web + "/demo/state")).json()).opened === 2)
  await button(p, "รอเสียบบัตร").click()
  await p.locator("#reader", { hasText: "เสียบบัตรได้เลย" }).waitFor()
  await button(p, "เสียบบัตร น.ส.ตัวอย่าง").click()
  await p.locator("#person", { hasText: "20 กรกฎาคม 2535" }).waitFor()
  ok(true, "waiting for a card shows the second person")
  await look(p, "devices")
  await button(p, "ถอดบัตร").click()
  await p.locator("#person").waitFor({ state: "hidden" })
  await button(p, "หยุดรอ").click()
  ok(await button(p, "รอเสียบบัตร").isEnabled(), "“ถอดบัตร” and “หยุดรอ” work")

  // The example pages in English. What stays Thai is the name on the card.
  const english = async (name) => {
    const thai = await p.evaluate(() => {
      const page = document.body.cloneNode(true)
      for (const e of page.querySelectorAll("script, .toast, .langs, dd, #offer .notice > div:first-of-type")) e.remove()
      const labels = [...page.querySelectorAll("[aria-label], [title], [alt]")].map((e) => [e.ariaLabel, e.title, e.alt].join(" ")).join(" ")
      return (page.textContent + labels + document.title).match(/[ก-๛]+/g)
    })
    ok(!thai, `${name} is all in English ${thai ?? ""}`)
  }
  await button(p, "EN").click()
  await p.locator("h1", { hasText: "Try the devices" }).waitFor()
  await english("devices")
  await button(p, "Wait for a card").click()
  await p.locator("#reader", { hasText: "Insert a card" }).waitFor()
  await button(p, "Insert Mr. Thotsop").click()
  await p.locator("#person", { hasText: "12 March 1984" }).waitFor()
  await english("devices, with a card,")
  await look(p, "devices-en")
  await button(p, "ไทย").click()
  await p.locator("#person", { hasText: "12 มีนาคม 2527" }).waitFor()
  ok(true, "switching the language also changes what is on the page")
  await button(p, "ถอดบัตร").click()
  await button(p, "หยุดรอ").click()

  // The register page
  const cid = () => p.locator("#cid").inputValue()
  await p.locator(".rail a", { hasText: "ลงทะเบียน" }).click()
  await p.getByText("พร้อมอ่านบัตร").waitFor()
  await button(p, "เสียบบัตร นายทดสอบ").click()
  await until("a card fills the empty form by itself", async () => (await cid()) === "0-0000-00000-00-1")
  await p.locator("#first").fill("แก้เอง")
  await button(p, "ถอดบัตร").click()
  await p.getByText("พร้อมอ่านบัตร").waitFor()
  await button(p, "เสียบบัตร นายทดสอบ").click()
  await p.getByText("อ่านบัตรแล้ว").waitFor()
  ok((await p.locator("#first").inputValue()) === "แก้เอง", "the same card keeps corrections")
  await button(p, "เสียบบัตร น.ส.ตัวอย่าง").click()
  await button(p, "ถอดบัตร").click()
  await p.getByText("พร้อมอ่านบัตร").waitFor()
  await button(p, "เสียบบัตร น.ส.ตัวอย่าง").click()
  await p.locator("#offer", { hasText: "ตัวอย่าง ใจดี" }).waitFor()
  ok((await cid()).endsWith("1"), "another person's card asks first")
  await look(p, "register")
  await button(p, "EN").click()
  await button(p, "Keep the form").waitFor()
  await english("register")
  await look(p, "register-en")
  ok((await p.locator("#first").inputValue()) === "แก้เอง", "switching the language keeps what was typed")
  await button(p, "ไทย").click()
  await button(p, "เก็บข้อมูลเดิม").click()
  ok((await cid()).endsWith("1") && (await p.locator("#offer").innerText()) === "", "“เก็บข้อมูลเดิม” keeps the form")
  await button(p, "ถอดบัตร").click()
  await p.getByText("พร้อมอ่านบัตร").waitFor()
  await button(p, "เสียบบัตร น.ส.ตัวอย่าง").click()
  await button(p, "ใช้ข้อมูลจากบัตร").click()
  ok((await cid()).endsWith("2") && (await p.locator("#first").inputValue()) === "ตัวอย่าง", "“ใช้ข้อมูลจากบัตร” replaces it")
  await button(p, "บันทึก").click()
  ok((await cid()) === "", "“บันทึก” empties the form, with the card still in")
  await button(p, "ถอดบัตร").click()
  await p.locator("#last").fill("ก")
  await button(p, "ล้างฟอร์ม").click()
  ok((await p.locator("#last").inputValue()) === "", "“ล้างฟอร์ม” clears it")
  const [opened] = await Promise.all([context.waitForEvent("page"), p.getByRole("link", { name: "เปิดหน้าตั้งค่าของ agent" }).click()])
  await opened.locator("h1", { hasText: "เว็บที่จับคู่" }).waitFor()
  ok(true, "the demo's settings button opens the agent's page")
  await opened.close()

  // The agent stops and comes back, with a job left over from before.
  await tab("งานพิมพ์")
  await look(s, "jobs")
  const print = (await papers()).length
  await p.locator(".rail a", { hasText: "ทดลองอุปกรณ์" }).click()
  for (let i = 0; i < 4; i++) await button(p, "พิมพ์ฉลาก").click() // enough to be caught printing
  await s.locator(".row .badge", { hasText: "กำลังพิมพ์" }).waitFor()
  ok(true, "the settings page shows a job that is printing")
  await stop()
  await s.getByText("หน้านี้หมดอายุแล้ว").waitFor()
  ok(true, "the settings page says that it has expired")
  if (pictures) await s.screenshot({ path: join(pictures, "expired.png") })
  await start()
  await s.goto(web + "/demo/settings?page=jobs")
  await s.locator(".card", { hasText: "ต้องดูก่อน" }).waitFor()
  ok((await papers()).length === 0 && print > 0, "a cut-off job is not printed again by itself")
  await look(s, "jobs-stuck")
  await button(s, "ทิ้งงาน…").first().click()
  if (pictures) await s.screenshot({ path: join(pictures, "discard.png") })
  await button(s, "ยกเลิก").click()
  const stuck = await button(s, "พิมพ์งานนี้").count()
  ok(stuck > 0, "cancel keeps the job")
  await button(s, "พิมพ์งานนี้").first().click()
  await until("“พิมพ์งานนี้” prints it", async () => (await papers()).length > 0)
  while (await button(s, "ทิ้งงาน…").count()) {
    const left = await button(s, "ทิ้งงาน…").count()
    await button(s, "ทิ้งงาน…").first().click()
    await button(s, "ทิ้งงาน").click()
    await until("“ทิ้งงาน…” takes a job away", async () => (await button(s, "ทิ้งงาน…").count()) < left)
  }

  // Shell
  await button(s, "เมนู").click()
  await until("the menu button folds the menu", async () => (await s.locator(".rail").boundingBox()).width < 80)
  await s.mouse.move(700, 500)
  await button(s, "เมนู").click()
  await until("and unfolds it", async () => (await s.locator(".rail").boundingBox()).width > 180)
  await s.setViewportSize({ width: 375, height: 800 })
  await s.locator(".bottom").getByRole("button", { name: "เพิ่มเติม" }).click()
  await s.locator("dialog.sheet a", { hasText: "ช่วยเหลือ" }).click()
  await s.locator("h1", { hasText: "ช่วยเหลือ" }).waitFor()
  ok((await s.locator("dialog").count()) === 0, "the phone menu opens a page and closes")
  await s.setViewportSize({ width: 1280, height: 860 })

  await tab("เว็บที่จับคู่")
  await button(s, "เลิกจับคู่…").click()
  await button(s, "เลิกจับคู่").click()
  await until("“เลิกจับคู่” removes the site", () => config().sites.length === 0)

  // English
  await tab("ทั่วไป")
  await s.locator(".row select").first().selectOption("en")
  await until("choosing English is saved", () => config().language === "en")
  await s.locator("h1", { hasText: "General" }).waitFor()
  for (let i = 0, n = await s.locator(".rail a").count(); i < n; i++) {
    await s.locator(".rail a").nth(i).click()
    await s.waitForTimeout(150)
    const [title, thai, over] = await s.evaluate(() => {
      const page = document.body.cloneNode(true)
      for (const e of page.querySelectorAll("select, script, .toast")) e.remove()
      return [document.querySelector("h1").textContent, page.textContent.match(/[ก-๛]+/g), document.documentElement.scrollWidth - innerWidth]
    })
    ok(!thai && over <= 0, `${title} is all in English ${thai ?? ""}`)
  }
} catch (e) {
  ok(false, e.stack)
} finally {
  await browser.close()
  agent.kill()
  rmSync(home, { recursive: true, force: true })
}
console.log(failed ? `${failed} failed` : "all good")
process.exit(failed ? 1 : 0)
