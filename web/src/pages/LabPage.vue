<script setup lang="ts">
// The lab: a second, throw-away nginx for trying GoNix without touching the
// real server. Off unless the server was started with GONIX_LAB=1.
import { computed, ref } from "vue"

import { api } from "@/api/client"
import ActionDialog from "@/components/ActionDialog.vue"
import Badge from "@/components/Badge.vue"
import Callout from "@/components/Callout.vue"
import Card from "@/components/Card.vue"
import Field from "@/components/Field.vue"
import PageHeader from "@/components/PageHeader.vue"
import PageState from "@/components/PageState.vue"
import Select from "@/components/Select.vue"
import Table from "@/components/Table.vue"
import WriteButton from "@/components/WriteButton.vue"
import { useLoad } from "@/composables/useLoad"
import AppShell from "@/layouts/AppShell.vue"

const { data, loading, error, reload } = useLoad(api.lab)
const notice = ref("")
const dialog = ref(false)
const act = ref<"setup" | "start" | "stop" | "host" | "remove">("setup")
const f = ref({ dir: "", http: "8080", https: "8443", include: "all", samples: true, scenario: "proxy", domain: "" })

const lab = computed(() => data.value?.lab)
const scenario = computed(() => data.value?.scenarios.find((s) => s.id === f.value.scenario))

function open(a: typeof act.value) {
  act.value = a
  const d = data.value
  if (d) f.value = { ...f.value, dir: lab.value?.dir || d.defaults.dir, http: String(lab.value?.http_port || d.defaults.http_port), https: String(lab.value?.https_port || d.defaults.https_port), include: lab.value?.include || "all", domain: "" }
  dialog.value = true
}
const call = computed(() => {
  switch (act.value) {
    case "setup": return { method: "POST" as const, path: "/lab", title: lab.value?.exists ? "Reset the lab" : "Set up the lab", preview: true, confirm: lab.value?.exists ? `Everything in ${lab.value.dir} is deleted and the lab is created again.` : undefined, destructive: !!lab.value?.exists,
      body: { dir: f.value.dir, http_port: Number(f.value.http), https_port: Number(f.value.https), include: f.value.include, samples: f.value.samples } }
    case "start": return { method: "POST" as const, path: "/lab/start", title: "Start the lab's nginx", preview: false, confirm: "Start the lab's own nginx.", body: undefined }
    case "stop": return { method: "POST" as const, path: "/lab/stop", title: "Stop the lab's nginx", preview: false, confirm: "Stop the lab's own nginx. Your real nginx is not touched.", body: undefined }
    case "host": return { method: "POST" as const, path: "/lab/hosts", title: "Add a test host", preview: true, confirm: undefined, body: { scenario: f.value.scenario, ...(f.value.domain ? { domain: f.value.domain } : {}) } }
    default: return { method: "DELETE" as const, path: "/lab", title: "Remove the lab", preview: false, destructive: true, confirm: `Stop the lab's nginx and delete ${lab.value?.dir}, its systemd unit and its GoNix instance. Your real nginx is not touched.`, body: undefined }
  }
})
async function done(m: string) { notice.value = m; await reload() }
</script>

<template>
  <AppShell>
    <PageHeader title="Lab" subtitle="A second nginx of its own, to try GoNix without touching this server." />
    <Callout v-if="notice" kind="ok" class="mb-4">{{ notice }}</Callout>
    <PageState :loading="loading" :error="error" @retry="reload">
      <Callout v-if="data && !lab?.enabled" kind="info" title="The lab is off">
        Start the panel with <code class="font-mono">GONIX_LAB=1</code> in its environment to use it. Nothing has been created.
      </Callout>
      <div v-else-if="data && lab" class="grid max-w-4xl gap-6">
        <Card title="Status">
          <template #actions>
            <Badge v-if="lab.exists" :kind="lab.active ? 'ok' : 'neutral'" dot>{{ lab.active ? "Running" : "Stopped" }}</Badge>
            <Badge v-else kind="neutral">No lab yet</Badge>
          </template>
          <p v-if="!lab.exists" class="m-0 text-[14px] text-text-body">Set it up once; it starts its own nginx on two spare ports and adds a few hand-written hosts to practise on.</p>
          <dl v-else class="m-0 grid grid-cols-[140px_1fr] gap-y-2 text-[14px]">
            <dt class="text-muted">Directory</dt><dd class="m-0 font-mono">{{ lab.dir }}</dd>
            <dt class="text-muted">Ports</dt><dd class="m-0">{{ lab.http_port }} / {{ lab.https_port }}</dd>
            <dt class="text-muted">Instance</dt><dd class="m-0">lab</dd>
          </dl>
          <template #footer>
            <WriteButton v-if="!lab.exists" @click="open('setup')">Set up the lab</WriteButton>
            <template v-else>
              <WriteButton variant="secondary" @click="open(lab.active ? 'stop' : 'start')">{{ lab.active ? "Stop" : "Start" }}</WriteButton>
              <WriteButton variant="secondary" @click="open('host')">Add test host</WriteButton>
              <WriteButton variant="secondary" @click="open('setup')">Reset</WriteButton>
              <WriteButton variant="danger-outline" @click="open('remove')">Remove</WriteButton>
            </template>
          </template>
        </Card>
        <Card v-if="lab.exists" title="Test hosts">
          <p v-if="!lab.hosts.length" class="m-0 text-muted">No test hosts yet.</p>
          <Table v-else :rows="lab.hosts.map((h) => ({ ...h, id: h.file }))" :columns="[{ key: 'file', label: 'File' }, { key: 'domain', label: 'Domain' }, { key: 'scenario', label: 'Kind' }]" />
        </Card>
      </div>
    </PageState>

    <ActionDialog v-model:open="dialog" :method="call.method" :path="call.path" :body="call.body" :title="call.title"
      :confirm="call.confirm" :destructive="call.destructive" :preview="call.preview" @done="done">
      <form v-if="act === 'setup'" class="flex flex-col gap-4" @submit.prevent>
        <Field id="lab-dir" v-model="f.dir" label="Directory" hint="New or empty; it is created for the lab." />
        <Field id="lab-http" v-model="f.http" label="HTTP port" inputmode="numeric" />
        <Field id="lab-https" v-model="f.https" label="HTTPS port" inputmode="numeric" />
        <div class="flex flex-col gap-1.5">
          <label for="lab-include" class="text-[13px] font-semibold text-text">How nginx.conf loads sites-enabled</label>
          <Select id="lab-include" v-model="f.include" :options="(data?.includes ?? []).map((i) => ({ label: i.title, value: i.id }))" />
        </div>
        <label class="flex items-center gap-2 text-[14px] text-text"><input v-model="f.samples" type="checkbox" class="size-4" /> Add one test host of every kind</label>
      </form>
      <form v-else-if="act === 'host'" class="flex flex-col gap-4" @submit.prevent>
        <div class="flex flex-col gap-1.5">
          <label for="lab-kind" class="text-[13px] font-semibold text-text">Kind of host</label>
          <Select id="lab-kind" v-model="f.scenario" :options="(data?.scenarios ?? []).map((s) => ({ label: s.title, value: s.id }))" />
        </div>
        <Field v-if="scenario?.needs_domain" id="lab-domain" v-model="f.domain" label="Domain" :hint="'Empty uses ' + scenario.default_domain" />
      </form>
    </ActionDialog>
  </AppShell>
</template>
