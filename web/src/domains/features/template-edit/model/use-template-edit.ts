import type { TemplateKind } from 'domains/entities/template';
import type { Nullable } from 'shared/lib/types/app/app';
import type { Ref } from 'vue';
import { usePersonService } from 'domains/entities/person';
import { fill, pickSample, TemplateRepository, useTemplateService } from 'domains/entities/template';
import { Executor } from 'shared/api/executor';
import { useLoading } from 'shared/lib/composables/useLoading';
import { commonError, fieldError } from 'shared/lib/errors';
import { toast } from 'shared/lib/overlay';
import { computed, reactive } from 'vue';

const NEW_TEXT = '🎉 Сегодня день рождения: {фио}!\nТекст поздравления…';
const NAME_VAR_RE = /\{(?:имя|фио)\}/;

export interface ITemplateForm {
  name: string;
  kind: TemplateKind;
  text: string;
}

export interface ITemplateErrors {
  name: string;
  text: string;
}

const NO_ERRORS: ITemplateErrors = { name: '', text: '' };

// useTemplateEdit — окно шаблона (решение 13): название, вид, текст с подстановками + живой пример.
export function useTemplateEdit(templateId: Ref<Nullable<number>>) {
  const loadingState = useLoading();
  const { findTemplate, fetchTemplates } = useTemplateService();
  const { people } = usePersonService();

  const form = reactive<ITemplateForm>({ name: '', kind: 'day', text: '' });
  const errors = reactive<ITemplateErrors>({ ...NO_ERRORS });

  const preview = computed(() => fill(form.text, pickSample(people.value, form.kind), form.kind === 'day'
    ? 0
    : 3) || '…');

  // reset — окно открыли: форма из шаблона (или новая с заготовкой текста), ошибок нет.
  function reset() {
    const t = findTemplate(templateId.value);
    Object.assign(form, t
      ? { name: t.name, kind: t.kind, text: t.text }
      : { name: '', kind: 'day', text: NEW_TEXT });
    Object.assign(errors, NO_ERRORS);
  }

  const hasErrors = () => !!(errors.name || errors.text);

  function validate(): boolean {
    Object.assign(errors, NO_ERRORS);
    form.name = form.name.trim();
    form.text = form.text.trim();
    if (!form.name)
      errors.name = 'Укажите название.';
    if (!form.text || !NAME_VAR_RE.test(form.text))
      errors.text = 'Напишите текст — минимум имя именинника: {имя} или {фио}.';
    return !hasErrors();
  }

  // Вид шаблона после создания не меняется: шаблон может быть уже выбран в чатах.
  function request() {
    const id = templateId.value;
    return id
      ? TemplateRepository.updateTemplate(id, { name: form.name, text: form.text })
      : TemplateRepository.createTemplate({ name: form.name, kind: form.kind, text: form.text });
  }

  // save — true: сохранили (окно можно закрыть); false — ошибки под полями или тост.
  async function save(): Promise<boolean> {
    if (!validate())
      return false;
    const result = await Executor.run({
      request: request(),
      loadingState,
      ignoreError: true, // ошибки полей — под полями; тост — только если поле не нашлось
      onError(e) {
        errors.name = fieldError(e, 'name', { too_long: 'Не длиннее 100 символов.' });
        errors.text = fieldError(e, 'text', { too_long: 'Не длиннее 2000 символов.' });
        if (!hasErrors())
          toast(commonError(e));
      },
    });
    if (!result.ok)
      return false;
    await fetchTemplates();
    toast('Шаблон сохранён');
    return true;
  }

  return {
    form,
    errors,
    preview,
    isLoading: loadingState.isLoading,
    reset,
    save,
  };
}
