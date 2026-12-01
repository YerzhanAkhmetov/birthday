// Даты и подписи — как в макете (next, whenText, yearsText, 29 февраля).
import { plural } from 'shared/lib/ui';

export const MON = [
  'янв',
  'фев',
  'мар',
  'апр',
  'мая',
  'июн',
  'июл',
  'авг',
  'сен',
  'окт',
  'ноя',
  'дек',
];
export const MONTHS = [
  'Январь',
  'Февраль',
  'Март',
  'Апрель',
  'Май',
  'Июнь',
  'Июль',
  'Август',
  'Сентябрь',
  'Октябрь',
  'Ноябрь',
  'Декабрь',
];
export const MONTHS_IN = [
  'январе',
  'феврале',
  'марте',
  'апреле',
  'мае',
  'июне',
  'июле',
  'августе',
  'сентябре',
  'октябре',
  'ноябре',
  'декабре',
];
export const MONTHS_GEN = [
  'января',
  'февраля',
  'марта',
  'апреля',
  'мая',
  'июня',
  'июля',
  'августа',
  'сентября',
  'октября',
  'ноября',
  'декабря',
];
export const MONTH_ORNAMENT = [
  '❄ ✧',
  '❄',
  '✿',
  '❧',
  '✿ ❀',
  '✿',
  '❀',
  '✿',
  '❧',
  '❧',
  '✧',
  '❄ ✧',
];
// цвет и узор карточек месяцев — как в референсе
export const MCOLOR = [
  'green',
  'blue',
  'green',
  'pink',
  'yellow',
  'pink',
  'blue',
  'green',
  'blue',
  'green',
  'pink',
  'yellow',
];
export const MPAT = [
  'waves',
  'stripes',
  'confetti',
  'dots',
  'waves',
  'stripes',
  'waves',
  'dots',
  'stripes',
  'confetti',
  'stripes',
  'waves',
];
export const WD = [
  'Пн',
  'Вт',
  'Ср',
  'Чт',
  'Пт',
  'Сб',
  'Вс',
];
export const WD_FULL = [
  'Понедельник',
  'Вторник',
  'Среда',
  'Четверг',
  'Пятница',
  'Суббота',
  'Воскресенье',
];

export function todayDate(): Date {
  const t = new Date();
  t.setHours(0, 0, 0, 0);
  return t;
}

// «YYYY-MM-DD» → части (без часовых поясов: дата рождения — просто дата)
export function parseDate(s: string): { y: number; m: number; d: number } {
  const [y, m, d] = s.split('-').map(Number);
  return { y, m: m - 1, d };
}

export interface Next {
  days: number; // через сколько дней ближайший день рождения (0 — сегодня)
  age: number; // сколько исполнится
  d: number;
  m: number; // 0–11
  y: number; // год рождения
}

// dayIn — какого числа праздновать в году y: 29 февраля в невисокосный год → 28-е (раунд 3, п.4)
export function dayIn(m: number, d: number, y: number) {
  return m === 1 && d === 29 && new Date(y, 1, 29).getMonth() !== 1
    ? 28
    : d;
}

// next — ближайший день рождения от сегодня (как в макете)
export function next(date: string, today = todayDate()): Next {
  const b = parseDate(date);
  const ty = today.getFullYear();
  let n = new Date(ty, b.m, dayIn(b.m, b.d, ty));
  if (n < today)
    n = new Date(ty + 1, b.m, dayIn(b.m, b.d, ty + 1));
  return {
    days: Math.round((n.getTime() - today.getTime()) / 864e5),
    age: n.getFullYear() - b.y,
    d: b.d,
    m: b.m,
    y: b.y,
  };
}

// 1 → «1 день» (не «Завтра»): в календаре идёт после «через» — «через 1 день»
export function whenText(d: number) {
  return d === 0
    ? 'Сегодня'
    : `${d} ${plural(d, 'день', 'дня', 'дней')}`;
}
export const yearsText = (n: number) => `${n} ${plural(n, 'год', 'года', 'лет')}`;
export const birthdaysText = (n: number) => `${n} ${plural(n, 'именинник', 'именинника', 'именинников')}`;
