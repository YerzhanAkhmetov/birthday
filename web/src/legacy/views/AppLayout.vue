<!-- Приложение после входа: шапка + вкладка. Профиль открывается по аватару в шапке — с любой вкладки. -->
<script setup lang="ts">
import { computed, ref, watchEffect } from "vue";
import AppHeader from "legacy/components/AppHeader.vue";
import AppToast from "shared/ui/AppToast.vue";
import ConfirmDialog from "shared/ui/ConfirmDialog.vue";
import ProfileDrawer from "legacy/components/ProfileDrawer.vue";
import { session } from "legacy/lib/session";

const profileOpen = ref(false);

// админ без Telegram: вход пускаем, но просим подключить — без него нет 2FA (решение 26)
// и не восстановить забытый пароль (шаг 12а-1)
const needTg = computed(() => {
  const me = session.me;
  return !!me && me.role === "admin" && me.bot_enabled && !me.tg_linked;
});

// роль на <body> — по ней CSS макета прячет «need-edit» / «need-admin»
watchEffect(() => {
  if (session.me) document.body.dataset.role = session.me.role;
});
</script>

<template>
  <!-- после выхода session.me = null раньше, чем уйдёт маршрут — не рисуем шапку без пользователя -->
  <template v-if="session.me">
    <AppHeader @profile="profileOpen = true" />
    <main>
      <div v-if="needTg" class="tfa-banner" role="alert">
        <span>🔐 Подключите Telegram: без него {{ session.me.two_factor_on ? "не работает подтверждение входа (2FA) и " : "" }}не восстановить забытый пароль.</span>
        <button class="btn btn-primary" type="button" @click="profileOpen = true">Подключить</button>
      </div>
      <RouterView />
    </main>
    <ProfileDrawer :open="profileOpen" @close="profileOpen = false" />
    <ConfirmDialog />
    <AppToast />
  </template>
</template>

<style scoped>
.tfa-banner {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  justify-content: space-between;
  gap: 10px 16px;
  margin: 0 0 16px;
  padding: 12px 16px;
  border-radius: var(--r);
  background: var(--danger-soft);
  color: var(--ink);
}
</style>
