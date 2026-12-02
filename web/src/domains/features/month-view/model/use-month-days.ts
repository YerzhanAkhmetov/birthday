import type { Ref } from 'vue';
import { passWho, usePersonService } from 'domains/entities/person';
import { dayIn, MONTHS_GEN, next, todayDate, WD_FULL } from 'shared/lib/dates';
import { computed, shallowRef } from 'vue';

// Сетка месяца Пн–Вс: кто в какой день празднует (с учётом фильтра «Кого показывать»), выбранный день.
export function useMonthDays(month: Ref<number>, viewYear: Ref<number>, who: Ref<string>) {
  const { everyone } = usePersonService();

  const today = todayDate();
  const sel = shallowRef(0);

  const m = computed(() => ((month.value % 12) + 12) % 12);
  const isNow = computed(() => viewYear.value === today.getFullYear() && m.value === today.getMonth());
  const people = computed(() =>
    everyone.value
      .map(p => ({
        ...p,
        ...next(p.date),
      }))
      .filter(p => p.m === m.value && passWho(p, who.value))
      .map(p => ({
        ...p,
        cd: dayIn(p.m, p.d, viewYear.value),
      })),
  );

  const days = computed(() => new Date(viewYear.value, m.value + 1, 0).getDate());
  const lead = computed(() => (new Date(viewYear.value, m.value, 1).getDay() + 6) % 7);
  const cells = computed(() =>
    Array.from({ length: days.value }, (_, i) => {
      const d = i + 1;
      const ps = people.value.filter(p => p.cd === d).sort((a, b) => a.name.localeCompare(b.name, 'ru'));
      const wd = (lead.value + d - 1) % 7;
      return {
        d,
        ps,
        wd,
        label: `${d} ${MONTHS_GEN[m.value]}, ${WD_FULL[wd].toLowerCase()}${ps.length
          ? `: ${ps.map(p => p.name).join(', ')}`
          : ''}`,
      };
    }),
  );
  const selPeople = computed(() => people.value.filter(p => p.cd === sel.value));

  // по умолчанию — сегодняшний день, если в нём праздник, иначе ближайший предстоящий, иначе первый с именинниками
  function pickDefault() {
    const sorted = [...people.value].sort((a, b) => a.cd - b.cd);
    const upcoming = sorted.find(p => !isNow.value || p.cd >= today.getDate());
    sel.value = isNow.value && people.value.some(p => p.cd === today.getDate())
      ? today.getDate()
      : (upcoming ?? sorted[0])?.cd ?? 0;
  }

  return {
    today,
    sel,
    m,
    isNow,
    people,
    lead,
    cells,
    selPeople,
    pickDefault,
  };
}
