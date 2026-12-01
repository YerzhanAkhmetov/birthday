// Данные календаря: общие родственники (person), семьи и мои друзья/коллеги (contact) — одним списком «все».
import { reactive } from "vue";
import { api, listQuery } from "shared/api/http";

export interface PersonApi {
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
export interface ContactApi {
  id: string;
  kind: "friend" | "colleague";
  last_name: string;
  first_name: string;
  middle_name: string;
  birth_date: string;
  birth_year_known: boolean;
  note: string;
  created_at: string;
}
export interface FamilyApi {
  id: string;
  name: string;
}
interface ListRep<T> {
  results: T[];
}

// Entry — один человек в календаре (родственник или свой контакт).
export interface Entry {
  key: string; // "p12" / "c3" — уникален среди обоих списков
  id: number;
  own: boolean; // свой друг/коллега (видит только владелец)
  kind: "" | "friend" | "colleague";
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

export const CIRCLE: Record<string, string> = { friend: "друг", colleague: "коллега" };
export const CIRCLE_COLOR: Record<string, string> = { friend: "pink", colleague: "blue" };
export const FAM_COLOR = ["yellow", "blue", "green", "pink"];

export const store = reactive<{ people: Entry[]; contacts: Entry[]; families: FamilyApi[]; loaded: boolean }>({
  people: [],
  contacts: [],
  families: [],
  loaded: false,
});

const fromPerson = (p: PersonApi): Entry => ({
  key: "p" + p.id,
  id: +p.id,
  own: false,
  kind: "",
  last: p.last_name,
  first: p.first_name,
  middle: p.middle_name,
  name: `${p.last_name} ${p.first_name}`,
  date: p.birth_date,
  noYear: !p.birth_year_known,
  fams: p.family_ids.map(Number),
  linkKind: p.link_kind,
  linkTo: +p.link_person_id,
  note: "",
  created: Date.parse(p.created_at) || 0,
});
const fromContact = (c: ContactApi): Entry => ({
  key: "c" + c.id,
  id: +c.id,
  own: true,
  kind: c.kind,
  last: c.last_name,
  first: c.first_name,
  middle: c.middle_name,
  name: `${c.last_name} ${c.first_name}`,
  date: c.birth_date,
  noYear: !c.birth_year_known,
  fams: [],
  linkKind: "",
  linkTo: 0,
  note: c.note,
  created: Date.parse(c.created_at) || 0,
});

export async function loadAll(): Promise<void> {
  const [p, c, f] = await Promise.all([
    api<ListRep<PersonApi>>("GET", "/person" + listQuery()),
    api<ListRep<ContactApi>>("GET", "/me/contact" + listQuery()),
    // по порядку создания (как в макете): цвет семьи — по номеру, и он не меняется, когда добавили новую
    api<ListRep<FamilyApi>>("GET", "/family" + listQuery({ "list_params.sort": "id" })),
  ]);
  store.people = p.results.map(fromPerson);
  store.contacts = c.results.map(fromContact);
  store.families = f.results;
  store.loaded = true;
}

export const everyone = () => [...store.people, ...store.contacts];
export const famName = (id: number) => store.families.find((f) => +f.id === id)?.name ?? "";

// «сын · Маншук»; для своего — «друг» / «коллега»
export function relText(p: Entry): string {
  if (p.own) return CIRCLE[p.kind];
  if (!p.linkKind || !p.linkTo) return "";
  const t = store.people.find((x) => x.id === p.linkTo);
  return t ? `${p.linkKind} · ${t.first}` : "";
}

// Фильтр «Кого показывать»: "" все · family родные · friend · colleague · fam:<id>
export function passWho(p: Entry, v: string): boolean {
  if (!v) return true;
  if (v === "family") return !p.own;
  if (v === "friend" || v === "colleague") return p.own && p.kind === v;
  return !p.own && p.fams.includes(+v.slice(4));
}

export function whoOptions() {
  return [
    { value: "", label: "Все" },
    { value: "family", label: "Родные" },
    { value: "friend", label: "Мои друзья" },
    { value: "colleague", label: "Мои коллеги" },
    ...store.families.map((f) => ({ value: "fam:" + f.id, label: "Семья " + f.name })),
  ];
}

export const whoLabel = (v: string) =>
  !v ? "" : v === "family" ? "Родные" : v === "friend" ? "Мои друзья" : v === "colleague" ? "Мои коллеги" : "Семья " + famName(+v.slice(4));

// ---- Изменения (шаг 6, часть 3). После каждого — перечитываем всё: данных мало, зато нет расхождений с сервером.

export const LINK_KINDS = ["сын", "дочь", "муж", "жена", "брат", "сестра", "мать", "отец", "внук", "внучка", "племянник", "племянница"];

// Формы человека и контакта. date — «YYYY-MM-DD» (год 2000, если noYear — как на бэке).
export interface PersonForm {
  last: string;
  first: string;
  middle: string;
  date: string;
  noYear: boolean;
  linkKind: string;
  linkTo: number;
  fams: number[];
}
export interface ContactForm {
  kind: "friend" | "colleague";
  last: string;
  first: string;
  middle: string;
  date: string;
  noYear: boolean;
  note: string;
}

// savePerson / saveContact возвращают id записи (новой — из ответа сервера)
export async function savePerson(id: number | null, f: PersonForm): Promise<number> {
  const body = {
    last_name: f.last,
    first_name: f.first,
    middle_name: f.middle,
    birth_date: f.date,
    birth_year_known: !f.noYear,
    link_kind: f.linkKind,
    link_person_id: f.linkKind ? f.linkTo : 0,
  };
  // в update список семей — обёртка Int64List: передан → заменяет семьи целиком
  if (id) await api("PUT", `/person/${id}`, { ...body, family_ids: { values: f.fams } });
  else id = +(await api<{ id: string }>("POST", "/person", { ...body, family_ids: f.fams })).id;
  await loadAll();
  return id;
}

export async function deletePerson(id: number): Promise<void> {
  await api("DELETE", `/person/${id}`);
  await loadAll();
}

// createFamily — то же название (без учёта регистра) вернёт ту же семью; «Семья » в начале бэк отрежет.
export async function createFamily(name: string): Promise<number> {
  const r = await api<{ id: string }>("POST", "/family", { name });
  await loadAll();
  return +r.id;
}

export async function deleteFamily(id: number): Promise<void> {
  await api("DELETE", `/family/${id}`);
  await loadAll();
}

export async function saveContact(id: number | null, f: ContactForm): Promise<number> {
  const body = {
    kind: f.kind,
    last_name: f.last,
    first_name: f.first,
    middle_name: f.middle,
    birth_date: f.date,
    birth_year_known: !f.noYear,
    note: f.note,
  };
  if (id) await api("PUT", `/me/contact/${id}`, body);
  else id = +(await api<{ id: string }>("POST", "/me/contact", body)).id;
  await loadAll();
  return id;
}

export async function deleteContact(id: number): Promise<void> {
  await api("DELETE", `/me/contact/${id}`);
  await loadAll();
}
