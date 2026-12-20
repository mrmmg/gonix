<script setup lang="ts">
import logo from "@/assets/logo.png"
import { computed } from "vue"
import { RouterLink, useRoute, useRouter } from "vue-router"

import Badge from "@/components/Badge.vue"
import Button from "@/components/Button.vue"
import ExpiryBanner from "@/components/ExpiryBanner.vue"
import SessionTimer from "@/components/SessionTimer.vue"
import ThemeToggle from "@/components/ThemeToggle.vue"
import * as icons from "@/lib/icons"
import { useSession } from "@/stores/session"

const session = useSession()
const route = useRoute()
const router = useRouter()

// The six groups of the sitemap (web-design.md). Screens arrive in later
// phases; an entry without a route is shown disabled so the shell is final.
const groups = [
  { title: "Overview", items: [{ name: "Dashboard", icon: icons.IconDashboard, to: "/" }] },
  { title: "Sites", items: [{ name: "Hosts", icon: icons.IconHosts, to: "/hosts" }, { name: "Certificates", icon: icons.IconCertificate, to: "/certificates" }] },
  { title: "Access", items: [
    { name: "Access Lists", icon: icons.IconAccessList, to: "/access-lists" }, { name: "IP Lists", icon: icons.IconIpList, to: "/ip-lists" },
    { name: "Country Blocking", icon: icons.IconCountry, to: "/country-lists" }, { name: "Real Client IP", icon: icons.IconRealIp, to: "/real-ip" },
  ] },
  { title: "Traffic", items: [
    { name: "Rate Limits", icon: icons.IconRateLimit, to: "/rate-limits" }, { name: "Upstream Groups", icon: icons.IconUpstream, to: "/upstreams" },
    { name: "Stream Proxies", icon: icons.IconStream, to: "/streams" }, { name: "Error Pages", icon: icons.IconErrorPage, to: "/error-pages" },
  ] },
  { title: "Operations", items: [
    { name: "Logs", icon: icons.IconLogs, to: "/logs" }, { name: "Config Check", icon: icons.IconConfigCheck, to: "/check" },
    { name: "History", icon: icons.IconHistory, to: "/history" }, { name: "Monitoring", icon: icons.IconMonitoring, to: "/monitoring" }, { name: "Nginx Status", icon: icons.IconNginx, to: "/nginx" },
  ] },
  { title: "System", items: [
    { name: "Export & Import", icon: icons.IconTransfer, to: "/export-import" }, { name: "Updates", icon: icons.IconUpdates, to: "/updates" },
    { name: "Settings", icon: icons.IconSettings, to: "/settings" }, { name: "Lab", icon: icons.IconLab, to: "/lab" },
  ] },
]

const roleLabel = computed(() => (session.isAdmin ? "Admin" : "Viewer"))

async function signOut() {
  await session.logout()
  await router.replace("/login")
}
</script>

<template>
  <div class="flex min-h-full">
    <aside class="sticky top-0 flex h-screen w-[248px] shrink-0 flex-col overflow-y-auto border-r border-border bg-surface" aria-label="Main">
      <div class="flex items-center gap-2.5 px-5 py-5">
        <img :src="logo" alt="" class="size-8" aria-hidden="true" />
        <span class="text-base font-bold text-text">GoNix</span>
      </div>
      <nav class="flex flex-col gap-5 px-3 pb-6">
        <div v-for="g in groups" :key="g.title">
          <p class="m-0 px-3 pb-1.5 text-[11px] font-semibold uppercase tracking-wide text-muted">{{ g.title }}</p>
          <template v-for="i in g.items" :key="i.name">
            <RouterLink v-if="i.to" :to="i.to"
              class="flex h-[34px] items-center gap-2.5 rounded-input px-3 text-[14px] no-underline"
              :class="route.path === i.to || (i.to !== '/' && route.path.startsWith(i.to + '/')) ? 'bg-accent-soft font-semibold text-accent-dark' : 'text-muted hover:bg-surface-alt'">
              <component :is="i.icon" class="size-[18px]" aria-hidden="true" /> {{ i.name }}
            </RouterLink>
            <span v-else class="flex h-[34px] cursor-not-allowed items-center gap-2.5 px-3 text-[14px] text-faint" aria-disabled="true" title="Coming in a later phase">
              <component :is="i.icon" class="size-[18px]" aria-hidden="true" /> {{ i.name }}
            </span>
          </template>
        </div>
      </nav>
    </aside>

    <div class="flex min-w-0 flex-1 flex-col">
      <header class="flex h-14 items-center justify-end gap-4 border-b border-border bg-surface px-6">
        <SessionTimer />
        <Badge :kind="session.isAdmin ? 'info' : 'neutral'">{{ roleLabel }}</Badge>
        <span class="flex items-center gap-1.5 text-[13px] font-semibold text-text"><icons.IconUser class="size-4 text-muted" aria-hidden="true" />{{ session.me?.username }}</span>
        <ThemeToggle />
        <Button variant="secondary" size="sm" @click="signOut"><template #icon><icons.IconLogout class="size-4" aria-hidden="true" /></template>Log out</Button>
      </header>
      <div class="px-10 pt-4"><ExpiryBanner /></div>
      <main class="flex-1 px-10 pb-10 pt-6"><slot /></main>
    </div>
  </div>
</template>
