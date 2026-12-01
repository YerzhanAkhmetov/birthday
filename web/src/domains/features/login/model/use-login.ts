import type { IMeDTO } from 'shared/model/auth.dto';
import { AuthRepository } from 'domains/entities/auth';
import { Executor } from 'shared/api/executor';
import { ApiError } from 'shared/api/http';
import { useLoading } from 'shared/lib/composables/useLoading';
import { commonError } from 'shared/lib/errors';
import { useAuthStore } from 'shared/stores/auth.store';
import { computed, nextTick, onBeforeUnmount, ref } from 'vue';

// 2FA админа (решение 29): ждём «Это я» в Telegram — опрос раз в 2 с, не дольше 5 минут
const POLL_MS = 2000;
const WAIT_SEC = 5 * 60;

export type LoginField = 'login' | 'password';

export interface UseLoginOptions {
  initialLogin: string; // после «Пароль изменён» логин уже введён
  onEntered: (me: IMeDTO) => void; // вошли — сразу или после «Это я»
  focus: (field: LoginField) => void; // UI ставит фокус (сценарий про DOM не знает)
}

// useLogin — сценарий входа: форма → вошли, или форма → ждём «Это я» в Telegram → вошли / отказ / время вышло.
export function useLogin(options: UseLoginOptions) {
  const auth = useAuthStore();
  const loadingState = useLoading();

  const loginName = ref(options.initialLogin);
  const password = ref('');
  const error = ref('');

  const waitId = ref(''); // не пусто — экран «Подтвердите вход в Telegram»
  const secondsLeft = ref(WAIT_SEC);
  const timeLeftText = computed(() => `${Math.floor(secondsLeft.value / 60)}:${String(secondsLeft.value % 60).padStart(2, '0')}`);
  let pollTimer = 0;
  let tickTimer = 0;

  function stopWait() {
    clearTimeout(pollTimer);
    clearInterval(tickTimer);
    waitId.value = '';
  }
  onBeforeUnmount(stopWait);

  function enter(me: IMeDTO) {
    auth.me = me;
    options.onEntered(me);
  }

  // backToForm — отказ / время вышло / «Отмена»: снова форма входа с текстом причины
  async function backToForm(text: string) {
    stopWait();
    error.value = text;
    await nextTick();
    options.focus('password');
  }

  function startWait(id: string) {
    waitId.value = id;
    secondsLeft.value = WAIT_SEC;
    const until = Date.now() + WAIT_SEC * 1000;
    tickTimer = window.setInterval(() => {
      secondsLeft.value = Math.max(0, Math.round((until - Date.now()) / 1000));
    }, 1000);
    pollTimer = window.setTimeout(poll, POLL_MS);
  }

  // poll — без Executor: фоновый опрос, сбой сети не показываем, а просто пробуем снова.
  async function poll() {
    const id = waitId.value;
    if (!id)
      return;
    try {
      const rep = await AuthRepository.readTwoFactor(id);
      if (waitId.value !== id)
        return; // пока ждали ответа, нажали «Отмена»
      if (rep.status === 'ok' && rep.me) {
        stopWait();
        enter(rep.me);
        return;
      }
      if (rep.status === 'denied')
        return backToForm('Вход отклонён в Telegram.');
      if (rep.status === 'expired')
        return backToForm('Время вышло — войдите ещё раз.');
    } catch (e) {
      if (waitId.value !== id)
        return;
      // 404 — запрос устарел или сменилась сеть (IP); сбой сети — просто пробуем снова
      if (e instanceof ApiError && e.status >= 400 && e.status < 500 && e.code !== 'too_many_attempts') {
        return backToForm(e.code === 'object_not_found'
          ? 'Запрос на вход устарел — войдите ещё раз.'
          : commonError(e));
      }
    }
    pollTimer = window.setTimeout(poll, POLL_MS);
  }

  async function submit() {
    if (!loginName.value.trim() || !password.value) {
      error.value = 'Введите логин и пароль.';
      options.focus(loginName.value.trim()
        ? 'password'
        : 'login');
      return;
    }
    error.value = '';
    await Executor.run({
      request: AuthRepository.login(loginName.value, password.value),
      loadingState,
      ignoreError: true, // ошибку показываем под паролем
      onResult(me) {
        password.value = '';
        if (me.two_factor_id)
          startWait(me.two_factor_id);
        else
          enter(me);
      },
      onError(e) {
        error.value = commonError(e);
        password.value = '';
        options.focus('password');
      },
    });
  }

  return {
    loginName,
    password,
    error,
    isLoading: loadingState.isLoading,
    waitId,
    timeLeftText,
    submit,
    cancelWait: () => backToForm(''),
  };
}
