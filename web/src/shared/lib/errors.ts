// Коды ошибок бэкенда → понятный текст (ошибка называет проблему и что делать).
import { ApiError } from 'shared/api/http';

const fieldText: Record<string, string> = {
  required: 'Заполните это поле.',
  too_long: 'Слишком длинно.',
  invalid: 'Проверьте значение.',
  not_found: 'Не найдено — возможно, его уже удалили.',
  taken: 'Уже занято.',
  too_short: 'Не короче 8 символов.',
  too_common: 'Этот пароль легко угадать. Возьмите фразу из слов, например: мама-чай-2026.',
  same_as_old: 'Новый пароль совпадает с текущим.',
};

// fieldError — текст под полем или "".
export function fieldError(e: unknown, field: string, overrides: Record<string, string> = {}): string {
  if (!(e instanceof ApiError))
    return '';
  const code = e.fields[field];
  if (!code)
    return '';
  return overrides[code] ?? fieldText[code] ?? 'Проверьте значение.';
}

// commonError — общий текст ошибки (не про конкретное поле).
export function commonError(e: unknown): string {
  if (!(e instanceof ApiError))
    return 'Что-то пошло не так. Обновите страницу и попробуйте ещё раз.';
  switch (e.code) {
    case 'network':
      return e.message;
    case 'invalid_credentials':
      return 'Неверный логин или пароль.';
    case 'too_many_attempts': {
      const m = e.fields.retry_after_min;
      return m
        ? `Слишком много попыток. Вход закрыт на ${m} мин. — потом попробуйте снова или попросите администратора снять блокировку.`
        : e.message;
    }
    case 'no_permission':
      return 'Недостаточно прав для этого действия.';
    case 'not_authorized':
      return 'Сессия закончилась — войдите снова.';
    case 'cant_change_self':
      return e.message || 'Себе это поменять нельзя.';
    case 'template_in_use':
      return 'Шаблон выбран в чате — сначала выберите там другой.';
    case 'template_last_of_kind':
      return 'Это последний шаблон такого вида — сначала создайте другой.';
    case 'telegram_failed':
    case 'bot_disabled':
      return e.message;
    case 'chat_external_id_exists':
      return 'Чат с таким ID уже добавлен.';
    case 'object_not_found':
      return 'Запись не найдена — возможно, её уже удалили.';
    default:
      return e.status >= 500 || e.status === 0
        ? 'Сервер не ответил. Попробуйте ещё раз через минуту.'
        : e.message;
  }
}
