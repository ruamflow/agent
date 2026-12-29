// A small client for RuamFlow Agent. Copy it, or generate one from openapi.yaml.
const PORTS = Array.from({ length: 10 }, (_, i) => 18622 + i)
const KEY = "ruamflow-agent"

export class AgentError extends Error {
  constructor(status, body) {
    super(body?.message?.[document.documentElement.lang] ?? body?.message?.en ?? `HTTP ${status}`)
    this.status = status
    this.code = body?.code
  }
}

const saved = () => JSON.parse(localStorage.getItem(KEY) ?? "null") // { port, token }

async function send(port, path, init = {}) {
  // Chrome asks the user once before a public site may reach a local program.
  return fetch(`http://127.0.0.1:${port}/v1${path}`, { ...init, targetAddressSpace: "loopback" })
}

/** Ports with an agent. Two people signed in to one computer have one each. */
export async function find() {
  const first = saved()?.port
  const order = first ? [first, ...PORTS.filter((p) => p !== first)] : PORTS
  const found = await Promise.all(order.map((p) => send(p, "/health", { signal: AbortSignal.timeout(1500) }).then((r) => r.ok && p, () => false)))
  return found.filter(Boolean)
}

/** Sends the code the user reads from the agent. Only the right agent knows it. */
export async function pair(code, name) {
  let last = new AgentError(0, { message: { th: "ไม่พบ RuamFlow Agent ในเครื่องนี้", en: "RuamFlow Agent was not found on this computer." } })
  for (const port of await find()) {
    const r = await send(port, "/pair", { method: "POST", headers: { "Content-Type": "application/json" }, body: JSON.stringify({ code, name }) })
    const body = await r.json()
    if (r.ok) return localStorage.setItem(KEY, JSON.stringify({ port, token: body.token }))
    last = new AgentError(r.status, body)
  }
  throw last
}

export async function call(path, init = {}) {
  const at = saved()
  if (!at) throw new AgentError(401, { code: "unpaired", message: { th: "ยังไม่ได้จับคู่", en: "Not paired yet." } })
  const go = (port) => send(port, path, { ...init, headers: { ...init.headers, Authorization: `Bearer ${at.token}` } })
  let r = await go(at.port).catch((err) => {
    if (init.signal?.aborted) throw err
    return null
  })
  if (!r || r.status === 401) {
    // The agent may have moved to another port.
    for (const port of await find()) {
      r = await go(port)
      if (r.status !== 401) {
        localStorage.setItem(KEY, JSON.stringify({ ...at, port }))
        break
      }
    }
  }
  if (!r) throw new AgentError(0, { code: "offline", message: { th: "RuamFlow Agent ไม่ได้เปิดอยู่", en: "RuamFlow Agent is not running." } })
  if (!r.ok) throw new AgentError(r.status, await r.json().catch(() => null))
  return r
}

/** Prints PNG pages. Keep the id: sending the same id again never prints twice. */
export async function print(id, job, pages) {
  const form = new FormData()
  form.append("job", new Blob([JSON.stringify(job)], { type: "application/json" }))
  for (const p of pages) form.append("page", p)
  await call(`/print-jobs/${id}`, { method: "PUT", body: form })
  for (;;) {
    const state = await (await call(`/print-jobs/${id}?wait=30`)).json()
    if (state.state !== "queued" && state.state !== "printing") return state
  }
}

export const openDrawer = () => call(`/drawer-openings/${crypto.randomUUID()}`, { method: "PUT" })

/** True once this browser has been paired, which also means the user let the site reach the agent. */
export const paired = () => saved() !== null

/** Calls on(event, data) as cards come and go. Ends when the agent stops, throws when it cannot start. */
async function listenCard(fields, on, signal) {
  const r = await call(`/card-events?fields=${fields}`, { signal })
  const reader = r.body.pipeThrough(new TextDecoderStream()).getReader()
  let rest = ""
  for (;;) {
    const { value, done } = await reader.read()
    if (done) return
    const blocks = (rest + value).split("\n\n")
    rest = blocks.pop()
    for (const b of blocks) {
      const event = b.match(/^event: (.*)$/m)?.[1]
      if (event) on(event, JSON.parse(b.match(/^data: (.*)$/m)[1]))
    }
  }
}

/**
 * Follows the card reader for as long as this tab is in view, and connects again
 * by itself when the agent restarts. Returns a function that stops it.
 *
 * on(event, data) gets the agent's events (waiting, reading, card, removed, error)
 * and two of its own, with an Error as data: "offline" while it keeps trying, and
 * "refused" when a person has to act first (not paired, or cards not allowed).
 */
export function followCard(fields, on) {
  let open // the connection in use
  let timer
  let tries = 0

  async function connect() {
    clearTimeout(timer)
    if (open || document.hidden) return
    const mine = (open = new AbortController())
    let problem
    try {
      await listenCard(fields, (event, data) => {
        tries = 0
        if (!mine.signal.aborted) on(event, data)
      }, mine.signal)
      problem = new AgentError(0, { code: "offline", message: { th: "RuamFlow Agent หยุดทำงาน", en: "RuamFlow Agent stopped." } })
    } catch (err) {
      problem = err
    }
    if (mine.signal.aborted) return
    open = undefined
    // Asking again cannot help here. Coming back to the tab tries once more.
    if ([400, 401, 403].includes(problem.status)) return on("refused", problem)
    timer = setTimeout(connect, Math.min(1000 * 2 ** tries++, 10_000))
    on("offline", problem)
  }

  function close() {
    clearTimeout(timer)
    open?.abort()
    open = undefined
  }

  // A card must not show up in a tab nobody is looking at.
  function look() {
    tries = 0
    if (document.hidden) close()
    else connect()
  }

  document.addEventListener("visibilitychange", look)
  connect()
  return () => {
    document.removeEventListener("visibilitychange", look)
    close()
  }
}
