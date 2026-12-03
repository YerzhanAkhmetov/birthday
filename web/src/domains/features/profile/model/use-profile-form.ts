import type { IMeUpdateDTO } from 'domains/entities/auth';
import type { IMeDTO } from 'shared/model/auth.dto';
import type { IDmSettings } from '../lib/tg-preview';
import type { useAvatarPick } from './use-avatar-pick';
import { changePassword, MeRepository } from 'domains/entities/auth';
import { usePersonService } from 'domains/entities/person';
import { Executor } from 'shared/api/executor';
import { ApiError } from 'shared/api/http';
import { useLoading } from 'shared/lib/composables/useLoading';
import { commonError, fieldError } from 'shared/lib/errors';
import { toast } from 'shared/lib/overlay';
import { phoneRest, showPhone } from 'shared/lib/phone';
import { avatarUrl } from 'shared/lib/ui';
import { useAuthStore } from 'shared/stores/auth.store';
import { computed, reactive } from 'vue';
import { tgPreview } from '../lib/tg-preview';

const MIN_PASSWORD_LEN = 8;
const EMAIL_RE = /^[^\s@]+@[^\s@][^\s.@]*\.[^\s@]{2,}$/;
const PHONE_DIGITS = 10;
const BAD_PHONE = 'Номер неполный: нужно 10 цифр после +7.';
const BAD_EMAIL = 'Похоже, в почте опечатка: нужен вид name@mail.kz.';

export interface IProfileForm {
  last: string;
  first: string;
  middle: string;
  date: string;
  noYear: boolean;
  phone: string;
  email: string;
  dm: IDmSettings;
  old: string;
  new1: string;
  new2: string;
}

export interface IProfileErrors {
  last: string;
  first: string;
  date: string;
  phone: string;
  email: string;
  old: string;
  new1: string;
  new2: string;
}

// порядок — как поля в окне: фокус уходит на первое поле с ошибкой
export const PROFILE_FIELDS = [
  'last',
  'first',
  'date',
  'phone',
  'email',
  'old',
  'new1',
  'new2',
] as const;
export type ProfileField = (typeof PROFILE_FIELDS)[number];

const NO_ERRORS: IProfileErrors = {
  last: '',
  first: '',
  date: '',
  phone: '',
  email: '',
  old: '',
  new1: '',
  new2: '',
};

export const DM_BEFORE_OPTIONS = [
  { value: '0', label: 'Нет, только в день' },
  { value: '1', label: 'За 1 день' },
  { value: '3', label: 'За 3 дня' },
  { value: '7', label: 'За неделю' },
];

type Stage = 'profile' | 'photo' | 'password';

