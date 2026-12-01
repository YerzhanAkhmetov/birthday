// Удаления с подтверждением (решение 21) — тексты из макета (delPerson, delContact, delFamily, delChat, delTpl, delUser).
// Возвращают true, если удалили. Ошибка сервера — тостом.
import { chatStore, deleteChat, deleteTemplate } from "legacy/lib/chats";
import { deleteContact, deleteFamily, deletePerson, famName, store } from "legacy/lib/data";
import { commonError } from "shared/lib/errors";
import { deleteUser, userStore } from "legacy/lib/users";
import { askDelete, toast } from "shared/lib/overlay";
import { plural } from "shared/lib/ui";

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

export async function delPerson(id: number): Promise<boolean> {
  const p = store.people.find((x) => x.id === id);
  if (!p) return false;
  const n = store.people.filter((x) => x.linkKind && x.linkTo === id).length;
  const ok = await askDelete(
    `Удалить «${p.name}»?`,
    `Человек пропадёт из календаря и из получателей чатов${n ? `, связи на него у ${n} ${plural(n, "человека", "человек", "человек")} снимутся` : ""}. Отменить будет нельзя.`,
  );
  return ok && run(() => deletePerson(id), `${p.name} — удалено`);
}

export async function delContact(id: number): Promise<boolean> {
  const c = store.contacts.find((x) => x.id === id);
  if (!c) return false;
  const ok = await askDelete(`Удалить «${c.name}»?`, "Запись пропадёт из вашего календаря, напоминаний о ней в Telegram больше не будет. Отменить будет нельзя.");
  return ok && run(() => deleteContact(id), `${c.name} — удалено`);
}

export async function delFamily(id: number): Promise<boolean> {
  const name = famName(id);
  const n = store.people.filter((p) => p.fams.includes(id)).length;
  const ok = await askDelete(`Удалить семью «${name}»?`, `Люди (${n}) останутся в календаре — пропадёт только группа.`);
  return ok && run(() => deleteFamily(id), `Семья ${name} удалена, люди остались`);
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

export async function delUser(id: number): Promise<boolean> {
  const u = userStore.users.find((x) => x.id === id);
  if (!u) return false;
  const ok = await askDelete(
    `Удалить пользователя «${u.name}»?`,
    "Он больше не сможет войти. Его запись в календаре останется, а личный список друзей и коллег удалится. Чтобы закрыть доступ на время, лучше выключить «Вход разрешён».",
  );
  return ok && run(() => deleteUser(id), `Пользователь ${u.name} удалён`);
}
