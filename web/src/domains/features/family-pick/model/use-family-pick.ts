import { PersonRepository, usePersonService } from 'domains/entities/person';
import { Executor } from 'shared/api/executor';
import { useLoading } from 'shared/lib/composables/useLoading';
import { commonError, fieldError } from 'shared/lib/errors';
import { askDelete, toast } from 'shared/lib/overlay';

export type AddFamilyResult = { ok: true; id: number } | { ok: false; error: string };

// useFamilyPick — семьи: создать (из «Новая семья → Создать») и удалить (с карточки семьи, только админ).
export function useFamilyPick() {
  const loadingState = useLoading();
  const { people, famName, fetchAll } = usePersonService();

  // addFamily — то же название вернёт уже существующую семью. Ошибка — текстом для показа под полем.
  async function addFamily(name: string): Promise<AddFamilyResult> {
    const result = await Executor.run({
      request: PersonRepository.createFamily(name),
      loadingState,
      ignoreError: true,
    });
    if (!result.ok)
      return { ok: false, error: fieldError(result.error, 'name') || commonError(result.error) };
    await fetchAll();
    return { ok: true, id: +result.data.id };
  }

  // Решение 21: удаление — только после подтверждения. Люди остаются, пропадает только группа.
  async function removeFamily(id: number): Promise<boolean> {
    const name = famName(id);
    const n = people.value.filter(p => p.fams.includes(id)).length;
    const confirmed = await askDelete(`Удалить семью «${name}»?`, `Люди (${n}) останутся в календаре — пропадёт только группа.`);
    if (!confirmed)
      return false;
    const result = await Executor.run({
      request: PersonRepository.deleteFamily(id),
      loadingState,
    });
    if (!result.ok)
      return false;
    await fetchAll();
    toast(`Семья ${name} удалена, люди остались`);
    return true;
  }

  return {
    isLoading: loadingState.isLoading,
    addFamily,
    removeFamily,
  };
}
