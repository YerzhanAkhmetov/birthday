import { AuthRepository } from 'domains/entities/auth';
import { Executor } from 'shared/api/executor';
import { ApiError } from 'shared/api/http';
import { useLoading } from 'shared/lib/composables/useLoading';
import { commonError, fieldError } from 'shared/lib/errors';
import { computed, onBeforeUnmount, ref } from 'vue';

const RESEND_SEC = 60; // на сервере — 1 код в минуту на логин
const MIN_PASSWORD_LEN = 8;

export type ResetStep = 'login' | 'code' | 'done';

export interface ResetErrors {
  login?: string;
  code?: string;
  new?: string;
  new2?: string;
  common?: string;
}

// tooMany — свой текст: общий говорит про «вход закрыт», а здесь речь о кодах
function errText(e: unknown): string {
  if (e instanceof ApiError && e.code === 'too_many_attempts') {
    const m = e.fields.retry_after_min;
    return `Слишком много запросов. Попробуйте через ${m || 1} мин.`;
  }
  return commonError(e);
}

// usePasswordReset — «Забыли пароль?» (шаг 12а-1): логин → код из Telegram + новый пароль → «Пароль изменён».
// Код получает только админ; ответ бэкенда одинаковый, есть такой логин или нет.
export function usePasswordReset(initialLogin: string) {
  const loadingState = useLoading();

  const step = ref<ResetStep>('login');
  const loginName = ref(initialLogin);
  const code = ref('');
  const newPassword = ref('');
  const newPassword2 = ref('');
  const errors = ref<ResetErrors>({});

  const resendLeft = ref(0);
  let resendTimer = 0;
  onBeforeUnmount(() => clearInterval(resendTimer));

  function startResendTimer() {
    resendLeft.value = RESEND_SEC;
    clearInterval(resendTimer);
    resendTimer = window.setInterval(() => {
      resendLeft.value = Math.max(0, resendLeft.value - 1);
      if (!resendLeft.value)
        clearInterval(resendTimer);
    }, 1000);
  }

  const codeOk = computed(() => /^\d{6}$/.test(code.value));

  // sendCode — true: код запрошен, открыт шаг «Введите код».
  async function sendCode(): Promise<boolean> {
    errors.value = {};
    if (!loginName.value.trim()) {
      errors.value.login = 'Введите логин.';
      return false;
    }
    let sent = false;
    await Executor.run({
      request: AuthRepository.createReset(loginName.value),
      loadingState,
      ignoreError: true, // ошибку показываем под полем
      onResult() {
        sent = true;
        step.value = 'code';
        code.value = '';
        startResendTimer();
      },
      onError(e) {
        errors.value = {
          login: fieldError(e, 'login'),
        };
        if (!errors.value.login)
          errors.value.common = errText(e);
      },
    });
    return sent;
  }

  // save — true: пароль сменён (шаг «Пароль изменён»); false — есть ошибки под полями.
  async function save(): Promise<boolean> {
    errors.value = {};
    if (!codeOk.value)
      errors.value.code = 'Введите 6 цифр из Telegram.';
    if ([...newPassword.value].length < MIN_PASSWORD_LEN)
      errors.value.new = 'Не короче 8 символов.';
    else if (newPassword.value !== newPassword2.value)
      errors.value.new2 = 'Пароли не совпадают.';
    if (Object.keys(errors.value).length)
      return false;

    let saved = false;
    await Executor.run({
      request: AuthRepository.confirmReset(loginName.value, code.value, newPassword.value),
      loadingState,
      ignoreError: true,
      onResult() {
        saved = true;
        newPassword.value = newPassword2.value = code.value = '';
        step.value = 'done';
      },
      onError(e) {
        errors.value = {
          code: fieldError(e, 'code', { invalid: 'Неверный или устаревший код. Запросите новый.' }),
          new: fieldError(e, 'new_password'),
        };
        if (!errors.value.code && !errors.value.new)
          errors.value.common = errText(e);
      },
    });
    return saved;
  }

  // setCode — только цифры (вставка «123 456» из Telegram тоже сработает). Возвращает очищенный код.
  function setCode(raw: string): string {
    code.value = raw.replace(/\D/g, '').slice(0, 6);
    return code.value;
  }

  return {
    step,
    loginName,
    code,
    newPassword,
    newPassword2,
    errors,
    resendLeft,
    isLoading: loadingState.isLoading,
    sendCode,
    save,
    setCode,
  };
}
