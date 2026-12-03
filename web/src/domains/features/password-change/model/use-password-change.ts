import { changePassword } from 'domains/entities/auth';
import { Executor } from 'shared/api/executor';
import { useLoading } from 'shared/lib/composables/useLoading';
import { commonError, fieldError } from 'shared/lib/errors';
import { ref } from 'vue';

const MIN_PASSWORD_LEN = 8;

export interface PasswordChangeErrors {
  old?: string;
  new?: string;
  new2?: string;
  common?: string;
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

    const result = await Executor.run({
      request: changePassword(oldPassword.value, newPassword.value),
      loadingState,
      ignoreError: true, // ошибку показываем под полями
      onError(e) {
        errors.value = {
          old: fieldError(e, 'current_password', { invalid: 'Неверный текущий пароль.' }),
          new: fieldError(e, 'new_password'),
        };
        if (!errors.value.old && !errors.value.new)
          errors.value.common = commonError(e);
      },
    });
    return result.ok;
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
