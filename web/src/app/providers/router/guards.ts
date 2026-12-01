import type { Router } from 'vue-router';
import { can, loadSession } from 'legacy/lib/session';
import { setUnauthorizedHandler } from 'shared/api/http';
import { PageName } from 'shared/lib/types/app/pages';
import { useAuthStoreOutside } from 'shared/stores/auth.store';

// Куда пускать: не вошёл → вход; пароль от админа → только смена пароля; не админ → без чатов и пользователей.
// Права всё равно проверяет бэкенд в каждой ручке — здесь только чтобы не показывать лишнее.
export function setupRouterGuards(router: Router) {
  const auth = useAuthStoreOutside();

  router.beforeEach(async (to) => {
    if (!auth.loaded)
      await loadSession();
    const me = auth.me;
    if (!me) {
      return to.meta.guest
        ? true
        : { name: PageName.LOGIN_PAGE };
    }
    if (me.must_change_password) {
      return to.name === PageName.PASSWORD_PAGE
        ? true
        : { name: PageName.PASSWORD_PAGE };
    }
    if (to.meta.guest || to.name === PageName.PASSWORD_PAGE)
      return { name: PageName.CALENDAR_PAGE };
    if (to.meta.admin && !can.admin())
      return { name: PageName.CALENDAR_PAGE };
    return true;
  });

  // Сессия кончилась посреди работы (401) → на вход.
  setUnauthorizedHandler(() => {
    auth.me = null;
    if (router.currentRoute.value.name !== PageName.LOGIN_PAGE)
      router.push({ name: PageName.LOGIN_PAGE });
  });
}
