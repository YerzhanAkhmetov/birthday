<!-- Окно по центру из макета (.drawer + .scrim). Esc и клик по фону — закрыть;
     при открытии фокус в первое поле (или на кнопку в шапке), при закрытии — обратно на то, что его открыло. -->
<template>
  <Teleport to="body">
    <div
      class="scrim"
      :class="[{ open }]"
      @click="emit('close')"
    />
    <aside
      :id="id"
      ref="el"
      class="drawer"
      :class="[{ open }]"
      :style="vars"
      role="dialog"
      aria-modal="true"
      :aria-labelledby="labelledby"
      :inert="!open || undefined"
    >
      <slot />
    </aside>
  </Teleport>
</template>

<script setup lang="ts">
import { nextTick, onBeforeUnmount, ref, watch } from 'vue';

// vars — цвет окна (--c/--d из colorVars), как style у #contactDrawer в макете
const props = defineProps<{ open: boolean; labelledby: string; id?: string; vars?: Record<string, string> }>();
const emit = defineEmits<{ close: [] }>();
const el = ref<HTMLElement>();
let trigger: HTMLElement | null = null;

function onKey(e: KeyboardEvent) {
  if (e.key === 'Escape')
    emit('close');
}

watch(
  () => props.open,
  async (v) => {
    if (v) {
      trigger = document.activeElement as HTMLElement | null;
      document.addEventListener('keydown', onKey);
      await nextTick();
      setTimeout(() => ((el.value?.querySelector('input,textarea') ?? el.value?.querySelector('.drawer-head .btn')) as HTMLElement | null)?.focus(), 50);
    } else {
      document.removeEventListener('keydown', onKey);
      trigger?.focus?.();
      trigger = null;
    }
  },
);
onBeforeUnmount(() => document.removeEventListener('keydown', onKey));
</script>
