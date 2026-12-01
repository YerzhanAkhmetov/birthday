<!-- Окно своего друга/коллеги из макета (#contactDrawer, решение 22). Видит и меняет только владелец — любая роль. -->
<template>
  <AppDrawer
    id="contactDrawer"
    :open="open"
    labelledby="ctTitle"
    :vars="color"
    @close="emit('close')"
  >
    <div class="drawer-head">
      <h2 id="ctTitle" class="display">{{ title }}</h2>
      <button
        class="btn btn-ghost btn-icon"
        aria-label="Закрыть"
        @click="emit('close')"
      ><svg class="i"><use href="#i-x" /></svg></button>
    </div>
    <form
      id="contactForm"
      class="drawer-body"
      novalidate
      @submit.prevent="onSave"
    >
      <div
        class="seg circle-seg"
        role="group"
        aria-label="Кто это"
      >
        <button
          type="button"
          :aria-pressed="form.kind === 'friend'"
          @click="form.kind = 'friend'"
        >Друг</button>
        <button
          type="button"
          :aria-pressed="form.kind === 'colleague'"
          @click="form.kind = 'colleague'"
        >Коллега</button>
      </div>
      <div class="field">
        <label for="ctLast">Фамилия</label>
        <input
          id="ctLast"
          ref="lastEl"
          v-model="form.last"
          :class="{ invalid: errors.last }"
          autocomplete="off"
          maxlength="100"
          placeholder="Кунанбаев"
        >
        <div v-if="errors.last" class="err-text">{{ errors.last }}</div>
      </div>
      <div class="row2">
        <div class="field">
          <label for="ctFirst">Имя</label>
          <input
            id="ctFirst"
            ref="firstEl"
            v-model="form.first"
            :class="{ invalid: errors.first }"
            autocomplete="off"
            maxlength="100"
            placeholder="Абай"
          >
          <div v-if="errors.first" class="err-text">{{ errors.first }}</div>
        </div>
        <div class="field">
          <label for="ctMiddle">Отчество</label>
          <input
            id="ctMiddle"
            v-model="form.middle"
            autocomplete="off"
            maxlength="100"
            placeholder="Необязательно"
          >
        </div>
      </div>
      <div class="field">
        <span class="label">Дата рождения</span>
        <DatePicker
          :key="openNo"
          ref="dateEl"
          v-model:date="form.date"
          v-model:no-year="form.noYear"
          :invalid="!!errors.date"
        />
        <div class="hint">Год не знаете — выберите «Не знаю»: возраст не покажем.</div>
        <div v-if="errors.date" class="err-text">{{ errors.date }}</div>
      </div>
      <div class="field">
        <label for="ctNote">Заметка</label>
        <textarea
          id="ctNote"
          v-model="form.note"
          :class="{ invalid: errors.note }"
          rows="3"
          maxlength="500"
          placeholder="Где работает, что любит, что подарить"
        />
        <div class="hint">Необязательно, до 500 символов.</div>
        <div v-if="errors.note" class="err-text">{{ errors.note }}</div>
      </div>
      <p class="private-note">
        <svg class="i" aria-hidden="true"><use href="#i-lock" /></svg><span>Видите только вы — ни родственники, ни администратор этот список не видят.</span>
      </p>
    </form>
    <div class="drawer-foot">
      <button
        v-if="id"
        class="btn btn-ghost btn-danger"
        style="margin-right: auto"
        @click="onDelete"
      >Удалить</button>
      <button class="btn" @click="emit('close')">Отмена</button>
      <button
        class="btn btn-primary"
        form="contactForm"
        type="submit"
        :disabled="isLoading"
      >Сохранить</button>
    </div>
  </AppDrawer>
</template>

<script setup lang="ts">
import type { Circle } from 'domains/entities/person';
import type { Nullable } from 'shared/lib/types/app/app';
import { CIRCLE_COLOR } from 'domains/entities/person';
import { colorVars } from 'shared/lib/ui';
import AppDrawer from 'shared/ui/AppDrawer.vue';
import DatePicker from 'shared/ui/DatePicker.vue';
import { computed, ref, shallowRef, toRef, watch } from 'vue';
import { useContactEdit } from '../model/use-contact-edit';
import { useContactRemove } from '../model/use-contact-remove';

// id — кого правим (null — новый); kind — вид нового: друг или коллега
const props = defineProps<{ open: boolean; id: Nullable<number>; kind?: Circle }>();
const emit = defineEmits<{ close: [] }>();

const { form, errors, isLoading, reset, save } = useContactEdit(toRef(props, 'id'));
const { removeContact } = useContactRemove();

const openNo = shallowRef(0); // ключ DatePicker: новое открытие — чистые списки
const color = shallowRef<Record<string, string>>({}); // цвет — по виду на момент открытия (как в макете)
const lastEl = ref<HTMLInputElement>();
const firstEl = ref<HTMLInputElement>();
const dateEl = ref<InstanceType<typeof DatePicker>>();

const title = computed(() => {
  if (props.id)
    return 'Изменить запись';
  return form.kind === 'friend'
    ? 'Новый друг'
    : 'Новый коллега';
});

watch(() => props.open, (open) => {
  if (!open)
    return;
  reset(props.kind);
  color.value = colorVars(CIRCLE_COLOR[form.kind]);
  openNo.value++;
});

// focusError — фокус на первое поле с ошибкой (по порядку в форме)
function focusError() {
  if (errors.last)
    lastEl.value?.focus();
  else if (errors.first)
    firstEl.value?.focus();
  else if (errors.date)
    dateEl.value?.focus();
}

async function onSave() {
  if (await save())
    emit('close');
  else
    focusError();
}

async function onDelete() {
  if (props.id && await removeContact(props.id))
    emit('close');
}
</script>
