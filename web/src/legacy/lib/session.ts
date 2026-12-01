// Переходник для старых экранов (до Ф6): раньше здесь был весь вход, теперь он разнесён —
// запросы и сессия → domains/entities/auth, смена пароля → domains/features/password-change,
// права → shared/stores/auth.store (canEdit, isAdmin). Новый код сюда не импортирует.
import { useAuthStoreOutside } from "shared/stores/auth.store";

export { loadSession, logout } from "domains/entities/auth";
export { changePassword } from "domains/features/password-change";

// session — Pinia-store входа; старые экраны читают session.me как раньше.
export const session = useAuthStoreOutside();

export const can = {
  edit: () => session.canEdit,
  admin: () => session.isAdmin,
};
