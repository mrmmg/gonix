<script setup lang="ts">
import { onBeforeUnmount, onMounted, watch } from "vue"
import { RouterView, useRouter } from "vue-router"

import { on } from "@/api/client"
import RouteBoundary from "@/components/RouteBoundary.vue"
import Toasts from "@/components/Toasts.vue"
import { useSession } from "@/stores/session"

const session = useSession()
const router = useRouter()

// 401 anywhere means the session is over: the expiry page, not a silent retry.
let off: Array<() => void> = []
onMounted(() => {
  off = [
    on("unauthorized", () => {
      session.expire()
      if (router.currentRoute.value.meta.public !== true) router.replace("/expired")
    }),
    on("closed", () => {
      session.closed = true
      router.replace("/closed")
    }),
  ]
})
onBeforeUnmount(() => off.forEach((f) => f()))

// However the session is lost (the countdown, a 401, a logout in another
// tab), a protected screen never stays up without a user.
watch(
  () => session.me,
  (me) => {
    if (me || !session.loaded) return
    if (router.currentRoute.value.meta.public === true) return
    router.replace(session.expired ? "/expired" : "/login")
  },
)
</script>

<template>
  <!-- Keyed by path: /ip-lists to /access-lists reuses ListsPage, and stale data of one list was read with the definition of the other. -->
  <RouterView v-slot="{ Component, route }">
    <RouteBoundary :key="route.path"><component :is="Component" /></RouteBoundary>
  </RouterView>
  <Toasts />
</template>
