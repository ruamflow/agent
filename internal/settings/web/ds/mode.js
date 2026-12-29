// Runs before the first paint, so a dark screen never flashes white.
{
  const dark = matchMedia("(prefers-color-scheme: dark)")
  const set = () => (document.documentElement.dataset.mode = dark.matches ? "dark" : "light")
  dark.addEventListener("change", set)
  set()
  try {
    if (localStorage.nav === "rail") document.documentElement.dataset.nav = "rail"
  } catch {} // storage may be off
}
