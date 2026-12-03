import type { IMeDTO } from 'shared/model/auth.dto';
import type { IAvatarDTO, IMeUpdateDTO, ITelegramLinkDTO } from '../model/me.dto';
import { api } from 'shared/api/http';

// Единственное место, где живут URL-ы /me/* («Мой профиль», решение 39). Бизнес-логики и тостов здесь нет.
export class MeRepository {
  static updateMe(body: IMeUpdateDTO) {
    return api<IMeDTO>('PUT', '/me', body);
  }

  // data — base64 JPEG 256×256 (бэк всё равно пересоберёт)
  static updateAvatar(data: string) {
    return api<IAvatarDTO>('PUT', '/me/avatar', { data });
  }

  static deleteAvatar() {
    return api<void>('DELETE', '/me/avatar');
  }

  static createTelegramLink() {
    return api<ITelegramLinkDTO>('POST', '/me/telegram', {});
  }

  static deleteTelegram() {
    return api<void>('DELETE', '/me/telegram');
  }
}
