<!-- Окно «Новый пользователь / Изменить пользователя» — разметка из макета (#userDrawer). -->
<template>
  <AppDrawer
    id="userDrawer"
    :open="open"
    labelledby="uTitle"
    @close="emit('close')"
  >
    <div class="drawer-head">
      <h2 id="uTitle" class="display">{{ id ? "Изменить пользователя" : "Новый пользователь" }}</h2>
      <button
        class="btn btn-ghost btn-icon"
        aria-label="Закрыть"
        @click="emit('close')"
      ><svg class="i"><use href="#i-x" /></svg></button>
    </div>
    <form
      id="userForm"
      class="drawer-body"
      novalidate
      @submit.prevent="onSave"
    >
      <div class="field">
        <label for="uName">Имя</label>
        <input
          id="uName"
          ref="nameEl"
          v-model="form.name"
          :class="{ invalid: errors.name }"
          autocomplete="off"
          maxlength="100"
          placeholder="Димаш"
        >
        <div v-if="errors.name" class="err-text">{{ errors.name }}</div>
      </div>
      <div class="field">
        <label for="uLogin">Логин</label>
        <input
          id="uLogin"
          ref="loginEl"
          v-model="form.login"
          :class="{ invalid: errors.login }"
          autocomplete="off"
          autocapitalize="none"
          spellcheck="false"
          maxlength="32"
          placeholder="dimash"
        >
        <div v-if="errors.login" class="err-text">{{ errors.login }}</div>
      </div>
      <!-- себе пароль здесь не сбросить — свой меняют в профиле -->
      <div v-if="!isMe" class="field">
        <label id="uPassLabel" for="uPass">{{ id ? "Новый пароль" : "Пароль" }}</label>
        <input
          id="uPass"
          ref="passEl"
          v-model="form.pass"
          :class="{ invalid: errors.pass }"
          type="text"
          autocomplete="off"
          spellcheck="false"
          maxlength="128"
        >
        <div id="uPassHint" class="hint">
          {{ id ? "Оставьте пустым, чтобы не менять. Не короче 8 символов." : "Не короче 8 символов. Передайте его человеку лично — потом он сможет сменить." }}
        </div>
        <div v-if="errors.pass" class="err-text">{{ errors.pass }}</div>
      </div>
      <div v-if="id && !isMe" class="field">
        <span class="label">Вход закрыт после ошибок?</span>
        <button
          id="uUnlock"
          type="button"
          class="btn"
          :disabled="isUnlocking"
          @click="unlock"
        ><svg class="i"><use href="#i-lock" /></svg>Снять блокировку входа</button>
        <div class="hint">Если человек 3 раза ошибся паролем, вход закрывается на 15 минут, потом на час. Кнопка открывает его сразу.</div>
      </div>
      <div class="field">
        <label for="uRole">Роль</label>
        <AppSelect
          id="uRole"
          v-model="form.role"
          :options="ROLE_OPTIONS_LONG"
          :disabled="isMe"
        />
        <div v-if="isMe" class="hint">Себе роль поменять нельзя — так вы не останетесь без администратора.</div>
      </div>
      <div class="field">
        <label for="uPerson">Кто это в календаре</label>
        <AppSelect
          id="uPerson"
          v-model="form.person"
          :options="personOptions"
          :invalid="!!errors.person"
        />
        <div class="hint">Нужно для личного поздравления: в свой день рождения человек увидит его при входе.</div>
        <div v-if="errors.person" class="err-text">{{ errors.person }}</div>
      </div>
    </form>
    <div class="drawer-foot">
      <button class="btn" @click="emit('close')">Отмена</button>
      <button
        class="btn btn-primary"
        form="userForm"
        type="submit"
        :disabled="isLoading"
      >Сохранить</button>
    </div>
  </AppDrawer>
</template>

<script setup lang="ts">
import type { Nullable } from 'shared/lib/types/app/app';
import type { IPersonRef } from '../model/use-user-edit';
import { ROLE_OPTIONS_LONG } from 'domains/entities/user';
import AppDrawer from 'shared/ui/AppDrawer.vue';
import AppSelect from 'shared/ui/AppSelect.vue';
import { ref, toRef, watch } from 'vue';
import { useUserEdit } from '../model/use-user-edit';

// id — кого правим (null — новый); people — люди календаря для «Кто это в календаре»
const props = defineProps<{ open: boolean; id: Nullable<number>; people: IPersonRef[] }>();
const emit = defineEmits<{ close: [] }>();

const nameEl = ref<HTMLInputElement>();
const loginEl = ref<HTMLInputElement>();
const passEl = ref<HTMLInputElement>();

const { form, errors, isMe, personOptions, isLoading, isUnlocking, reset, save, unlock } = useUserEdit(
  toRef(props, 'id'),
  toRef(props, 'people'),
);

watch(() => props.open, (open) => {
  if (open)
    reset();
});

// focusError — фокус на первое поле с ошибкой (по порядку в форме)
function focusError() {
  if (errors.name)
    nameEl.value?.focus();
  else if (errors.login)
    loginEl.value?.focus();
  else if (errors.pass)
    passEl.value?.focus();
}

async function onSave() {
  if (await save())
    emit('close');
  else
    focusError();
}
</script>
