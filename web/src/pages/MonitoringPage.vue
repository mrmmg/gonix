<script setup lang="ts">
// The Prometheus exporter: its service (on, off, at boot), its settings, a
// preview of one scrape, the Grafana dashboard and the systemd unit. The same
// options as the terminal screen.
import { computed, ref } from "vue"

import { api } from "@/api/client"
import ActionDialog from "@/components/ActionDialog.vue"
import Badge from "@/components/Badge.vue"
import Button from "@/components/Button.vue"
import Callout from "@/components/Callout.vue"
import Card from "@/components/Card.vue"
import Checkbox from "@/components/Checkbox.vue"
import Field from "@/components/Field.vue"
import Modal from "@/components/Modal.vue"
import PageHeader from "@/components/PageHeader.vue"
import PageState from "@/components/PageState.vue"
import WriteButton from "@/components/WriteButton.vue"
import { useLoad } from "@/composables/useLoad"
import AppShell from "@/layouts/AppShell.vue"
import { notify } from "@/lib/notify"

const { data, loading, error, reload } = useLoad(api.monitoring)
const m = computed(() => data.value)

// One dialog for the service buttons and the settings form.
type Act = "enable" | "disable" | "start" | "stop" | "restart" | "settings"
const dialog = ref(false)
const act = ref<Act>("start")
const f = ref({ listen: "", hosts: "", exclude: "", ttl: "", stub: false, stubListen: "", on: {} as Record<string, boolean> })
const words = (v: string) => v.split(/[\s,]+/).filter(Boolean)

const titles: Record<Exclude<Act, "settings">, [string, string, string]> = {
  enable: ["Enable the exporter", "Installs the systemd unit, then starts the exporter now and at every boot.", "Enable"],
  disable: ["Disable the exporter", "Stops the exporter and keeps it from starting at boot. The unit and the settings stay.", "Disable"],
  start: ["Start the exporter", "Starts the exporter now.", "Start"],
  stop: ["Stop the exporter", "Prometheus can no longer scrape the metrics until it is started again.", "Stop"],
  restart: ["Restart the exporter", "Restarts the exporter, and rewrites its systemd unit if it is out of date.", "Restart"],
}
function start(a: Act) {
  act.value = a
  if (a === "settings" && m.value) {
    const s = m.value.settings
    f.value = {
      listen: s.listen, hosts: s.hosts.join(" "), exclude: s.exclude_hosts.join(" "), ttl: s.cache_ttl,
      stub: s.stub_status.enabled, stubListen: s.stub_status.listen,
      on: Object.fromEntries(m.value.collectors.map((c) => [c, !s.collectors.length || s.collectors.includes(c)])),
    }
  }
  dialog.value = true
}
const call = computed(() => {
  if (act.value === "settings") {
    const chosen = Object.keys(f.value.on).filter((c) => f.value.on[c])
    const all = !!m.value && chosen.length === m.value.collectors.length
    return {
      method: "PUT" as const, path: "/monitoring/settings", title: "Exporter settings", confirm: undefined, label: undefined, preview: true,
      body: {
        listen: f.value.listen.trim(), hosts: words(f.value.hosts), exclude_hosts: words(f.value.exclude),
        collectors: all ? [] : chosen, cache_ttl: f.value.ttl.trim(),
        stub_status: { enabled: f.value.stub, listen: f.value.stubListen.trim() },
      },
    }
  }
  const [title, confirm, label] = titles[act.value]
  return { method: "POST" as const, path: `/monitoring/${act.value}`, title, confirm, label, body: undefined, preview: false }
})
async function done(message: string) { notify.ok(message); await reload() }

// What the viewers below show.
const preview = ref("")
const previewOpen = ref(false)
const previewBusy = ref(false)
async function showMetrics() {
  previewBusy.value = true
  try {
    preview.value = (await api.metricsPreview()).text
    previewOpen.value = true
  } catch (e) {
    notify.bad(e instanceof Error ? e.message : "Could not collect the metrics.")
  } finally { previewBusy.value = false }
}
const unitOpen = ref(false)
const listOrDash = (v: string[], empty: string) => (v.length ? v.join(", ") : empty)
</script>

