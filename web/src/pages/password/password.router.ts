import type { Router, RouteRecordRaw } from 'vue-router';
import { PageName } from 'shared/lib/types/app/pages';

// «Придумайте свой пароль» — вне общего layout; guard держит здесь, пока пароль от админа (must_change_password).
export const pageRoute: RouteRecordRaw = {
  path: '/password',
  name: PageName.PASSWORD_PAGE,
  component: () => import('./ui/PasswordPage.vue'),
};

export default (router: Router) => {
  router.addRoute(pageRoute);
};
