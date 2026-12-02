import type { TemplateKind } from '../model/template.dto';
import { MONTHS_GEN, next, yearsText } from 'shared/lib/dates';
import { plural } from 'shared/lib/ui';

// Именинник для примера. Люди календаря (entities/person) подходят по форме — их передаёт тот, кто вызывает (решение 30).
export interface ISample {
  first: string;
  name: string;
  date: string;
  noYear: boolean;
}

// Подстановка (как fill в макете). Возраст без года рождения — пусто, висящие « — » (в конце строки и перед « (дата)»),
// «, !», «()» убираем. То же на бэке — internal/service/greeting (тест там же).
export function fill(text: string, p: ISample, days?: number): string {
  const n = next(p.date); // возраст — сколько исполнится в ближайший день рождения
  const dd = days ?? 3;
  return text
    .replaceAll('{имя}', p.first)
    .replaceAll('{фио}', p.name)
    .replaceAll('{возраст}', p.noYear
      ? ''
      : yearsText(n.age))
    .replaceAll('{дата}', `${n.d} ${MONTHS_GEN[n.m]}`)
    .replaceAll('{дней}', `${dd} ${plural(dd, 'день', 'дня', 'дней')}`)
    .replace(/ — ( |\n|$)/g, '$1')
    .replace(/, !/g, '!')
    .replace(/\(\)/g, '');
}

const DEMO: ISample = {
  first: 'Айгерим',
  name: 'Сапарова Айгерим',
  date: '1990-03-21',
  noYear: false,
};

// Пример для предпросмотра: ближайшие именинники (в день — первый, напоминание — второй); никого нет — DEMO.
export function pickSample(candidates: ISample[], kind: TemplateKind): ISample {
  const s = [...candidates].sort((a, b) => next(a.date).days - next(b.date).days);
  return (kind === 'day'
    ? s[0]
    : (s[1] ?? s[0])) ?? DEMO;
}
