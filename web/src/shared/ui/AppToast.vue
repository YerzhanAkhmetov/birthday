<!-- Тост из макета (#toast). Кнопки «Отменить» нет — её заменило подтверждение удаления (решение 21). -->
<template>
  <div
    class="toast"
    :class="[{ show: toastState.show }]"
    role="status"
    aria-live="polite"
  ><span>{{ toastState.text }}</span></div>
</template>

<script setup lang="ts">
import { toastState } from 'shared/lib/overlay';
</script>
