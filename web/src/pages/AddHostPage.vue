<script setup lang="ts">
// The add-host wizard: where it goes, what it serves, HTTPS, extras, Review.
import { computed, onMounted, reactive, ref } from "vue"
import { useRouter } from "vue-router"

import { api, ApiError, write } from "@/api/client"
import type { PlannedChange } from "@/api/schema"
import Button from "@/components/Button.vue"
import Callout from "@/components/Callout.vue"
import ChangePreview from "@/components/ChangePreview.vue"
import Field from "@/components/Field.vue"
import PageHeader from "@/components/PageHeader.vue"
import Select from "@/components/Select.vue"
import AppShell from "@/layouts/AppShell.vue"
import { useSession } from "@/stores/session"

const router = useRouter()
const session = useSession()
const steps = ["Name", "Target", "HTTPS", "Extras", "Review"]
const step = ref(0)
const f = reactive({ name: "", aliases: "", mode: "proxy", upstream: "http://127.0.0.1:3000", group: "", websocket: false, root: "", redirect: "", certificate: "", ip_list: "", rate_limit: "", disabled: false })
const certs = ref<{ label: string; value: string }[]>([{ label: "No HTTPS", value: "" }])
const ipLists = ref<{ label: string; value: string }[]>([{ label: "None", value: "" }])
const limits = ref<{ label: string; value: string }[]>([{ label: "None", value: "" }])
const changes = ref<PlannedChange[]>([])
const error = ref("")
const rolledBack = ref(false)
const busy = ref(false)

onMounted(async () => {
  const [c, i, r] = await Promise.all([api.certificates(), api.ipLists(), api.rateLimits()])
  certs.value = [{ label: "No HTTPS", value: "" }, ...c.filter((x) => x.source === "gonix").map((x) => ({ label: `${x.name} (${x.remaining})`, value: x.name }))]
  ipLists.value = [{ label: "None", value: "" }, ...i.map((x) => ({ label: x.name, value: x.name }))]
  limits.value = [{ label: "None", value: "" }, ...r.map((x) => ({ label: x.Name, value: x.Name }))]
})

const body = computed(() => {
  const b: Record<string, unknown> = { name: f.name.trim(), mode: f.mode, disabled: f.disabled }
  const aliases = f.aliases.split(/[\s,]+/).filter(Boolean)
  if (aliases.length) b.aliases = aliases
  if (f.mode === "proxy") b.proxy = f.group ? { group: f.group, websocket: f.websocket } : { upstream: f.upstream, websocket: f.websocket }
  if (f.mode === "static") b.root = f.root
  if (f.mode === "redirect") b.redirect = { target: f.redirect, code: 301, preserve_path: true }
  if (f.certificate) b.ssl = { certificate: f.certificate, http2: true, http3: false, force_https: true }
  if (f.ip_list) b.ip_list = f.ip_list
  if (f.rate_limit) b.rate_limit = f.rate_limit
  return b
})

const modes = [{ label: "Reverse proxy", value: "proxy" }, { label: "Static files", value: "static" }, { label: "Redirect", value: "redirect" }]
const blocked = computed(() => (step.value === 0 && !f.name.trim()) || (step.value === 1 && ((f.mode === "proxy" && !f.upstream && !f.group) || (f.mode === "static" && !f.root) || (f.mode === "redirect" && !f.redirect))))

async function next() {
  error.value = ""
  if (step.value === 3) {
    busy.value = true
    try { changes.value = (await write("POST", "/hosts", body.value, true)).changes ?? [] } catch (e) { error.value = e instanceof ApiError ? e.message : "Something went wrong."; busy.value = false; return }
    busy.value = false
  }
  step.value++
}
async function create() {
  busy.value = true
  error.value = ""
  try {
    await write("POST", "/hosts", body.value)
    await router.push(`/hosts/${f.name.trim()}`)
  } catch (e) {
    error.value = e instanceof ApiError ? e.message : "Something went wrong."
    rolledBack.value = e instanceof ApiError && e.rolledBack
  } finally { busy.value = false }
}
</script>

