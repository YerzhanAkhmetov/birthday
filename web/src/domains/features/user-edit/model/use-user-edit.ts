import type { Nullable } from 'shared/lib/types/app/app';
import type { Role } from 'shared/model/auth.dto';
import type { Ref } from 'vue';
import { loadSession } from 'domains/entities/auth';
import { UserRepository, useUserService } from 'domains/entities/user';
import { Executor } from 'shared/api/executor';
import { useLoading } from 'shared/lib/composables/useLoading';
import { commonError, fieldError } from 'shared/lib/errors';
import { toast } from 'shared/lib/overlay';
import { computed, reactive } from 'vue';

const LOGIN_RE = /^[a-z0-9_.-]{3,32}$/;
const MIN_PASSWORD_LEN = 8;

// Человек из календаря — для «Кто это в календаре» (список даёт страница, решение 21).
export interface IPersonRef {
  id: number;
  name: string;
}

export interface IUserEditForm {
  name: string;
  login: string;
  pass: string;
  role: Role;
  person: string; // id человека строкой ("" — не связан): так его отдаёт AppSelect
}

export interface IUserEditErrors {
  name: string;
  login: string;
  pass: string;
  person: string;
}

const EMPTY_FORM: IUserEditForm = {
  name: '',
  login: '',
  pass: '',
  role: 'viewer',
  person: '',
};
const NO_ERRORS: IUserEditErrors = {
  name: '',
  login: '',
  pass: '',
  person: '',
};

// useUserEdit — окно «Новый пользователь / Изменить пользователя» и «Снять блокировку входа».
export function useUserEdit(userId: Ref<Nullable<number>>, people: Ref<IPersonRef[]>) {
  const loadingState = useLoading();
  const unlockLoading = useLoading();
  const { users, findUser, fetchUsers } = useUserService();

  const form = reactive<IUserEditForm>({ ...EMPTY_FORM });
  const errors = reactive<IUserEditErrors>({ ...NO_ERRORS });

  const user = computed(() => findUser(userId.value));
  const isMe = computed(() => !!user.value?.me);

  // «Не связан» + люди по алфавиту; уже связанные с другими пользователями — недоступны
  const personOptions = computed(() => {
    const taken = new Set(users.value.filter(u => u.id !== userId.value && u.personId).map(u => u.personId));
    return [
      { value: '', label: 'Не связан' },
      ...[...people.value]
        .sort((a, b) => a.name.localeCompare(b.name, 'ru'))
        .map(p => ({
          value: String(p.id),
          label: p.name + (taken.has(p.id)
            ? ' — уже у другого пользователя'
            : ''),
          disabled: taken.has(p.id),
        })),
    ];
  });

  // reset — окно открыли: форма из пользователя (или пустая для нового), ошибок нет.
  function reset() {
    const u = user.value;
    Object.assign(form, u
      ? {
          name: u.name,
          login: u.login,
          pass: '',
          role: u.role,
          person: u.personId
            ? String(u.personId)
            : '',
        }
      : EMPTY_FORM);
    Object.assign(errors, NO_ERRORS);
  }

  const hasErrors = () => !!(errors.name || errors.login || errors.pass || errors.person);

  function validate(): boolean {
    Object.assign(errors, NO_ERRORS);
    form.name = form.name.trim();
    form.login = form.login.trim().toLowerCase();
    if (!form.name)
      errors.name = 'Укажите имя — чтобы вы понимали, чья это учётная запись.';
    if (!LOGIN_RE.test(form.login) || users.value.some(u => u.login === form.login && u.id !== userId.value))
      errors.login = 'Логин: латинские буквы и цифры, от 3 символов, без повторов.';
    if ((!userId.value || form.pass) && form.pass.length < MIN_PASSWORD_LEN)
      errors.pass = 'Пароль короче 8 символов.';
    return !hasErrors();
  }

  // Пароль при правке: пусто — не меняем; задан — сброс (человек сменит при входе). Себе роль не шлём.
  function request() {
    const personId = +form.person || 0;
    const id = userId.value;
    if (!id) {
      return UserRepository.createUser({
        display_name: form.name,
        login: form.login,
        password: form.pass,
        role: form.role,
        person_id: personId,
      });
    }
    return UserRepository.updateUser(id, {
      display_name: form.name,
      login: form.login,
      person_id: personId,
      ...(isMe.value
        ? {}
        : { role: form.role }),
      ...(form.pass
        ? { password: form.pass }
        : {}),
    });
  }

  // save — true: сохранили (окно можно закрыть); false — ошибки под полями или тост.
  async function save(): Promise<boolean> {
    if (!validate())
      return false;
    const wasEdit = !!userId.value;
    const me = isMe.value;
    const result = await Executor.run({
      request: request(),
      loadingState,
      ignoreError: true, // ошибки полей — под полями; тост — только если поле не нашлось
      onError(e) {
        errors.name = fieldError(e, 'display_name', { too_long: 'Не длиннее 100 символов.' });
        errors.login = fieldError(e, 'login', { taken: 'Такой логин уже есть — придумайте другой.', invalid: 'Логин: латинские буквы, цифры и . _ -, от 3 до 32 символов.' });
        errors.pass = fieldError(e, 'password', { too_long: 'Слишком длинный пароль.' });
        errors.person = fieldError(e, 'person_id', { taken: 'Этот человек уже связан с другим пользователем.', not_found: 'Этого человека уже удалили — выберите другого.' });
        if (!hasErrors())
          toast(commonError(e));
      },
    });
    if (!result.ok)
      return false;
    // своё имя / запись в календаре поменялись — обновить и шапку
    // (loadSession бросает при сбое сети — показываем тостом, сохранение уже прошло)
    await Promise.all([
      fetchUsers(),
      me
        ? loadSession().catch(e => toast(commonError(e)))
        : Promise.resolve(),
    ]);
    toast(wasEdit
      ? (form.pass ? 'Сохранено, пароль обновлён' : 'Изменения сохранены')
      : `${form.name} — может входить`);
    return true;
  }

  // Сервер не говорит, заблокирован ли человек, — кнопка видна всегда; нет блокировки — ничего не меняется.
  async function unlock() {
    const u = user.value;
    if (!u)
      return;
    const result = await Executor.run({
      request: UserRepository.deleteLock(u.id),
      loadingState: unlockLoading,
    });
    if (result.ok)
      toast(`Блокировка снята — ${u.name} может входить`);
  }

  return {
    form,
    errors,
    isMe,
    personOptions,
    isLoading: loadingState.isLoading,
    isUnlocking: unlockLoading.isLoading,
    reset,
    save,
    unlock,
  };
}
