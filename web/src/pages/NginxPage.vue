<script setup lang="ts">
// Nginx Status: the service facts and the same actions as the terminal
// (Start, Stop, Restart, Reload, Test Configuration). Each one asks first.
import { computed, ref } from "vue"

import { api } from "@/api/client"
import ActionDialog from "@/components/ActionDialog.vue"
import Badge from "@/components/Badge.vue"
import Callout from "@/components/Callout.vue"
import Card from "@/components/Card.vue"
import Chips from "@/components/Chips.vue"
import PageHeader from "@/components/PageHeader.vue"
import PageState from "@/components/PageState.vue"
import WriteButton from "@/components/WriteButton.vue"
import { useLoad } from "@/composables/useLoad"
import AppShell from "@/layouts/AppShell.vue"
import { notify } from "@/lib/notify"

const { data, loading, error, reload } = useLoad(api.nginx)
const n = computed(() => data.value)

type Act = "start" | "stop" | "restart" | "reload" | "test"
const info: Record<Act, { title: string; confirm: string; label: string; destructive?: boolean }> = {
  start: { title: "Start nginx", confirm: "Nginx starts and the sites begin answering.", label: "Start" },
  stop: { title: "Stop nginx", confirm: "Every site stops answering until nginx is started again. If this panel is served through nginx, it goes away too, and you will need the terminal to start it.", label: "Stop", destructive: true },
  restart: { title: "Restart nginx", confirm: "Nginx is stopped and started again, which drops open connections. The configuration is tested first, and nothing happens if the test fails.", label: "Restart", destructive: true },
  reload: { title: "Reload nginx", confirm: "Nginx reads its configuration again without dropping connections. The configuration is tested first, and nothing happens if the test fails.", label: "Reload" },
  test: { title: "Test the configuration", confirm: "Runs nginx -t. Nothing is changed.", label: "Run test" },
}
const dialog = ref(false)
const act = ref<Act>("reload")
function start(a: Act) { act.value = a; dialog.value = true }
const cur = computed(() => info[act.value])
async function done(message: string) { notify.ok(message); await reload() }

function size(b: number) { return b >= 1 << 30 ? `${(b / (1 << 30)).toFixed(1)} GB` : `${(b / (1 << 20)).toFixed(1)} MB` }
function span(sec: number) {
  const d = Math.floor(sec / 86400), h = Math.floor((sec % 86400) / 3600), m = Math.floor((sec % 3600) / 60)
  return d ? `${d}d ${h}h` : h ? `${h}h ${m}m` : `${m}m ${sec % 60}s`
}
</script>

<template>
  <AppShell>
    <PageHeader title="Nginx Status" subtitle="Is nginx running, and which version." />
    <PageState :loading="loading" :error="error" @retry="reload">
      <template v-if="n">
        <Callout v-if="!n.running" kind="warn" class="mb-4">Nginx is not running, so no site is answering.</Callout>
        <Card class="mb-4">
          <dl class="m-0 grid grid-cols-[200px_1fr] gap-y-3 text-[14px]">
            <dt class="text-muted">Service</dt><dd class="m-0"><Badge :kind="n.running ? 'ok' : 'bad'" dot>{{ n.running ? "Running" : "Stopped" }}</Badge></dd>
            <dt class="text-muted">Starts at boot</dt><dd class="m-0"><Badge :kind="n.enabled_at_boot ? 'ok' : 'neutral'" dot>{{ n.enabled_at_boot ? "Yes" : "No" }}</Badge></dd>
            <dt class="text-muted">Version</dt><dd class="m-0">{{ n.version }}</dd>
            <dt class="text-muted">HTTP/3</dt><dd class="m-0"><Badge :kind="n.http3 ? 'ok' : 'neutral'" dot>{{ n.http3 ? "Yes" : "No" }}</Badge></dd>
            <template v-if="n.master_pid">
              <dt class="text-muted">Master process</dt><dd class="m-0">{{ n.master_pid }}</dd>
              <dt class="text-muted">Workers</dt><dd class="m-0">{{ n.workers }} <span class="text-muted">({{ n.processes }} processes in all)</span></dd>
              <template v-if="n.memory_bytes"><dt class="text-muted">Memory (master)</dt><dd class="m-0">{{ size(n.memory_bytes) }}</dd></template>
              <template v-if="n.uptime_seconds !== undefined"><dt class="text-muted">Uptime</dt><dd class="m-0">{{ span(n.uptime_seconds) }}</dd></template>
              <template v-if="n.ports?.length"><dt class="text-muted">Listening ports</dt><dd class="m-0"><Chips :items="n.ports.map(String)" /></dd></template>
            </template>
          </dl>
          <template #footer>
            <WriteButton v-if="!n.running" @click="start('start')">Start</WriteButton>
            <WriteButton v-if="n.running" variant="secondary" @click="start('reload')">Reload</WriteButton>
            <WriteButton v-if="n.running" variant="secondary" @click="start('restart')">Restart</WriteButton>
            <WriteButton v-if="n.running" variant="danger-outline" @click="start('stop')">Stop</WriteButton>
            <WriteButton variant="secondary" @click="start('test')">Test configuration</WriteButton>
          </template>
        </Card>
      </template>
    </PageState>
    <ActionDialog v-model:open="dialog" method="POST" :path="`/nginx/${act}`" :title="cur.title" :confirm="cur.confirm"
      :destructive="cur.destructive" :apply-label="cur.label" :preview="false" @done="done" />
  </AppShell>
</template>
