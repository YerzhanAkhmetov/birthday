<!-- Семьи «таблетками» + «Новая семья → Создать» (решение 10). Общий для окна человека и вкладки «Добавить».
     Новая семья создаётся на сервере сразу и тут же выбирается; то же название вернёт существующую. -->
<template>
  <div
    class="chips"
    role="group"
    :aria-labelledby="labelledby"
  >
    <button
      v-for="(f, i) in families"
      :key="f.id"
      type="button"
      class="chip"
      :style="colorVars(FAM_COLOR[i % 4])"
      :aria-pressed="modelValue.includes(f.id)"
      @click="toggle(f.id)"
    >
      <svg class="i"><use href="#i-check" /></svg>{{ f.name }}
    </button>
  </div>
  <div class="new-family">
    <input
      ref="input"
      v-model="name"
      placeholder="Новая семья, например «Байсеитовы»"
      aria-label="Название новой семьи"
      maxlength="100"
      @keydown.enter.prevent="add"
    >
    <button
      type="button"
      class="btn"
      @click="add"
    >Создать</button>
  </div>
  <slot />
  <div v-if="err" class="err-text">{{ err }}</div>
</template>

<script setup lang="ts">
import { FAM_COLOR, usePersonService } from 'domains/entities/person';
import { colorVars } from 'shared/lib/ui';
import { shallowRef, useTemplateRef } from 'vue';
import { useFamilyPick } from '../model/use-family-pick';

const props = defineProps<{ modelValue: number[]; labelledby: string }>();
const emit = defineEmits<{ 'update:modelValue': [v: number[]] }>();

const { families } = usePersonService();
const { addFamily } = useFamilyPick();

const name = shallowRef('');
const err = shallowRef('');
const input = useTemplateRef<HTMLInputElement>('input');

function toggle(id: number) {
  const v = props.modelValue;
  emit('update:modelValue', v.includes(id)
    ? v.filter(x => x !== id)
    : [...v, id]);
}

async function add() {
  const n = name.value.trim().replace(/^семья\s+/i, '');
  err.value = '';
  if (!n)
    return input.value?.focus();
  const result = await addFamily(n);
  if (!result.ok) {
    err.value = result.error;
    return;
  }
  if (!props.modelValue.includes(result.id))
    emit('update:modelValue', [...props.modelValue, result.id]);
  name.value = '';
}

defineExpose({
  reset: () => {
    name.value = '';
    err.value = '';
  },
});
</script>
