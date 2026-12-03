import type { IPerson } from 'domains/entities/person';
import { CIRCLE } from 'domains/entities/person';
import { next, yearsText } from 'shared/lib/dates';
import { plural } from 'shared/lib/ui';

// О ком и когда напоминать в личку Telegram.
export interface IDmSettings {
  time: string; // «ЧЧ:ММ»
  before: string; // за сколько дней: "0" | "1" | "3" | "7" (значение AppSelect)
  friends: boolean;
  colleagues: boolean;
  relatives: boolean;
}

// tgPreview — пример сообщения о ближайшем имениннике из выбранных групп — как на бэке
// (scheduler/service/plan_dm.go: друзья/коллеги по галочкам, «Родные» — все люди календаря, кроме себя;
// у родственников подписи в скобках нет). null — ничего не выбрано; [] — выбрано, но людей нет.
export function tgPreview(dm: IDmSettings, contacts: IPerson[], people: IPerson[], myPersonId: number): string[] | null {
  if (!dm.friends && !dm.colleagues && !dm.relatives)
    return null;
  const pool = [
    ...contacts.filter(x => x.kind === 'friend'
      ? dm.friends
      : dm.colleagues),
    ...(dm.relatives
      ? people.filter(x => x.id !== myPersonId)
      : []),
  ];
  const c = pool
    .map(x => ({
      ...x,
      ...next(x.date),
    }))
    .sort((a, b) => a.days - b.days)[0];
  if (!c)
    return [];
  const b = +dm.before;
  const age = c.noYear
    ? ''
    : ` — ${yearsText(c.age)}`;
  const circle = c.kind
    ? ` (${CIRCLE[c.kind]})`
    : '';
  const who = `${c.name}${age}${circle}`;
  const note = c.note
    ? `\nЗаметка: ${c.note}`
    : '';
  return [
    ...(b
      ? [`⏰ Через ${b} ${plural(b, 'день', 'дня', 'дней')} день рождения: ${who}`]
      : []),
    `🎂 Сегодня день рождения: ${who}${note}`,
  ];
}
