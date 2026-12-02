import type { TemplateKind } from 'domains/entities/template';
import type { Nullable } from 'shared/lib/types/app/app';
import type { Ref } from 'vue';
import { ChatRepository, useChatService } from 'domains/entities/chat';
import { usePersonService } from 'domains/entities/person';
import { fill, pickSample, useTemplateService } from 'domains/entities/template';
import { Executor } from 'shared/api/executor';
import { ApiError } from 'shared/api/http';
import { useLoading } from 'shared/lib/composables/useLoading';
import { commonError, fieldError } from 'shared/lib/errors';
import { toast } from 'shared/lib/overlay';
import { computed, reactive } from 'vue';

const EXT_RE = /^-?\d{5,}$/;

// Форма чата. before, tplDay, tplBefore — строкой: так их отдаёт AppSelect ("" — не выбран).
export interface IChatForm {
  name: string;
  ext: string;
  time: string;
  before: string;
  tplDay: string;
  tplBefore: string;
}

export interface IChatErrors {
  name: string;
  ext: string;
  time: string;
  tplDay: string;
  tplBefore: string;
}

const NO_ERRORS: IChatErrors = {
  name: '',
  ext: '',
  time: '',
  tplDay: '',
  tplBefore: '',
};

// useChatEdit — окно «Новый чат / Изменить чат»: название, ID в Telegram, время, «заранее», шаблоны + живой пример. Только админ.
export function useChatEdit(chatId: Ref<Nullable<number>>) {
  const loadingState = useLoading();
  const { findChat, fetchChats } = useChatService();
  const { templates, findTemplate } = useTemplateService();
  const { people } = usePersonService();

  const form = reactive<IChatForm>({
    name: '',
    ext: '',
    time: '09:00',
    before: '0',
    tplDay: '',
    tplBefore: '',
  });
  const errors = reactive<IChatErrors>({ ...NO_ERRORS });

  const optionsOf = (kind: TemplateKind) => templates.value
    .filter(t => t.kind === kind)
    .map(t => ({
      value: String(t.id),
      label: t.name,
    }));
  const dayOptions = computed(() => optionsOf('day'));
  const beforeTemplateOptions = computed(() => optionsOf('before'));
  const firstOf = (kind: TemplateKind) => String(templates.value.find(t => t.kind === kind)?.id ?? '');

  // Так будет выглядеть сообщение: напоминание (если включено), потом — в сам день
  const preview = computed(() => {
    const b = +form.before;
    const td = findTemplate(+form.tplDay);
    const tb = findTemplate(+form.tplBefore);
    return [
      ...(b && tb
        ? [
            fill(tb.text, pickSample(people.value, 'before'), b),
          ]
        : []),
      ...(td
        ? [
            fill(td.text, pickSample(people.value, 'day'), 0),
          ]
        : []),
    ];
  });

  // reset — окно открыли: форма из чата (или новая — с первыми шаблонами), ошибок нет.
  function reset() {
    const c = findChat(chatId.value);
    Object.assign(form, c
      ? {
          name: c.name,
          ext: c.ext,
          time: c.time,
          before: String(c.before),
          tplDay: String(c.tplDay),
          tplBefore: c.tplBefore
            ? String(c.tplBefore)
            : firstOf('before'),
        }
      : {
          name: '',
          ext: '',
          time: '09:00',
          before: '0',
          tplDay: firstOf('day'),
          tplBefore: firstOf('before'),
        });
    Object.assign(errors, NO_ERRORS);
  }

  const hasErrors = () => !!(errors.name || errors.ext || errors.time || errors.tplDay || errors.tplBefore);

  function validate(): boolean {
    Object.assign(errors, NO_ERRORS);
    form.name = form.name.trim();
    form.ext = form.ext.trim();
    if (!form.name)
      errors.name = 'Укажите название.';
    if (!EXT_RE.test(form.ext))
      errors.ext = 'Укажите ID: число, у групп начинается с «-100».';
    if (!form.tplDay)
      errors.tplDay = 'Создайте шаблон «в день рождения» в разделе ниже.';
    if (+form.before && !form.tplBefore)
      errors.tplBefore = 'Создайте шаблон напоминания в разделе ниже.';
    return !hasErrors();
  }

  function request() {
    const before = +form.before;
    const body = {
      name: form.name,
      external_id: form.ext,
      notify_time: form.time,
      days_before: before,
      template_day_id: +form.tplDay,
      template_before_id: before
        ? +form.tplBefore
        : 0,
    };
    const id = chatId.value;
    return id
      ? ChatRepository.updateChat(id, body)
      : ChatRepository.createChat(body);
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
        errors.ext = fieldError(e, 'external_id', { required: 'Укажите ID: число, у групп начинается с «-100».' });
        errors.time = fieldError(e, 'notify_time', { invalid: 'Укажите время, например 09:00.' });
        errors.tplDay = fieldError(e, 'template_day_id');
        errors.tplBefore = fieldError(e, 'template_before_id');
        if (e instanceof ApiError && e.code === 'chat_external_id_exists')
          errors.ext = 'Чат с таким ID уже добавлен.';
        if (!hasErrors())
          toast(commonError(e));
      },
    });
    if (!result.ok)
      return false;
    await fetchChats();
    toast('Чат сохранён');
    return true;
  }

  return {
    form,
    errors,
    dayOptions,
    beforeTemplateOptions,
    preview,
    isLoading: loadingState.isLoading,
    reset,
    save,
  };
}
