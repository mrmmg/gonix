<script setup lang="ts">
import Callout from "@/components/Callout.vue"
import AppShell from "@/layouts/AppShell.vue"
import { useSession } from "@/stores/session"

const session = useSession()
</script>

<template>
  <AppShell>
    <h1 class="m-0 mb-1 text-[26px] font-bold text-text">Dashboard</h1>
    <p class="m-0 mb-6 text-muted">Signed in as {{ session.me?.username }}.</p>
    <Callout kind="info" title="The screens arrive in the next phases">Sign-in, sessions and the shell are in place. Hosts, certificates and the rest follow.</Callout>
  </AppShell>
</template>
