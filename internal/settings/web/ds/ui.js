// Small helpers for pages without a framework.

// The icons become part of the page, so they stay when the agent has stopped.
fetch(new URL("icons/all.svg", import.meta.url)).then((r) => r.text()).then((text) => {
  const all = document.importNode(new DOMParser().parseFromString(text, "image/svg+xml").documentElement, true)
  all.setAttribute("class", "sr")
  all.setAttribute("aria-hidden", "true")
  for (const s of all.querySelectorAll("symbol")) s.id = "icon-" + s.id // a page may have its own #print
  document.body.append(all)
})

export function h(tag, props = {}, ...children) {
  const e = document.createElement(tag)
  for (const [k, v] of Object.entries(props)) {
    if (v === undefined || v === null) continue
    if (k.startsWith("on")) e.addEventListener(k.slice(2), v)
    else if (k in e) e[k] = v
    else e.setAttribute(k, v)
  }
  e.append(...children.flat(9).filter((c) => c !== null && c !== undefined && c !== false && c !== ""))
  return e
}

export function icon(name) {
  const svg = document.createElementNS("http://www.w3.org/2000/svg", "svg")
  svg.setAttribute("class", "icon")
  svg.setAttribute("aria-hidden", "true")
  const use = document.createElementNS("http://www.w3.org/2000/svg", "use")
  use.setAttribute("href", `#icon-${name}`)
  svg.append(use)
  return svg
}

const tones = {
  success: { icon: "status-success" }, warning: { icon: "status-warning" }, danger: { icon: "status-danger" },
  info: { icon: "status-info" }, unknown: { icon: "unknown" },
}
export const badge = (tone, text) => h("span", { className: `badge ${tone}` }, tones[tone] && icon(tones[tone].icon), text)
export const notice = (tone, text, ...actions) =>
  h("div", { className: `notice ${tone}`, role: tone === "danger" ? "alert" : "status" }, icon(tones[tone].icon), h("div", {}, text), actions.length > 0 && h("div", { className: "line" }, actions))
export const empty = (symbol, title, hint, action) =>
  h("div", { className: "empty" }, h("span", { className: "tile" }, symbol), h("p", { className: "name" }, title), hint && h("p", { className: "mute" }, hint), action)

let toastTimer
/** Says that something worked. A problem needs a notice, because this goes away. */
export function toast(text) {
  let box = document.querySelector(".toast")
  if (!box) document.body.append((box = h("div", { className: "toast", role: "status" })))
  box.hidden = !text
  box.replaceChildren(...(text ? [icon("status-success"), h("span", {}, text)] : []))
  clearTimeout(toastTimer)
  toastTimer = setTimeout(() => (box.hidden = true), 4000)
}

/** Opens a dialog. Resolves to true when the user chooses yes. */
export function ask({ title, body, yes, no, danger = false }) {
  return new Promise((done) => {
    const box = h("dialog", { "aria-labelledby": "ask-title" }, h("form", { method: "dialog" },
      h("h2", { id: "ask-title" }, title), body,
      h("div", { className: "line" },
        h("button", { type: "button", className: "btn", onclick: () => box.close() }, no),
        h("button", { type: "submit", className: danger ? "btn bad final" : "btn main", value: "yes" }, yes))))
    box.addEventListener("close", () => { box.remove(); done(box.returnValue === "yes") })
    document.body.append(box)
    box.showModal()
  })
}

/**
 * Draws the bar and the menu around <main>. Call it again when something changes.
 * nav: [{ id, label, href, icon, count }]
 */
export function shell({ name, end, nav, current, words }) {
  const link = (n) => h("a", { href: n.href, title: n.label, "aria-current": n.id === current ? "page" : undefined },
    icon(n.icon), h("span", {}, n.label), n.count > 0 && h("span", { className: "count" }, n.count))
  const rail = h("nav", { className: "rail", id: "rail", "aria-label": words.menu }, nav.map(link))
  const more = () => {
    const box = h("dialog", { className: "sheet", "aria-label": words.menu, onclick: () => box.close(), onclose: () => box.remove() },
      h("nav", { className: "rail" }, nav.map(link)))
    document.body.append(box)
    box.showModal()
  }
  const few = nav.length > 5 ? nav.slice(0, 4) : nav
  const parts = {
    top: h("header", { className: "top" },
      h("button", { type: "button", className: "menu", "aria-label": words.menu, "aria-controls": "rail", onclick: flip }, icon("menu")),
      h("span", { className: "brand" }, h("img", { src: new URL("mark.svg", import.meta.url).href, alt: "" }), name),
      h("span", { className: "end" }, end)),
    rail,
    bottom: h("nav", { className: "bottom", "aria-label": words.menu }, few.map(link),
      few.length < nav.length && h("button", { type: "button", onclick: more }, icon("menu"), h("span", {}, words.more))),
  }
  for (const [part, e] of Object.entries(parts)) {
    const old = document.body.querySelector(`:scope > .${part}`)
    if (!old) document.body.insertBefore(e, part === "bottom" ? null : document.querySelector("main"))
    else if (old.outerHTML !== e.outerHTML) {
      const at = [...old.querySelectorAll("a, button")].indexOf(document.activeElement)
      old.replaceWith(e)
      if (at >= 0) e.querySelectorAll("a, button")[at]?.focus()
    }
  }
}

function flip() {
  if (matchMedia("(max-width: 64rem)").matches) return document.getElementById("rail").classList.toggle("open")
  const html = document.documentElement
  if (html.dataset.nav) delete html.dataset.nav
  else html.dataset.nav = "rail"
  try {
    localStorage.nav = html.dataset.nav ?? ""
  } catch {} // storage may be off
}
