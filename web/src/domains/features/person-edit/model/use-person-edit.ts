import type { ExecutorResult } from 'shared/api/executor';
import type { LoadingService, Nullable } from 'shared/lib/types/app/app';
import type { Ref } from 'vue';
import { LINK_KINDS, PersonRepository, usePersonService } from 'domains/entities/person';
import { Executor } from 'shared/api/executor';
import { useLoading } from 'shared/lib/composables/useLoading';
import { commonError, fieldError } from 'shared/lib/errors';
import { toast } from 'shared/lib/overlay';
import { computed, reactive } from 'vue';

// Форма человека. date — «YYYY-MM-DD» (год 2000, если noYear — как на бэке).
export interface IPersonForm {
  last: string;
  first: string;
  middle: string;
  date: string;
  noYear: boolean;
  linkKind: string;
  linkTo: number;
  fams: number[];
}

export interface IPersonErrors {
  last: string;
  first: string;
  date: string;
  link: string;
  fams: string;
}

function emptyForm(): IPersonForm {
  return {
    last: '',
    first: '',
    middle: '',
    date: '',
    noYear: false,
    linkKind: '',
    linkTo: 0,
    fams: [],
  };
}
const NO_ERRORS: IPersonErrors = {
  last: '',
  first: '',
  date: '',
  link: '',
  fams: '',
};

export const LINK_KIND_OPTIONS = [
  { value: '', label: 'Не указано' },
  ...LINK_KINDS.map(k => ({ value: k, label: k })),
];

// requestSave — создать или изменить; id записи (новой — из ответа сервера).
async function requestSave(id: Nullable<number>, f: IPersonForm): Promise<number> {
  const body = {
    last_name: f.last,
    first_name: f.first,
    middle_name: f.middle,
    birth_date: f.date,
    birth_year_known: !f.noYear,
    link_kind: f.linkKind,
    link_person_id: f.linkKind
      ? f.linkTo
      : 0,
  };
  if (id) {
    await PersonRepository.updatePerson(id, {
      ...body,
      family_ids: { values: f.fams },
    });
    return id;
  }
  return +(await PersonRepository.createPerson({ ...body, family_ids: f.fams })).id;
}

// createPerson — для формы «Добавить» (виджет person-add): id новой записи; после успеха перечитывает людей.
// Ошибку не показывает — форма разложит её под поля (personFieldErrors) или покажет тостом.
export async function createPerson(f: IPersonForm, loadingState?: LoadingService): Promise<ExecutorResult<number>> {
  const result = await Executor.run({
    request: requestSave(null, f),
    loadingState,
    ignoreError: true,
  });
  if (result.ok)
    await usePersonService().fetchAll();
  return result;
}

// Текст ошибок с сервера — под полями (те же, что в «Добавить»).
export function personFieldErrors(e: unknown): IPersonErrors {
  return {
    last: fieldError(e, 'last_name'),
    first: fieldError(e, 'first_name'),
    date: fieldError(e, 'birth_date', { invalid: 'Проверьте дату: год не раньше 1900 и не в будущем.' }),
    link: fieldError(e, 'link_person_id', { not_found: 'Этого человека уже удалили — выберите другого.' }) || fieldError(e, 'link_kind'),
    fams: fieldError(e, 'family_ids', { invalid: 'Одна из семей уже удалена — обновите страницу.' }),
  };
}

// usePersonEdit — окно «Новый человек / Изменить запись». Изменять — редактор и админ (проверяет бэкенд).
export function usePersonEdit(personId: Ref<Nullable<number>>) {
  const loadingState = useLoading();
  const { people, findPerson, fetchAll } = usePersonService();

  const form = reactive<IPersonForm>(emptyForm());
  const errors = reactive<IPersonErrors>({ ...NO_ERRORS });

  // «Кому» — все, кроме самого человека, по алфавиту
  const linkToOptions = computed(() => [
    { value: '', label: 'Кому' },
    ...people.value
      .filter(x => x.id !== personId.value)
      .sort((a, b) => a.name.localeCompare(b.name, 'ru'))
      .map(x => ({
        value: String(x.id),
        label: x.name,
      })),
  ]);

  // reset — окно открыли: форма из записи (или пустая для нового; fams — семья из фильтра), ошибок нет.
  function reset(fams: number[] = []) {
    const p = findPerson(personId.value);
    Object.assign(form, p
      ? {
          last: p.last,
          first: p.first,
          middle: p.middle,
          date: p.date,
          noYear: p.noYear,
          linkKind: p.linkTo
            ? p.linkKind
            : '',
          linkTo: p.linkTo,
          fams: [...p.fams],
        }
      : {
          ...emptyForm(),
          fams: [...fams],
        });
    Object.assign(errors, NO_ERRORS);
  }

  const hasErrors = () => !!(errors.last || errors.first || errors.date || errors.link || errors.fams);

  function validate(): boolean {
    Object.assign(errors, NO_ERRORS);
    Object.assign(form, {
      last: form.last.trim(),
      first: form.first.trim(),
      middle: form.middle.trim(),
    });
    if (!form.last)
      errors.last = 'Укажите фамилию.';
    if (!form.first)
      errors.first = 'Укажите имя.';
    if (!form.date)
      errors.date = 'Выберите день, месяц и год (или «Не знаю»).';
    if (form.linkKind && !form.linkTo)
      errors.link = 'Выберите, кому человек приходится родственником.';
    return !hasErrors();
  }

  // save — true: сохранили (окно можно закрыть); false — ошибки под полями или тост.
  async function save(): Promise<boolean> {
    if (!validate())
      return false;
    const id = personId.value;
    const result = await Executor.run({
      request: requestSave(id, form),
      loadingState,
      ignoreError: true, // ошибки полей — под полями; тост — только если поле не нашлось
      onError(e) {
        Object.assign(errors, personFieldErrors(e));
        if (!hasErrors())
          toast(commonError(e));
      },
    });
    if (!result.ok)
      return false;
    await fetchAll();
    toast(id
      ? 'Изменения сохранены'
      : `${form.last} ${form.first} — добавлено в календарь`);
    return true;
  }

  return {
    form,
    errors,
    linkToOptions,
    isLoading: loadingState.isLoading,
    reset,
    save,
  };
}
