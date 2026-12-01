import type { Nullable } from 'shared/lib/types/app/app';
import type { IUser } from './user.dto';
import { defineStore } from 'pinia';
import { shallowRef } from 'vue';

const STORE_ID = 'user';

// Список пользователей. Запросы делает сервис, а не store. Массив заменяется целиком — shallowRef.
export const useUserStore = defineStore(STORE_ID, () => {
  const users = shallowRef<IUser[]>([]);
  const loaded = shallowRef(false); // уже загружали — при возврате на вкладку таблица видна сразу

  function findUser(id: Nullable<number>): IUser | undefined {
    return id
      ? users.value.find(u => u.id === id)
      : undefined;
  }

  return { users, loaded, findUser };
});
