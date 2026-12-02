// Люди календаря: общие родственники (person), свои друзья и коллеги (contact), семьи (family).
// Ответы API — protojson: int64 приходят строкой.
import type { Next } from 'shared/lib/dates';

export type Circle = 'friend' | 'colleague';

export interface IPersonDTO {
  id: string;
  last_name: string;
  first_name: string;
  middle_name: string;
  birth_date: string;
  birth_year_known: boolean;
  link_kind: string;
  link_person_id: string;
  family_ids: string[];
  created_at: string;
}

export interface IContactDTO {
  id: string;
  kind: Circle;
  last_name: string;
  first_name: string;
  middle_name: string;
  birth_date: string;
  birth_year_known: boolean;
  note: string;
  created_at: string;
}

export interface IFamilyDTO {
  id: string;
  name: string;
}

export interface IPersonListDTO {
  results: IPersonDTO[];
}
export interface IContactListDTO {
  results: IContactDTO[];
}
export interface IFamilyListDTO {
  results: IFamilyDTO[];
}

// Ответ на создание — id новой записи.
export interface ICreatedDTO {
  id: string;
}

interface IPersonBodyDTO {
  last_name: string;
  first_name: string;
  middle_name: string;
  birth_date: string; // «YYYY-MM-DD», год 2000 — если год не знаем
  birth_year_known: boolean;
  link_kind: string;
  link_person_id: number; // 0 — не связан
}
export interface IPersonCreateDTO extends IPersonBodyDTO {
  family_ids: number[];
}
// В update список семей — обёртка Int64List: передан → заменяет семьи целиком.
export interface IPersonUpdateDTO extends IPersonBodyDTO {
  family_ids: { values: number[] };
}

export interface IContactSaveDTO {
  kind: Circle;
  last_name: string;
  first_name: string;
  middle_name: string;
  birth_date: string;
  birth_year_known: boolean;
  note: string;
}

// IPerson — одна запись календаря: родственник или свой контакт (одним списком «все»).
export interface IPerson {
  key: string; // "p12" / "c3" — уникален среди обоих списков
  id: number;
  own: boolean; // свой друг/коллега (видит только владелец)
  kind: '' | Circle;
  last: string;
  first: string;
  middle: string;
  name: string;
  date: string;
  noYear: boolean;
  fams: number[];
  linkKind: string;
  linkTo: number;
  note: string;
  created: number; // когда внесён (мс) — для «Недавно добавленные»
}

// человек + его ближайший день рождения (календарь, окно месяца, строка PersonRow)
export type IPersonNext = IPerson & Next;

export interface IFamily {
  id: number;
  name: string;
}

export function toPerson(dto: IPersonDTO): IPerson {
  return {
    key: `p${dto.id}`,
    id: +dto.id,
    own: false,
    kind: '',
    last: dto.last_name,
    first: dto.first_name,
    middle: dto.middle_name,
    name: `${dto.last_name} ${dto.first_name}`,
    date: dto.birth_date,
    noYear: !dto.birth_year_known,
    fams: dto.family_ids.map(Number),
    linkKind: dto.link_kind,
    linkTo: +dto.link_person_id,
    note: '',
    created: Date.parse(dto.created_at) || 0,
  };
}

export function toContact(dto: IContactDTO): IPerson {
  return {
    key: `c${dto.id}`,
    id: +dto.id,
    own: true,
    kind: dto.kind,
    last: dto.last_name,
    first: dto.first_name,
    middle: dto.middle_name,
    name: `${dto.last_name} ${dto.first_name}`,
    date: dto.birth_date,
    noYear: !dto.birth_year_known,
    fams: [],
    linkKind: '',
    linkTo: 0,
    note: dto.note,
    created: Date.parse(dto.created_at) || 0,
  };
}

export function toFamily(dto: IFamilyDTO): IFamily {
  return { id: +dto.id, name: dto.name };
}