<template>
  <AppShell>
    <PageHeader title="Add host" subtitle="A new site, tested with nginx -t before it goes live." />
    <Callout v-if="!session.canWrite" kind="info" class="mb-4">Viewers cannot change settings.</Callout>
    <ol class="m-0 mb-6 flex list-none gap-2 p-0" aria-label="Steps">
      <li v-for="(s, i) in steps" :key="s" class="rounded-full px-3 py-1 text-[13px] font-semibold" :class="i === step ? 'bg-accent text-white' : i < step ? 'bg-accent-soft text-accent-dark' : 'bg-surface-alt text-muted'" :aria-current="i === step ? 'step' : undefined">{{ i + 1 }}. {{ s }}</li>
    </ol>
    <Callout v-if="error" kind="bad" :title="rolledBack ? 'nginx refused this, and nothing was changed' : 'This did not work'" class="mb-4"><pre class="m-0 whitespace-pre-wrap font-mono text-[12px]">{{ error }}</pre></Callout>
    <form class="flex max-w-xl flex-col gap-4 rounded-card border border-border bg-surface p-6" @submit.prevent>
      <template v-if="step === 0">
        <Field id="h-name" v-model="f.name" label="Domain name" hint="e.g. shop.example.com" autofocus />
        <Field id="h-aliases" v-model="f.aliases" label="Other names (optional)" hint="Separate with spaces, e.g. www.shop.example.com" />
      </template>
      <template v-else-if="step === 1">
        <div class="flex flex-col gap-1.5"><label for="h-mode" class="text-[13px] font-semibold text-text">What does it do?</label><Select id="h-mode" v-model="f.mode" :options="modes" /></div>
        <template v-if="f.mode === 'proxy'">
          <Field id="h-up" v-model="f.upstream" label="Send requests to" hint="e.g. http://127.0.0.1:3000" />
          <label class="flex items-center gap-2 text-[14px] text-text"><input v-model="f.websocket" type="checkbox" class="size-4" /> WebSocket support</label>
        </template>
        <Field v-else-if="f.mode === 'static'" id="h-root" v-model="f.root" label="Folder to serve" hint="e.g. /var/www/shop" />
        <Field v-else id="h-redir" v-model="f.redirect" label="Redirect to" hint="e.g. https://example.com" />
      </template>
      <template v-else-if="step === 2">
        <div class="flex flex-col gap-1.5">
<label for="h-cert" class="text-[13px] font-semibold text-text">Certificate</label><Select id="h-cert" v-model="f.certificate" :options="certs" />
          <p class="m-0 text-xs text-muted">Certificates from GoNix's folder. Let's Encrypt (certbot) certificates are renewed by certbot and attached from the terminal.</p>
</div>
      </template>
      <template v-else-if="step === 3">
        <div class="flex flex-col gap-1.5"><label for="h-ip" class="text-[13px] font-semibold text-text">IP list</label><Select id="h-ip" v-model="f.ip_list" :options="ipLists" /></div>
        <div class="flex flex-col gap-1.5"><label for="h-rl" class="text-[13px] font-semibold text-text">Rate limit</label><Select id="h-rl" v-model="f.rate_limit" :options="limits" /></div>
        <label class="flex items-center gap-2 text-[14px] text-text"><input v-model="f.disabled" type="checkbox" class="size-4" /> Create it switched off</label>
      </template>
      <template v-else>
        <p class="m-0 text-[14px] text-muted">This is exactly what will be written. Nothing has changed yet.</p>
        <ChangePreview :changes="changes" />
      </template>
    </form>
    <div class="mt-4 flex max-w-xl justify-between">
      <Button variant="secondary" :disabled="step === 0" @click="step--">Back</Button>
      <Button v-if="step < 4" :disabled="blocked" :loading="busy" @click="next">{{ step === 3 ? "Review" : "Next" }}</Button>
      <span v-else :title="session.canWrite ? undefined : 'Viewers cannot change settings'"><Button :loading="busy" :disabled="!session.canWrite" @click="create">Create host</Button></span>
    </div>
  </AppShell>
</template>
