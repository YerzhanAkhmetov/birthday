import type { IPerson } from 'domains/entities/person';
import type { Ref } from 'vue';
import type { AddCircle } from './add-state';
import { CIRCLE, usePersonService } from 'domains/entities/person';
import { contactFieldErrors, createContact } from 'domains/features/contact-edit';
import { createPerson, personFieldErrors } from 'domains/features/person-edit';
import { useLoading } from 'shared/lib/composables/useLoading';
import { MON, parseDate } from 'shared/lib/dates';
import { commonError } from 'shared/lib/errors';
import { toast } from 'shared/lib/overlay';
import { useAuthStore } from 'shared/stores/auth.store';
import { computed, reactive, shallowRef, watch } from 'vue';
import { savedCircle, savedFams } from './add-state';

export interface IAddForm {
  last: string;
  first: string;
  middle: string;
  date: string; // «YYYY-MM-DD» (год 2000, если noYear)
  noYear: boolean;
  linkKind: string;
  linkTo: number;
  fams: number[];
  note: string;
}

export interface IAddErrors {
  last: string;
  first: string;
  date: string;
  link: string;
  fams: string;
  note: string;
}

const NO_ERRORS: IAddErrors = {
  last: '',
  first: '',
  date: '',
  link: '',
  fams: '',
  note: '',
};

// Чем кончилось «Добавить»: added — добавили (фокус в «Фамилию»); invalid — ошибки под полями; failed — показали тост.
export type AddResult = 'added' | 'invalid' | 'failed';

// usePersonAdd — форма «Добавить человека» + «Недавно добавленные».
// Родственник (редактор / админ) → общий календарь; друг / коллега (любая роль) → только свой список (решение 22).
// После добавления форма очищается, выбранная семья остаётся (часто вносят семью подряд).
export function usePersonAdd(circle: Ref<AddCircle>) {
  const loadingState = useLoading();
  const auth = useAuthStore();
  const { people, families, everyone, famName } = usePersonService();

  const own = computed(() => circle.value !== 'family');

  const form = reactive<IAddForm>({
    last: '',
    first: '',
    middle: '',
    date: '',
    noYear: false,
    linkKind: '',
    linkTo: 0,
    fams: [...savedFams.value],
    note: '',
  });
  const errors = reactive<IAddErrors>({ ...NO_ERRORS });
  const formNo = shallowRef(0); // ключ DatePicker / FamilyPicker: очистка формы — чистые списки
  const fresh = shallowRef(''); // ключ только что добавленного — подсветка в «Недавно добавленных»

  watch(circle, (v) => {
    savedCircle.value = v;
  });
  watch(() => form.fams, (v) => {
    savedFams.value = [...v];
  });
  // семья могла быть удалена, пока были на другой вкладке
  watch(families, (list) => {
    form.fams = form.fams.filter(id => list.some(x => x.id === id));
  });

  // «Кому» — все родственники по алфавиту
  const linkToOptions = computed(() => [
    { value: '', label: 'Кому' },
    ...[...people.value]
      .sort((a, b) => a.name.localeCompare(b.name, 'ru'))
      .map(x => ({
        value: String(x.id),
        label: x.name,
      })),
  ]);
  const linkToValue = computed({
    get: () => form.linkTo
      ? String(form.linkTo)
      : '',
    set: (v: string) => {
      form.linkTo = +v;
    },
  });

  // Недавно добавленные: свои — всем, родственники — тем, кто может их менять (как в макете)
  const recent = computed(() =>
    everyone.value
      .filter(p => p.own || auth.canEdit)
      .sort((a, b) => b.created - a.created || b.id - a.id)
      .slice(0, 6),
  );

  function recentSub(p: IPerson): string {
    const d = parseDate(p.date);
    let tail = '';
    if (p.own && p.kind)
      tail = ` · ${CIRCLE[p.kind]}`;
    else if (!p.own && p.fams.length)
      tail = ` · ${p.fams.map(famName).join(', ')}`;
    return `${d.d} ${MON[d.m]}${p.noYear
      ? ''
      : ` ${d.y}`}${tail}`;
  }

  const hasErrors = () => !!(errors.last || errors.first || errors.date || errors.link || errors.fams || errors.note);

  // reset — «Очистить» и после добавления. keepFams — семью оставляем (вносят семью подряд).
  function reset(keepFams = false) {
    Object.assign(form, {
      last: '',
      first: '',
      middle: '',
      date: '',
      noYear: false,
      linkKind: '',
      linkTo: 0,
      note: '',
      fams: keepFams
        ? form.fams
        : [],
    });
    Object.assign(errors, NO_ERRORS);
    formNo.value++;
  }

  function validate(): boolean {
    Object.assign(errors, NO_ERRORS);
    Object.assign(form, {
      last: form.last.trim(),
      first: form.first.trim(),
      middle: form.middle.trim(),
      note: form.note.trim(),
    });
    if (!form.last)
      errors.last = 'Укажите фамилию.';
    if (!form.first)
      errors.first = 'Укажите имя.';
    if (!form.date)
      errors.date = 'Выберите день, месяц и год (или «Не знаю»).';
    if (!own.value && form.linkKind && !form.linkTo)
      errors.link = 'Выберите, кому человек приходится родственником.';
    return !hasErrors();
  }

  async function add(): Promise<AddResult> {
    if (!validate())
      return 'invalid';
    const name = `${form.last} ${form.first}`;
    const base = {
      last: form.last,
      first: form.first,
      middle: form.middle,
      date: form.date,
      noYear: form.noYear,
    };

    if (own.value) {
      const kind = circle.value as Exclude<AddCircle, 'family'>;
      const result = await createContact({ ...base, kind, note: form.note }, loadingState);
      if (!result.ok)
        return showError(result.error);
      fresh.value = `c${result.data}`;
      reset();
      toast(`${name} — в вашем списке (${CIRCLE[kind]})`);
      return 'added';
    }

    const result = await createPerson({
      ...base,
      linkKind: form.linkKind,
      linkTo: form.linkTo,
      fams: form.fams,
    }, loadingState);
    if (!result.ok)
      return showError(result.error);
    fresh.value = `p${result.data}`;
    reset(true); // семью оставляем: часто добавляют несколько человек подряд
    toast(`${name} — добавлено в календарь`);
    return 'added';
  }

  // showError — ошибки полей под полями; если ни одно поле не подошло — тост.
  function showError(e: unknown): AddResult {
    Object.assign(errors, personFieldErrors(e), { note: contactFieldErrors(e).note });
    if (hasErrors())
      return 'invalid';
    toast(commonError(e));
    return 'failed';
  }

  return {
    form,
    errors,
    own,
    formNo,
    fresh,
    linkToOptions,
    linkToValue,
    recent,
    recentSub,
    isLoading: loadingState.isLoading,
    reset,
    add,
  };
}
