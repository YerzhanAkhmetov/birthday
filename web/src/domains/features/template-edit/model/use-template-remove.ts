import { useChatService } from 'domains/entities/chat';
import { TemplateRepository, useTemplateService } from 'domains/entities/template';
import { Executor } from 'shared/api/executor';
import { useLoading } from 'shared/lib/composables/useLoading';
import { askDelete, toast } from 'shared/lib/overlay';

// useTemplateRemove — удалить шаблон. Последний своего вида и выбранный в чате удалить нельзя —
// сразу говорим почему (бэк проверит ещё раз).
export function useTemplateRemove() {
  const loadingState = useLoading();
  const { templates, findTemplate, fetchTemplates } = useTemplateService();
  const { chats } = useChatService();

  async function removeTemplate(id: number): Promise<boolean> {
    const t = findTemplate(id);
    if (!t)
      return false;
    if (templates.value.filter(x => x.kind === t.kind).length < 2) {
      toast('Это последний шаблон такого вида — сначала создайте другой');
      return false;
    }
    const used = chats.value.filter(c => c.tplDay === id || c.tplBefore === id);
    if (used.length) {
      toast(`Шаблон выбран в чатах: ${used.map(c => c.name).join(', ')} — сначала выберите там другой`);
      return false;
    }
    // Решение 21: только после подтверждения. Тексты — из макета.
    const confirmed = await askDelete(`Удалить шаблон «${t.name}»?`, 'Текст шаблона пропадёт. Отменить будет нельзя.');
    if (!confirmed)
      return false;
    const result = await Executor.run({
      request: TemplateRepository.deleteTemplate(id),
      loadingState,
    });
    if (!result.ok)
      return false;
    await fetchTemplates();
    toast(`Шаблон «${t.name}» удалён`);
    return true;
  }

  return {
    isLoading: loadingState.isLoading,
    removeTemplate,
  };
}
