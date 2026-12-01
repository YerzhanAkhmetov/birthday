// Маска телефона Казахстана: +7 (7XX) XXX-XX-XX — логика из макета (maskPhone/phoneKey).
// Разделители ставим только перед уже набранной цифрой — иначе Backspace «застревает» на висящем «-».
// Понимает ввод 8701…, +7701…, 701… и вставку целого номера. На бэк уходит как есть — бэк оставит цифры «77012345678».

// phoneRest — 10 цифр после +7
export function phoneRest(v: string): string {
  let r = v.replace(/\D/g, '');
  if (v.startsWith('+7'))
    r = r.slice(1);
  else if (r.length >= 11 && /^[78]/.test(r))
    r = r.slice(1);
  else if (r[0] === '8')
    r = r.slice(1);
  return r.slice(0, 10);
}

export function fmtPhone(r: string): string {
  if (!r)
    return '+7';
  let o = `+7 (${r.slice(0, 3)}`;
  if (r.length > 3)
    o += `) ${r.slice(3, 6)}`;
  if (r.length > 6)
    o += `-${r.slice(6, 8)}`;
  if (r.length > 8)
    o += `-${r.slice(8, 10)}`;
  return o;
}

// showPhone — «77012345678» с бэка → «+7 (701) 234-56-78»; пусто → пусто
export function showPhone(digits: string) {
  return digits
    ? fmtPhone(phoneRest(digits))
    : '';
}

// позиция курсора сразу после n-й цифры номера (не считая 7 из +7)
function phonePos(o: string, n: number): number {
  if (n <= 0) {
    return Math.min(o.length, o.startsWith('+7 (')
      ? 4
      : 2);
  }
  for (let i = 2, c = 0; i < o.length; i++) {
    if (/\d/.test(o[i]) && ++c === n)
      return i + 1;
  }
  return o.length;
}

// onPhoneInput — @input: переформатировать и вернуть курсор на место
export function onPhoneInput(el: HTMLInputElement): string {
  const v = el.value;
  const n = phoneRest(v.slice(0, el.selectionStart ?? v.length)).length;
  el.value = v.replace(/\D/g, '') === ''
    ? ''
    : fmtPhone(phoneRest(v));
  if (document.activeElement === el) {
    const q = phonePos(el.value, n);
    el.setSelectionRange(q, q);
  }
  return el.value;
}

// onPhoneKey — @keydown: Backspace/Delete у разделителя стирает ближайшую цифру
export function onPhoneKey(e: KeyboardEvent): string | null {
  const el = e.target as HTMLInputElement;
  const a = el.selectionStart ?? 0;
  const b = el.selectionEnd ?? 0;
  const v = el.value;
  if (a !== b)
    return null;
  const back = e.key === 'Backspace';
  if (!back && e.key !== 'Delete')
    return null;
  const ch = back
    ? v[a - 1]
    : v[a];
  if (ch === undefined || /\d/.test(ch))
    return null; // цифру браузер сотрёт сам
  e.preventDefault();
  const r = phoneRest(v);
  const n = phoneRest(v.slice(0, a)).length;
  if (back && n === 0) {
    el.value = r
      ? fmtPhone(r)
      : '';
    return el.value;
  }
  const k = back
    ? n - 1
    : n;
  if (k >= r.length)
    return null;
  const r2 = r.slice(0, k) + r.slice(k + 1);
  el.value = r2
    ? fmtPhone(r2)
    : '';
  const q = phonePos(el.value, k);
  el.setSelectionRange(q, q);
  return el.value;
}
