// «Я»: тело сохранения профиля и ответы /me/avatar, /me/telegram. Сам IMeDTO — в shared/model/auth.dto (его читает store).

// Своя запись в календаре — только если пользователь связан с человеком.
export interface IMePersonDTO {
  last_name: string;
  first_name: string;
  middle_name: string;
  birth_date: string; // «YYYY-MM-DD», год 2000 — если год не знаем
  birth_year_known: boolean;
}

export interface IMeUpdateDTO {
  phone: string;
  email: string;
  dm_time: string;
  dm_days_before: number;
  dm_friends: boolean;
  dm_colleagues: boolean;
  dm_relatives: boolean;
  person?: IMePersonDTO;
  display_name?: string;
}

export interface IAvatarDTO {
  avatar_version: string; // int64 строкой
}

// Ссылка t.me/<бот>?start=<код>; код живёт 15 минут.
export interface ITelegramLinkDTO {
  url: string;
  expires_at: string;
}
