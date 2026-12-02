// Чаты Telegram, куда бот шлёт поздравления (вкладка «Чаты», только админ; решения 11–13).
// Ответы API — protojson: int64 приходят строкой.

export interface IChatDTO {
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

export interface IChatListDTO {
  results: IChatDTO[];
}

export interface IChatSaveDTO {
  name: string;
  external_id: string; // int64 — строкой (protojson принимает)
  notify_time: string;
  days_before: number;
  template_day_id: number;
  template_before_id: number; // 0 — без напоминания заранее
}

// Чат в интерфейсе: id числом, время последней доставки — в мс.
export interface IChat {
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

export function toChat(dto: IChatDTO): IChat {
  return {
    id: +dto.id,
    name: dto.name,
    ext: String(dto.external_id ?? ''),
    time: dto.notify_time || '09:00',
    before: dto.days_before ?? 0,
    tplDay: +(dto.template_day_id ?? 0),
    tplBefore: +(dto.template_before_id ?? 0),
    err: dto.last_error ?? '',
    lastSent: dto.last_sent_at
      ? Date.parse(dto.last_sent_at) || 0
      : 0,
    recips: (dto.recipient_ids ?? []).map(Number),
  };
}
