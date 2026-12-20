<script setup lang="ts">
import Checkbox from "@/components/Checkbox.vue"
import Field from "@/components/Field.vue"
import FormField from "@/components/FormField.vue"
import Select from "@/components/Select.vue"
import Textarea from "@/components/Textarea.vue"
import { ref, watch } from "vue"

import type { FieldDef } from "@/lib/resources"

const props = defineProps<{ fields: FieldDef[]; creating: boolean }>()
const values = defineModel<Record<string, string | number | boolean>>({ required: true })

// Options read from the API (e.g. the IP lists), loaded when the form opens.
const loaded = ref<Record<string, string[]>>({})
watch(() => props.fields, async (fields) => {
  for (const f of fields) {
    if (f.optionsFrom) {
      try { loaded.value[f.key] = await f.optionsFrom() } catch { loaded.value[f.key] = [] }
    }
  }
}, { immediate: true })
function choices(f: FieldDef) {
  if (!f.optionsFrom) return (f.options ?? []).map((o) => ({ label: o, value: o }))
  const names = loaded.value[f.key] ?? []
  const cur = String(values.value[f.key] ?? "")
  const o = [{ label: f.noneLabel ?? "None", value: "" }, ...names.map((n) => ({ label: n, value: n }))]
  if (cur && !names.includes(cur)) o.push({ label: cur + " (missing)", value: cur })
  return o
}
</script>

<template>
  <form class="flex flex-col gap-4" @submit.prevent>
    <template v-for="f in fields" :key="f.key">
      <template v-if="!f.createOnly || creating">
        <Select v-if="f.kind === 'choice'" v-model="values[f.key] as string" :id="'f-' + f.key" :label="f.label" :hint="f.hint"
          :options="choices(f)" />
        <Checkbox v-else-if="f.kind === 'bool'" v-model="values[f.key] as boolean" :label="f.label" />
        <FormField v-else-if="f.kind === 'number'" :id="'f-' + f.key" :label="f.label" :hint="f.hint">
          <input :id="'f-' + f.key" v-model.number="values[f.key]" type="number" inputmode="numeric" class="control">
        </FormField>
        <Textarea v-else-if="f.kind === 'lines'" v-model="values[f.key] as string" :id="'f-' + f.key" :label="f.label" :hint="f.hint" />
        <Field v-else v-model="values[f.key] as string" :id="'f-' + f.key" :label="f.label" :type="f.kind === 'password' ? 'password' : 'text'" :hint="f.hint" />
      </template>
    </template>
  </form>
</template>
