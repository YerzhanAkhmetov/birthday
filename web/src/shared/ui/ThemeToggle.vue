<!-- Переключатель день/ночь из макета -->
<template>
  <button
    class="theme-toggle"
    :class="[extraClass]"
    type="button"
    :aria-label="night ? 'Включить светлую тему' : 'Включить тёмную тему'"
    :title="night ? 'Включить светлую тему' : 'Включить тёмную тему'"
    @click="toggleTheme"
  >
    <span class="theme-icon" aria-hidden="true">{{ night ? "☀" : "☾" }}</span><span class="theme-word">{{ night ? "День" : "Ночь" }}</span>
  </button>
</template>

<script setup lang="ts">
import { night, toggleTheme } from 'shared/lib/theme';

defineProps<{ extraClass?: string }>();
</script>
