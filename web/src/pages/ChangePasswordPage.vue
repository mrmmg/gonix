<script setup lang="ts">
import { computed, ref } from "vue"
import { useRouter } from "vue-router"

import { api, ApiError } from "@/api/client"
import Button from "@/components/Button.vue"
import Callout from "@/components/Callout.vue"
import CodeInput from "@/components/CodeInput.vue"
import Field from "@/components/Field.vue"
import AuthLayout from "@/layouts/AuthLayout.vue"
import { useSession } from "@/stores/session"

const session = useSession()
const router = useRouter()

const current = ref("")
const next = ref("")
const again = ref("")
const code = ref("")
// The code is asked for only when the account has two-factor on.
const needCode = computed(() => session.me?.two_factor !== false)
const busy = ref(false)
const error = ref("")

const mismatch = computed(() => again.value !== "" && again.value !== next.value)
const tooShort = computed(() => next.value !== "" && next.value.length < 12)

async function submit() {
  if (busy.value || mismatch.value || tooShort.value || !current.value || (needCode.value && !code.value) || !next.value) return
  busy.value = true
  error.value = ""
  try {
    await api.changePassword(current.value, code.value, next.value)
    await session.passwordChanged()
    await router.replace("/")
  } catch (e) {
    error.value = e instanceof ApiError && e.status === 422 ? e.message : (needCode.value ? "The current password or the code is wrong." : "The current password is wrong.")
    code.value = ""
  } finally {
    busy.value = false
  }
}
</script>

<template>
  <AuthLayout>
    <form class="flex flex-col gap-4" novalidate @submit.prevent="submit">
      <h1 class="m-0 text-xl font-bold text-text">Choose a new password</h1>
      <p class="m-0 text-[13px] text-muted">An administrator reset your password. Set your own before you continue.</p>
      <Callout v-if="error" kind="bad">{{ error }}</Callout>
      <Field id="current" v-model="current" label="Current password" type="password" autocomplete="current-password" />
      <Field id="new" v-model="next" label="New password" type="password" autocomplete="new-password" hint="At least 12 characters." :error="tooShort ? 'At least 12 characters.' : ''" />
      <Field id="again" v-model="again" label="Repeat the new password" type="password" autocomplete="new-password" :error="mismatch ? 'The passwords differ.' : ''" />
      <CodeInput v-if="needCode" id="code" v-model="code" label="Authentication code" />
      <Button type="submit" :loading="busy">Change password</Button>
    </form>
  </AuthLayout>
</template>
