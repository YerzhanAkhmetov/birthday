import { PersonRepository, usePersonService } from 'domains/entities/person';
import { Executor } from 'shared/api/executor';
import { useLoading } from 'shared/lib/composables/useLoading';
import { askDelete, toast } from 'shared/lib/overlay';
import { plural } from 'shared/lib/ui';

// usePersonRemove — удалить родственника (только админ; проверяет бэкенд). Из окна и из таблицы «Списком».
export function usePersonRemove() {
  const loadingState = useLoading();
  const { people, findPerson, fetchAll } = usePersonService();

  // Решение 21: только после подтверждения. Тексты — из макета.
  async function removePerson(id: number): Promise<boolean> {
    const p = findPerson(id);
    if (!p)
      return false;
    const n = people.value.filter(x => x.linkKind && x.linkTo === id).length;
    const linked = n
      ? `, связи на него у ${n} ${plural(n, 'человека', 'человек', 'человек')} снимутся`
      : '';
    const confirmed = await askDelete(
      `Удалить «${p.name}»?`,
      `Человек пропадёт из календаря и из получателей чатов${linked}. Отменить будет нельзя.`,
    );
    if (!confirmed)
      return false;
    const result = await Executor.run({
      request: PersonRepository.deletePerson(id),
      loadingState,
    });
    if (!result.ok)
      return false;
    await fetchAll();
    toast(`${p.name} — удалено`);
    return true;
  }

  return {
    isLoading: loadingState.isLoading,
    removePerson,
  };
}
