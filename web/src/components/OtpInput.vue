<script setup lang="ts">
// Six boxes for an authenticator code. Typing moves on, Backspace goes back,
// pasting "123 456" or "123-456" fills them all, and the sixth digit emits "complete".
// Recovery codes are not six digits: use CodeInput for those.
import { nextTick, ref } from "vue"

const props = withDefaults(defineProps<{ label: string; id: string; length?: number; error?: string }>(), { length: 6, error: undefined })
const model = defineModel<string>({ default: "" })
const emit = defineEmits<{ complete: [] }>()
const boxes = ref<HTMLInputElement[]>([])

const digit = (i: number) => model.value[i] ?? ""
async function set(value: string, focus: number) {
  model.value = value.slice(0, props.length)
  await nextTick()
  boxes.value[Math.min(focus, props.length - 1)]?.focus()
  if (model.value.length === props.length) emit("complete")
}
function onInput(e: Event, i: number) {
  const typed = (e.target as HTMLInputElement).value.replace(/\D/g, "")
  ;(e.target as HTMLInputElement).value = digit(i)
  if (!typed) return
  const next = model.value.slice(0, i) + typed + model.value.slice(i + 1)
  set(next, i + typed.length)
}
function onKey(e: KeyboardEvent, i: number) {
  if (e.key === "Backspace" && !digit(i) && i > 0) {
    e.preventDefault()
    set(model.value.slice(0, i - 1) + model.value.slice(i), i - 1)
  } else if (e.key === "ArrowLeft" && i > 0) boxes.value[i - 1]?.focus()
  else if (e.key === "ArrowRight" && i < props.length - 1) boxes.value[i + 1]?.focus()
}
function onPaste(e: ClipboardEvent) {
  e.preventDefault()
  const text = (e.clipboardData?.getData("text") ?? "").replace(/\D/g, "")
  if (text) set(text, text.length)
}
</script>

<template>
  <div class="flex flex-col gap-1.5">
    <span :id="id + '-label'" class="text-[13px] font-semibold text-text">{{ label }}</span>
    <div role="group" :aria-labelledby="id + '-label'" class="flex gap-2" @paste="onPaste">
      <input v-for="(_, i) in length" :id="i === 0 ? id : undefined" :key="i" :ref="(el) => { if (el) boxes[i] = el as HTMLInputElement }"
        :value="digit(i)" inputmode="numeric" autocomplete="one-time-code" maxlength="1" :aria-label="`Digit ${i + 1}`"
        :aria-invalid="!!error || undefined" class="control !w-11 px-0 text-center text-[18px] font-semibold" @input="onInput($event, i)" @keydown="onKey($event, i)" @focus="($event.target as HTMLInputElement).select()">
    </div>
    <p v-if="error" class="m-0 text-xs text-bad" role="alert">{{ error }}</p>
  </div>
</template>
