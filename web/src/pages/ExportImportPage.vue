<script setup lang="ts">
// Export everything GoNix manages, or import such a file. The export holds
// access list password hashes but never panel accounts or keys.
import { ref } from "vue"

import { ApiError, upload } from "@/api/client"
import type { PlannedChange } from "@/api/schema"
import Button from "@/components/Button.vue"
import Checkbox from "@/components/Checkbox.vue"
import Callout from "@/components/Callout.vue"
import Card from "@/components/Card.vue"
import ChangePreview from "@/components/ChangePreview.vue"
import PageHeader from "@/components/PageHeader.vue"
import AppShell from "@/layouts/AppShell.vue"
import { useSession } from "@/stores/session"

const session = useSession()
const file = ref<File | null>(null)
const overwrite = ref(false)
const stage = ref<"pick" | "review">("pick")
const changes = ref<PlannedChange[]>([])
const busy = ref(false)
const error = ref("")
const rolledBack = ref(false)
const notice = ref("")

function pick(e: Event) {
  file.value = (e.target as HTMLInputElement).files?.[0] ?? null
  stage.value = "pick"
  error.value = ""
  notice.value = ""
}

async function run(fn: () => Promise<void>) {
  busy.value = true
  error.value = ""
  rolledBack.value = false
  try { await fn() } catch (e) {
    error.value = e instanceof ApiError ? e.message : "Something went wrong."
    rolledBack.value = e instanceof ApiError && e.rolledBack
  } finally { busy.value = false }
}

const review = () => run(async () => {
  if (!file.value) return
  const a = await upload("/import", file.value, { dryRun: true, overwrite: overwrite.value })
  changes.value = a.changes ?? []
  stage.value = "review"
})
const apply = () => run(async () => {
  if (!file.value) return
  const a = await upload("/import", file.value, { overwrite: overwrite.value })
  notice.value = a.message ?? "Imported."
  stage.value = "pick"
  file.value = null
})
</script>

<template>
  <AppShell>
    <PageHeader title="Export & Import" subtitle="Move your GoNix setup to another server." />
    <div class="grid max-w-3xl gap-6">
      <Card title="Export">
        <p class="m-0 mb-4 text-[14px] text-text-body">
          Downloads the hosts, lists, limits and streams GoNix manages as one file. It contains access list password hashes, so keep it private.
          Panel accounts and keys are never included.
        </p>
        <span :title="session.isAdmin ? undefined : 'Only administrators can export'" class="inline-flex">
          <a v-if="session.isAdmin" href="/api/v1/export" download
            class="inline-flex h-10 items-center rounded-input bg-accent px-4 text-[14px] font-semibold text-white no-underline hover:bg-accent-dark">Download export</a>
          <Button v-else disabled>Download export</Button>
        </span>
      </Card>

      <Card title="Import">
        <Callout v-if="notice" kind="ok" class="mb-4">{{ notice }}</Callout>
        <Callout v-if="error" kind="bad" :title="rolledBack ? 'nginx refused this, and the change was undone' : 'This did not work'" class="mb-4">
          <pre class="m-0 whitespace-pre-wrap font-mono text-[12px]">{{ error }}</pre>
        </Callout>
        <template v-if="stage === 'pick'">
          <p class="m-0 mb-4 text-[14px] text-text-body">Choose a file made by Export. You will see every file it would write before anything changes.</p>
          <div class="flex flex-col gap-3">
            <label class="text-[13px] font-semibold text-text" for="import-file">Export file</label>
            <input id="import-file" type="file" class="text-[13px] file:mr-3 file:cursor-pointer file:rounded-input file:border file:border-border-input file:bg-surface file:px-3 file:py-1.5 file:font-semibold file:text-text-body" accept=".gz,.tgz,application/gzip" :disabled="!session.canWrite" @change="pick" />
            <Checkbox v-model="overwrite" label="Replace files that differ" :disabled="!session.canWrite" />
            <span :title="session.canWrite ? undefined : 'Viewers cannot change settings'" class="inline-flex">
              <Button :disabled="!session.canWrite || !file" :loading="busy" @click="review">Review</Button>
            </span>
          </div>
        </template>
        <template v-else>
          <ChangePreview :changes="changes" />
          <div class="mt-4 flex justify-end gap-2">
            <Button variant="secondary" @click="stage = 'pick'">Back</Button>
            <Button :loading="busy" @click="apply">Apply</Button>
          </div>
        </template>
      </Card>
    </div>
  </AppShell>
</template>
