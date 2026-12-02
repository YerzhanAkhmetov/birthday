<!-- Шапка из макета: бренд, вкладки (по роли), тема, профиль (аватар), выход. -->
<template>
  <header>
    <div class="bar">
      <div class="brand">
        <svg class="i" aria-hidden="true"><use href="#i-cake" /></svg>
        <span class="display">Дни рождения</span>
      </div>
      <div
        class="tabs"
        role="tablist"
        aria-label="Разделы"
      >
        <button
          v-for="t in tabs"
          :key="t.name"
          class="tab"
          role="tab"
          :aria-selected="route.name === t.name"
          :data-tab="t.name"
          @click="router.push({ name: t.name })"
        >
          <svg class="i"><use :href="`#i-${t.icon}`" /></svg>{{ t.title }}
        </button>
      </div>
      <div class="spacer" />
      <div class="user-box">
        <ThemeToggle />
        <button
          type="button"
          class="whoami"
          :style="colorVars(ROLE_COLOR[me.role])"
          :title="whoTitle"
          :aria-label="`Мой профиль: ${me.display_name}, ${ROLE[me.role]}`"
          @click="emit('profile', $event.currentTarget as HTMLElement)"
        >
          <div class="avatar">
            <img
              v-if="ava"
              :src="ava"
              alt=""
            >
            <template v-else>{{ initials(me.display_name) }}</template>
          </div>
        </button>
        <button
          class="btn btn-ghost btn-icon"
          aria-label="Выйти"
          title="Выйти"
          @click="onLogout"
        >
          <svg class="i"><use href="#i-logout" /></svg>
        </button>
      </div>
    </div>
  </header>
</template>

<script setup lang="ts">
import type { IMeDTO } from 'shared/model/auth.dto';
import { logout } from 'domains/entities/auth';
import { PageName } from 'shared/lib/types/app/pages';
import { avatarUrl, colorVars, initials, ROLE, ROLE_COLOR } from 'shared/lib/ui';
import { useAuthStore } from 'shared/stores/auth.store';
import ThemeToggle from 'shared/ui/ThemeToggle.vue';
import { computed } from 'vue';
import { useRoute, useRouter } from 'vue-router';

// profile — открыть «Мой профиль» (окно открывает layout)
const emit = defineEmits<{ profile: [trigger: HTMLElement] }>();

const route = useRoute();
const router = useRouter();
const auth = useAuthStore();

const tabs = computed(() =>
  [
    {
      name: PageName.CALENDAR_PAGE,
      icon: 'calendar',
      title: 'Календарь',
      show: true,
    },
    {
      name: PageName.PEOPLE_PAGE,
      icon: 'users',
      title: 'Люди',
      show: true,
    },
    {
      name: PageName.ADD_PAGE,
      icon: 'plus',
      title: 'Добавить',
      show: true,
    },
    {
      name: PageName.CHATS_PAGE,
      icon: 'chat',
      title: 'Чаты',
      show: auth.isAdmin,
    },
    {
      name: PageName.USERS_PAGE,
      icon: 'shield',
      title: 'Пользователи',
      show: auth.isAdmin,
    },
  ].filter(t => t.show),
);

// шапку рисуют только при вошедшем (layout проверяет me)
const me = computed(() => auth.me as IMeDTO);
const ava = computed(() => avatarUrl(me.value.id, me.value.avatar_version));
const whoTitle = computed(() => `${me.value.display_name} — ${ROLE[me.value.role]}`);

async function onLogout() {
  await logout();
  router.push({ name: PageName.LOGIN_PAGE });
}
</script>
