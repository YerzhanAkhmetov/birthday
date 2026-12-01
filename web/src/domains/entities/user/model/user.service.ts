import type { ExecutorResult } from 'shared/api/executor';
import type { IUserListDTO } from './user.dto';
import { storeToRefs } from 'pinia';
import { Executor } from 'shared/api/executor';
import { useLoading } from 'shared/lib/composables/useLoading';
import { useAuthStore } from 'shared/stores/auth.store';
import { UserRepository } from '../api/user.repository';
import { toUser } from './user.dto';
import { useUserStore } from './user.store';

// Сервис сущности — чтение: запрос через Executor, состояние запроса, запись в store.
// Изменения (создать, роль, вход, удалить) — в сервисах фич user-edit и user-access.
export function useUserService() {
  const loadingState = useLoading();
  const userStore = useUserStore();
  const { users, loaded } = storeToRefs(userStore);
  const auth = useAuthStore();

  // fetchUsers — ignoreError: экран сам покажет ошибку загрузки с кнопкой «Попробовать ещё раз».
  async function fetchUsers(options: { ignoreError?: boolean } = {}): Promise<ExecutorResult<IUserListDTO>> {
    return Executor.run({
      request: UserRepository.fetchUsers(),
      loadingState,
      ignoreError: options.ignoreError,
      onResult(data) {
        const meId = +(auth.me?.id ?? 0);
        users.value = data.results.map(u => toUser(u, meId));
        loaded.value = true;
      },
    });
  }

  return {
    users,
    loaded,
    findUser: userStore.findUser,
    isLoading: loadingState.isLoading,
    fetchUsers,
  };
}
