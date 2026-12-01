// Переходник для старых экранов (календарь, «Добавить», профиль, чаты — до Ф4б–Ф6): раньше здесь были все люди,
// теперь они в domains/entities/person; сохранения — в фичах person-edit / contact-edit. Новый код сюда не импортирует.
import type { IFamily, IPerson } from "domains/entities/person";
import { CIRCLE as CIRCLE_BY_KIND, passWho, usePersonService, usePersonStoreOutside } from "domains/entities/person";

export { CIRCLE_COLOR, FAM_COLOR, LINK_KINDS } from "domains/entities/person";
// старые экраны берут CIRCLE по любой строке (вид "" у родственника) — как раньше, Record<string, string>
export const CIRCLE: Record<string, string> = CIRCLE_BY_KIND;
export { saveContact } from "domains/features/contact-edit";
export type { IContactForm as ContactForm } from "domains/features/contact-edit";
export { savePerson } from "domains/features/person-edit";
export type { IPersonForm as PersonForm } from "domains/features/person-edit";
export { passWho };

export type Entry = IPerson;
export type FamilyApi = IFamily;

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
