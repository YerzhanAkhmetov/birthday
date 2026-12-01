<!-- Семьи «таблетками» + «Новая семья → Создать» (решение 10). Общий для окна человека и вкладки «Добавить».
     Новая семья создаётся на сервере сразу и тут же выбирается; то же название вернёт существующую. -->
<script setup lang="ts">
import { ref } from "vue";
import { FAM_COLOR, createFamily, store } from "legacy/lib/data";
import { commonError, fieldError } from "shared/lib/errors";
import { colorVars } from "shared/lib/ui";

const props = defineProps<{ modelValue: number[]; labelledby: string }>();
const emit = defineEmits<{ "update:modelValue": [v: number[]] }>();

const name = ref("");
const err = ref("");
const input = ref<HTMLInputElement>();

function toggle(id: number) {
  const v = props.modelValue;
  emit("update:modelValue", v.includes(id) ? v.filter((x) => x !== id) : [...v, id]);
}

async function add() {
  const n = name.value.trim().replace(/^семья\s+/i, "");
  err.value = "";
  if (!n) return input.value?.focus();
  try {
    const id = await createFamily(n);
    if (!props.modelValue.includes(id)) emit("update:modelValue", [...props.modelValue, id]);
    name.value = "";
  } catch (e) {
    err.value = fieldError(e, "name") || commonError(e);
  }
}

defineExpose({ reset: () => ((name.value = ""), (err.value = "")) });
</script>

<template>
  <div class="chips" role="group" :aria-labelledby="labelledby">
    <button
      v-for="(f, i) in store.families"
      :key="f.id"
      type="button"
      class="chip"
      :style="colorVars(FAM_COLOR[i % 4])"
      :aria-pressed="modelValue.includes(+f.id)"
      @click="toggle(+f.id)"
    >
      <svg class="i"><use href="#i-check" /></svg>{{ f.name }}
    </button>
  </div>
  <div class="new-family">
    <input ref="input" v-model="name" placeholder="Новая семья, например «Байсеитовы»" aria-label="Название новой семьи" maxlength="100" @keydown.enter.prevent="add" />
    <button type="button" class="btn" @click="add">Создать</button>
  </div>
  <slot />
  <div v-if="err" class="err-text">{{ err }}</div>
</template>
