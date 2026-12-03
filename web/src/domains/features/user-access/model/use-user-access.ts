import type { IUser } from 'domains/entities/user';
import type { Role } from 'shared/model/auth.dto';
import { UserRepository, useUserService } from 'domains/entities/user';
import { Executor } from 'shared/api/executor';
import { useLoading } from 'shared/lib/composables/useLoading';
import { askDelete, toast } from 'shared/lib/overlay';
import { ROLE } from 'shared/lib/ui';

// useUserAccess — быстрые действия в таблице пользователей: роль, «Вход разрешён», удалить.
// Ошибку показывает Executor тостом; после изменения список перечитываем (как было до переноса на FSD).
export function useUserAccess() {
  const loadingState = useLoading();
  const { fetchUsers } = useUserService();

  async function setRole(user: IUser, role: Role): Promise<boolean> {
    const result = await Executor.run({
      request: UserRepository.updateUser(user.id, { role }),
      loadingState,
    });
    if (!result.ok)
      return false;
    await fetchUsers();
    toast(`${user.name}: роль «${ROLE[role]}»`);
    return true;
  }

  // setActive — false: не получилось, переключатель надо вернуть назад.
  async function setActive(user: IUser, active: boolean): Promise<boolean> {
    const result = await Executor.run({
      request: UserRepository.updateUser(user.id, { active }),
      loadingState,
    });
    if (!result.ok)
      return false;
    await fetchUsers();
    toast(active
      ? `${user.name} снова может входить`
      : `${user.name} больше не может войти`);
    return true;
  }

  // Решение 21: удаление — только после подтверждения. Тексты — из макета.
  async function removeUser(user: IUser): Promise<boolean> {
    const confirmed = await askDelete(
      `Удалить пользователя «${user.name}»?`,
      'Он больше не сможет войти. Его запись в календаре останется, а личный список друзей и коллег удалится. Чтобы закрыть доступ на время, лучше выключить «Вход разрешён».',
    );
    if (!confirmed)
      return false;
    const result = await Executor.run({
      request: UserRepository.deleteUser(user.id),
      loadingState,
    });
    if (!result.ok)
      return false;
    await fetchUsers();
    toast(`Пользователь ${user.name} удалён`);
    return true;
  }

  return {
    isLoading: loadingState.isLoading,
    setRole,
    setActive,
    removeUser,
  };
}
