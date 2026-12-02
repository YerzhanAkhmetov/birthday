import type { Router, RouteRecordRaw } from 'vue-router';
import { PageName } from 'shared/lib/types/app/pages';

// «Календарь» (главная) — внутри общего layout (шапка), любая роль, только просмотр (решение 14).
export const pageRoute: RouteRecordRaw = {
  path: 'calendar',
  name: PageName.CALENDAR_PAGE,
  component: () => import('./ui/CalendarPage.vue'),
};

export default (router: Router) => {
  router.addRoute(PageName.BASE_LAYOUT, pageRoute);
};
