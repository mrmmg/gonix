<script setup lang="ts">
// The native <dialog>: the browser gives the focus trap, Esc and the backdrop.
// A click on the backdrop closes it, like before.
import { nextTick, onBeforeUnmount, ref, watch } from "vue"

import { IconClose } from "@/lib/icons"

const props = defineProps<{ title: string; width?: string }>()
const open = defineModel<boolean>("open", { default: false })
const el = ref<HTMLDialogElement>()

watch(open, async (v) => {
  await nextTick()
  const d = el.value
  if (!d) return
  if (v && !d.open) d.showModal()
  else if (!v && d.open) d.close()
}, { immediate: true, flush: "post" })
onBeforeUnmount(() => el.value?.open && el.value.close())

const onBackdrop = (e: MouseEvent) => { if (e.target === el.value) open.value = false }
</script>

<template>
  <dialog ref="el" :aria-label="props.title" class="m-auto max-h-[90vh] max-w-[calc(100vw-2rem)] overflow-visible rounded-modal border-0 bg-surface p-0 text-text-body shadow-modal backdrop:bg-[#0F172A]/60"
    :style="{ width: width ?? '30rem' }" @close="open = false" @click="onBackdrop">
    <div v-if="open" class="flex max-h-[90vh] flex-col">
      <header class="flex items-center justify-between px-6 pt-5 pb-3">
        <h2 class="m-0 text-[18px] font-bold text-text">{{ title }}</h2>
        <button type="button" class="flex size-8 cursor-pointer items-center justify-center rounded-input border-0 bg-transparent text-muted hover:bg-neutral-bg" aria-label="Close" @click="open = false"><IconClose class="size-[18px]" /></button>
      </header>
      <div class="overflow-y-auto px-6 pb-4"><slot /></div>
      <footer v-if="$slots.footer" class="flex justify-end gap-2 px-6 pt-2 pb-5"><slot name="footer" /></footer>
    </div>
  </dialog>
</template>