<template>
  <AppShell>
    <PageHeader title="Monitoring" subtitle="A Prometheus exporter for Grafana: certificates, backends, hosts, Nginx and traffic." />
    <PageState :loading="loading" :error="error" @retry="reload">
      <template v-if="m">
        <Callout v-if="m.unit_stale" kind="warn" class="mb-4">The systemd unit is out of date (GoNix moved?). Restart rewrites it.</Callout>

        <Card class="mb-4">
          <dl class="m-0 grid grid-cols-[200px_1fr] gap-y-3 text-[14px]">
            <dt class="text-muted">State</dt>
            <dd class="m-0"><Badge :kind="m.running ? 'ok' : 'neutral'" dot>{{ m.running ? "Running" : (m.state || "Stopped") }}</Badge> <span class="ml-2 text-muted">{{ m.unit }}</span></dd>
            <dt class="text-muted">Unit</dt><dd class="m-0">{{ m.installed ? "Installed" : "Not installed" }}</dd>
            <dt class="text-muted">Starts at boot</dt><dd class="m-0"><Badge :kind="m.enabled_at_boot ? 'ok' : 'neutral'" dot>{{ m.enabled_at_boot ? "Yes" : "No" }}</Badge></dd>
            <dt class="text-muted">Metrics address</dt><dd class="m-0 font-mono text-[13px]">{{ m.url }}</dd>
          </dl>
          <template #footer>
            <WriteButton v-if="!m.installed || !m.enabled_at_boot" @click="start('enable')">Enable</WriteButton>
            <WriteButton v-if="m.installed && !m.running" variant="secondary" @click="start('start')">Start</WriteButton>
            <WriteButton v-if="m.running" variant="secondary" @click="start('restart')">Restart</WriteButton>
            <WriteButton v-if="m.running" variant="secondary" @click="start('stop')">Stop</WriteButton>
            <WriteButton v-if="m.installed" variant="danger-outline" @click="start('disable')">Disable</WriteButton>
          </template>
        </Card>

        <Card class="mb-4">
          <h2 class="m-0 mb-3 text-[15px] font-bold text-text">Settings</h2>
          <dl class="m-0 grid grid-cols-[200px_1fr] gap-y-3 text-[14px]">
            <dt class="text-muted">Only these hosts</dt><dd class="m-0">{{ listOrDash(m.settings.hosts, "All") }}</dd>
            <dt class="text-muted">Left out</dt><dd class="m-0">{{ listOrDash(m.settings.exclude_hosts, "None") }}</dd>
            <dt class="text-muted">Collectors</dt><dd class="m-0">{{ listOrDash(m.settings.collectors, "All") }}</dd>
            <dt class="text-muted">Slow results reused for</dt><dd class="m-0">{{ m.settings.cache_ttl }}</dd>
            <dt class="text-muted">stub_status</dt>
            <dd class="m-0">
<Badge :kind="m.settings.stub_status.enabled ? 'ok' : 'neutral'" dot>{{ m.settings.stub_status.enabled ? "On" : "Off" }}</Badge>
              <span v-if="m.settings.stub_status.enabled" class="ml-2 font-mono text-[13px] text-muted">{{ m.settings.stub_status.listen }}</span>
</dd>
          </dl>
          <template #footer><WriteButton variant="secondary" @click="start('settings')">Change settings</WriteButton></template>
        </Card>

        <Card>
          <h2 class="m-0 mb-1 text-[15px] font-bold text-text">Tools</h2>
          <p class="m-0 mb-3 text-[13px] text-muted">The dashboard is made by this GoNix, so it always matches the metrics this version exports. In Grafana: Dashboards, New, Import.</p>
          <div class="flex flex-wrap gap-2">
            <Button variant="secondary" :disabled="previewBusy" @click="showMetrics">{{ previewBusy ? "Collecting..." : "Preview metrics" }}</Button>
            <a href="/api/v1/monitoring/dashboard" download="gonix-dashboard.json"
              class="inline-flex h-10 items-center rounded-input border border-border-input bg-surface px-4 text-[14px] font-semibold text-text no-underline hover:bg-neutral-bg">Download Grafana dashboard</a>
            <Button variant="secondary" @click="unitOpen = true">View systemd unit</Button>
          </div>
        </Card>
      </template>
    </PageState>

    <Modal v-model:open="previewOpen" title="Metrics" width="56rem">
      <p class="mt-0 text-[13px] text-muted">One scrape, as Prometheus would see it. Traffic counters start at zero in a preview.</p>
      <pre class="m-0 h-[420px] overflow-auto rounded-card border border-border bg-surface-alt p-4 font-mono text-[12px] leading-relaxed text-text-body">{{ preview }}</pre>
      <template #footer><Button variant="secondary" @click="previewOpen = false">Close</Button></template>
    </Modal>
    <Modal v-model:open="unitOpen" :title="`${m?.unit ?? ''}.service`" width="44rem">
      <pre class="m-0 max-h-[420px] overflow-auto rounded-card border border-border bg-surface-alt p-4 font-mono text-[12px] leading-relaxed text-text-body">{{ m?.unit_file }}</pre>
      <template #footer><Button variant="secondary" @click="unitOpen = false">Close</Button></template>
    </Modal>

    <ActionDialog v-model:open="dialog" :method="call.method" :path="call.path" :body="call.body" :title="call.title"
      :confirm="call.confirm" :destructive="act === 'disable' || act === 'stop'" :apply-label="call.label" :preview="call.preview" @done="done">
      <div v-if="act === 'settings'" class="flex flex-col gap-4">
        <Field id="m-listen" v-model="f.listen" label="Address /metrics is served on" hint="e.g. 127.0.0.1:9113. Keep it on loopback unless you mean otherwise." />
        <Field id="m-hosts" v-model="f.hosts" label="Only these hosts" hint="Patterns like *.example.com, separated by spaces. Empty means all." />
        <Field id="m-excl" v-model="f.exclude" label="Leave out these hosts" hint="Patterns. Empty means none." />
        <fieldset class="m-0 flex flex-col gap-2 border-0 p-0">
          <legend class="mb-1 p-0 text-[14px] font-semibold text-text">Collectors</legend>
          <Checkbox v-for="c in m?.collectors ?? []" :key="c" v-model="f.on[c]" :label="c" />
        </fieldset>
        <Field id="m-ttl" v-model="f.ttl" label="Reuse slow results for" hint="Certificates, backends and nginx -t. A duration such as 30s or 1m." />
        <Checkbox v-model="f.stub" label="Serve Nginx connection counters (stub_status, needs its module)" />
        <Field v-if="f.stub" id="m-stub" v-model="f.stubListen" label="stub_status address (local only)" />
        <p class="m-0 text-[13px] text-muted">A running exporter is restarted to use the new settings.</p>
      </div>
    </ActionDialog>
  </AppShell>
</template>
