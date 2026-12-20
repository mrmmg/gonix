/* global localStorage, matchMedia, document */
// Runs before the app (and before the first paint) so a dark-mode user never
// sees a white flash. A file, not inline: the panel's CSP allows only 'self'.
// Same rule as src/lib/theme.ts: a saved choice, else the system setting.
(function () {
  var t = null
  try { t = localStorage.getItem("gonix-theme") } catch { /* storage blocked */ }
  if (t !== "light" && t !== "dark") t = matchMedia("(prefers-color-scheme: dark)").matches ? "dark" : "light"
  document.documentElement.dataset.theme = t
})()
