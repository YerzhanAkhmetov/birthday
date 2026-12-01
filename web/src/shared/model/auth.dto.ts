// Ответы API (protojson: int64 приходят строкой — переводим в number в api/*.ts при необходимости).

export type Role = 'viewer' | 'editor' | 'admin';

export interface IMeDTO {
  id: string;
  display_name: string;
  login: string;
  role: Role;
  must_change_password: boolean;
  person_id: string; // "0" — не связан с человеком в календаре
  phone: string;
  email: string;
  tg_linked: boolean;
  created_at: string;
  dm_time: string;
  dm_days_before: number;
  dm_friends: boolean;
  dm_colleagues: boolean;
  dm_relatives: boolean;
  avatar_version: string; // int64 строкой; "0" — фото нет
  bot_enabled: boolean; // есть TELEGRAM_BOT_TOKEN — кнопки «Тест» и «Подключить Telegram» работают
  tg_blocked: boolean; // бот не смог написать в личку (его заблокировали) — Telegram отвязан
  two_factor_id?: string; // только в ответе входа: админ подтверждает вход в Telegram, cookie ещё нет
  two_factor_on: boolean; // 2FA админов работает — админ без Telegram видит баннер
}

// Опрос 2FA: pending — ждём, ok — вошли (me), denied — «Это не я», expired — 5 минут прошло.
export interface ITwoFactorDTO {
  status: 'pending' | 'ok' | 'denied' | 'expired';
  me?: IMeDTO;
}
