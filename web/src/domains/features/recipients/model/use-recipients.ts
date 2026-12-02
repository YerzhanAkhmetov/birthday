import type { Nullable } from 'shared/lib/types/app/app';
import type { Ref } from 'vue';
import { ChatRepository, useChatService } from 'domains/entities/chat';
import { usePersonService } from 'domains/entities/person';
import { Executor } from 'shared/api/executor';
import { useLoading } from 'shared/lib/composables/useLoading';
import { next } from 'shared/lib/dates';
import { toast } from 'shared/lib/overlay';
import { plural } from 'shared/lib/ui';
import { computed, shallowRef } from 'vue';

const humans = (n: number) => `${n} ${plural(n, 'человек', 'человека', 'человек')}`;

// useRecipients — окно «Кто получает» (решение 12): галочки, поиск, «Всех / Никого», «+ Семья …». Только админ.
export function useRecipients(chatId: Ref<Nullable<number>>) {
  const loadingState = useLoading();
  const { findChat, fetchChats } = useChatService();
  const { people, famName } = usePersonService();

  const picked = shallowRef<number[]>([]);
  const query = shallowRef('');
  const chat = computed(() => findChat(chatId.value));

  // reset — окно открыли: получатели — только те, кто есть в календаре (удалённых бэк уже убрал каскадом).
  function reset() {
    picked.value = (chat.value?.recips ?? []).filter(id => people.value.some(p => p.id === id));
    query.value = '';
  }

  // Люди по алфавиту, отфильтрованные поиском; рядом — ближайший день рождения
  const rows = computed(() => {
    const s = query.value.trim().toLowerCase();
    return [...people.value]
      .sort((a, b) => a.name.localeCompare(b.name, 'ru'))
      .filter(p => p.name.toLowerCase().includes(s))
      .map(p => ({
        ...p,
        n: next(p.date),
      }));
  });

  function toggle(id: number, on: boolean) {
    picked.value = on
      ? [
          ...new Set([...picked.value, id]),
        ]
      : picked.value.filter(x => x !== id);
  }

  function pickAll(on: boolean) {
    picked.value = on
      ? people.value.map(p => p.id)
      : [];
  }

  function pickFamily(familyId: number) {
    const ids = people.value.filter(p => p.fams.includes(familyId)).map(p => p.id);
    picked.value = [
      ...new Set([
        ...picked.value,
        ...ids,
      ]),
    ];
    toast(`Добавлена семья ${famName(familyId)}: ${humans(ids.length)}`);
  }

  // save — true: сохранили (окно можно закрыть). Ошибку показывает Executor тостом.
  async function save(): Promise<boolean> {
    const c = chat.value;
    if (!c)
      return false;
    const count = picked.value.length;
    const result = await Executor.run({
      request: ChatRepository.updateRecipients(c.id, picked.value),
      loadingState,
    });
    if (!result.ok)
      return false;
    await fetchChats();
    toast(`«${c.name}»: получают ${humans(count)}`);
    return true;
  }

  return {
    chat,
    picked,
    query,
    rows,
    isLoading: loadingState.isLoading,
    reset,
    toggle,
    pickAll,
    pickFamily,
    save,
  };
}
