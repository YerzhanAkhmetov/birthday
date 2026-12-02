import type { Nullable } from 'shared/lib/types/app/app';
import type { ITemplate } from './template.dto';
import { defineStore } from 'pinia';
import { shallowRef } from 'vue';

const STORE_ID = 'template';

// Шаблоны сообщений. Запросы делает сервис, а не store. Массив заменяется целиком — shallowRef.
export const useTemplateStore = defineStore(STORE_ID, () => {
  const templates = shallowRef<ITemplate[]>([]);
  const loaded = shallowRef(false);

  function findTemplate(id: Nullable<number>): ITemplate | undefined {
    return id
      ? templates.value.find(t => t.id === id)
      : undefined;
  }

  // имя шаблона для карточки чата; нет такого — «—»
  function templateName(id: number): string {
    return findTemplate(id)?.name ?? '—';
  }

  return {
    templates,
    loaded,
    findTemplate,
    templateName,
  };
});
