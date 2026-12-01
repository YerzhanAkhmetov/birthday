import type { Role } from 'shared/model/auth.dto';

// Ответ API (protojson: int64 приходят строкой).
export interface IUserDTO {
  id: string;
  display_name: string;
  login: string;
  role: Role;
  active: boolean;
  must_change_password: boolean;
  person_id: string; // "0" — не связан с человеком в календаре
  avatar_version: string;
}

export interface IUserListDTO {
  results: IUserDTO[];
}

// Создание: пароль обязателен, человек сменит его при входе (решение 26).
export interface IUserCreateDTO {
  display_name: string;
  login: string;
  password: string;
  role: Role;
  person_id: number;
}

// Правка: шлём только то, что меняем. Себе роль не шлём — бэк запрещает менять себе роль, вход и пароль.
export interface IUserUpdateDTO {
  display_name?: string;
  login?: string;
  password?: string; // задан — сброс пароля
  role?: Role;
  active?: boolean;
  person_id?: number;
}

// Пользователь в интерфейсе: id числом, me — это вы.
export interface IUser {
  id: number;
  name: string;
  login: string;
  role: Role;
  active: boolean;
  personId: number; // 0 — не связан
  avatarVersion: string;
  me: boolean;
}

export function toUser(dto: IUserDTO, meId: number): IUser {
  return {
    id: +dto.id,
    name: dto.display_name,
    login: dto.login,
    role: dto.role,
    active: dto.active,
    personId: +(dto.person_id ?? 0),
    avatarVersion: dto.avatar_version ?? '0',
    me: +dto.id === meId,
  };
}
