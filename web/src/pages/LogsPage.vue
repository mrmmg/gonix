<script setup lang="ts">
// Read a host's access or error log here, live. No redirect to the host page.
import { computed, nextTick, onBeforeUnmount, ref, watch } from "vue"

import { api } from "@/api/client"
import Button from "@/components/Button.vue"
import PageHeader from "@/components/PageHeader.vue"
import PageState from "@/components/PageState.vue"
import SearchInput from "@/components/SearchInput.vue"
import SegmentedControl from "@/components/SegmentedControl.vue"
import Select from "@/components/Select.vue"
import { useLoad } from "@/composables/useLoad"
import AppShell from "@/layouts/AppShell.vue"

const MAX = 1000
const { data, loading, error, reload } = useLoad(api.hosts)
const hostOptions = computed(() => (data.value ?? []).map((h) => ({ label: h.name, value: h.name })))

const host = ref("")
const kind = ref<"access" | "error">("access")
const filter = ref("")
const paused = ref(false)
const live = ref(false)
const failed = ref("")
const lines = ref<string[]>([])
// Lines that arrive while paused wait here and are added on resume, so
// pausing to read never loses a line.
const held = ref<string[]>([])
const box = ref<HTMLElement>()

let source: EventSource | undefined
let gen = 0 // a late answer from a host or kind we already left is dropped
function stop() { source?.close(); source = undefined; live.value = false }
function append(more: string[]) {
  const next = lines.value.concat(more)
  lines.value = next.length > MAX ? next.slice(-MAX) : next
}
onBeforeUnmount(stop)

async function open() {
  stop()
  lines.value = []
  held.value = []
  failed.value = ""
  if (!host.value) return
  const my = ++gen
  try {
    const first = (await api.hostLogs(host.value, kind.value)).lines ?? []
    if (my !== gen) return
    lines.value = first
  } catch {
    if (my !== gen) return
    failed.value = "Could not read this log."
    return
  }
  const es = new EventSource(`/api/v1/logs/stream?host=${encodeURIComponent(host.value)}&kind=${kind.value}`)
  source = es
  live.value = true
  es.onmessage = (e) => {
    if (paused.value) {
      held.value = held.value.length >= MAX ? [...held.value.slice(-(MAX - 1)), e.data] : [...held.value, e.data]
      return
    }
    append([e.data])
  }
  // The server ends the stream when the session ends; do not reconnect forever.
  es.addEventListener("end", stop)
  es.onerror = stop
}
watch([host, kind], open)

const shown = computed(() => {
  const q = filter.value.trim().toLowerCase()
  return q ? lines.value.filter((l) => l.toLowerCase().includes(q)) : lines.value
})
// Keep the newest line in view, unless paused or the reader scrolled up.
watch(shown, () => {
  const el = box.value
  if (!el || paused.value) return
  const atEnd = el.scrollHeight - el.scrollTop - el.clientHeight < 60
  if (atEnd) void nextTick(() => { el.scrollTop = el.scrollHeight })
})
watch(live, (v) => { if (v) paused.value = false })
watch(paused, (p) => {
  if (!p && held.value.length) { append(held.value); held.value = [] }
})
function clear() { lines.value = []; held.value = [] }
</script>

<template>
  <AppShell>
    <PageHeader title="Logs" subtitle="Read a host's access or error log live." />
    <PageState :loading="loading" :error="error" :empty="!hostOptions.length" empty-text="No hosts yet." @retry="reload">
      <div class="mb-4 flex flex-wrap items-end gap-3">
        <div class="w-64"><Select id="log-host" v-model="host" label="Host" placeholder="Choose a host" :options="hostOptions" /></div>
        <SegmentedControl v-model="kind" name="log-kind" label="Which log" :options="[{ label: 'Access', value: 'access' }, { label: 'Error', value: 'error' }]" :disabled="!host" />
        <div class="min-w-56 flex-1"><SearchInput v-model="filter" label="Filter lines" placeholder="Filter, e.g. 404 or an IP" /></div>
        <Button variant="secondary" :disabled="!live" @click="paused = !paused">{{ paused ? "Resume" : "Pause" }}</Button>
        <Button variant="secondary" :disabled="!host" @click="clear">Clear</Button>
      </div>
      <p v-if="!host" class="m-0 rounded-card border border-border bg-surface px-6 py-10 text-center text-muted">Choose a host to see its log.</p>
      <template v-else>
        <p v-if="failed" class="mb-2 text-[13px] text-bad">{{ failed }}</p>
        <p class="mb-2 text-[12px] text-muted" role="status">
          {{ live ? (paused ? (held.length ? `Paused, ${held.length} new` : "Paused") : "Live") : "Not live" }} · {{ shown.length }}<template v-if="filter"> of {{ lines.length }}</template> lines
        </p>
        <pre ref="box" class="m-0 h-[480px] overflow-auto rounded-card border border-border bg-surface p-4 font-mono text-[12px] leading-relaxed text-text-body" aria-live="off">{{ shown.join("\n") || (filter ? "No line matches the filter." : "No log lines yet.") }}</pre>
      </template>
    </PageState>
  </AppShell>
</template>
