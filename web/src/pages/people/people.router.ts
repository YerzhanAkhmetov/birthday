import type { Router, RouteRecordRaw } from 'vue-router';
import { PageName } from 'shared/lib/types/app/pages';

// «Все люди» — внутри общего layout (шапка), любая роль: свой список видит каждый, родственников меняют редактор и админ.
export const pageRoute: RouteRecordRaw = {
  path: 'people',
  name: PageName.PEOPLE_PAGE,
  component: () => import('./ui/PeoplePage.vue'),
};

export default (router: Router) => {
  router.addRoute(PageName.BASE_LAYOUT, pageRoute);
};
