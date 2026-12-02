// Переходник для старого профиля (до Ф6): раньше здесь были все люди,
// теперь они в domains/entities/person. Новый код сюда не импортирует.
import { CIRCLE as CIRCLE_BY_KIND, usePersonService, usePersonStoreOutside } from "domains/entities/person";

// старый профиль берёт CIRCLE по любой строке (вид "" у родственника) — как раньше, Record<string, string>
export const CIRCLE: Record<string, string> = CIRCLE_BY_KIND;

// store — Pinia-store людей; профиль читает store.people / contacts / families / loaded как раньше.
export const store = usePersonStoreOutside();

// loadAll — как раньше: при ошибке бросает (профиль ловит и показывает сам).
export async function loadAll(): Promise<void> {
  const result = await usePersonService().fetchAll({ ignoreError: true });
  if (!result.ok)
    throw result.error;
}

export const famName = (id: number) => store.famName(id);
