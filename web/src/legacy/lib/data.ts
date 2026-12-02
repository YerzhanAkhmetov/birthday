// Переходник для старых экранов (календарь, профиль, чаты — до Ф3, Ф5, Ф6): раньше здесь были все люди,
// теперь они в domains/entities/person. Новый код сюда не импортирует.
import type { IPerson } from "domains/entities/person";
import { CIRCLE as CIRCLE_BY_KIND, passWho, usePersonService, usePersonStoreOutside } from "domains/entities/person";

export { FAM_COLOR } from "domains/entities/person";
export { passWho };
// старые экраны берут CIRCLE по любой строке (вид "" у родственника) — как раньше, Record<string, string>
export const CIRCLE: Record<string, string> = CIRCLE_BY_KIND;

export type Entry = IPerson;

// store — Pinia-store людей; старые экраны читают store.people / contacts / families / loaded как раньше.
export const store = usePersonStoreOutside();

// loadAll — как раньше: при ошибке бросает (экраны ловят и показывают сами).
export async function loadAll(): Promise<void> {
  const result = await usePersonService().fetchAll({ ignoreError: true });
  if (!result.ok)
    throw result.error;
}

export const everyone = () => [...store.everyone];
export const famName = (id: number) => store.famName(id);
export const relText = (p: Entry) => store.relText(p);
export const whoOptions = () => store.whoOptions();
export const whoLabel = (v: string) => store.whoLabel(v);
