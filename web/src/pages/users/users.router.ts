import type { Router, RouteRecordRaw } from 'vue-router';
import { PageName } from 'shared/lib/types/app/pages';

// «Пользователи» — внутри общего layout (шапка), только админ (guard по meta.admin; права проверяет бэкенд).
export const pageRoute: RouteRecordRaw = {
  path: 'users',
  name: PageName.USERS_PAGE,
  meta: { admin: true },
  component: () => import('./ui/UsersPage.vue'),
};

export default (router: Router) => {
  router.addRoute(PageName.BASE_LAYOUT, pageRoute);
};
