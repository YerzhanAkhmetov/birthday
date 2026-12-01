<!-- Поле пароля с кнопкой «Показать / Скрыть» (глаз). id, class, autocomplete и т.п. уходят в сам input. -->
<template>
  <div class="pw-field">
    <input
      ref="el"
      v-bind="$attrs"
      v-model="model"
      :type="shown ? 'text' : 'password'"
      autocapitalize="none"
      spellcheck="false"
    >
    <!-- mousedown.prevent: мышью фокус остаётся в поле; с клавиатуры кнопка доступна по Tab -->
    <button
      type="button"
      class="pw-eye"
      :aria-label="shown ? 'Скрыть пароль' : 'Показать пароль'"
      :title="shown ? 'Скрыть пароль' : 'Показать пароль'"
      :aria-pressed="shown"
      @mousedown.prevent
      @click="shown = !shown"
    >
      <svg class="i"><use :href="shown ? '#i-eye-off' : '#i-eye'" /></svg>
    </button>
  </div>
</template>

<script setup lang="ts">
import { ref } from 'vue';

defineOptions({ inheritAttrs: false });
const model = defineModel<string>({ required: true });
const shown = ref(false);
const el = ref<HTMLInputElement>();
defineExpose({
  focus: () => el.value?.focus(),
});
</script>

<style scoped>
.pw-field { position: relative }
.pw-field input { padding-right: 46px }
.pw-eye {
  position: absolute; top: 50%; right: 4px; transform: translateY(-50%);
  width: 38px; height: 38px; display: grid; place-items: center;
  border: 0; border-radius: var(--r-sm); background: transparent; color: var(--muted); cursor: pointer;
}
.pw-eye:hover { color: var(--ink) }
.pw-eye:focus-visible { outline: none; box-shadow: var(--focus); color: var(--ink) }
</style>
