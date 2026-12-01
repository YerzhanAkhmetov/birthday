// Кто вошёл (решение 13): Pinia без сохранения в браузер — вход живёт в HttpOnly-cookie,
// после перезагрузки страницы me заново приходит с GET /api/auth/me.
import type { Me } from 'shared/model/auth.dto';
import { store } from 'app/providers/store';
import { defineStore } from 'pinia';
import { ref } from 'vue';

const STORE_ID = 'auth';

export const useAuthStore = defineStore(STORE_ID, () => {
  const me = ref<Me | null>(null);
  const loaded = ref(false); // уже спросили бэкенд (до этого не знаем, вошёл ли)
  return { me, loaded };
});

// useAuthStoreOutside — вне setup() (guards, обработчик 401), как в шаблоне.
export function useAuthStoreOutside() {
  return useAuthStore(store);
}
