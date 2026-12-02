import type { Nullable } from 'shared/lib/types/app/app';
import type { IChat } from './chat.dto';
import { defineStore } from 'pinia';
import { shallowRef } from 'vue';

const STORE_ID = 'chat';

// Чаты. Запросы делает сервис, а не store. Массив заменяется целиком — shallowRef.
export const useChatStore = defineStore(STORE_ID, () => {
  const chats = shallowRef<IChat[]>([]);
  const loaded = shallowRef(false); // уже загружали — при возврате на вкладку карточки видны сразу

  function findChat(id: Nullable<number>): IChat | undefined {
    return id
      ? chats.value.find(c => c.id === id)
      : undefined;
  }

  return { chats, loaded, findChat };
});
