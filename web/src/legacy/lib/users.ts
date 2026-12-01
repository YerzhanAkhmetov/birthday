// Пользователи приложения (вкладка «Пользователи», только админ; решения 4, 26).
import { reactive } from "vue";
import { api, listQuery } from "shared/api/http";
import type { Role } from "shared/model/auth.dto";
import { loadSession, session } from "legacy/lib/session";

export interface UserApi {
  id: string;
  display_name: string;
  login: string;
  role: Role;
  active: boolean;
  must_change_password: boolean;
  person_id: string; // "0" — не связан
  avatar_version: string;
}

export interface AppUser {
  id: number;
  name: string;
  login: string;
  role: Role;
  active: boolean;
  personId: number;
  avatarVersion: string;
  me: boolean;
}

export const ROLE_OPTS = [
  { value: "viewer", label: "Просмотр" },
  { value: "editor", label: "Редактор" },
  { value: "admin", label: "Админ" },
];
export const ROLE_OPTS_LONG = [
  { value: "viewer", label: "Просмотр — только смотреть" },
  { value: "editor", label: "Редактор — добавлять и исправлять людей" },
  { value: "admin", label: "Админ — всё, включая чаты и пользователей" },
];

export const userStore = reactive<{ users: AppUser[]; loaded: boolean }>({ users: [], loaded: false });

export async function loadUsers(): Promise<void> {
  const r = await api<{ results: UserApi[] }>("GET", "/user" + listQuery({ "list_params.sort": "id" }));
  const meId = +(session.me?.id ?? 0);
  userStore.users = r.results.map((u) => ({
    id: +u.id,
    name: u.display_name,
    login: u.login,
    role: u.role,
    active: u.active,
    personId: +(u.person_id ?? 0),
    avatarVersion: u.avatar_version ?? "0",
    me: +u.id === meId,
  }));
  userStore.loaded = true;
}

export interface UserForm {
  name: string;
  login: string;
  pass: string;
  role: Role;
  personId: number;
}

// Пароль при правке: пусто — не меняем; задан — сброс (человек сменит при входе).
// Себе роль не шлём (бэк запрещает менять себе роль, вход и пароль).
export async function saveUser(id: number | null, f: UserForm, me: boolean): Promise<void> {
  if (id) {
    const body: Record<string, unknown> = { display_name: f.name, login: f.login, person_id: f.personId };
    if (!me) body.role = f.role;
    if (f.pass) body.password = f.pass;
    await api("PUT", `/user/${id}`, body);
  } else {
    await api("POST", "/user", { display_name: f.name, login: f.login, password: f.pass, role: f.role, person_id: f.personId });
  }
  await afterChange(me);
}

export async function patchUser(id: number, body: { role?: Role; active?: boolean }): Promise<void> {
  await api("PUT", `/user/${id}`, body);
  await afterChange(false);
}

export async function deleteUser(id: number): Promise<void> {
  await api("DELETE", `/user/${id}`);
  await afterChange(false);
}

// Снять блокировку входа (3 неверных пароля → 15 мин / 1 час) — для этого логина со всех IP.
export async function unlockUser(id: number): Promise<void> {
  await api("DELETE", `/user/${id}/lock`);
}

// своё имя/запись в календаре поменялись — обновить шапку
async function afterChange(me: boolean) {
  await Promise.all([loadUsers(), me ? loadSession() : Promise.resolve()]);
}
