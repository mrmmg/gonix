<script setup lang="ts">
// Settings: the panel's own status, the accounts (read-only: they are made
// and changed from the terminal), your password, the update options and the
// server paths.
import { computed, ref } from "vue"

import { api, ApiError } from "@/api/client"
import ActionDialog from "@/components/ActionDialog.vue"
import Badge from "@/components/Badge.vue"
import Button from "@/components/Button.vue"
import Callout from "@/components/Callout.vue"
import Card from "@/components/Card.vue"
import CodeInput from "@/components/CodeInput.vue"
import Field from "@/components/Field.vue"
import Modal from "@/components/Modal.vue"
import PageHeader from "@/components/PageHeader.vue"
import PageState from "@/components/PageState.vue"
import Table from "@/components/Table.vue"
import WriteButton from "@/components/WriteButton.vue"
import { useLoad } from "@/composables/useLoad"
import AppShell from "@/layouts/AppShell.vue"
import { notify } from "@/lib/notify"
import { when } from "@/lib/format"
import { useSession } from "@/stores/session"

const session = useSession()
const settings = useLoad(api.settings)
const panel = useLoad(api.panel)
const accounts = useLoad(() => (session.isAdmin ? api.accounts() : Promise.resolve([])))

// the two update switches
const dialog = ref(false)
const pending = ref<{ update_check?: boolean; restart_exporter?: boolean }>({})
function toggle(key: "update_check" | "restart_exporter") {
  const u = settings.data.value?.update as { check: boolean; restart_exporter: boolean } | undefined
  pending.value = { [key]: !(key === "update_check" ? u?.check : u?.restart_exporter) }
  dialog.value = true
}
async function saved(m: string) { notify.ok(m); await settings.reload() }

// your own password
const pw = ref(false)
const cur = ref("")
const next = ref("")
const again = ref("")
const code = ref("")
// The code is asked for only when the account has two-factor on.
const needCode = computed(() => session.me?.two_factor !== false)
const busy = ref(false)
const pwError = ref("")
const short = computed(() => next.value !== "" && next.value.length < 12)
const differ = computed(() => again.value !== "" && again.value !== next.value)
async function changePassword() {
  if (busy.value || short.value || differ.value || !cur.value || !next.value || (needCode.value && !code.value)) return
  busy.value = true
  pwError.value = ""
  try {
    await api.changePassword(cur.value, code.value, next.value)
    pw.value = false
    notify.ok("Your password was changed.")
    cur.value = next.value = again.value = code.value = ""
  } catch (e) {
    pwError.value = e instanceof ApiError && e.status === 422 ? e.message : (needCode.value ? "The current password or the code is wrong." : "The current password is wrong.")
    code.value = ""
  } finally { busy.value = false }
}

const rows = computed(() => (accounts.data.value ?? []).map((a) => ({ ...a, id: a.username })))
const paths = computed(() => {
  const d = settings.data.value
  if (!d) return []
  const n = d.nginx as Record<string, unknown>
  const c = d.certificates as Record<string, unknown>
  const b = d.backup as Record<string, unknown>
  return [["Nginx config", n.config_dir], ["sites-available", n.sites_available], ["sites-enabled", n.sites_enabled], ["Certificates", c.directory], ["Backups", `${b.directory} (keep ${b.keep_count})`], ["History", (d.history as { enabled: boolean }).enabled ? "On" : "Off"]]
})
const upd = computed(() => (settings.data.value?.update ?? { check: false, restart_exporter: false }) as { check: boolean; restart_exporter: boolean })
</script>

