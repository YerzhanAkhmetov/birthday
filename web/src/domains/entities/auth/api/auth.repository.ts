import type { IMeDTO, ITwoFactorDTO } from 'shared/model/auth.dto';
import { api } from 'shared/api/http';

// Единственное место, где живут URL-ы /auth/*. Бизнес-логики, записи в store и тостов здесь нет.
// silent401: на экранах входа 401 — это «неверный пароль», а не «сессия кончилась» (не уводим на вход).
export class AuthRepository {
  static readMe() {
    return api<IMeDTO>('GET', '/auth/me', undefined, { silent401: true });
  }

  // Вошли → me; админ на новом устройстве → me.two_factor_id (cookie ещё нет, ждём «Это я»).
  static login(login: string, password: string) {
    return api<IMeDTO>('POST', '/auth/login', { login, password }, { silent401: true });
  }

  // Ответил ли админ в Telegram. ok → cookie поставлена, в ответе me.
  static readTwoFactor(id: string) {
    return api<ITwoFactorDTO>('GET', `/auth/2fa/${encodeURIComponent(id)}`, undefined, { silent401: true });
  }

  // «Забыли пароль?» (шаг 12а-1): код в Telegram — только админу. Ответ всегда пустой, что бы ни ввели.
  static createReset(login: string) {
    return api<void>('POST', '/auth/reset', { login }, { silent401: true });
  }

  // Код + новый пароль. Сессию не выдаёт: дальше обычный вход (админу — с «Это я»).
  static confirmReset(login: string, code: string, newPassword: string) {
    return api<void>('POST', '/auth/reset/confirm', { login, code, new_password: newPassword }, { silent401: true });
  }

  static updatePassword(currentPassword: string, newPassword: string) {
    return api<void>('POST', '/auth/password', { current_password: currentPassword, new_password: newPassword });
  }

  static logout() {
    return api<void>('POST', '/auth/logout', {}, { silent401: true });
  }
}
