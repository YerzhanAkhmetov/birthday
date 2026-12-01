import type { DefaultModule } from 'shared/lib/types/app/app';
import type { Router } from 'vue-router';

interface AppPage {
  router?: (router: Router) => void;
}

// Слой pages: каждая страница отдаёт свой маршрут через index.ts (как в шаблоне).
// Пока страниц нет — все экраны в legacy-routes.ts; переносим по одной (шаги Ф1–Ф6).
const pages = import.meta.glob<DefaultModule<AppPage>>('/src/pages/*/index.ts', { eager: true });

export function registerPages(router: Router) {
  Object.keys(pages)
    .sort()
    .forEach((key) => {
      pages[key]?.default.router?.(router);
    });
}
