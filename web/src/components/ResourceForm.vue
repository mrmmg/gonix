<script setup lang="ts">
import Checkbox from "@/components/Checkbox.vue"
import Field from "@/components/Field.vue"
import FormField from "@/components/FormField.vue"
import Select from "@/components/Select.vue"
import Textarea from "@/components/Textarea.vue"
import type { FieldDef } from "@/lib/resources"

defineProps<{ fields: FieldDef[]; creating: boolean }>()
const values = defineModel<Record<string, string | number | boolean>>({ required: true })
</script>

<template>
  <form class="flex flex-col gap-4" @submit.prevent>
    <template v-for="f in fields" :key="f.key">
      <template v-if="!f.createOnly || creating">
        <Select v-if="f.kind === 'choice'" v-model="values[f.key] as string" :id="'f-' + f.key" :label="f.label" :hint="f.hint"
          :options="(f.options ?? []).map((o) => ({ label: o, value: o }))" />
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
