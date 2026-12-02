import type { Router, RouteRecordRaw } from 'vue-router';
import { PageName } from 'shared/lib/types/app/pages';

// «Добавить» — внутри общего layout (шапка), любая роль: своих друзей и коллег добавляет каждый, родственников — редактор и админ.
export const pageRoute: RouteRecordRaw = {
  path: 'add',
  name: PageName.ADD_PAGE,
  component: () => import('./ui/AddPage.vue'),
};

export default (router: Router) => {
  router.addRoute(PageName.BASE_LAYOUT, pageRoute);
};
