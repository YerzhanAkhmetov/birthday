import type { Nullable } from 'shared/lib/types/app/app';
import type { IFamily, IPerson } from './person.dto';
import { store } from 'app/providers/store';
import { defineStore } from 'pinia';
import { computed, shallowRef } from 'vue';
import { CIRCLE } from './person.const';

const STORE_ID = 'person';

// Люди календаря. Запросы делает сервис, а не store. Массивы заменяются целиком — shallowRef.
export const usePersonStore = defineStore(STORE_ID, () => {
  const people = shallowRef<IPerson[]>([]);
  const contacts = shallowRef<IPerson[]>([]);
  const families = shallowRef<IFamily[]>([]);
  const loaded = shallowRef(false); // уже загружали — при возврате на вкладку список виден сразу

  // все — родственники и свои контакты одним списком
  const everyone = computed(() => [
    ...people.value,
    ...contacts.value,
  ]);

  function findPerson(id: Nullable<number>): IPerson | undefined {
    return id
      ? people.value.find(p => p.id === id)
      : undefined;
  }

  function findContact(id: Nullable<number>): IPerson | undefined {
    return id
      ? contacts.value.find(c => c.id === id)
      : undefined;
  }

  function famName(id: number): string {
    return families.value.find(f => f.id === id)?.name ?? '';
  }

  // «сын · Маншук»; для своего — «друг» / «коллега»
  function relText(p: IPerson): string {
    if (p.own)
      return p.kind ? CIRCLE[p.kind] : '';
    if (!p.linkKind || !p.linkTo)
      return '';
    const t = findPerson(p.linkTo);
    return t
      ? `${p.linkKind} · ${t.first}`
      : '';
  }

  // Варианты фильтра «Кого показывать» (значения — см. passWho)
  function whoOptions() {
    return [
      { value: '', label: 'Все' },
      { value: 'family', label: 'Родные' },
      { value: 'friend', label: 'Мои друзья' },
      { value: 'colleague', label: 'Мои коллеги' },
      ...families.value.map(f => ({ value: `fam:${f.id}`, label: `Семья ${f.name}` })),
    ];
  }

  function whoLabel(v: string): string {
    if (!v)
      return '';
    if (v === 'family')
      return 'Родные';
    if (v === 'friend')
      return 'Мои друзья';
    if (v === 'colleague')
      return 'Мои коллеги';
    return `Семья ${famName(+v.slice(4))}`;
  }

  return {
    people,
    contacts,
    families,
    loaded,
    everyone,
    findPerson,
    findContact,
    famName,
    relText,
    whoOptions,
    whoLabel,
  };
});

// usePersonStoreOutside — вне setup() (переходник legacy/lib/data.ts).
export function usePersonStoreOutside() {
  return usePersonStore(store);
}
