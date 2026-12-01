import { PageName } from 'shared/lib/types/app/pages';
import { createRouter, createWebHistory } from 'vue-router';
import { legacyLayoutChildren } from './legacy-routes';

export const router = createRouter({
  history: createWebHistory(),
  routes: [
    {
      path: '/',
      name: PageName.BASE_LAYOUT,
      redirect: { name: PageName.CALENDAR_PAGE },
      component: () => import('legacy/views/AppLayout.vue'),
      children: [...legacyLayoutChildren],
    },
    // неизвестный адрес → календарь (после страниц: addRoute кладёт их раньше по приоритету)
    {
      path: '/:pathMatch(.*)*',
      redirect: { name: PageName.CALENDAR_PAGE },
    },
  ],
});