<template>
  <AppShell>
    <PageHeader title="Settings" subtitle="The panel, its accounts and how GoNix is set up." />
    <div class="grid max-w-4xl gap-6">
      <Card title="Web panel">
        <PageState :loading="panel.loading.value" :error="panel.error.value" @retry="panel.reload">
          <dl v-if="panel.data.value" class="m-0 grid grid-cols-[160px_1fr] gap-y-2 text-[14px]">
            <dt class="text-muted">State</dt><dd class="m-0"><Badge :kind="panel.data.value.state === 'open' ? 'ok' : 'neutral'" dot>{{ panel.data.value.state === "open" ? "Open" : "Closed" }}</Badge></dd>
            <dt class="text-muted">Host name</dt><dd class="m-0">{{ panel.data.value.hostname }}</dd>
            <dt class="text-muted">Listens on</dt><dd class="m-0 font-mono">{{ panel.data.value.listen }}</dd>
            <dt class="text-muted">Mode</dt><dd class="m-0">{{ panel.data.value.always_on ? "Always on" : "Opened from the terminal for a while" }}</dd>
            <dt class="text-muted">Login lasts</dt><dd class="m-0">up to {{ panel.data.value.session_minutes }} minutes</dd>
          </dl>
          <div v-if="session.isAdmin && panel.data.value?.sessions.length" class="mt-4">
            <p class="m-0 mb-2 text-[13px] font-semibold text-text">Signed in now</p>
            <ul class="m-0 list-none p-0 text-[14px] text-text-body">
              <li v-for="s in panel.data.value.sessions" :key="s.user + s.created">{{ s.user }} ({{ s.role }}) from {{ s.ip }}, until {{ when(s.expires) }}</li>
            </ul>
          </div>
        </PageState>
      </Card>

      <Card v-if="session.isAdmin" title="Accounts">
        <Callout kind="info" class="mb-4">Accounts are managed from the terminal: <code class="font-mono">gonix web user ...</code></Callout>
        <PageState :loading="accounts.loading.value" :error="accounts.error.value" :empty="!rows.length" empty-text="No accounts yet." @retry="accounts.reload">
          <Table :rows="rows" :columns="[{ key: 'username', label: 'User' }, { key: 'role', label: 'Role' }, { key: 'enabled', label: 'Status' }, { key: 'two_factor', label: '2FA' }, { key: 'last_login_at', label: 'Last login' }]">
            <template #role="{ row }"><Badge :kind="row.role === 'admin' ? 'info' : 'neutral'">{{ row.role === "admin" ? "Admin" : "Viewer" }}</Badge></template>
            <template #enabled="{ row }"><Badge :kind="row.enabled ? 'ok' : 'neutral'" dot>{{ row.enabled ? "Active" : "Disabled" }}</Badge></template>
            <template #two_factor="{ row }">{{ row.two_factor ? "On" : "Off" }}</template>
            <template #last_login_at="{ row }">{{ row.last_login_at && !row.last_login_at.startsWith("0001") ? when(row.last_login_at) : "never" }}</template>
          </Table>
        </PageState>
      </Card>
      <Callout v-else kind="info">Accounts are managed from the terminal: <code class="font-mono">gonix web user ...</code></Callout>

      <Card title="Your password">
        <p class="m-0 mb-4 text-[14px] text-text-body">Signed in as <strong>{{ session.me?.username }}</strong>. Changing it asks for your current password{{ needCode ? " and a code" : "" }}.</p>
        <Button variant="secondary" @click="pw = true">Change password</Button>
      </Card>

      <Card title="Updates">
        <PageState :loading="settings.loading.value" :error="settings.error.value" @retry="settings.reload">
          <ul class="m-0 flex list-none flex-col gap-3 p-0 text-[14px]">
            <li class="flex items-center justify-between gap-3"><span>Check for a new GoNix once a day <Badge :kind="upd.check ? 'ok' : 'neutral'">{{ upd.check ? "On" : "Off" }}</Badge></span><WriteButton variant="secondary" size="sm" @click="toggle('update_check')">Turn {{ upd.check ? "off" : "on" }}</WriteButton></li>
            <li class="flex items-center justify-between gap-3"><span>Restart the monitoring exporter after an update <Badge :kind="upd.restart_exporter ? 'ok' : 'neutral'">{{ upd.restart_exporter ? "On" : "Off" }}</Badge></span><WriteButton variant="secondary" size="sm" @click="toggle('restart_exporter')">Turn {{ upd.restart_exporter ? "off" : "on" }}</WriteButton></li>
          </ul>
        </PageState>
      </Card>

      <Card title="This server">
        <p class="m-0 mb-3 text-[13px] text-muted">These are set in the configuration file and changed there.</p>
        <dl class="m-0 grid grid-cols-[160px_1fr] gap-y-2 text-[14px]">
          <template v-for="p in paths" :key="String(p[0])"><dt class="text-muted">{{ p[0] }}</dt><dd class="m-0 font-mono">{{ p[1] }}</dd></template>
        </dl>
      </Card>
    </div>

    <ActionDialog v-model:open="dialog" method="PATCH" path="/settings" :body="pending" title="Change update setting" @done="saved" />

    <Modal v-model:open="pw" title="Change your password" width="30rem">
      <form class="flex flex-col gap-4" novalidate @submit.prevent="changePassword">
        <Callout v-if="pwError" kind="bad">{{ pwError }}</Callout>
        <Field id="pw-cur" v-model="cur" label="Current password" type="password" autocomplete="current-password" />
        <Field id="pw-new" v-model="next" label="New password" type="password" autocomplete="new-password" hint="At least 12 characters." :error="short ? 'At least 12 characters.' : ''" />
        <Field id="pw-again" v-model="again" label="Repeat the new password" type="password" autocomplete="new-password" :error="differ ? 'The passwords differ.' : ''" />
        <CodeInput v-if="needCode" id="pw-code" v-model="code" label="Authentication code" />
      </form>
      <template #footer>
        <Button variant="secondary" @click="pw = false">Cancel</Button>
        <Button :loading="busy" @click="changePassword">Change password</Button>
      </template>
    </Modal>
  </AppShell>
</template>
