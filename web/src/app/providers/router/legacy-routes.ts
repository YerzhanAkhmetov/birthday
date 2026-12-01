import type { RouteRecordRaw } from 'vue-router';
import { PageName } from 'shared/lib/types/app/pages';

// Экраны, которые ещё не перенесены в pages/ (как modules/ в шаблоне). Перенёс экран — убрал строку отсюда.
export const legacyRoutes: RouteRecordRaw[] = [
  {
    path: '/login',
    name: PageName.LOGIN_PAGE,
    component: () => import('legacy/views/LoginView.vue'),
    meta: { guest: true },
  },
  {
    path: '/reset',
    name: PageName.RESET_PAGE,
    component: () => import('legacy/views/ResetView.vue'),
    meta: { guest: true },
  },
  {
    path: '/password',
    name: PageName.PASSWORD_PAGE,
    component: () => import('legacy/views/PasswordView.vue'),
  },
];

// Экраны внутри общего layout (шапка, профиль) — дети PageName.BASE_LAYOUT.
export const legacyLayoutChildren: RouteRecordRaw[] = [
  {
    path: 'calendar',
    name: PageName.CALENDAR_PAGE,
    component: () => import('legacy/views/CalendarView.vue'),
  },
  {
    path: 'people',
    name: PageName.PEOPLE_PAGE,
    component: () => import('legacy/views/PeopleView.vue'),
  },
  {
    path: 'add',
    name: PageName.ADD_PAGE,
    component: () => import('legacy/views/AddView.vue'),
  },
  {
    path: 'chats',
    name: PageName.CHATS_PAGE,
    component: () => import('legacy/views/ChatsView.vue'),
    meta: { admin: true },
  },
  {
    path: 'users',
    name: PageName.USERS_PAGE,
    component: () => import('legacy/views/UsersView.vue'),
    meta: { admin: true },
  },
];
