import type { ExecutorResult } from 'shared/api/executor';
import type { ITemplateListDTO } from './template.dto';
import { storeToRefs } from 'pinia';
import { Executor } from 'shared/api/executor';
import { useLoading } from 'shared/lib/composables/useLoading';
import { TemplateRepository } from '../api/template.repository';
import { toTemplate } from './template.dto';
import { useTemplateStore } from './template.store';

// Сервис сущности — чтение: запрос через Executor, состояние запроса, запись в store.
// Изменения (сохранить, удалить) — в сервисе фичи template-edit.
export function useTemplateService() {
  const loadingState = useLoading();
  const templateStore = useTemplateStore();
  const { templates, loaded } = storeToRefs(templateStore);

  // fetchTemplates — как в макете: сначала «в день», потом «заранее»; внутри — по порядку создания.
  async function fetchTemplates(options: { ignoreError?: boolean } = {}): Promise<ExecutorResult<ITemplateListDTO>> {
    return Executor.run({
      request: TemplateRepository.fetchTemplates(),
      loadingState,
      ignoreError: options.ignoreError,
      onResult(data) {
        templates.value = data.results
          .map(toTemplate)
          .sort((a, b) => {
            if (a.kind === b.kind)
              return a.id - b.id;
            return a.kind === 'day'
              ? -1
              : 1;
          });
        loaded.value = true;
      },
    });
  }

  return {
    templates,
    loaded,
    findTemplate: templateStore.findTemplate,
    templateName: templateStore.templateName,
    isLoading: loadingState.isLoading,
    fetchTemplates,
  };
}
