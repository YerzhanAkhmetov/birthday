import type { Circle, IPerson } from 'domains/entities/person';
import type { Next } from 'shared/lib/dates';
import type { Nullable } from 'shared/lib/types/app/app';
import { usePersonService } from 'domains/entities/person';
import { MON, next, todayDate } from 'shared/lib/dates';
import { useAuthStore } from 'shared/stores/auth.store';
import { computed } from 'vue';

// Строка списка: человек + ближайший день рождения (через сколько дней, сколько исполнится).
export type IPersonRow = IPerson & Next;

// События виджета: открыть окно человека или своего контакта (kind — вид нового контакта).
export interface IPeopleListEmits {
  editPerson: [id: number];
  editContact: [id: Nullable<number>, kind: Nullable<Circle>];
}

// usePeopleRows — общее для видов «По семьям» и «Списком»: все по близости дня рождения, кого можно открыть.
export function usePeopleRows() {
  const { everyone } = usePersonService();
  const auth = useAuthStore();
  const today = todayDate();

  const list = computed<IPersonRow[]>(() =>
    everyone.value
      .map(p => ({
        ...p,
        ...next(p.date, today),
      }))
      .sort((a, b) => a.days - b.days),
  );

  // своих открывает любой; родственников — редактор и админ
  const canOpen = (p: IPersonRow) => p.own || auth.canEdit;

  const dateText = (p: IPersonRow) => `${p.d} ${MON[p.m]}${p.noYear
    ? ''
    : ` ${p.y}`}`;

  return { list, canOpen, dateText };
}
