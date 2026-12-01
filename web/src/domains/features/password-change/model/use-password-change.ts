import { AuthRepository } from 'domains/entities/auth';
import { Executor } from 'shared/api/executor';
import { useLoading } from 'shared/lib/composables/useLoading';
import { commonError, fieldError } from 'shared/lib/errors';
import { useAuthStoreOutside } from 'shared/stores/auth.store';
import { ref } from 'vue';

const MIN_PASSWORD_LEN = 8;

export interface PasswordChangeErrors {
  old?: string;
  new?: string;
  new2?: string;
  common?: string;
}

// changePassword — сменить свой пароль. После смены флаг «пароль от админа» снят — guard больше не держит на этом экране.
// Обычная функция: её зовёт и экран «Придумайте свой пароль», и профиль (legacy, до Ф6).
export async function changePassword(currentPassword: string, newPassword: string): Promise<void> {
  await AuthRepository.updatePassword(currentPassword, newPassword);
  const auth = useAuthStoreOutside();
  if (auth.me)
    auth.me.must_change_password = false;
}

// usePasswordChange — форма «Придумайте свой пароль» (решение 26): пароль от админа → свой.
export function usePasswordChange() {
  const loadingState = useLoading();

  const oldPassword = ref('');
  const newPassword = ref('');
  const newPassword2 = ref('');
  const errors = ref<PasswordChangeErrors>({});

  // submit — true: пароль сменён; false — есть ошибки под полями.
  async function submit(): Promise<boolean> {
    errors.value = {};
    if (!oldPassword.value)
      errors.value.old = 'Введите пароль, который выдал администратор.';
    if ([...newPassword.value].length < MIN_PASSWORD_LEN)
      errors.value.new = 'Не короче 8 символов.';
    else if (newPassword.value !== newPassword2.value)
      errors.value.new2 = 'Пароли не совпадают.';
    if (Object.keys(errors.value).length)
      return false;

    let saved = false;
    await Executor.run({
      request: changePassword(oldPassword.value, newPassword.value),
      loadingState,
      ignoreError: true, // ошибку показываем под полями
      onResult() {
        saved = true;
      },
      onError(e) {
        errors.value = {
          old: fieldError(e, 'current_password', { invalid: 'Неверный текущий пароль.' }),
          new: fieldError(e, 'new_password'),
        };
        if (!errors.value.old && !errors.value.new)
          errors.value.common = commonError(e);
      },
    });
    return saved;
  }

  return {
    oldPassword,
    newPassword,
    newPassword2,
    errors,
    isLoading: loadingState.isLoading,
    submit,
  };
}
