<!-- Тост из макета (#toast). Кнопки «Отменить» нет — её заменило подтверждение удаления (решение 21). -->
<script setup lang="ts">
import { toastState } from "../lib/overlay";
</script>

<template>
  <div :class="['toast', { show: toastState.show }]" role="status" aria-live="polite"><span>{{ toastState.text }}</span></div>
</template>
