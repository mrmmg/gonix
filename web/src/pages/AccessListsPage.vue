<script setup lang="ts">
// Access lists: create, delete, and manage users (add, remove, change password),
// the same options the terminal screen gives.
import { computed, ref } from "vue"

import { api } from "@/api/client"
import ActionDialog from "@/components/ActionDialog.vue"
import Button from "@/components/Button.vue"
import Callout from "@/components/Callout.vue"
import Chips from "@/components/Chips.vue"
import Field from "@/components/Field.vue"
import Modal from "@/components/Modal.vue"
import PageHeader from "@/components/PageHeader.vue"
import PageState from "@/components/PageState.vue"
import Table from "@/components/Table.vue"
import WriteButton from "@/components/WriteButton.vue"
import { useLoad } from "@/composables/useLoad"
import AppShell from "@/layouts/AppShell.vue"
import { notify } from "@/lib/notify"
import { useSession } from "@/stores/session"

const { data, loading, error, reload } = useLoad(api.accessLists)
const session = useSession()
const rows = computed(() => (data.value ?? []).map((l) => ({ ...l, id: l.name })))

// The "manage users" modal. It reads the list from the loaded data, so it refreshes after a change.
const manageOpen = ref(false)
const managed = ref("")
const current = computed(() => rows.value.find((r) => r.name === managed.value))
function manage(name: string) { managed.value = name; manageOpen.value = true }

// One dialog for every change.
type Act = "create" | "delete" | "add" | "passwd" | "remove"
const dialog = ref(false)
const act = ref<Act>("create")
const user = ref("")
const f = ref({ name: "", username: "", password: "" })
function start(a: Act, list = "", u = "") {
  act.value = a
  if (list) managed.value = list
  user.value = u
  f.value = { name: "", username: "", password: "" }
  dialog.value = true
}
const enc = encodeURIComponent
// Deleting a list does not change the hosts that use it: they keep pointing
// at the missing file and nginx refuses every visitor (403) until they change.
const deleteWarning = computed(() => {
  const used = rows.value.find((r) => r.name === managed.value)?.used_by ?? []
  return used.length
    ? `${managed.value} is used by ${used.join(", ")}. Those hosts will refuse every visitor until you pick another access list for them. Delete it anyway?`
    : `Delete the access list ${managed.value}?`
})
const call = computed(() => {
  const base = `/access-lists/${enc(managed.value)}`
  switch (act.value) {
    case "create": return { method: "POST" as const, path: "/access-lists", body: { name: f.value.name }, title: "Add access list", preview: true }
    case "add": return { method: "POST" as const, path: base + "/users", body: { username: f.value.username, password: f.value.password }, title: `Add a user to ${managed.value}`, preview: false }
    case "passwd": return { method: "PUT" as const, path: `${base}/users/${enc(user.value)}`, body: { password: f.value.password }, title: `New password for ${user.value}`, preview: false }
    case "remove": return { method: "DELETE" as const, path: `${base}/users/${enc(user.value)}`, body: undefined, title: `Remove ${user.value}`, preview: false, confirm: `Remove ${user.value} from ${managed.value}? They can no longer sign in to hosts that use this list.`, destructive: true, label: "Remove" }
    default: return { method: "DELETE" as const, path: base, body: undefined, title: `Delete ${managed.value}`, preview: true, confirm: deleteWarning.value, destructive: true, label: "Delete" }
  }
})
async function done(m: string) {
  notify.ok(m)
  if (act.value === "delete") manageOpen.value = false
  await reload()
}
const hint = computed(() => (session.canWrite ? undefined : "Viewers cannot change settings"))
</script>

<template>
  <AppShell>
    <PageHeader title="Access Lists" subtitle="Basic-auth users. Passwords are never shown.">
      <template #actions><WriteButton @click="start('create')">Add access list</WriteButton></template>
    </PageHeader>
    <PageState :loading="loading" :error="error" :empty="!rows.length" empty-text="No access lists yet." @retry="reload">
      <Table :rows="rows" :columns="[{ key: 'name', label: 'Name' }, { key: 'users', label: 'Users' }, { key: 'used_by', label: 'Used by' }, { key: 'actions', label: '' }]">
        <template #name="{ row }"><a href="#" class="font-semibold text-text hover:underline" @click.prevent="manage(row.name)">{{ row.name }}</a></template>
        <template #users="{ row }"><Chips :items="row.users" /></template>
        <template #used_by="{ row }"><Chips :items="row.used_by" /></template>
        <template #actions="{ row }">
          <span class="inline-flex gap-2" :title="hint">
            <Button variant="secondary" size="sm" @click="manage(row.name)">Manage users</Button>
            <Button variant="danger-outline" size="sm" :disabled="!session.canWrite" @click="start('delete', row.name)">Delete</Button>
          </span>
        </template>
      </Table>
    </PageState>

    <Modal v-model:open="manageOpen" :title="managed" width="36rem">
      <p v-if="!current?.users.length" class="m-0 text-muted">No users yet.</p>
      <ul v-else class="m-0 list-none divide-y divide-divider p-0">
        <li v-for="u in current.users" :key="u" class="flex items-center justify-between gap-3 py-2 text-[14px]">
          <span class="font-mono">{{ u }}</span>
          <span class="inline-flex gap-2" :title="hint">
            <Button variant="secondary" size="sm" :disabled="!session.canWrite" @click="start('passwd', managed, u)">Change password</Button>
            <Button variant="danger-outline" size="sm" :disabled="!session.canWrite" @click="start('remove', managed, u)">Remove</Button>
          </span>
        </li>
      </ul>
      <div class="mt-4 text-[13px]">
        <span class="text-muted">Used by: </span>
        <Chips v-if="current?.used_by.length" :items="current.used_by" />
        <span v-else>no host</span>
      </div>
      <template #footer>
        <WriteButton @click="start('add', managed)">Add user</WriteButton>
        <Button variant="secondary" @click="manageOpen = false">Close</Button>
      </template>
    </Modal>

    <ActionDialog v-model:open="dialog" :method="call.method" :path="call.path" :body="call.body" :title="call.title"
      :confirm="call.confirm" :destructive="call.destructive" :apply-label="call.label" :preview="call.preview" @done="done">
      <div v-if="act === 'create'" class="flex flex-col gap-4">
        <Field id="al-name" v-model="f.name" label="Name" hint="e.g. admin-panel" />
      </div>
      <div v-else-if="act === 'add'" class="flex flex-col gap-4">
        <Field id="al-user" v-model="f.username" label="Username" autocomplete="off" />
        <Field id="al-pass" v-model="f.password" type="password" label="Password" autocomplete="new-password" hint="At least 4 characters" />
      </div>
      <div v-else-if="act === 'passwd'" class="flex flex-col gap-4">
        <Callout kind="info">Sets a new password for {{ user }}. The old one stops working.</Callout>
        <Field id="al-newpass" v-model="f.password" type="password" label="New password" autocomplete="new-password" hint="At least 4 characters" />
      </div>
    </ActionDialog>
  </AppShell>
</template>
