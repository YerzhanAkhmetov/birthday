import type { IPersonNext } from 'domains/entities/person';
import type { Ref } from 'vue';
import { CIRCLE, passWho, usePersonService } from 'domains/entities/person';
import { MONTHS, MONTHS_GEN, next, todayDate } from 'shared/lib/dates';
import { plural } from 'shared/lib/ui';
import { useAuthStore } from 'shared/stores/auth.store';
import { computed } from 'vue';

export const MAX_ROWS = 5; // на карточке — 5 ближайших дат месяца, остальные в окне месяца

// Все именинники по ближайшей дате + личное поздравление.
export function useCalendarList() {
  const { everyone } = usePersonService();
  const auth = useAuthStore();

  const today = todayDate();
  const curMonth = today.getMonth();

  const list = computed<IPersonNext[]>(() =>
    everyone.value
      .map(p => ({
        ...p,
        ...next(p.date, today),
      }))
      .sort((a, b) => a.days - b.days),
  );

  // Личное поздравление — только вошедшему, если сегодня его день рождения (решение 19)
  const meP = computed(() => {
    const pid = +(auth.me?.person_id ?? 0);
    return pid
      ? list.value.find(p => !p.own && p.id === pid && p.days === 0)
      : undefined;
  });

  return { today, curMonth, list, meP };
}

// 12 карточек месяцев с учётом года и фильтра «Кого показывать».
export function useMonthCards(viewYear: Ref<number>, who: Ref<string>) {
  const { today, curMonth, list } = useCalendarList();

  const isThisYear = computed(() => viewYear.value === today.getFullYear());
  const months = computed(() =>
    MONTHS.map((name, m) => {
      const ps = list.value.filter(p => p.m === m && passWho(p, who.value)).sort((a, b) => a.d - b.d);
      return {
        m,
        name,
        ps,
        top: ps.slice(0, MAX_ROWS),
        more: ps.length - Math.min(ps.length, MAX_ROWS),
        now: isThisYear.value && m === curMonth,
      };
    }),
  );

  return { months };
}

// «Дни рождения в …» — текущий месяц (год не влияет), с учётом фильтра.
export function useMonthPeople(who: Ref<string>) {
  const { today, curMonth, list } = useCalendarList();

  const monthPeople = computed(() => list.value.filter(p => p.m === curMonth && passWho(p, who.value)).sort((a, b) => a.d - b.d));

  function monthStatus(p: IPersonNext) {
    const td = today.getDate();
    const s = p.d === td
      ? 'Сегодня праздник'
      : p.d > td
        ? `Через ${p.d - td} ${plural(p.d - td, 'день', 'дня', 'дней')}`
        : `Отметили ${p.d} ${MONTHS_GEN[curMonth]}`;
    return s + (p.own && p.kind
      ? ` · ${CIRCLE[p.kind]}`
      : '');
  }

  return {
    today,
    curMonth,
    monthPeople,
    monthStatus,
  };
}
