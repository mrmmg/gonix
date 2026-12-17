<script setup lang="ts">
import { computed, onBeforeUnmount, ref, watch } from "vue"
import { useRoute } from "vue-router"

import { api } from "@/api/client"
import Badge from "@/components/Badge.vue"
import Callout from "@/components/Callout.vue"
import Card from "@/components/Card.vue"
import Chips from "@/components/Chips.vue"
import PageHeader from "@/components/PageHeader.vue"
import PageState from "@/components/PageState.vue"
import Tabs from "@/components/Tabs.vue"
import { useLoad } from "@/composables/useLoad"
import AppShell from "@/layouts/AppShell.vue"

const route = useRoute()
const name = computed(() => String(route.params.name))
const { data: host, loading, error, reload } = useLoad(() => api.host(name.value))
const tab = ref("overview")
const config = ref("")
const lines = ref<string[]>([])
const tabs = [
  { key: "overview", label: "Overview" }, { key: "locations", label: "Locations" }, { key: "access", label: "Access" },
  { key: "config", label: "Config" }, { key: "logs", label: "Logs" },
]

let source: EventSource | undefined
function stopLive() { source?.close(); source = undefined }
onBeforeUnmount(stopLive)

watch(tab, async (t) => {
  stopLive()
  if (t === "config" && !config.value) config.value = (await api.hostConfig(name.value)).content
  if (t === "logs") {
    lines.value = (await api.hostLogs(name.value, "access")).lines
    source = new EventSource(`/api/v1/logs/stream?host=${encodeURIComponent(name.value)}`)
    source.onmessage = (e) => { lines.value = [...lines.value.slice(-499), e.data] }
    // The server ends the stream when the session ends; do not reconnect forever.
    source.addEventListener("end", stopLive)
    source.onerror = stopLive
  }
})
</script>

<template>
  <AppShell>
    <PageHeader :title="host?.name ?? name" subtitle="Read only: changes arrive in a later phase." />
    <PageState :loading="loading" :error="error" @retry="reload">
      <Callout v-if="host && !host.managed" kind="info" title="GoNix does not manage this file">It is shown as written. Adopt it from the terminal to manage it here.</Callout>
      <Tabs v-if="host" v-model="tab" :tabs="tabs" class="mt-4">
        <template #overview>
          <Card>
            <dl class="m-0 grid grid-cols-[180px_1fr] gap-y-3 text-[14px]">
              <dt class="text-muted">State</dt><dd class="m-0"><Badge :kind="host.enabled ? 'ok' : 'neutral'" dot>{{ host.enabled ? "Enabled" : "Disabled" }}</Badge></dd>
              <dt class="text-muted">Type</dt><dd class="m-0">{{ host.mode ?? "-" }}</dd>
              <dt class="text-muted">Other names</dt><dd class="m-0"><Chips :items="host.aliases ?? []" /></dd>
              <dt class="text-muted">HTTPS</dt><dd class="m-0">{{ host.ssl ? host.ssl.certificate : "Off" }}</dd>
              <dt class="text-muted">Maintenance</dt><dd class="m-0">{{ host.maintenance ? "On" : "Off" }}</dd>
              <dt class="text-muted">Presets</dt><dd class="m-0"><Chips :items="host.presets ?? []" /></dd>
            </dl>
          </Card>
        </template>
        <template #locations>
          <Card>
            <p v-if="!host.locations?.length" class="m-0 text-muted">No locations.</p>
            <ul v-else class="m-0 list-none space-y-3 p-0">
              <li v-for="l in host.locations" :key="l.path" class="text-[14px]">
                <span class="font-mono font-semibold">{{ l.path }}</span>
                <span class="ml-3 text-muted">{{ l.proxy ? (l.proxy.group ? "group " + l.proxy.group : l.proxy.upstream) : l.custom ? "custom block" : "" }}</span>
              </li>
            </ul>
          </Card>
        </template>
        <template #access>
          <Card>
            <dl class="m-0 grid grid-cols-[180px_1fr] gap-y-3 text-[14px]">
              <dt class="text-muted">Access list</dt><dd class="m-0">{{ host.access_list || "None" }}</dd>
              <dt class="text-muted">IP list</dt><dd class="m-0">{{ host.ip_list || "None" }}</dd>
              <dt class="text-muted">Country list</dt><dd class="m-0">{{ host.country_list || "None" }}</dd>
              <dt class="text-muted">Rate limit</dt><dd class="m-0">{{ host.rate_limit || "None" }}</dd>
            </dl>
          </Card>
        </template>
        <template #config><pre class="m-0 overflow-auto rounded-card border border-border bg-surface p-4 font-mono text-[12px] leading-relaxed text-text-body">{{ config }}</pre></template>
        <template #logs>
          <pre class="m-0 h-[420px] overflow-auto rounded-card border border-border bg-surface p-4 font-mono text-[12px] leading-relaxed text-text-body" aria-live="off">{{ lines.join("\n") || "No log lines yet." }}</pre>
        </template>
      </Tabs>
    </PageState>
  </AppShell>
</template>
