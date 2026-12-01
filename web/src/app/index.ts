import { createApp } from 'vue';
import App from './App.vue';
import { registerPages } from './providers/register-pages';
import { setupRouterGuards } from './providers/router/guards';
import { router } from './providers/router/router';
import { store } from './providers/store';
// порядок как в макете: сначала стили макета, потом тема «пергамент»
import './styles/mockup.css';
import './styles/theme-parchment.css';

// Порядок как в шаблоне: store → маршруты страниц → router → guards → mount.
export function initialize() {
  const app = createApp(App);
  app.use(store);
  registerPages(router);
  app.use(router);
  setupRouterGuards(router);
  app.mount('#app');
}
