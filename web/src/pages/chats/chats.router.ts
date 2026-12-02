import type { Router, RouteRecordRaw } from 'vue-router';
import { PageName } from 'shared/lib/types/app/pages';

// «Чаты» — внутри общего layout (шапка), только админ (guard по meta.admin; права проверяет бэкенд).
export const pageRoute: RouteRecordRaw = {
  path: 'chats',
  name: PageName.CHATS_PAGE,
  meta: { admin: true },
  component: () => import('./ui/ChatsPage.vue'),
};

export default (router: Router) => {
  router.addRoute(PageName.BASE_LAYOUT, pageRoute);
};
