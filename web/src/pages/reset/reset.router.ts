import type { Router, RouteRecordRaw } from 'vue-router';
import { PageName } from 'shared/lib/types/app/pages';

// «Забыли пароль?» — вне общего layout, только для невошедших.
export const pageRoute: RouteRecordRaw = {
  path: '/reset',
  name: PageName.RESET_PAGE,
  meta: { guest: true },
  component: () => import('./ui/ResetPage.vue'),
};

export default (router: Router) => {
  router.addRoute(pageRoute);
};
