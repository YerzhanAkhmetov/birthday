import type { Circle } from 'domains/entities/person';
import type { ExecutorResult } from 'shared/api/executor';
import type { LoadingService, Nullable } from 'shared/lib/types/app/app';
import type { Ref } from 'vue';
import { CIRCLE, PersonRepository, usePersonService } from 'domains/entities/person';
import { Executor } from 'shared/api/executor';
import { useLoading } from 'shared/lib/composables/useLoading';
import { commonError, fieldError } from 'shared/lib/errors';
import { toast } from 'shared/lib/overlay';
import { reactive } from 'vue';

// Форма своего друга / коллеги. date — «YYYY-MM-DD» (год 2000, если noYear).
export interface IContactForm {
  kind: Circle;
  last: string;
  first: string;
  middle: string;
  date: string;
  noYear: boolean;
  note: string;
}

export interface IContactErrors {
  last: string;
  first: string;
  date: string;
  note: string;
}

function emptyForm(): IContactForm {
  return {
    kind: 'friend',
    last: '',
    first: '',
    middle: '',
    date: '',
    noYear: false,
    note: '',
  };
}
const NO_ERRORS: IContactErrors = {
  last: '',
  first: '',
  date: '',
  note: '',
};

// requestSave — создать или изменить; id записи (новой — из ответа сервера).
async function requestSave(id: Nullable<number>, f: IContactForm): Promise<number> {
  const body = {
    kind: f.kind,
    last_name: f.last,
    first_name: f.first,
    middle_name: f.middle,
    birth_date: f.date,
    birth_year_known: !f.noYear,
    note: f.note,
  };
  if (id) {
    await PersonRepository.updateContact(id, body);
    return id;
  }
  return +(await PersonRepository.createContact(body)).id;
}

// createContact — для формы «Добавить» (виджет person-add): id новой записи; после успеха перечитывает людей.
// Ошибку не показывает — форма разложит её под поля (contactFieldErrors) или покажет тостом.
export async function createContact(f: IContactForm, loadingState?: LoadingService): Promise<ExecutorResult<number>> {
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
export function contactFieldErrors(e: unknown): IContactErrors {
  return {
    last: fieldError(e, 'last_name'),
    first: fieldError(e, 'first_name'),
    date: fieldError(e, 'birth_date', { invalid: 'Проверьте дату: год не раньше 1900 и не в будущем.' }),
    note: fieldError(e, 'note', { too_long: 'Не длиннее 500 символов.' }),
  };
}

// useContactEdit — окно «Новый друг / коллега, Изменить запись». Видит и меняет только владелец — любая роль.
export function useContactEdit(contactId: Ref<Nullable<number>>) {
  const loadingState = useLoading();
  const { findContact, fetchAll } = usePersonService();

  const form = reactive<IContactForm>(emptyForm());
  const errors = reactive<IContactErrors>({ ...NO_ERRORS });

  // reset — окно открыли: форма из записи (или пустая для нового — с видом kind), ошибок нет.
  function reset(kind: Circle = 'friend') {
    const c = findContact(contactId.value);
    Object.assign(form, c
      ? {
          kind: c.kind || 'friend',
          last: c.last,
          first: c.first,
          middle: c.middle,
          date: c.date,
          noYear: c.noYear,
          note: c.note,
        }
      : {
          ...emptyForm(),
          kind,
        });
    Object.assign(errors, NO_ERRORS);
  }

  const hasErrors = () => !!(errors.last || errors.first || errors.date || errors.note);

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
    return !hasErrors();
  }

  // save — true: сохранили (окно можно закрыть); false — ошибки под полями или тост.
  async function save(): Promise<boolean> {
    if (!validate())
      return false;
    const id = contactId.value;
    const result = await Executor.run({
      request: requestSave(id, form),
      loadingState,
      ignoreError: true, // ошибки полей — под полями; тост — только если поле не нашлось
      onError(e) {
        Object.assign(errors, contactFieldErrors(e));
        if (!hasErrors())
          toast(commonError(e));
      },
    });
    if (!result.ok)
      return false;
    await fetchAll();
    toast(id
      ? 'Изменения сохранены'
      : `${form.last} ${form.first} — в вашем списке (${CIRCLE[form.kind]})`);
    return true;
  }

  return {
    form,
    errors,
    isLoading: loadingState.isLoading,
    reset,
    save,
  };
}
