<!-- Окно чата из макета (#chatDrawer): название, ID в Telegram, время, «заранее», шаблоны + живой пример. Только админ. -->
<template>
  <AppDrawer
    id="chatDrawer"
    :open="open"
    labelledby="cTitle"
    @close="emit('close')"
  >
    <div class="drawer-head">
      <h2 id="cTitle" class="display">{{ id ? "Изменить чат" : "Новый чат" }}</h2>
      <button
        class="btn btn-ghost btn-icon"
        aria-label="Закрыть"
        @click="emit('close')"
      ><svg class="i"><use href="#i-x" /></svg></button>
    </div>
    <form
      id="chatForm"
      class="drawer-body"
      novalidate
      @submit.prevent="onSave"
    >
      <div class="field">
        <label for="cName">Название</label>
        <input
          id="cName"
          ref="nameEl"
          v-model="form.name"
          :class="{ invalid: errors.name }"
          maxlength="100"
          placeholder="Семья"
          autocomplete="off"
        >
        <div v-if="errors.name" class="err-text">{{ errors.name }}</div>
      </div>
      <div class="field">
        <label for="cExt">ID чата в Telegram</label>
        <input
          id="cExt"
          ref="extEl"
          v-model="form.ext"
          class="num"
          :class="[{ invalid: errors.ext }]"
          inputmode="numeric"
          maxlength="20"
          placeholder="-1001234567890"
          autocomplete="off"
        >
        <div class="hint">Добавьте бота в чат и напишите в нём /id — бот ответит номером.</div>
        <div v-if="errors.ext" class="err-text">{{ errors.ext }}</div>
      </div>
      <div class="row2">
        <div class="field">
          <label for="cTime">Время отправки</label>
          <input
            id="cTime"
            v-model="form.time"
            type="time"
            :class="{ invalid: errors.time }"
          >
          <div v-if="errors.time" class="err-text">{{ errors.time }}</div>
        </div>
        <div class="field">
          <label for="cBefore">Напомнить заранее</label><AppSelect
            id="cBefore"
            v-model="form.before"
            :options="BEFORE_OPTIONS"
          />
        </div>
      </div>
      <div class="field">
        <label for="cTplDay">Шаблон в день рождения</label>
        <AppSelect
          id="cTplDay"
          v-model="form.tplDay"
          :options="dayOptions"
          :invalid="!!errors.tplDay"
        />
        <div v-if="errors.tplDay" class="err-text">{{ errors.tplDay }}</div>
      </div>
      <div
        v-if="+form.before"
        id="cTplBeforeWrap"
        class="field"
      >
        <label for="cTplBefore">Шаблон напоминания</label>
        <AppSelect
          id="cTplBefore"
          v-model="form.tplBefore"
          :options="beforeTemplateOptions"
          :invalid="!!errors.tplBefore"
        />
        <div v-if="errors.tplBefore" class="err-text">{{ errors.tplBefore }}</div>
      </div>
      <div class="field">
        <span class="label">Так будет выглядеть сообщение</span>
        <div id="preview"><div
          v-for="(t, i) in preview"
          :key="i"
          class="bubble"
        >{{ t }}</div></div>
        <div class="hint">Получателей выбираете в карточке чата — кнопка «Получатели».</div>
      </div>
    </form>
    <div class="drawer-foot">
      <button class="btn" @click="emit('close')">Отмена</button>
      <button
        class="btn btn-primary"
        form="chatForm"
        type="submit"
        :disabled="isLoading"
      >Сохранить</button>
    </div>
  </AppDrawer>
</template>

<script setup lang="ts">
import type { Nullable } from 'shared/lib/types/app/app';
import { BEFORE_OPTIONS } from 'domains/entities/chat';
import AppDrawer from 'shared/ui/AppDrawer.vue';
import AppSelect from 'shared/ui/AppSelect.vue';
import { ref, toRef, watch } from 'vue';
import { useChatEdit } from '../model/use-chat-edit';

// id — какой чат правим (null — новый)
const props = defineProps<{ open: boolean; id: Nullable<number> }>();
const emit = defineEmits<{ close: [] }>();

const { form, errors, dayOptions, beforeTemplateOptions, preview, isLoading, reset, save } = useChatEdit(toRef(props, 'id'));

const nameEl = ref<HTMLInputElement>();
const extEl = ref<HTMLInputElement>();

watch(() => props.open, (open) => {
  if (open)
    reset();
});

// focusError — фокус на первое поле с ошибкой (название, ID)
function focusError() {
  if (errors.name)
    nameEl.value?.focus();
  else if (errors.ext)
    extEl.value?.focus();
}

async function onSave() {
  if (await save())
    emit('close');
  else
    focusError();
}
</script>
