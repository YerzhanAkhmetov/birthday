// Удаления с подтверждением (решение 21) — тексты из макета (delChat, delTpl).
// Удаление пользователя — в domains/features/user-access (Ф2); человека, контакта, семьи — в person-edit, contact-edit, family-pick (Ф4а).
// Возвращают true, если удалили. Ошибка сервера — тостом.
import { chatStore, deleteChat, deleteTemplate } from "legacy/lib/chats";
import { commonError } from "shared/lib/errors";
import { askDelete, toast } from "shared/lib/overlay";

async function run(fn: () => Promise<void>, done: string): Promise<boolean> {
  try {
    await fn();
    toast(done);
    return true;
  } catch (e) {
    toast(commonError(e));
    return false;
  }
}

export async function delChat(id: number): Promise<boolean> {
  const c = chatStore.chats.find((x) => x.id === id);
  if (!c) return false;
  const ok = await askDelete(`Удалить чат «${c.name}»?`, "Бот перестанет слать поздравления в этот чат. Сам чат в Telegram останется.");
  return ok && run(() => deleteChat(id), `Чат «${c.name}» удалён`);
}

// Шаблон: последний своего вида и выбранный в чате удалить нельзя — сразу говорим почему (бэк проверит ещё раз).
export async function delTemplate(id: number): Promise<boolean> {
  const t = chatStore.templates.find((x) => x.id === id);
  if (!t) return false;
  if (chatStore.templates.filter((x) => x.kind === t.kind).length < 2) {
    toast("Это последний шаблон такого вида — сначала создайте другой");
    return false;
  }
  const used = chatStore.chats.filter((c) => c.tplDay === id || c.tplBefore === id);
  if (used.length) {
    toast(`Шаблон выбран в чатах: ${used.map((c) => c.name).join(", ")} — сначала выберите там другой`);
    return false;
  }
  const ok = await askDelete(`Удалить шаблон «${t.name}»?`, "Текст шаблона пропадёт. Отменить будет нельзя.");
  return ok && run(() => deleteTemplate(id), `Шаблон «${t.name}» удалён`);
}
