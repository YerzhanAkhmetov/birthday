// Кто вошёл. Роль только прячет кнопки — права проверяет бэкенд в каждой ручке (раунд 5, п.9).
import { api, ApiError } from "shared/api/http";
import type { Me, Role, TwoFactorRep } from "shared/model/auth.dto";
import { useAuthStoreOutside } from "shared/stores/auth.store";

// session — Pinia-store входа (shared/stores/auth.store.ts); старые экраны читают session.me как раньше.
export const session = useAuthStoreOutside();

const level: Record<Role, number> = { viewer: 1, editor: 2, admin: 3 };

export const can = {
  edit: () => !!session.me && level[session.me.role] >= level.editor,
  admin: () => session.me?.role === "admin",
};

// load — при старте и после входа: cookie есть и живая → me, иначе null.
export async function loadSession(): Promise<void> {
  try {
    session.me = await api<Me>("GET", "/auth/me", undefined, { silent401: true });
  } catch (e) {
    if (!(e instanceof ApiError) || e.status !== 401) throw e;
    session.me = null;
  } finally {
    session.loaded = true;
  }
}

// login — вошли → me; админ на новом устройстве → twoFactorId (ждём «Это я» в Telegram, cookie ещё нет).
export async function login(loginName: string, password: string): Promise<{ me: Me } | { twoFactorId: string }> {
  const me = await api<Me>("POST", "/auth/login", { login: loginName, password }, { silent401: true });
  if (me.two_factor_id) return { twoFactorId: me.two_factor_id };
  session.me = me;
  return { me };
}

// pollTwoFactor — ответил ли админ в Telegram. ok → cookie поставлена, session.me заполнена.
export async function pollTwoFactor(id: string): Promise<TwoFactorRep> {
  const rep = await api<TwoFactorRep>("GET", `/auth/2fa/${encodeURIComponent(id)}`, undefined, { silent401: true });
  if (rep.status === "ok" && rep.me) session.me = rep.me;
  return rep;
}

// «Забыли пароль?» (шаг 12а-1): код в Telegram — только админу. Ответ всегда пустой, что бы ни ввели.
export async function requestReset(loginName: string): Promise<void> {
  await api("POST", "/auth/reset", { login: loginName }, { silent401: true });
}

// Код + новый пароль. Сессию не выдаёт: дальше обычный вход (админу — с «Это я»).
export async function confirmReset(loginName: string, code: string, next: string): Promise<void> {
  await api("POST", "/auth/reset/confirm", { login: loginName, code, new_password: next }, { silent401: true });
}

export async function changePassword(current: string, next: string): Promise<void> {
  await api("POST", "/auth/password", { current_password: current, new_password: next });
  if (session.me) session.me.must_change_password = false;
}

export async function logout(): Promise<void> {
  try {
    await api("POST", "/auth/logout", {}, { silent401: true });
  } finally {
    session.me = null;
  }
}
