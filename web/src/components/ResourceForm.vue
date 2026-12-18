<script setup lang="ts">
import Field from "@/components/Field.vue"
import Select from "@/components/Select.vue"
import type { FieldDef } from "@/lib/resources"

defineProps<{ fields: FieldDef[]; creating: boolean }>()
const values = defineModel<Record<string, string | number | boolean>>({ required: true })
</script>

<template>
  <form class="flex flex-col gap-4" @submit.prevent>
    <template v-for="f in fields" :key="f.key">
      <template v-if="!f.createOnly || creating">
        <div v-if="f.kind === 'choice'" class="flex flex-col gap-1.5">
          <label :for="'f-' + f.key" class="text-[13px] font-semibold text-text">{{ f.label }}</label>
          <Select v-model="values[f.key] as string" :id="'f-' + f.key" :options="(f.options ?? []).map((o) => ({ label: o, value: o }))" />
          <p v-if="f.hint" class="m-0 text-xs text-muted">{{ f.hint }}</p>
        </div>
        <label v-else-if="f.kind === 'bool'" class="flex items-center gap-2 text-[14px] text-text">
          <input v-model="values[f.key]" type="checkbox" class="check" /> {{ f.label }}
        </label>
        <div v-else-if="f.kind === 'number'" class="flex flex-col gap-1.5">
          <label :for="'f-' + f.key" class="text-[13px] font-semibold text-text">{{ f.label }}</label>
          <input :id="'f-' + f.key" v-model.number="values[f.key]" type="number" inputmode="numeric" class="control">
          <p v-if="f.hint" class="m-0 text-xs text-muted">{{ f.hint }}</p>
        </div>
        <div v-else-if="f.kind === 'lines'" class="flex flex-col gap-1.5">
          <label :for="'f-' + f.key" class="text-[13px] font-semibold text-text">{{ f.label }}</label>
          <textarea :id="'f-' + f.key" v-model="values[f.key] as string" rows="5" class="control" />
          <p v-if="f.hint" class="m-0 text-xs text-muted">{{ f.hint }}</p>
        </div>
        <Field v-else v-model="values[f.key] as string" :id="'f-' + f.key" :label="f.label" :type="f.kind === 'password' ? 'password' : 'text'" :hint="f.hint" />
      </template>
    </template>
  </form>
</template>
