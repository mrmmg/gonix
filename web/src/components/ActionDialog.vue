<script setup lang="ts">
// The one dialog every change goes through: fill in, Review (a dry run that
// shows exactly what would be written), then Apply. A destructive action asks
// first and uses the red button. A failed change shows the server's words and
// says it was rolled back.
import { ref, watch } from "vue"

import { ApiError, write, type Method } from "@/api/client"
import type { PlannedChange } from "@/api/schema"
import Button from "@/components/Button.vue"
import Callout from "@/components/Callout.vue"
import ChangePreview from "@/components/ChangePreview.vue"
import Modal from "@/components/Modal.vue"

const props = withDefaults(defineProps<{
  title: string
  method: Method
  path: string
  body?: unknown
  /** Shown instead of the form for a delete: what is going away. */
  confirm?: string
  destructive?: boolean
  applyLabel?: string
  /** False for secrets: a preview would only echo them back. */
  preview?: boolean
}>(), { preview: true, body: undefined, confirm: undefined, applyLabel: undefined })
const open = defineModel<boolean>("open", { default: false })
const emit = defineEmits<{ done: [message: string] }>()

const stage = ref<"edit" | "review">("edit")
const changes = ref<PlannedChange[]>([])
const busy = ref(false)
const error = ref("")
const rolledBack = ref(false)

watch(open, (v) => {
  if (v) { stage.value = "edit"; changes.value = []; error.value = ""; rolledBack.value = false }
})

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
  const a = await write(props.method, props.path, props.body, true)
  changes.value = a.changes ?? []
  stage.value = "review"
})
const apply = () => run(async () => {
  const a = await write(props.method, props.path, props.body)
  open.value = false
  emit("done", a.message ?? "Done.")
})
const skipReview = () => props.preview === false || !!props.confirm
</script>

<template>
  <Modal v-model:open="open" :title="title" width="40rem">
    <Callout v-if="error" kind="bad" :title="rolledBack ? 'nginx refused this, and the change was undone' : 'This did not work'" class="mb-4">
      <pre class="m-0 whitespace-pre-wrap font-mono text-[12px]">{{ error }}</pre>
    </Callout>
    <p v-if="confirm" class="m-0 mb-3 text-[14px] text-text-body">{{ confirm }}</p>
    <slot v-if="stage === 'edit'" />
    <ChangePreview v-else :changes="changes" />
    <template #footer>
      <Button variant="secondary" @click="open = false">Cancel</Button>
      <Button v-if="stage === 'review'" variant="secondary" @click="stage = 'edit'">Back</Button>
      <Button v-if="stage === 'edit' && !skipReview()" variant="secondary" :loading="busy" @click="review">Review</Button>
      <Button v-if="stage === 'review' || skipReview()" :variant="destructive ? 'danger' : 'primary'" :loading="busy" @click="apply">{{ applyLabel ?? (destructive ? "Delete" : "Apply") }}</Button>
    </template>
  </Modal>
</template>
