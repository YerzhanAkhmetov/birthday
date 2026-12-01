<!-- Карточка экранов входа (#login в макете): картинка слева, форма — в слот. Разметка та же, что была в каждом экране. -->
<template>
  <div class="login">
    <div class="panel login-card">
      <LoginArt />
      <slot />
    </div>
  </div>
</template>

<script setup lang="ts">
import LoginArt from './LoginArt.vue';
</script>
