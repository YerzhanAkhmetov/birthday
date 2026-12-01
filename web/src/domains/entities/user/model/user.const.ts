import type { Role } from 'shared/model/auth.dto';

export interface IRoleOption {
  value: Role;
  label: string;
}

// Роль в таблице — коротко, в окне — с пояснением.
export const ROLE_OPTIONS: IRoleOption[] = [
  { value: 'viewer', label: 'Просмотр' },
  { value: 'editor', label: 'Редактор' },
  { value: 'admin', label: 'Админ' },
];

export const ROLE_OPTIONS_LONG: IRoleOption[] = [
  { value: 'viewer', label: 'Просмотр — только смотреть' },
  { value: 'editor', label: 'Редактор — добавлять и исправлять людей' },
  { value: 'admin', label: 'Админ — всё, включая чаты и пользователей' },
];
