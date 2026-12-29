// The frame around the example pages. None of it is needed to use the agent.
import { badge, h, icon, shell } from "./ds/ui.js"

export function frame(current) {
  shell({
    name: "เว็บตัวอย่าง", end: "RuamFlow Agent", current, words: { menu: "เมนู", more: "เพิ่มเติม" },
    nav: [
      { id: "devices", label: "ทดลองอุปกรณ์", href: "index.html", icon: "print" },
      { id: "register", label: "ลงทะเบียน", href: "register.html", icon: "card-reader" },
    ],
  })
  bench(document.getElementById("bench"))
}

/** Buttons that stand in for hardware. They show only when cmd/agent-demo serves the page. */
async function bench(place) {
  let shown
  const people = { "0000000000001": "นายทดสอบ", "0000000000002": "น.ส.ตัวอย่าง" }
  const put = async (cid) => { await fetch("/demo/card", { method: "POST", body: cid }); await look() }
  async function look() {
    const r = await fetch("/demo/state").catch(() => null)
    if (!r?.ok) return false
    const s = await r.json(), text = JSON.stringify(s)
    if (text === shown) return true
    shown = text
    const last = s.papers.length - 1, paper = s.papers[last]
    const focus = [...place.querySelectorAll("button, a")].indexOf(document.activeElement)
    place.replaceChildren(h("section", { className: "card" },
      h("header", {}, h("h2", {}, "อุปกรณ์จำลอง"), h("span", { className: "mute small" }, "กดแทนการใช้เครื่องจริง")),
      h("div", { className: "in" },
        h("div", { className: "part" }, h("p", { className: "name" }, "เครื่องอ่านบัตร"),
          s.card ? badge("success", `มีบัตรของ ${people[s.card]}`) : badge("", "ยังไม่มีบัตร"),
          h("div", { className: "line" },
            Object.entries(people).map(([cid, name]) => h("button", { type: "button", className: "btn", disabled: s.card === cid, onclick: () => put(cid) }, `เสียบบัตร ${name}`)),
            h("button", { type: "button", className: "btn", disabled: !s.card, onclick: () => put("") }, "ถอดบัตร"))),
        h("div", { className: "part" }, h("p", { className: "name" }, "กระดาษที่พิมพ์ออกมา"),
          paper ? [h("img", { className: "paper", src: `/demo/paper/${last}`, alt: `ใบล่าสุด ${paper.title}` }), h("p", { className: "mute small" }, `ใบที่ ${last + 1} · ${paper.title} · ${paper.w} × ${paper.h} มม.`)]
            : h("p", { className: "mute" }, "ยังไม่มี")),
        h("div", { className: "part" }, h("p", { className: "name" }, "ลิ้นชัก"), s.opened ? badge("success", `เปิดแล้ว ${s.opened} ครั้ง`) : badge("", "ปิดอยู่")),
        h("div", { className: "part" }, h("a", { className: "btn", href: "/demo/settings?page=sites", target: "agent" }, icon("settings"), "เปิดหน้าตั้งค่าของ agent")))))
    if (focus >= 0) place.querySelectorAll("button, a")[focus]?.focus()
    return true
  }
  if (!(await look())) return
  place.hidden = false
  setInterval(look, 1000)
}
