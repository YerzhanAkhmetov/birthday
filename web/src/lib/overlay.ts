// Тост и окно «Удалить?» — одни на всё приложение (рисует AppLayout).
import { reactive } from "vue";

export const toastState = reactive({ text: "", show: false });
let timer: ReturnType<typeof setTimeout> | undefined;

export function toast(text: string) {
  toastState.text = text;
  toastState.show = true;
  clearTimeout(timer);
  timer = setTimeout(() => (toastState.show = false), 2200);
}

// Решение 21: любое удаление — только после подтверждения. true — нажали «Удалить».
export const confirmState = reactive<{ open: boolean; title: string; text: string; ok: string; resolve: ((ok: boolean) => void) | null }>({
  open: false,
  title: "",
  text: "",
  ok: "Удалить",
  resolve: null,
});

// ok — подпись красной кнопки (как в макете: «Удалить», для Telegram — «Отключить»)
export function askDelete(title: string, text: string, ok = "Удалить"): Promise<boolean> {
  confirmState.resolve?.(false);
  return new Promise((resolve) => {
    Object.assign(confirmState, { open: true, title, text, ok, resolve });
  });
}

export function answerDelete(ok: boolean) {
  const r = confirmState.resolve;
  Object.assign(confirmState, { open: false, resolve: null });
  r?.(ok);
}
