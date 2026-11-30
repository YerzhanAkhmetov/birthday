<!-- Переключатель день/ночь из макета -->
<script setup lang="ts">
import { night, toggleTheme } from "../lib/theme";

defineProps<{ extraClass?: string }>();
</script>

<template>
  <button
    :class="['theme-toggle', extraClass]"
    type="button"
    :aria-label="night ? 'Включить светлую тему' : 'Включить тёмную тему'"
    :title="night ? 'Включить светлую тему' : 'Включить тёмную тему'"
    @click="toggleTheme"
  >
    <span class="theme-icon" aria-hidden="true">{{ night ? "☀" : "☾" }}</span><span class="theme-word">{{ night ? "День" : "Ночь" }}</span>
  </button>
</template>
