import type { ExecutorResult } from 'shared/api/executor';
import type { IChatListDTO } from './chat.dto';
import { storeToRefs } from 'pinia';
import { Executor } from 'shared/api/executor';
import { useLoading } from 'shared/lib/composables/useLoading';
import { ChatRepository } from '../api/chat.repository';
import { toChat } from './chat.dto';
import { useChatStore } from './chat.store';

// Сервис сущности — чтение: запрос через Executor, состояние запроса, запись в store.
// Изменения (сохранить, «Тест», получатели, удалить) — в сервисах фич chat-edit, chat-actions, recipients.
export function useChatService() {
  const loadingState = useLoading();
  const chatStore = useChatStore();
  const { chats, loaded } = storeToRefs(chatStore);

  // fetchChats — ignoreError: экран сам покажет ошибку загрузки с кнопкой «Попробовать ещё раз».
  async function fetchChats(options: { ignoreError?: boolean } = {}): Promise<ExecutorResult<IChatListDTO>> {
    return Executor.run({
      request: ChatRepository.fetchChats(),
      loadingState,
      ignoreError: options.ignoreError,
      onResult(data) {
        chats.value = data.results.map(toChat);
        loaded.value = true;
      },
    });
  }

  return {
    chats,
    loaded,
    findChat: chatStore.findChat,
    isLoading: loadingState.isLoading,
    fetchChats,
  };
}
