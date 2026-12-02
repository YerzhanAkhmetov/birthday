import type { IChat } from 'domains/entities/chat';
import { ChatRepository, useChatService } from 'domains/entities/chat';
import { Executor } from 'shared/api/executor';
import { useLoading } from 'shared/lib/composables/useLoading';
import { askDelete, toast } from 'shared/lib/overlay';
import { shallowRef } from 'vue';

// Какие чаты сейчас отправляют тест — общее для всех карточек (кнопка «Отправляем…»).
const testing = shallowRef(new Set<number>());

function setTesting(id: number, on: boolean) {
  const next = new Set(testing.value);
  if (on)
    next.add(id);
  else
    next.delete(id);
  testing.value = next;
}

// useChatActions — кнопки на карточке чата: «Тест» / «Проверить» (решение 27) и удалить.
// Ошибку показывает Executor тостом (в т.ч. «подождите 10 секунд»); после изменения чаты перечитываем.
export function useChatActions() {
  const loadingState = useLoading();
  const { findChat, fetchChats } = useChatService();

  const isTesting = (id: number) => testing.value.has(id);

  // Как в макете: «Отправляем…», потом тост. Дошло — ошибка с карточки стирается (перечитали чаты).
  async function runTest(chat: IChat): Promise<boolean> {
    setTesting(chat.id, true);
    const result = await Executor.run({
      request: ChatRepository.testChat(chat.id),
      loadingState,
    });
    if (result.ok) {
      await fetchChats();
      toast(`Тест доставлен в «${chat.name}»`);
    }
    setTesting(chat.id, false);
    return result.ok;
  }

  // Решение 21: удаление — только после подтверждения. Тексты — из макета.
  async function removeChat(id: number): Promise<boolean> {
    const c = findChat(id);
    if (!c)
      return false;
    const confirmed = await askDelete(`Удалить чат «${c.name}»?`, 'Бот перестанет слать поздравления в этот чат. Сам чат в Telegram останется.');
    if (!confirmed)
      return false;
    const result = await Executor.run({
      request: ChatRepository.deleteChat(id),
      loadingState,
    });
    if (!result.ok)
      return false;
    await fetchChats();
    toast(`Чат «${c.name}» удалён`);
    return true;
  }

  return {
    isLoading: loadingState.isLoading,
    isTesting,
    runTest,
    removeChat,
  };
}
