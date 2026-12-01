<!-- Окно человека из макета (#personDrawer): ФИО, дата из 3 списков, «Кем приходится · Кому», семьи таблетками
     + «Новая семья → Создать». Изменять — редактор и админ; «Удалить» — только админ (решение про роли).
     id = null — новый человек (fams — семья, выбранная в фильтре). -->
<template>
  <AppDrawer
    id="personDrawer"
    :open="open"
    labelledby="pTitle"
    @close="emit('close')"
  >
    <div class="drawer-head">
      <h2 id="pTitle" class="display">{{ id ? "Изменить запись" : "Новый человек" }}</h2>
      <button
        class="btn btn-ghost btn-icon"
        aria-label="Закрыть"
        @click="emit('close')"
      ><svg class="i"><use href="#i-x" /></svg></button>
    </div>
    <form
      id="personForm"
      class="drawer-body"
      novalidate
      @submit.prevent="onSave"
    >
      <div class="field">
        <label for="fLast">Фамилия</label>
        <input
          id="fLast"
          ref="lastEl"
          v-model="form.last"
          :class="{ invalid: errors.last }"
          autocomplete="off"
          maxlength="100"
          placeholder="Байсеитова"
        >
        <div v-if="errors.last" class="err-text">{{ errors.last }}</div>
      </div>
      <div class="row2">
        <div class="field">
          <label for="fFirst">Имя</label>
          <input
            id="fFirst"
            ref="firstEl"
            v-model="form.first"
            :class="{ invalid: errors.first }"
            autocomplete="off"
            maxlength="100"
            placeholder="Куляш"
          >
          <div v-if="errors.first" class="err-text">{{ errors.first }}</div>
        </div>
        <div class="field">
          <label for="fMiddle">Отчество</label>
          <input
            id="fMiddle"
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
        <span id="fLinkLabel" class="label">Кем приходится</span>
        <div
          class="row2"
          role="group"
          aria-labelledby="fLinkLabel"
          style="gap: 8px"
        >
          <AppSelect
            v-model="form.linkKind"
            :options="LINK_KIND_OPTIONS"
            aria-label="Кем приходится"
          />
          <AppSelect
            ref="toEl"
            v-model="linkToValue"
            :options="linkToOptions"
            aria-label="Кому"
            :disabled="!form.linkKind"
            :invalid="!!errors.link"
          />
        </div>
        <div class="hint">Например: Мухтар — <b>сын</b> Маншук. Необязательно.</div>
        <div v-if="errors.link" class="err-text">{{ errors.link }}</div>
      </div>
      <div class="field">
        <span id="fFamLabel" class="label">Семья</span>
        <FamilyPicker
          :key="openNo"
          v-model="form.fams"
          labelledby="fFamLabel"
        >
          <div class="hint">Можно выбрать несколько: жена — и в семье мужа, и в родительской.</div>
        </FamilyPicker>
        <div v-if="errors.fams" class="err-text">{{ errors.fams }}</div>
      </div>
    </form>
    <div class="drawer-foot">
      <button
        v-if="id && auth.isAdmin"
        class="btn btn-ghost btn-danger"
        style="margin-right: auto"
        @click="onDelete"
      >Удалить</button>
      <button class="btn" @click="emit('close')">Отмена</button>
      <button
        class="btn btn-primary"
        form="personForm"
        type="submit"
        :disabled="isLoading"
      >Сохранить</button>
    </div>
  </AppDrawer>
</template>

<script setup lang="ts">
import type { Nullable } from 'shared/lib/types/app/app';
import { FamilyPicker } from 'domains/features/family-pick';
import { useAuthStore } from 'shared/stores/auth.store';
import AppDrawer from 'shared/ui/AppDrawer.vue';
import AppSelect from 'shared/ui/AppSelect.vue';
import DatePicker from 'shared/ui/DatePicker.vue';
import { computed, ref, shallowRef, toRef, watch } from 'vue';
import { LINK_KIND_OPTIONS, usePersonEdit } from '../model/use-person-edit';
import { usePersonRemove } from '../model/use-person-remove';

// id — кого правим (null — новый); fams — семьи для нового (выбранная в фильтре)
const props = defineProps<{ open: boolean; id: Nullable<number>; fams?: number[] }>();
const emit = defineEmits<{ close: [] }>();

const auth = useAuthStore();
const { form, errors, linkToOptions, isLoading, reset, save } = usePersonEdit(toRef(props, 'id'));
const { removePerson } = usePersonRemove();

const openNo = shallowRef(0); // ключ DatePicker и FamilyPicker: новое открытие — чистые списки
const lastEl = ref<HTMLInputElement>();
const firstEl = ref<HTMLInputElement>();
const dateEl = ref<InstanceType<typeof DatePicker>>();
const toEl = ref<InstanceType<typeof AppSelect>>();

const linkToValue = computed({
  get: () => form.linkTo
    ? String(form.linkTo)
    : '',
  set: (v: string) => {
    form.linkTo = +v;
  },
});

watch(() => props.open, (open) => {
  if (!open)
    return;
  reset(props.fams);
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
  else if (errors.link)
    toEl.value?.focus();
}

async function onSave() {
  if (await save())
    emit('close');
  else
    focusError();
}

async function onDelete() {
  if (props.id && await removePerson(props.id))
    emit('close');
}
</script>
