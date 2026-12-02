import { MON, todayDate } from 'shared/lib/dates';

// «сегодня в 09:00» / «вчера в 10:00» / «21 мар в 09:00»
export function sentText(ms: number): string {
  const d = new Date(ms);
  const hm = `${String(d.getHours()).padStart(2, '0')}:${String(d.getMinutes()).padStart(2, '0')}`;
  const day = new Date(d);
  day.setHours(0, 0, 0, 0);
  const diff = Math.round((todayDate().getTime() - day.getTime()) / 864e5);
  if (diff === 0)
    return `сегодня в ${hm}`;
  if (diff === 1)
    return `вчера в ${hm}`;
  return `${d.getDate()} ${MON[d.getMonth()]} в ${hm}`;
}
