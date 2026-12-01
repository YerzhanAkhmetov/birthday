import { ApiError } from 'shared/api/http';
import { useAuthStoreOutside } from 'shared/stores/auth.store';
import { AuthRepository } from '../api/auth.repository';

// Сессия: кто вошёл и выход. Обычные функции, не composable — их зовут guard и шапка вне setup().
// Без Executor: ошибку загрузки не показываем тостом, а отдаём роутеру (как было в legacy/lib/session.ts).

// loadSession — при старте и после изменений себя: cookie есть и живая → me, иначе null.
export async function loadSession(): Promise<void> {
  const auth = useAuthStoreOutside();
  try {
    auth.me = await AuthRepository.readMe();
  } catch (e) {
    if (!(e instanceof ApiError) || e.status !== 401)
      throw e;
    auth.me = null;
  } finally {
    auth.loaded = true;
  }
}

// logout — даже если запрос упал, локально считаем, что вышли.
export async function logout(): Promise<void> {
  const auth = useAuthStoreOutside();
  try {
    await AuthRepository.logout();
  } finally {
    auth.me = null;
  }
}