// useProfileForm — «Мой профиль» (решение 22): любая роль, только про себя. Всё применяется по «Сохранить»:
// профиль → фото → пароль. Фото выбирает useAvatarPick, его передаёт окно.
export function useProfileForm(avatar: ReturnType<typeof useAvatarPick>) {
  const auth = useAuthStore();
  const loadingState = useLoading();
  const { people, contacts, loaded, findPerson, fetchAll } = usePersonService();

  const me = computed(() => auth.me as IMeDTO); // окно рисуют только при вошедшем
  const myPerson = computed(() => findPerson(+me.value.person_id)); // своя запись в календаре (если связан)

  const form = reactive<IProfileForm>({
    last: '',
    first: '',
    middle: '',
    date: '',
    noYear: false,
    phone: '',
    email: '',
    dm: {
      time: '09:00',
      before: '0',
      friends: true,
      colleagues: true,
      relatives: false,
    },
    old: '',
    new1: '',
    new2: '',
  });
  const errors = reactive<IProfileErrors>({ ...NO_ERRORS });

  const preview = computed(() => tgPreview(form.dm, contacts.value, people.value, +me.value.person_id));

  const clearErrors = () => {
    Object.assign(errors, NO_ERRORS);
    avatar.fileError.value = '';
  };
  const firstError = (): ProfileField | undefined => PROFILE_FIELDS.find(k => errors[k]);
  const hasErrors = () => !!firstError() || !!avatar.fileError.value;

  // reset — окно открыли: нужна своя запись в календаре и семьи; форма — из «я».
  async function reset() {
    if (!loaded.value)
      await fetchAll({ ignoreError: true });
    const m = me.value;
    const p = myPerson.value;
    Object.assign(form, {
      last: p?.last ?? '',
      first: p?.first ?? '',
      middle: p?.middle ?? '',
      date: p?.date ?? '',
      noYear: p?.noYear ?? false,
      phone: showPhone(m.phone),
      email: m.email,
      dm: {
        time: m.dm_time || '09:00',
        before: String(m.dm_days_before),
        friends: m.dm_friends,
        colleagues: m.dm_colleagues,
        relatives: m.dm_relatives,
      },
      old: '',
      new1: '',
      new2: '',
    });
    clearErrors();
    avatar.reset(avatarUrl(m.id, m.avatar_version));
  }

  function validate() {
    if (myPerson.value) {
      if (!form.last.trim())
        errors.last = 'Укажите фамилию.';
      if (!form.first.trim())
        errors.first = 'Укажите имя.';
      if (!form.date)
        errors.date = 'Выберите день, месяц и год (или «Не знаю»).';
    }
    if (form.phone && phoneRest(form.phone).length !== PHONE_DIGITS)
      errors.phone = BAD_PHONE;
    const em = form.email.trim();
    if (em && !EMAIL_RE.test(em))
      errors.email = BAD_EMAIL;
    if (form.old || form.new1 || form.new2) {
      if (!form.old)
        errors.old = 'Введите текущий пароль, чтобы поменять его.';
      if (form.new1.length < MIN_PASSWORD_LEN)
        errors.new1 = 'Не короче 8 символов.';
      else if (form.new1 !== form.new2)
        errors.new2 = 'Пароли не совпадают.';
    }
  }

  function body(): IMeUpdateDTO {
    const b: IMeUpdateDTO = {
      phone: form.phone,
      email: form.email.trim(),
      dm_time: form.dm.time,
      dm_days_before: +form.dm.before,
      dm_friends: form.dm.friends,
      dm_colleagues: form.dm.colleagues,
      dm_relatives: form.dm.relatives,
    };
    if (myPerson.value) {
      b.person = {
        last_name: form.last.trim(),
        first_name: form.first.trim(),
        middle_name: form.middle.trim(),
        birth_date: form.date,
        birth_year_known: !form.noYear,
      };
      b.display_name = form.first.trim(); // как в макете: имя в шапке — имя из своей записи
    }
    return b;
  }

  // Ошибка этапа — под поля. Профиль и фото к этапу «пароль» уже сохранены.
  function showError(stage: Stage, e: unknown) {
    if (stage === 'profile') {
      errors.last = fieldError(e, 'last_name');
      errors.first = fieldError(e, 'first_name');
      errors.date = fieldError(e, 'birth_date', { invalid: 'Проверьте дату: год не раньше 1900 и не в будущем.' });
      errors.phone = fieldError(e, 'phone', { invalid: BAD_PHONE });
      errors.email = fieldError(e, 'email', { invalid: BAD_EMAIL });
    } else if (stage === 'photo') {
      avatar.fileError.value = fieldError(e, 'data', { invalid: 'Это не картинка.', too_long: 'Файл слишком большой.' }) || commonError(e);
    } else {
      errors.old = fieldError(e, 'current_password', { invalid: 'Неверный текущий пароль.' });
      errors.new1 = fieldError(e, 'new_password');
      if (!errors.old && !errors.new1)
        errors.old = commonError(e);
      toast('Профиль сохранён, а пароль — нет: проверьте поля пароля');
    }
    if (!hasErrors()) {
      toast(e instanceof ApiError
        ? commonError(e)
        : 'Не удалось сохранить. Попробуйте ещё раз.');
    }
  }

  // save — true: всё сохранено (окно можно закрыть); false — ошибки под полями (фокус ставит окно) или тост.
  async function save(): Promise<boolean> {
    clearErrors();
    validate();
    if (hasErrors())
      return false;

    const withPassword = !!form.old;
    let stage: Stage = 'profile';
    const request = async () => {
      let m = await MeRepository.updateMe(body());

      stage = 'photo';
      if (avatar.photo.value) {
        const r = await MeRepository.updateAvatar(avatar.photo.value);
        m = { ...m, avatar_version: r.avatar_version };
      } else if (avatar.photo.value === null) {
        await MeRepository.deleteAvatar();
        m = { ...m, avatar_version: '0' };
      }
      auth.me = m;

      stage = 'password';
      if (withPassword)
        await changePassword(form.old, form.new1);
    };
    const result = await Executor.run({
      request: request(),
      loadingState,
      ignoreError: true, // ошибки — под полями своего этапа
      onError: e => showError(stage, e),
    });
    if (!result.ok)
      return false;

    if (myPerson.value)
      await fetchAll({ ignoreError: true }); // своя запись в календаре могла поменяться
    toast(withPassword
      ? 'Профиль сохранён, пароль изменён'
      : 'Профиль сохранён');
    return true;
  }

  return {
    me,
    myPerson,
    form,
    errors,
    preview,
    isLoading: loadingState.isLoading,
    firstError,
    reset,
    save,
  };
}
