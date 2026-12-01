<!-- «Придумайте свой пароль» — после входа с паролем от администратора (решение 26).
     В макете такого окна нет: собрано из той же карточки входа и полей пароля из профиля. -->
<template>
  <form
    class="login-form"
    novalidate
    @submit.prevent="onSubmit"
  >
    <ThemeToggle extra-class="login-theme" />
    <div class="brand display"><svg class="i" style="color: var(--accent)"><use href="#i-cake" /></svg>Дни рождения</div>
    <h1 class="display">Придумайте свой пароль</h1>
    <p class="lead">Этот пароль выдал администратор. Смените его на свой — его будете знать только вы.</p>
    <div class="field">
      <label for="pwOld">Пароль от администратора</label>
      <PasswordInput
        id="pwOld"
        ref="oldEl"
        v-model="oldPassword"
        autocomplete="current-password"
        :class="{ invalid: errors.old }"
      />
      <div
        v-if="errors.old"
        class="err-text"
        role="alert"
      >{{ errors.old }}</div>
    </div>
    <div class="field">
      <label for="pwNew">Новый пароль</label>
      <PasswordInput
        id="pwNew"
        v-model="newPassword"
        autocomplete="new-password"
        aria-describedby="pwHint"
        :class="{ invalid: errors.new }"
      />
      <div
        v-if="errors.new"
        class="err-text"
        role="alert"
      >{{ errors.new }}</div>
      <div
        v-else
        id="pwHint"
        class="hint"
      >Можно фразу из слов: мама-чай-2026 — легко запомнить, трудно подобрать. Забыли — админ сбросит.</div>
    </div>
    <div class="field">
      <label for="pwNew2">Ещё раз</label>
      <PasswordInput
        id="pwNew2"
        v-model="newPassword2"
        autocomplete="new-password"
        :class="{ invalid: errors.new2 }"
      />
      <div
        v-if="errors.new2"
        class="err-text"
        role="alert"
      >{{ errors.new2 }}</div>
    </div>
    <div
      v-if="errors.common"
      class="err-text"
      role="alert"
      style="margin: 0 0 12px"
    >{{ errors.common }}</div>
    <button
      class="btn btn-primary"
      style="width: 100%; min-height: 46px"
      type="submit"
      :disabled="isLoading"
    >{{ isLoading ? "Сохраняем…" : "Сохранить и войти" }}</button>
    <p class="note"><button
      type="button"
      class="name-btn"
      @click="emit('logout')"
    >Выйти</button> — если это не вы.</p>
  </form>
</template>

<script setup lang="ts">
import { focusFirstInvalid } from 'shared/lib/ui';
import PasswordInput from 'shared/ui/PasswordInput.vue';
import ThemeToggle from 'shared/ui/ThemeToggle.vue';
import { onMounted, ref } from 'vue';
import { usePasswordChange } from '../model/use-password-change';

// saved — пароль сменён; logout — «Выйти, если это не вы» (выход и переход делает страница)
const emit = defineEmits<{ saved: []; logout: [] }>();

const oldEl = ref<InstanceType<typeof PasswordInput>>();

const { oldPassword, newPassword, newPassword2, errors, isLoading, submit } = usePasswordChange();

onMounted(() => oldEl.value?.focus());

async function onSubmit() {
  if (await submit())
    emit('saved');
  else
    focusFirstInvalid();
}
</script>
