import type { IChatListDTO, IChatSaveDTO } from '../model/chat.dto';
import { api, listQuery } from 'shared/api/http';

// Единственное место, где живут URL-ы /chat*. Бизнес-логики, записи в store и тостов здесь нет.
// Вкладка «Чаты» — только админ; права проверяет бэкенд.
export class ChatRepository {
  static fetchChats() {
    return api<IChatListDTO>('GET', `/chat${listQuery({ 'list_params.sort': 'id' })}`);
  }

  static createChat(body: IChatSaveDTO) {
    return api<void>('POST', '/chat', body);
  }

  static updateChat(id: number, body: IChatSaveDTO) {
    return api<void>('PUT', `/chat/${id}`, body);
  }

  static deleteChat(id: number) {
    return api<void>('DELETE', `/chat/${id}`);
  }

  // Тестовое сообщение в чат (не чаще раза в 10 с на чат). Дошло — ошибка с карточки стирается.
  static testChat(id: number) {
    return api<void>('POST', `/chat/${id}/test`, {});
  }

  // Получатели заменяются целиком.
  static updateRecipients(id: number, personIds: number[]) {
    return api<void>('PUT', `/chat/${id}/recipients`, { person_ids: personIds });
  }
}
