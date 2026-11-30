import { createRouter, createWebHistory } from "vue-router";
import { session, loadSession, can } from "./lib/session";
import { setUnauthorizedHandler } from "./api/http";

export const router = createRouter({
  history: createWebHistory(),
  routes: [
    { path: "/login", name: "login", component: () => import("./views/LoginView.vue"), meta: { guest: true } },
    { path: "/reset", name: "reset", component: () => import("./views/ResetView.vue"), meta: { guest: true } },
    { path: "/password", name: "password", component: () => import("./views/PasswordView.vue") },
    {
      path: "/",
      component: () => import("./views/AppLayout.vue"),
      children: [
        { path: "", redirect: { name: "calendar" } },
        { path: "calendar", name: "calendar", component: () => import("./views/CalendarView.vue") },
        { path: "people", name: "people", component: () => import("./views/PeopleView.vue") },
        { path: "add", name: "add", component: () => import("./views/AddView.vue") },
        { path: "chats", name: "chats", component: () => import("./views/ChatsView.vue"), meta: { admin: true } },
        { path: "users", name: "users", component: () => import("./views/UsersView.vue"), meta: { admin: true } },
      ],
    },
    { path: "/:pathMatch(.*)*", redirect: { name: "calendar" } },
  ],
});

// Куда пускать: не вошёл → вход; пароль от админа → только смена пароля; не админ → без чатов и пользователей.
router.beforeEach(async (to) => {
  if (!session.loaded) await loadSession();
  const me = session.me;
  if (!me) return to.meta.guest ? true : { name: "login" };
  if (me.must_change_password) return to.name === "password" ? true : { name: "password" };
  if (to.meta.guest || to.name === "password") return { name: "calendar" };
  if (to.meta.admin && !can.admin()) return { name: "calendar" };
  return true;
});

// Сессия кончилась посреди работы (401) → на вход.
setUnauthorizedHandler(() => {
  session.me = null;
  if (router.currentRoute.value.name !== "login") router.push({ name: "login" });
});
