<script setup lang="ts">
import { computed } from "vue"
import { RouterLink } from "vue-router"

import { api } from "@/api/client"
import Badge from "@/components/Badge.vue"
import Card from "@/components/Card.vue"
import PageHeader from "@/components/PageHeader.vue"
import PageState from "@/components/PageState.vue"
import { useLoad } from "@/composables/useLoad"
import AppShell from "@/layouts/AppShell.vue"
import { useSession } from "@/stores/session"

const session = useSession()
const { data, loading, error, reload } = useLoad(async () => {
  const [hosts, certs, nginx, check] = await Promise.all([api.hosts(), api.certificates(), api.nginx(), api.check()])
  return { hosts, certs, nginx, check }
})
const tiles = computed(() => {
  const d = data.value
  if (!d) return []
  const soon = d.certs.filter((c) => c.status !== "valid").length
  const problems = d.check.findings.filter((f) => f.severity !== "info").length
  return [
    { label: "Hosts", value: d.hosts.length, sub: `${d.hosts.filter((h) => h.enabled).length} enabled`, to: "/hosts", kind: "neutral" as const },
    { label: "Certificates", value: d.certs.length, sub: soon ? `${soon} need attention` : "all valid", to: "/certificates", kind: soon ? ("warn" as const) : ("ok" as const) },
    { label: "Nginx", value: d.nginx.running ? "Running" : "Stopped", sub: "version " + d.nginx.version, to: "/nginx", kind: d.nginx.running ? ("ok" as const) : ("bad" as const) },
    { label: "Config check", value: problems ? `${problems} problem${problems > 1 ? "s" : ""}` : "Clean", sub: d.check.nginx_ok ? "nginx -t passes" : "nginx -t fails", to: "/check", kind: problems || !d.check.nginx_ok ? ("warn" as const) : ("ok" as const) },
  ]
})
</script>

<template>
  <AppShell>
    <PageHeader title="Dashboard" :subtitle="`Signed in as ${session.me?.username}.`" />
    <PageState :loading="loading" :error="error" @retry="reload">
      <div class="grid grid-cols-4 gap-4">
        <RouterLink v-for="t in tiles" :key="t.label" :to="t.to" class="no-underline">
          <Card>
            <p class="m-0 text-[13px] text-muted">{{ t.label }}</p>
            <p class="m-0 mt-1 text-[24px] font-bold text-text">{{ t.value }}</p>
            <Badge :kind="t.kind" class="mt-2">{{ t.sub }}</Badge>
          </Card>
        </RouterLink>
      </div>
    </PageState>
  </AppShell>
</template>
