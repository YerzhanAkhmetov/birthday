// Мелочи из макета: цвета ролей, инициалы, склонения.
import type { Role } from 'shared/model/auth.dto';

export const ROLE: Record<Role, string> = { admin: 'Админ', editor: 'Редактор', viewer: 'Просмотр' };
export const ROLE_COLOR: Record<Role, string> = { admin: 'pink', editor: 'blue', viewer: 'green' };

// colorVars — CSS-переменные цвета карточки/аватара (как в макете: --c фон, --d акцент).
export function colorVars(c: string): Record<string, string> {
  return c === 'surface'
    ? { '--c': 'var(--surface)', '--d': 'var(--muted)' }
    : { '--c': `var(--${c})`, '--d': `var(--${c}-d)` };
}

export const initials = (s: string) => s.trim().slice(0, 1).toUpperCase();

// avatarUrl — адрес фото пользователя; версия в адресе меняется с новым фото (старое не берётся из кэша). "" — фото нет
export function avatarUrl(userId: string | number, version: string | number) {
  return +version
    ? `/api/user/${userId}/avatar?v=${version}`
    : '';
}

export function plural(n: number, one: string, few: string, many: string): string {
  n = Math.abs(n) % 100;
  const m = n % 10;
  if (n > 10 && n < 20)
    return many;
  if (m > 1 && m < 5)
    return few;
  if (m === 1)
    return one;
  return many;
}

// focusFirstInvalid — фокус на первое поле с ошибкой, когда форма уже перерисовалась (класс .invalid появился).
export function focusFirstInvalid(selector = '.login-form .invalid') {
  setTimeout(() => (document.querySelector(selector) as HTMLElement | null)?.focus());
}
