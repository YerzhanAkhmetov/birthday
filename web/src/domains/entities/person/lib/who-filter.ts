import type { IPerson } from '../model/person.dto';

// Фильтр «Кого показывать»: "" все · family родные · friend · colleague · fam:<id>
export function passWho(p: IPerson, v: string): boolean {
  if (!v)
    return true;
  if (v === 'family')
    return !p.own;
  if (v === 'friend' || v === 'colleague')
    return p.own && p.kind === v;
  return !p.own && p.fams.includes(+v.slice(4));
}
