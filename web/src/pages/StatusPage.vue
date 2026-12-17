<script setup lang="ts">
// Nginx Status, Monitoring and Real Client IP: small read-only fact sheets.
import { computed } from "vue"
import { useRoute } from "vue-router"

import { api } from "@/api/client"
import Badge from "@/components/Badge.vue"
import Card from "@/components/Card.vue"
import Chips from "@/components/Chips.vue"
import PageHeader from "@/components/PageHeader.vue"
import PageState from "@/components/PageState.vue"
import { useLoad } from "@/composables/useLoad"
import AppShell from "@/layouts/AppShell.vue"

const route = useRoute()
const which = String(route.meta.status)
const titles: Record<string, [string, string]> = {
  nginx: ["Nginx Status", "Is nginx running, and which version."],
  monitoring: ["Monitoring", "The Prometheus exporter for Grafana."],
  "real-ip": ["Real Client IP", "Cloudflare and load balancer addresses."],
}
const load = { nginx: api.nginx, monitoring: api.monitoring, "real-ip": api.realIp }[which] as () => Promise<Record<string, unknown>>
const { data, loading, error, reload } = useLoad(load)
type Fact = { label: string; value: unknown }
const facts = computed<Fact[]>(() => {
  const d = (data.value ?? {}) as Record<string, unknown>
  if (which === "nginx") return [{ label: "Running", value: d.running }, { label: "Starts at boot", value: d.enabled_at_boot }, { label: "Version", value: d.version }, { label: "HTTP/3", value: d.http3 }]
  if (which === "monitoring") return [{ label: "Installed", value: d.installed }, { label: "Running", value: d.running }, { label: "Starts at boot", value: d.enabled_at_boot }, { label: "Metrics address", value: d.url }]
  return [{ label: "Enabled", value: d.enabled }, { label: "Cloudflare", value: d.cloudflare }, { label: "Header", value: d.header || "-" }, { label: "Trusted proxies", value: d.proxies }]
})
</script>

<template>
  <AppShell>
    <PageHeader :title="titles[which][0]" :subtitle="titles[which][1]" />
    <PageState :loading="loading" :error="error" @retry="reload">
      <Card>
        <dl class="m-0 grid grid-cols-[200px_1fr] gap-y-3 text-[14px]">
          <template v-for="f in facts" :key="f.label">
            <dt class="text-muted">{{ f.label }}</dt>
            <dd class="m-0">
              <Chips v-if="Array.isArray(f.value)" :items="f.value.map(String)" />
              <Badge v-else-if="typeof f.value === 'boolean'" :kind="f.value ? 'ok' : 'neutral'" dot>{{ f.value ? "Yes" : "No" }}</Badge>
              <span v-else>{{ f.value }}</span>
            </dd>
          </template>
        </dl>
      </Card>
    </PageState>
  </AppShell>
</template>
