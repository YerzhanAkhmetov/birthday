// Переходник для старого профиля (до Ф6б): раньше здесь был весь вход, теперь он разнесён —
// запросы и сессия → domains/entities/auth, смена пароля → domains/features/password-change,
// права → shared/stores/auth.store (canEdit, isAdmin). Новый код сюда не импортирует.
import { useAuthStoreOutside } from "shared/stores/auth.store";

export { loadSession } from "domains/entities/auth";
export { changePassword } from "domains/features/password-change";

// session — Pinia-store входа; профиль читает session.me как раньше.
export const session = useAuthStoreOutside();
