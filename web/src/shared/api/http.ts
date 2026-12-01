// Запросы к бэкенду. Токен — в HttpOnly-cookie: JS его не видит и не хранит (решение 26).
// Ошибка бэкенда: HTTP-статус + {code, message, fields}.

export class ApiError extends Error {
  constructor(
    public status: number,
    public code: string,
    message: string,
    public fields: Record<string, string> = {},
  ) {
    super(message);
  }
}

type Method = 'GET' | 'POST' | 'PUT' | 'DELETE';

// Срабатывает, когда сессия кончилась (401) — роутер уводит на вход.
let onUnauthorized: () => void = () => {};
export function setUnauthorizedHandler(fn: () => void) {
  onUnauthorized = fn;
}

export async function api<T>(method: Method, path: string, body?: unknown, opts: { silent401?: boolean } = {}): Promise<T> {
  let res: Response;
  try {
    res = await fetch(`/api${path}`, {
      method,
      credentials: 'same-origin',
      headers: body === undefined
        ? { Accept: 'application/json' }
        : { 'Accept': 'application/json', 'Content-Type': 'application/json' },
      body: body === undefined
        ? undefined
        : JSON.stringify(body),
    });
  } catch {
    throw new ApiError(0, 'network', 'Нет связи с сервером. Проверьте интернет и попробуйте ещё раз.');
  }

  const text = await res.text();
  let data: any = null;
  if (text) {
    try {
      data = JSON.parse(text);
    } catch {
      data = null;
    }
  }

  if (!res.ok) {
    const err = new ApiError(res.status, data?.code ?? 'unknown', data?.message ?? 'Что-то пошло не так', data?.fields ?? {});
    if (res.status === 401 && !opts.silent401)
      onUnauthorized();
    throw err;
  }
  return data as T;
}

// Списки: page_size обязателен (≤ 1000). Для семейного приложения хватает одной страницы.
export function listQuery(params: Record<string, string | number | boolean | undefined> = {}): string {
  const q = new URLSearchParams({ 'list_params.page_size': '1000' });
  for (const [k, v] of Object.entries(params)) {
    if (v !== undefined && v !== '')
      q.set(k, String(v));
  }
  return `?${q.toString()}`;
}
