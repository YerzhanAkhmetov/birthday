import { loadSession, MeRepository } from 'domains/entities/auth';
import { Executor } from 'shared/api/executor';
import { useLoading } from 'shared/lib/composables/useLoading';
import { askDelete, toast } from 'shared/lib/overlay';
import { useAuthStore } from 'shared/stores/auth.store';
import { onBeforeUnmount, shallowRef } from 'vue';

const POLL_MS = 3000;
const LINK_TTL_MS = 15 * 60_000;

// useTelegramLink — личка Telegram в профиле (решения 22, 28). Ссылка t.me/<бот>?start=<код> — код живёт 15 минут.
// Пока ждём нажатия Start, раз в 3 с спрашиваем /auth/me: привязалось → tg_linked.
export function useTelegramLink() {
  const auth = useAuthStore();
  const loadingState = useLoading();

  const waiting = shallowRef(false);
  const url = shallowRef('');
  let timer: ReturnType<typeof setInterval> | undefined;

  function stop() {
    clearInterval(timer);
    timer = undefined;
    waiting.value = false;
  }
  onBeforeUnmount(stop);

  function poll(until: number) {
    clearInterval(timer);
    timer = setInterval(async () => {
      if (Date.now() > until)
        return stop();
      await loadSession().catch(() => {});
      if (auth.me?.tg_linked) {
        stop();
        toast('Telegram подключён — бот прислал приветствие');
      }
    }, POLL_MS);
  }

  async function link() {
    // окно открываем сразу по нажатию — открытое после ответа сервера браузер заблокирует как всплывающее
    const w = window.open('about:blank', '_blank');
    if (w)
      w.opener = null; // t.me не получит ссылку на нашу вкладку
    const result = await Executor.run({
      request: MeRepository.createTelegramLink(),
      loadingState,
    });
    if (!result.ok) {
      w?.close();
      return;
    }
    url.value = result.data.url;
    if (w)
      w.location.href = result.data.url;
    waiting.value = true;
    poll(Date.parse(result.data.expires_at) || Date.now() + LINK_TTL_MS);
  }

  async function unlink() {
    if (!(await askDelete('Отключить Telegram?', 'Бот перестанет писать вам в личку. Подключить снова можно в любой момент.', 'Отключить')))
      return;
    const result = await Executor.run({
      request: MeRepository.deleteTelegram().then(loadSession),
      loadingState,
    });
    if (result.ok)
      toast('Telegram отключён');
  }

  return {
    waiting,
    url,
    isLoading: loadingState.isLoading,
    stop,
    link,
    unlink,
  };
}
