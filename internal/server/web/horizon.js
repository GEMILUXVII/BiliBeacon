// Only display preferences are persisted. The management key stays in memory.
(() => {
  const palettes = [...document.querySelectorAll("[data-color]")]
  const motion = document.getElementById("motion")
  const reduced = matchMedia("(prefers-reduced-motion: reduce)")
  const setting = "bilibeacon.appearance"
  const preferences = {}
  let playOnce = false
  try {
    const stored = JSON.parse(localStorage.getItem(setting))
    preferences.color = stored?.color
    preferences.paused = stored?.paused === true
  } catch { /* Storage may be disabled. The controls still work for this visit. */ }

  function isPaused() {
    return preferences.paused || (reduced.matches && !playOnce)
  }

  function apply() {
    const color = palettes.find(b => b.dataset.color === preferences.color) || palettes[0]
    document.body.dataset.palette = color.dataset.color
    for (const button of palettes) button.setAttribute("aria-pressed", String(button === color))

    const paused = isPaused()
    document.body.classList.toggle("playing", !paused && !document.hidden)
    const label = paused ? "播放背景" : "暂停背景"
    motion.title = label
    motion.setAttribute("aria-label", label)
  }

  function save() {
    apply()
    try { localStorage.setItem(setting, JSON.stringify(preferences)) } catch {}
  }

  for (const button of palettes) {
    button.onclick = () => {
      preferences.color = button.dataset.color
      save()
    }
  }
  motion.onclick = () => {
    preferences.paused = !isPaused()
    playOnce = reduced.matches && !preferences.paused
    save()
  }
  reduced.addEventListener("change", () => {
    playOnce = false
    apply()
  })
  document.addEventListener("visibilitychange", apply)
  apply()
})()
