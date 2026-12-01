<!-- «Забыли пароль?» (шаг 12а-1): код из 6 цифр в Telegram — только админу.
     В макете такого окна нет: собрано из карточки входа, как «Придумайте свой пароль». -->
<template>
  <form
    v-if="step === 'login'"
    class="login-form"
    novalidate
    @submit.prevent="onSendCode"
  >
    <ThemeToggle extra-class="login-theme" />
    <div class="brand display"><svg class="i" style="color: var(--accent)"><use href="#i-cake" /></svg>Дни рождения</div>
    <h1 class="display">Забыли пароль?</h1>
    <p class="lead">Администратору пришлём код в Telegram. Остальным новый пароль задаёт администратор.</p>
    <div class="field">
      <label for="rLgn">Логин</label>
      <input
        id="rLgn"
        ref="loginEl"
        v-model="loginName"
        autocomplete="username"
        autocapitalize="none"
        spellcheck="false"
        maxlength="64"
        :class="{ invalid: errors.login }"
      >
      <div
        v-if="errors.login"
        class="err-text"
        role="alert"
      >{{ errors.login }}</div>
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
    >{{ isLoading ? "Отправляем…" : "Получить код" }}</button>
    <p class="note"><button
      type="button"
      class="name-btn"
      @click="toLogin"
    >← Ко входу</button></p>
  </form>

  <form
    v-else-if="step === 'code'"
    class="login-form"
    novalidate
    @submit.prevent="onSave"
  >
    <ThemeToggle extra-class="login-theme" />
    <div class="brand display"><svg class="i" style="color: var(--accent)"><use href="#i-cake" /></svg>Дни рождения</div>
    <h1 class="display">Введите код</h1>
    <p class="lead">Если для «{{ loginName.trim() }}» можно восстановить пароль, код уже в Telegram. Он действует 15 минут.</p>
    <div class="field">
      <label for="rCode">Код из Telegram</label>
      <input
        id="rCode"
        ref="codeEl"
        :value="code"
        inputmode="numeric"
        autocomplete="one-time-code"
        maxlength="7"
        class="reset-code"
        :class="{ invalid: errors.code }"
        @input="onCodeInput"
      >
      <div
        v-if="errors.code"
        class="err-text"
        role="alert"
      >{{ errors.code }}</div>
    </div>
    <div class="field">
      <label for="rNew">Новый пароль</label>
      <PasswordInput
        id="rNew"
        v-model="newPassword"
        autocomplete="new-password"
        aria-describedby="rHint"
        :class="{ invalid: errors.new }"
      />
      <div
        v-if="errors.new"
        class="err-text"
        role="alert"
      >{{ errors.new }}</div>
      <div
        v-else
        id="rHint"
        class="hint"
      >Можно фразу из слов: мама-чай-2026 — легко запомнить, трудно подобрать.</div>
    </div>
    <div class="field">
      <label for="rNew2">Ещё раз</label>
      <PasswordInput
        id="rNew2"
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
    >{{ isLoading ? "Сохраняем…" : "Сохранить пароль" }}</button>
    <p class="note">
      <button
        v-if="!resendLeft"
        type="button"
        class="name-btn"
        :disabled="isLoading"
        @click="onSendCode"
      >Отправить код ещё раз</button>
      <span v-else>Новый код — через {{ resendLeft }} с</span>
      · <button
        type="button"
        class="name-btn"
        @click="step = 'login'"
      >Другой логин</button>
    </p>
  </form>

  <div
    v-else
    class="login-form"
    role="status"
    aria-live="polite"
  >
    <ThemeToggle extra-class="login-theme" />
    <div class="brand display"><svg class="i" style="color: var(--accent)"><use href="#i-cake" /></svg>Дни рождения</div>
    <h1 class="display">Пароль изменён</h1>
    <p class="lead">Войдите с новым паролем. Входы на других устройствах закрыты.</p>
    <button
      class="btn btn-primary"
      style="width: 100%; min-height: 46px"
      type="button"
      @click="toLogin"
    >Войти</button>
  </div>
</template>

<script setup lang="ts">
import { focusFirstInvalid } from 'shared/lib/ui';
import PasswordInput from 'shared/ui/PasswordInput.vue';
import ThemeToggle from 'shared/ui/ThemeToggle.vue';
import { nextTick, onMounted, ref } from 'vue';
import { usePasswordReset } from '../model/use-password-reset';

const props = defineProps<{ initialLogin: string }>();
// toLogin — «Ко входу» / «Войти»: логин (обрезанный) переносим на экран входа
const emit = defineEmits<{ toLogin: [login: string] }>();

const loginEl = ref<HTMLInputElement>();
const codeEl = ref<HTMLInputElement>();

const {
  step,
  loginName,
  code,
  newPassword,
  newPassword2,
  errors,
  resendLeft,
  isLoading,
  sendCode,
  save,
  setCode,
} = usePasswordReset(props.initialLogin);

onMounted(() => loginEl.value?.focus());

async function onSendCode() {
  if (await sendCode()) {
    await nextTick();
    codeEl.value?.focus();
  } else if (!loginName.value.trim()) {
    loginEl.value?.focus();
  }
}

async function onSave() {
  if (!await save())
    focusFirstInvalid();
}

function onCodeInput(ev: Event) {
  const el = ev.target as HTMLInputElement;
  el.value = setCode(el.value); // буква не меняет code — без этого осталась бы в поле
}

function toLogin() {
  emit('toLogin', loginName.value.trim());
}
</script>

<style scoped>
.reset-code {
  font-size: 22px;
  letter-spacing: 0.3em;
  font-variant-numeric: tabular-nums;
}
</style>
