<script setup lang="ts">
import { ref } from "vue"
import { useRouter } from "vue-router"

import { ApiError } from "@/api/client"
import Button from "@/components/Button.vue"
import Callout from "@/components/Callout.vue"
import CodeInput from "@/components/CodeInput.vue"
import Field from "@/components/Field.vue"
import AuthLayout from "@/layouts/AuthLayout.vue"
import { useSession } from "@/stores/session"

const session = useSession()
const router = useRouter()

const step = ref<1 | 2>(1)
const username = ref("")
const password = ref("")
const code = ref("")
const recovery = ref(false)
const busy = ref(false)
const error = ref("")
const alreadyActive = ref(false)

// Step 1 sends the password alone. An account with two-factor off is signed
// in at once; one with it on answers code_required and step 2 asks for the code.
async function next() {
  if (busy.value) return
  error.value = ""
  alreadyActive.value = false
  if (!username.value.trim() || !password.value) {
    error.value = "Enter your username and password."
    return
  }
  await attempt("")
}

async function submit() {
  if (busy.value || !code.value) return
  await attempt(code.value)
}

async function attempt(withCode: string) {
  busy.value = true
  error.value = ""
  alreadyActive.value = false
  try {
    await session.login(username.value.trim(), password.value, withCode)
    await router.replace(session.me?.must_change_password ? "/change-password" : "/")
  } catch (e) {
    const err = e as ApiError
    if (err.codeRequired) {
      step.value = 2
      code.value = ""
      return
    }
    if (err.status === 409) alreadyActive.value = true
    else if (err.status === 429) error.value = `Too many attempts. Try again in ${Math.max(1, Math.ceil(err.retryAfter / 60))} min.`
    else error.value = "Sign-in failed."
    code.value = ""
    if (err.status !== 409 && err.status !== 429) step.value = 1
    password.value = ""
  } finally {
    busy.value = false
  }
}
</script>

<template>
  <AuthLayout>
    <form class="flex flex-col gap-4" novalidate @submit.prevent="step === 1 ? next() : submit()">
      <h1 class="m-0 text-xl font-bold text-text">Sign in</h1>

      <Callout v-if="alreadyActive" kind="warn" title="Session already active">
        This account is signed in somewhere else. Ask a root user to run <code class="font-mono">gonix web sessions kill {{ username }}</code>, or wait until it expires.
      </Callout>
      <Callout v-else-if="error" kind="bad">{{ error }}</Callout>

      <template v-if="step === 1">
        <Field id="username" v-model="username" label="Username" autocomplete="username" autofocus />
        <Field id="password" v-model="password" label="Password" type="password" autocomplete="current-password" />
        <Button type="submit" :loading="busy">Sign in</Button>
      </template>
      <template v-else>
        <p class="m-0 text-[13px] text-muted">
          {{ recovery ? "Enter one of your recovery codes." : "Enter the 6-digit code from your authenticator app." }}
        </p>
        <CodeInput id="code" v-model="code" :label="recovery ? 'Recovery code' : 'Authentication code'" :recovery="recovery" @complete="submit" />
        <Button type="submit" :loading="busy">Sign in</Button>
        <button type="button" class="cursor-pointer border-0 bg-transparent p-0 text-left text-[13px] font-semibold text-accent-dark" @click="recovery = !recovery; code = ''">
          {{ recovery ? "Use an authenticator code" : "Use a recovery code" }}
        </button>
        <button type="button" class="cursor-pointer border-0 bg-transparent p-0 text-left text-[13px] text-muted" @click="step = 1; code = ''">Back</button>
      </template>
    </form>
  </AuthLayout>
</template>
