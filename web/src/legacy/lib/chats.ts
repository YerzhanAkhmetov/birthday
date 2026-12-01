// Чаты Telegram и шаблоны сообщений (вкладка «Чаты», только админ; решения 11–13).
import { reactive } from "vue";
import { api, listQuery } from "shared/api/http";
import { store, type Entry } from "legacy/lib/data";
import { MON, MONTHS_GEN, next, todayDate, yearsText } from "shared/lib/dates";
import { plural } from "shared/lib/ui";

export interface ChatApi {
  id: string;
  name: string;
  external_id: string;
  notify_time: string; // «09:00»
  days_before: number;
  template_day_id: string;
  template_before_id: string; // "0" — нет
  last_error: string;
  last_error_at?: string;
  last_sent_at?: string;
  recipient_ids: string[];
}
export interface TemplateApi {
  id: string;
  name: string;
  kind: "day" | "before";
  text: string;
}
interface ListRep<T> {
  results: T[];
}

export interface Chat {
  id: number;
  name: string;
  ext: string; // ID чата в Telegram (int64 — держим строкой)
  time: string;
  before: number;
  tplDay: number;
  tplBefore: number;
  err: string;
  lastSent: number; // мс, 0 — ещё не было
  recips: number[];
}
export interface Template {
  id: number;
  name: string;
  kind: "day" | "before";
  text: string;
}

export const CHAT_COLOR = ["pink", "blue", "green", "yellow"];
export const BEFORE_OPTS = [
  { value: "0", label: "Нет, только в день" },
  { value: "1", label: "За 1 день" },
  { value: "3", label: "За 3 дня" },
  { value: "7", label: "За неделю" },
];
export const KIND_OPTS = [
  { value: "day", label: "В день рождения" },
  { value: "before", label: "Напоминание заранее" },
];
// Подстановки в шаблон (решение 13)
export const VARS: [string, string][] = [
  ["{имя}", "Имя"],
  ["{фио}", "Фамилия и имя"],
  ["{возраст}", "Сколько исполнится"],
  ["{дата}", "Дата"],
  ["{дней}", "Через сколько дней"],
];

export const chatStore = reactive<{ chats: Chat[]; templates: Template[]; loaded: boolean }>({ chats: [], templates: [], loaded: false });

const fromChat = (c: ChatApi): Chat => ({
  id: +c.id,
  name: c.name,
  ext: String(c.external_id ?? ""),
  time: c.notify_time || "09:00",
  before: c.days_before ?? 0,
  tplDay: +(c.template_day_id ?? 0),
  tplBefore: +(c.template_before_id ?? 0),
  err: c.last_error ?? "",
  lastSent: c.last_sent_at ? Date.parse(c.last_sent_at) || 0 : 0,
  recips: (c.recipient_ids ?? []).map(Number),
});

export async function loadChats(): Promise<void> {
  const [c, t] = await Promise.all([
    api<ListRep<ChatApi>>("GET", "/chat" + listQuery({ "list_params.sort": "id" })),
    api<ListRep<TemplateApi>>("GET", "/template" + listQuery({ "list_params.sort": "id" })),
  ]);
  chatStore.chats = c.results.map(fromChat);
  // как в макете: сначала «в день», потом «заранее»; внутри — по порядку создания
  chatStore.templates = t.results
    .map((x) => ({ id: +x.id, name: x.name, kind: x.kind, text: x.text }))
    .sort((a, b) => (a.kind === b.kind ? a.id - b.id : a.kind === "day" ? -1 : 1));
  chatStore.loaded = true;
}

export const tplName = (id: number) => chatStore.templates.find((t) => t.id === id)?.name ?? "—";
// по порядку внесения в календарь (как в макете)
export const recipients = (c: Chat) => store.people.filter((p) => c.recips.includes(p.id)).sort((a, b) => a.id - b.id);

// «сегодня в 09:00» / «вчера в 10:00» / «21 мар в 09:00»
export function sentText(ms: number): string {
  const d = new Date(ms);
  const hm = `${String(d.getHours()).padStart(2, "0")}:${String(d.getMinutes()).padStart(2, "0")}`;
  const day = new Date(d);
  day.setHours(0, 0, 0, 0);
  const diff = Math.round((todayDate().getTime() - day.getTime()) / 864e5);
  return diff === 0 ? `сегодня в ${hm}` : diff === 1 ? `вчера в ${hm}` : `${d.getDate()} ${MON[d.getMonth()]} в ${hm}`;
}

// ---- Подстановка (как fill в макете). Возраст без года рождения — пусто, висящие « — » (в конце строки и перед « (дата)»),
// «, !», «()» убираем. То же на бэке — internal/service/greeting (тест там же).
export interface Sample {
  first: string;
  name: string;
  date: string;
  noYear: boolean;
}
export function fill(text: string, p: Sample, days?: number): string {
  const n = next(p.date); // возраст — сколько исполнится в ближайший день рождения
  const dd = days ?? 3;
  return text
    .replaceAll("{имя}", p.first)
    .replaceAll("{фио}", p.name)
    .replaceAll("{возраст}", p.noYear ? "" : yearsText(n.age))
    .replaceAll("{дата}", `${n.d} ${MONTHS_GEN[n.m]}`)
    .replaceAll("{дней}", `${dd} ${plural(dd, "день", "дня", "дней")}`)
    .replace(/ — ( |\n|$)/g, "$1")
    .replace(/, !/g, "!")
    .replace(/\(\)/g, "");
}

// Пример для предпросмотра: ближайшие именинники из календаря (в день — первый, напоминание — второй).
const DEMO: Sample = { first: "Айгерим", name: "Сапарова Айгерим", date: "1990-03-21", noYear: false };
export function sample(kind: "day" | "before"): Sample {
  const s: Entry[] = [...store.people].sort((a, b) => next(a.date).days - next(b.date).days);
  return (kind === "day" ? s[0] : (s[1] ?? s[0])) ?? DEMO;
}

// ---- Изменения. После каждого — перечитываем чаты и шаблоны.
export interface ChatForm {
  name: string;
  ext: string;
  time: string;
  before: number;
  tplDay: number;
  tplBefore: number;
}

export async function saveChat(id: number | null, f: ChatForm): Promise<void> {
  const body = {
    name: f.name,
    external_id: f.ext, // int64 — строкой (protojson принимает)
    notify_time: f.time,
    days_before: f.before,
    template_day_id: f.tplDay,
    template_before_id: f.before ? f.tplBefore : 0,
  };
  if (id) await api("PUT", `/chat/${id}`, body);
  else await api("POST", "/chat", body);
  await loadChats();
}

export async function deleteChat(id: number): Promise<void> {
  await api("DELETE", `/chat/${id}`);
  await loadChats();
}

// Тестовое сообщение в чат (не чаще раза в 10 с на чат). Дошло — ошибка с карточки стирается.
export async function testChat(id: number): Promise<void> {
  await api("POST", `/chat/${id}/test`, {});
  await loadChats();
}

export async function setRecipients(id: number, personIds: number[]): Promise<void> {
  await api("PUT", `/chat/${id}/recipients`, { person_ids: personIds });
  await loadChats();
}

// Вид шаблона после создания не меняется (на бэке Update без kind).
export async function saveTemplate(id: number | null, f: { name: string; kind: string; text: string }): Promise<void> {
  if (id) await api("PUT", `/template/${id}`, { name: f.name, text: f.text });
  else await api("POST", "/template", f);
  await loadChats();
}

export async function deleteTemplate(id: number): Promise<void> {
  await api("DELETE", `/template/${id}`);
  await loadChats();
}
