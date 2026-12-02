import type { DefaultModule } from 'shared/lib/types/app/app';
import type { Router } from 'vue-router';

interface AppPage {
  router?: (router: Router) => void;
}

// Слой pages: каждая страница отдаёт свой маршрут через index.ts (как в шаблоне).
// Все экраны уже здесь (Ф1–Ф5); из legacy/ остался только общий layout (шапка, профиль) — Ф6.
const pages = import.meta.glob<DefaultModule<AppPage>>('/src/pages/*/index.ts', { eager: true });

export function registerPages(router: Router) {
  Object.keys(pages)
    .sort()
    .forEach((key) => {
      pages[key]?.default.router?.(router);
    });
}
