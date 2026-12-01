import type { IUserCreateDTO, IUserListDTO, IUserUpdateDTO } from '../model/user.dto';
import { api, listQuery } from 'shared/api/http';

// Единственное место, где живут URL-ы /user*. Бизнес-логики, записи в store и тостов здесь нет.
// Вкладка «Пользователи» — только админ; права проверяет бэкенд (решения 4, 26).
export class UserRepository {
  static fetchUsers() {
    return api<IUserListDTO>('GET', `/user${listQuery({ 'list_params.sort': 'id' })}`);
  }

  static createUser(body: IUserCreateDTO) {
    return api<void>('POST', '/user', body);
  }

  static updateUser(id: number, body: IUserUpdateDTO) {
    return api<void>('PUT', `/user/${id}`, body);
  }

  static deleteUser(id: number) {
    return api<void>('DELETE', `/user/${id}`);
  }

  // Снять блокировку входа (3 неверных пароля → 15 мин / 1 час) — для этого логина со всех IP.
  static deleteLock(id: number) {
    return api<void>('DELETE', `/user/${id}/lock`);
  }
}
