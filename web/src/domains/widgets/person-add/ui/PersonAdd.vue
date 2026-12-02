<!-- «Добавить человека» — разметка и классы из макета (#tab-add, решение 15): форма + «Недавно добавленные».
     Родственник (редактор/админ) → общий календарь; Друг/Коллега (любая роль) → только свой список (решение 22).
     После добавления форма очищается, выбранная семья остаётся, фокус — в «Фамилию». «Изменить» в недавних — окна из фич. -->
<template>
  <div class="add-grid">
    <form
      class="panel add-form"
      :class="[{ own }]"
      novalidate
      @submit.prevent="onAdd"
    >
      <div
        class="seg circle-seg"
        role="group"
        aria-label="Кого добавляем"
      >
        <button
          type="button"
          class="need-edit"
          :aria-pressed="circle === 'family'"
          @click="circle = 'family'"
        >Родственник</button>
        <button
          type="button"
          :aria-pressed="circle === 'friend'"
          @click="circle = 'friend'"
        >Друг</button>
        <button
          type="button"
          :aria-pressed="circle === 'colleague'"
          @click="circle = 'colleague'"
        >Коллега</button>
      </div>
      <div class="row2">
        <div class="field">
          <label for="aLast">Фамилия</label>
          <input
            id="aLast"
            ref="lastEl"
            v-model="form.last"
            :class="{ invalid: errors.last }"
            autocomplete="off"
            maxlength="100"
            placeholder="Байсеитова"
          >
          <div v-if="errors.last" class="err-text">{{ errors.last }}</div>
        </div>
        <div class="field">
          <label for="aFirst">Имя</label>
          <input
            id="aFirst"
            ref="firstEl"
            v-model="form.first"
            :class="{ invalid: errors.first }"
            autocomplete="off"
            maxlength="100"
            placeholder="Куляш"
          >
          <div v-if="errors.first" class="err-text">{{ errors.first }}</div>
        </div>
      </div>
      <div class="row2">
        <div class="field">
          <label for="aMiddle">Отчество</label><input
            id="aMiddle"
            v-model="form.middle"
            autocomplete="off"
            maxlength="100"
            placeholder="Необязательно"
          >
        </div>
      </div>
      <div>
        <div class="field">
          <span class="label">Дата рождения</span>
          <DatePicker
            :key="formNo"
            ref="dateEl"
            v-model:date="form.date"
            v-model:no-year="form.noYear"
            :invalid="!!errors.date"
          />
          <div class="hint">Год не знаете — выберите «Не знаю»: возраст не покажем.</div>
          <div v-if="errors.date" class="err-text">{{ errors.date }}</div>
        </div>
      </div>
      <div class="field rel-only">
        <span id="aLinkLabel" class="label">Кем приходится</span>
        <div
          class="row2"
          role="group"
          aria-labelledby="aLinkLabel"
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
      <div class="field rel-only">
        <span id="aFamLabel" class="label">Семья</span>
        <FamilyPicker
          :key="formNo"
          v-model="form.fams"
          labelledby="aFamLabel"
        />
        <div v-if="errors.fams" class="err-text">{{ errors.fams }}</div>
      </div>
      <div class="field own-only">
        <label for="aNote">Заметка</label>
        <textarea
          id="aNote"
          v-model="form.note"
          :class="{ invalid: errors.note }"
          rows="3"
          maxlength="500"
          placeholder="Где работает, что любит, что подарить"
        />
        <div class="hint">Необязательно, до 500 символов.</div>
        <div v-if="errors.note" class="err-text">{{ errors.note }}</div>
      </div>
      <p class="private-note own-only">
        <svg class="i" aria-hidden="true"><use href="#i-lock" /></svg><span>Друзей и коллег видите только вы — ни родственники, ни администратор их не видят.</span>
      </p>
      <div class="add-actions">
        <button
          type="button"
          class="btn"
          @click="reset()"
        >Очистить</button>
        <button
          class="btn btn-primary"
          type="submit"
          :disabled="isLoading"
        >
          <svg class="i"><use href="#i-plus" /></svg><span>{{ own ? "Добавить в мой список" : "Добавить в календарь" }}</span>
        </button>
      </div>
    </form>

    <aside class="panel recent">
      <h2 class="display">Недавно добавленные</h2>
      <ul>
        <li
          v-for="p in recent"
          :key="p.key"
          :class="{ fresh: p.key === fresh }"
        >
          <div class="avatar" :style="colorVars(MCOLOR[parseDate(p.date).m])">{{ initials(p.first) }}</div>
          <div class="who-line"><b>{{ p.name }}</b><small>{{ recentSub(p) }}</small></div>
          <button
            class="btn btn-ghost btn-icon"
            :aria-label="`Изменить ${p.name}`"
            title="Изменить"
            @click="edit(p)"
          ><svg class="i"><use href="#i-pencil" /></svg></button>
        </li>
        <li v-if="!recent.length" class="muted">Пока никого</li>
      </ul>
    </aside>
  </div>

  <PersonDrawer
    :id="personId"
    :open="personOpen"
    @close="personOpen = false"
  />
  <ContactDrawer
    :id="contactId"
    :open="contactOpen"
    @close="contactOpen = false"
  />
</template>

<script setup lang="ts">
import type { IPerson } from 'domains/entities/person';
import type { Nullable } from 'shared/lib/types/app/app';
import type { AddCircle } from '../model/add-state';
import { ContactDrawer } from 'domains/features/contact-edit';
import { FamilyPicker, LINK_KIND_OPTIONS, PersonDrawer } from 'domains/features/person-edit';
import { MCOLOR, parseDate } from 'shared/lib/dates';
import { colorVars, initials } from 'shared/lib/ui';
import AppSelect from 'shared/ui/AppSelect.vue';
import DatePicker from 'shared/ui/DatePicker.vue';
import { ref, shallowRef } from 'vue';
import { usePersonAdd } from '../model/use-person-add';

// circle — кого добавляем; живёт на странице (от него зависит подпись в шапке)
const circle = defineModel<AddCircle>('circle', { required: true });

const { form, errors, own, formNo, fresh, linkToOptions, linkToValue, recent, recentSub, isLoading, reset, add } = usePersonAdd(circle);

const lastEl = ref<HTMLInputElement>();
const firstEl = ref<HTMLInputElement>();
const dateEl = ref<InstanceType<typeof DatePicker>>();
const toEl = ref<InstanceType<typeof AppSelect>>();

// «Изменить» в недавних — те же окна, что на «Людях»
const personOpen = shallowRef(false);
const personId = shallowRef<Nullable<number>>(null);
const contactOpen = shallowRef(false);
const contactId = shallowRef<Nullable<number>>(null);

function edit(p: IPerson) {
  if (p.own) {
    contactId.value = p.id;
    contactOpen.value = true;
  } else {
    personId.value = p.id;
    personOpen.value = true;
  }
}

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

async function onAdd() {
  const result = await add();
  if (result === 'added')
    lastEl.value?.focus();
  else if (result === 'invalid')
    focusError();
}
</script>
