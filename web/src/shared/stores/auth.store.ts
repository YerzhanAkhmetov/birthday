// Кто вошёл (решение 13): Pinia без сохранения в браузер — вход живёт в HttpOnly-cookie,
// после перезагрузки страницы me заново приходит с GET /api/auth/me.
import type { IMeDTO, Role } from 'shared/model/auth.dto';
import { store } from 'app/providers/store';
import { defineStore } from 'pinia';
import { computed, ref } from 'vue';

const STORE_ID = 'auth';

const ROLE_LEVEL: Record<Role, number> = { viewer: 1, editor: 2, admin: 3 };

export const useAuthStore = defineStore(STORE_ID, () => {
  const me = ref<IMeDTO | null>(null);
  const loaded = ref(false); // уже спросили бэкенд (до этого не знаем, вошёл ли)

  // Роль только прячет кнопки — права проверяет бэкенд в каждой ручке (раунд 5, п.9).
  const canEdit = computed(() => !!me.value && ROLE_LEVEL[me.value.role] >= ROLE_LEVEL.editor);
  const isAdmin = computed(() => me.value?.role === 'admin');

  return { me, loaded, canEdit, isAdmin };
});

// useAuthStoreOutside — вне setup() (guards, обработчик 401), как в шаблоне.
export function useAuthStoreOutside() {
  return useAuthStore(store);
}
