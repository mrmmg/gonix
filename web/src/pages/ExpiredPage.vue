<script setup lang="ts">
import { useRouter } from "vue-router"

import Button from "@/components/Button.vue"
import Callout from "@/components/Callout.vue"
import AuthLayout from "@/layouts/AuthLayout.vue"
import { useSession } from "@/stores/session"

const session = useSession()
const router = useRouter()

function again() {
  session.expired = false
  router.replace("/login")
}
</script>

<template>
  <AuthLayout>
    <div class="flex flex-col gap-4">
      <Callout kind="info" title="Your session ended" />
      <Button @click="again">Sign in</Button>
    </div>
  </AuthLayout>
</template>
