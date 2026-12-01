import type { Router, RouteRecordRaw } from 'vue-router';
import { PageName } from 'shared/lib/types/app/pages';

// Вход — вне общего layout (без шапки); guest: вошедшего guard уводит в календарь.
export const pageRoute: RouteRecordRaw = {
  path: '/login',
  name: PageName.LOGIN_PAGE,
  meta: { guest: true },
  component: () => import('./ui/LoginPage.vue'),
};

export default (router: Router) => {
  router.addRoute(pageRoute);
};
