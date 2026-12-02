import { PageName } from 'shared/lib/types/app/pages';
import { createRouter, createWebHistory } from 'vue-router';

export const router = createRouter({
  history: createWebHistory(),
  routes: [
    {
      path: '/',
      name: PageName.BASE_LAYOUT,
      redirect: { name: PageName.CALENDAR_PAGE },
      // layout ещё старый (до Ф6); экраны внутри него — дети, их добавляют страницы (pages/*/*.router.ts)
      component: () => import('legacy/views/AppLayout.vue'),
      children: [],
    },
    // неизвестный адрес → календарь (после страниц: addRoute кладёт их раньше по приоритету)
    {
      path: '/:pathMatch(.*)*',
      redirect: { name: PageName.CALENDAR_PAGE },
    },
  ],
});
