import { PersonRepository, usePersonService } from 'domains/entities/person';
import { Executor } from 'shared/api/executor';
import { useLoading } from 'shared/lib/composables/useLoading';
import { askDelete, toast } from 'shared/lib/overlay';

// useContactRemove — удалить своего друга / коллегу (только владелец). Из окна и из таблицы «Списком».
export function useContactRemove() {
  const loadingState = useLoading();
  const { findContact, fetchAll } = usePersonService();

  // Решение 21: только после подтверждения. Тексты — из макета.
  async function removeContact(id: number): Promise<boolean> {
    const c = findContact(id);
    if (!c)
      return false;
    const confirmed = await askDelete(
      `Удалить «${c.name}»?`,
      'Запись пропадёт из вашего календаря, напоминаний о ней в Telegram больше не будет. Отменить будет нельзя.',
    );
    if (!confirmed)
      return false;
    const result = await Executor.run({
      request: PersonRepository.deleteContact(id),
      loadingState,
    });
    if (!result.ok)
      return false;
    await fetchAll();
    toast(`${c.name} — удалено`);
    return true;
  }

  return {
    isLoading: loadingState.isLoading,
    removeContact,
  };
}
