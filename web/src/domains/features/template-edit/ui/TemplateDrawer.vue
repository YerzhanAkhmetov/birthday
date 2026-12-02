<!-- Окно шаблона из макета (#tplDrawer, решение 13): название, вид, текст с подстановками (кнопки вставки) + живой пример. -->
<template>
  <AppDrawer
    id="tplDrawer"
    :open="open"
    labelledby="tTitle"
    @close="emit('close')"
  >
    <div class="drawer-head">
      <h2 id="tTitle" class="display">{{ id ? "Изменить шаблон" : "Новый шаблон" }}</h2>
      <button
        class="btn btn-ghost btn-icon"
        aria-label="Закрыть"
        @click="emit('close')"
      ><svg class="i"><use href="#i-x" /></svg></button>
    </div>
    <form
      id="tplForm"
      class="drawer-body"
      novalidate
      @submit.prevent="onSave"
    >
      <div class="row2">
        <div class="field">
          <label for="tName">Название</label>
          <input
            id="tName"
            ref="nameEl"
            v-model="form.name"
            :class="{ invalid: errors.name }"
            maxlength="100"
            placeholder="Тёплый"
            autocomplete="off"
          >
          <div v-if="errors.name" class="err-text">{{ errors.name }}</div>
        </div>
        <div class="field">
          <label for="tKind">Когда</label>
          <!-- вид после создания не меняется: шаблон может быть уже выбран в чатах -->
          <AppSelect
            id="tKind"
            v-model="form.kind"
            :options="KIND_OPTIONS"
            :disabled="!!id"
          />
        </div>
      </div>
      <div class="field">
        <label for="tText">Текст</label>
        <textarea
          id="tText"
          ref="textEl"
          v-model="form.text"
          :class="{ invalid: errors.text }"
          rows="5"
          maxlength="2000"
        />
        <div
          id="vars"
          class="vars"
          aria-label="Вставить в текст"
        >
          <button
            v-for="[v, l] in VARS"
            :key="v"
            type="button"
            :title="l"
            @click="insertVar(v)"
          >{{ v }}</button>
        </div>
        <div class="hint">Имя подставляется как есть, без склонения: пишите «{имя} празднует», а не «у {имя}». Без года рождения {возраст} пропускается.</div>
        <div v-if="errors.text" class="err-text">{{ errors.text }}</div>
      </div>
      <div class="field">
        <span class="label">Пример</span>
        <div id="tplPreview"><div class="bubble">{{ preview }}</div></div>
      </div>
    </form>
    <div class="drawer-foot">
      <button class="btn" @click="emit('close')">Отмена</button>
      <button
        class="btn btn-primary"
        form="tplForm"
        type="submit"
        :disabled="isLoading"
      >Сохранить</button>
    </div>
  </AppDrawer>
</template>

<script setup lang="ts">
import type { Nullable } from 'shared/lib/types/app/app';
import { KIND_OPTIONS, VARS } from 'domains/entities/template';
import AppDrawer from 'shared/ui/AppDrawer.vue';
import AppSelect from 'shared/ui/AppSelect.vue';
import { nextTick, ref, toRef, watch } from 'vue';
import { useTemplateEdit } from '../model/use-template-edit';

// id — какой шаблон правим (null — новый)
const props = defineProps<{ open: boolean; id: Nullable<number> }>();
const emit = defineEmits<{ close: [] }>();

const { form, errors, preview, isLoading, reset, save } = useTemplateEdit(toRef(props, 'id'));

const nameEl = ref<HTMLInputElement>();
const textEl = ref<HTMLTextAreaElement>();

watch(() => props.open, (open) => {
  if (open)
    reset();
});

// Вставить подстановку на место курсора
async function insertVar(v: string) {
  const ta = textEl.value;
  if (!ta)
    return;
  const a = ta.selectionStart;
  const b = ta.selectionEnd;
  form.text = form.text.slice(0, a) + v + form.text.slice(b);
  await nextTick();
  ta.focus();
  ta.selectionStart = ta.selectionEnd = a + v.length;
}

// focusError — фокус на первое поле с ошибкой
function focusError() {
  if (errors.name)
    nameEl.value?.focus();
  else if (errors.text)
    textEl.value?.focus();
}

async function onSave() {
  if (await save())
    emit('close');
  else
    focusError();
}
</script>
