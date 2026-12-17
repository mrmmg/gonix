import { defineStore } from "pinia"
import { computed, ref } from "vue"

import { api, ApiError, type Me } from "@/api/client"

export const WARN_AT = 60 // seconds left when the banner appears

export const useSession = defineStore("session", () => {
  const me = ref<Me | null>(null)
  const loaded = ref(false)
  const closed = ref(false)
  // The server's clock decides when a session ends; we only count down from
  // what it told us, so a wrong clock in the browser changes nothing.
  const secondsLeft = ref(0)
  let timer: ReturnType<typeof setInterval> | undefined

  const isAdmin = computed(() => me.value?.role === "admin")
  /** Write controls are shown disabled, with VIEWER_HINT, when this is false. */
  const canWrite = computed(() => isAdmin.value)
  const expiring = computed(() => me.value !== null && secondsLeft.value <= WARN_AT && secondsLeft.value > 0)

  function stop() {
    if (timer) clearInterval(timer)
    timer = undefined
  }

  function set(next: Me | null) {
    stop()
    me.value = next
    if (!next) {
      secondsLeft.value = 0
      return
    }
    secondsLeft.value = next.seconds_left
    timer = setInterval(() => {
      secondsLeft.value = Math.max(0, secondsLeft.value - 1)
      if (secondsLeft.value === 0) expire()
    }, 1000)
  }

  /** The session ran out: forget the user and let the router show the expiry page. */
  const expired = ref(false)
  function expire() {
    if (me.value) expired.value = true
    set(null)
  }

  async function load() {
    try {
      set(await api.me())
      closed.value = false
    } catch (e) {
      set(null)
      closed.value = e instanceof ApiError && e.status === 503
    } finally {
      loaded.value = true
    }
  }

  async function login(username: string, password: string, code: string) {
    const next = await api.login(username, password, code)
    expired.value = false
    set(next)
  }

  async function logout() {
    try {
      await api.logout()
    } finally {
      expired.value = false
      set(null)
    }
  }

  async function passwordChanged() {
    if (me.value) me.value = { ...me.value, must_change_password: false }
  }

  return { me, loaded, closed, expired, secondsLeft, isAdmin, canWrite, expiring, load, login, logout, expire, passwordChanged }
})

export function formatLeft(total: number): string {
  const m = Math.floor(total / 60)
  const s = total % 60
  return `${m}:${String(s).padStart(2, "0")}`
}
