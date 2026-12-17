<script setup lang="ts">
// Is a newer GoNix out? The panel only tells you: replacing the program is
// done from the terminal, never from a page served by that same program.
import { ref } from "vue"

import { api, ApiError } from "@/api/client"
import Badge from "@/components/Badge.vue"
import Button from "@/components/Button.vue"
import Callout from "@/components/Callout.vue"
import Card from "@/components/Card.vue"
import PageHeader from "@/components/PageHeader.vue"
import PageState from "@/components/PageState.vue"
import { useLoad } from "@/composables/useLoad"
import AppShell from "@/layouts/AppShell.vue"
import { when } from "@/lib/format"

const { data, loading, error, reload } = useLoad(() => api.updates())
const checking = ref(false)
const problem = ref("")

async function check() {
  checking.value = true
  problem.value = ""
  try { data.value = await api.updates(true) } catch (e) {
    problem.value = e instanceof ApiError ? e.message : "Something went wrong."
  } finally { checking.value = false }
}
</script>

<template>
  <AppShell>
    <PageHeader title="Updates" subtitle="Which GoNix is running, and whether a newer one exists.">
      <template #actions><Button variant="secondary" :loading="checking" @click="check">Check now</Button></template>
    </PageHeader>
    <PageState :loading="loading" :error="error" @retry="reload">
      <div v-if="data" class="grid max-w-3xl gap-6">
        <Callout v-if="problem" kind="warn">{{ problem }}</Callout>
        <Callout v-if="data.error" kind="warn">{{ data.error }}</Callout>
        <Card>
          <dl class="m-0 grid grid-cols-[160px_1fr] gap-y-3 text-[14px]">
            <dt class="text-muted">Running</dt><dd class="m-0">{{ data.current }}</dd>
            <dt class="text-muted">Latest release</dt><dd class="m-0">{{ data.latest ?? "not checked yet" }}</dd>
            <dt class="text-muted">Status</dt>
            <dd class="m-0">
              <Badge v-if="data.update_available" kind="info" dot>Update available</Badge>
              <Badge v-else-if="data.latest" kind="ok" dot>Up to date</Badge>
              <Badge v-else kind="neutral">Unknown</Badge>
            </dd>
            <template v-if="data.published"><dt class="text-muted">Published</dt><dd class="m-0">{{ when(data.published) }}</dd></template>
            <dt class="text-muted">Daily check</dt><dd class="m-0">{{ data.checking_enabled ? "On" : "Off (change it in Settings)" }}</dd>
          </dl>
        </Card>
        <Card v-if="data.update_available" title="What is new">
          <pre class="m-0 mb-3 whitespace-pre-wrap font-sans text-[14px] text-text-body">{{ data.notes || "No release notes." }}</pre>
          <a v-if="data.url" :href="data.url" target="_blank" rel="noopener noreferrer" class="text-[14px] font-semibold text-accent-dark">Release page</a>
        </Card>
        <Callout kind="info" title="Updating is done from the terminal">
          Run <code class="font-mono">sudo gonix update</code> on the server. It checks the download against its checksum and keeps the old version, so
          <code class="font-mono">sudo gonix update --rollback</code> undoes it.
        </Callout>
      </div>
    </PageState>
  </AppShell>
</template>
