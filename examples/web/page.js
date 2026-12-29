// The frame around the example pages. None of it is needed to use the agent.
import { badge, h, icon, shell } from "./ds/ui.js"
import { lang, speak, t } from "./words.js"

export function frame(current) {
  const draw = () => {
    document.title = `${t(current)} · RuamFlow Agent`
    const choice = (id, text) => h("button", { type: "button", lang: id, "aria-pressed": String(lang() === id), onclick: () => { speak(id); draw(); redraw() } }, text)
    shell({
      name: t("site"), end: h("span", { className: "langs", role: "group", "aria-label": t("language") }, choice("th", "ไทย"), choice("en", "EN")),
      current, words: { menu: t("menu"), more: t("more") },
      nav: [
        { id: "devices", label: t("devices"), href: "index.html", icon: "print" },
        { id: "register", label: t("register"), href: "register.html", icon: "card-reader" },
      ],
    })
  }
  const redraw = bench(document.getElementById("bench"))
  speak()
  draw()
}

/** Buttons that stand in for hardware. They show only when cmd/agent-demo serves the page. */
function bench(place) {
  let shown, state
  const people = { "0000000000001": "person1", "0000000000002": "person2" }
  const put = async (cid) => { await fetch("/demo/card", { method: "POST", body: cid }); await look() }
  async function look() {
    const r = await fetch("/demo/state").catch(() => null)
    if (!r?.ok) return false
    state = await r.json()
    const text = JSON.stringify(state)
    if (text !== shown) draw()
    shown = text
    return true
  }
  function draw() {
    if (!state) return
    const s = state, last = s.papers.length - 1, paper = s.papers[last]
    const focus = [...place.querySelectorAll("button, a")].indexOf(document.activeElement)
    place.replaceChildren(h("section", { className: "card" },
      h("header", {}, h("h2", {}, t("bench")), h("span", { className: "mute small" }, t("benchHint"))),
      h("div", { className: "in" },
        h("div", { className: "part" }, h("p", { className: "name" }, t("reader")),
          s.card ? badge("success", `${t("has")} ${t(people[s.card])}`) : badge("", t("noCard")),
          h("div", { className: "line" },
            Object.entries(people).map(([cid, name]) => h("button", { type: "button", className: "btn", disabled: s.card === cid, onclick: () => put(cid) }, `${t("put")} ${t(name)}`)),
            h("button", { type: "button", className: "btn", disabled: !s.card, onclick: () => put("") }, t("take")))),
        h("div", { className: "part" }, h("p", { className: "name" }, t("papers")),
          paper ? [h("img", { className: "paper", src: `/demo/paper/${last}`, alt: `${t("latest")} ${paper.title}` }), h("p", { className: "mute small" }, `${t("sheet")} ${last + 1} · ${paper.title} · ${paper.w} × ${paper.h} ${t("mm")}`)]
            : h("p", { className: "mute" }, t("nothing"))),
        h("div", { className: "part" }, h("p", { className: "name" }, t("drawerName")), s.opened ? badge("success", `${t("opened")} ${s.opened}`) : badge("", t("shut"))),
        h("div", { className: "part" }, h("a", { className: "btn", href: "/demo/settings?page=sites", target: "agent" }, icon("settings"), t("settings"))))))
    if (focus >= 0) place.querySelectorAll("button, a")[focus]?.focus()
  }
  look().then((demo) => {
    if (!demo) return
    place.hidden = false
    setInterval(look, 1000)
  })
  return draw
}
