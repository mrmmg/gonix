// Light or dark. The colours live in styles/theme.css (:root[data-theme="dark"]);
// this only picks one. public/theme.js applies the same choice before the
// first paint. With nothing saved, the system setting wins and is followed live.
import { ref, watch } from "vue"

export type Theme = "light" | "dark"
const KEY = "gonix-theme"

function saved(): Theme | null {
  try {
    const t = localStorage.getItem(KEY)
    return t === "light" || t === "dark" ? t : null
  } catch {
    return null
  }
}

const media = typeof matchMedia === "function" ? matchMedia("(prefers-color-scheme: dark)") : null
const system = (): Theme => (media?.matches ? "dark" : "light")

export const theme = ref<Theme>(saved() ?? system())

watch(theme, (t) => { document.documentElement.dataset.theme = t }, { immediate: true })
media?.addEventListener("change", () => { if (!saved()) theme.value = system() })

export function toggleTheme() {
  theme.value = theme.value === "dark" ? "light" : "dark"
  try { localStorage.setItem(KEY, theme.value) } catch { /* private mode: still switches for this tab */ }
}
