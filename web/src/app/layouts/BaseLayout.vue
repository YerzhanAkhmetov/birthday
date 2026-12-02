<!-- Приложение после входа: шапка + экран. Профиль открывается по аватару в шапке — с любой вкладки. -->
<template>
  <!-- после выхода me = null раньше, чем уйдёт маршрут — не рисуем шапку без пользователя -->
  <template v-if="auth.me">
    <AppHeader @profile="profileOpen = true" />
    <main>
      <div
        v-if="needTg"
        class="tfa-banner"
        role="alert"
      >
        <span>🔐 Подключите Telegram: без него {{ auth.me.two_factor_on ? "не работает подтверждение входа (2FA) и " : "" }}не восстановить забытый пароль.</span>
        <button
          class="btn btn-primary"
          type="button"
          @click="profileOpen = true"
        >Подключить</button>
      </div>
      <RouterView />
    </main>
    <ProfileDrawer :open="profileOpen" @close="profileOpen = false" />
    <ConfirmDialog />
    <AppToast />
  </template>
</template>

<script setup lang="ts">
import { AppHeader } from 'domains/widgets/app-header';
// профиль ещё старый — переезжает в features/profile на шаге Ф6б
import ProfileDrawer from 'legacy/components/ProfileDrawer.vue';
import { useAuthStore } from 'shared/stores/auth.store';
import AppToast from 'shared/ui/AppToast.vue';
import ConfirmDialog from 'shared/ui/ConfirmDialog.vue';
import { computed, shallowRef, watchEffect } from 'vue';

const auth = useAuthStore();

const profileOpen = shallowRef(false);

// админ без Telegram: вход пускаем, но просим подключить — без него нет 2FA (решение 26)
// и не восстановить забытый пароль (шаг 12а-1)
const needTg = computed(() => {
  const me = auth.me;
  return !!me && me.role === 'admin' && me.bot_enabled && !me.tg_linked;
});

// роль на <body> — по ней CSS макета прячет «need-edit» / «need-admin»
watchEffect(() => {
  if (auth.me)
    document.body.dataset.role = auth.me.role;
});
</script>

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
