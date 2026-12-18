<script setup lang="ts">
// Underline tabs. Arrow keys move between them; only the active panel is shown.
defineProps<{ tabs: { key: string; label: string }[] }>()
const active = defineModel<string>({ required: true })

function move(e: KeyboardEvent, keys: string[], i: number) {
  const step = e.key === "ArrowRight" ? 1 : e.key === "ArrowLeft" ? -1 : 0
  if (!step) return
  const next = keys[(i + step + keys.length) % keys.length]
  active.value = next
  ;(e.currentTarget as HTMLElement).parentElement?.querySelector<HTMLElement>(`[data-tab="${next}"]`)?.focus()
}
</script>

<template>
  <div>
    <div role="tablist" class="flex gap-6 border-b border-border">
      <button v-for="(t, i) in tabs" :id="'tab-' + t.key" :key="t.key" type="button" role="tab" :data-tab="t.key"
        :aria-selected="active === t.key" :aria-controls="'panel-' + t.key" :tabindex="active === t.key ? 0 : -1"
        class="-mb-px cursor-pointer border-0 border-b-2 bg-transparent px-1 pt-2 pb-3 text-[14px] font-semibold"
        :class="active === t.key ? 'border-accent text-accent-dark' : 'border-transparent text-muted hover:text-text'"
        @click="active = t.key" @keydown="move($event, tabs.map((x) => x.key), i)">
        {{ t.label }}
      </button>
    </div>
    <div v-for="t in tabs" v-show="active === t.key" :id="'panel-' + t.key" :key="t.key" role="tabpanel" :aria-labelledby="'tab-' + t.key" class="pt-4">
      <slot v-if="active === t.key" :name="t.key" />
    </div>
  </div>
</template>
