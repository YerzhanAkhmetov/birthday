<!-- Вход — разметка и классы из макета (#login). Второй вид — «Подтвердите вход» (2FA админа). -->
<template>
  <div
    v-if="waitId"
    class="login-form"
    role="status"
    aria-live="polite"
  >
    <ThemeToggle extra-class="login-theme" />
    <div class="brand display"><svg class="i" style="color: var(--accent)"><use href="#i-cake" /></svg>Дни рождения</div>
    <h1 class="display">Подтвердите вход</h1>
    <p class="lead">Мы отправили сообщение в Telegram. Нажмите там «✅ Это я» — вход откроется сам.</p>
    <p class="tfa-timer" :aria-label="`Осталось ${timeLeftText}`">{{ timeLeftText }}</p>
    <button
      class="btn"
      style="width: 100%; min-height: 46px"
      type="button"
      @click="cancelWait"
    >Отмена</button>
    <p class="note">Если это были не вы — нажмите в Telegram «❌ Это не я» и смените пароль.</p>
  </div>
  <form
    v-else
    class="login-form"
    novalidate
    @submit.prevent="submit"
  >
    <ThemeToggle extra-class="login-theme" />
    <div class="brand display"><svg class="i" style="color: var(--accent)"><use href="#i-cake" /></svg>Дни рождения</div>
    <h1 class="display">С возвращением!</h1>
    <p class="lead">Семейный календарь: все даты в одном месте. Логин и пароль выдаёт администратор.</p>
    <div class="field">
      <label for="lgn">Логин</label>
      <input
        id="lgn"
        ref="loginEl"
        v-model="loginName"
        autocomplete="username"
        autocapitalize="none"
        spellcheck="false"
        maxlength="64"
        :class="{ invalid: error && !loginName.trim() }"
      >
    </div>
    <div class="field">
      <label for="pwd">Пароль</label>
      <PasswordInput
        id="pwd"
        ref="passwordEl"
        v-model="password"
        autocomplete="current-password"
        aria-describedby="pwdErr"
        :class="{ invalid: !!error }"
      />
      <div
        v-if="error"
        id="pwdErr"
        class="err-text"
        role="alert"
      >{{ error }}</div>
    </div>
    <button
      class="btn btn-primary"
      style="width: 100%; min-height: 46px"
      type="submit"
      :disabled="isLoading"
    >{{ isLoading ? "Входим…" : "Войти" }}</button>
    <p class="note">
      <RouterLink class="name-btn" :to="resetLink">Забыли пароль?</RouterLink>
      Админу пришлём код в Telegram, остальным новый пароль задаёт администратор.
    </p>
  </form>
</template>

<script setup lang="ts">
import type { IMeDTO } from 'shared/model/auth.dto';
import type { LoginField } from '../model/use-login';
import { PageName } from 'shared/lib/types/app/pages';
import PasswordInput from 'shared/ui/PasswordInput.vue';
import ThemeToggle from 'shared/ui/ThemeToggle.vue';
import { computed, onMounted, ref } from 'vue';
import { useLogin } from '../model/use-login';

const props = defineProps<{ initialLogin: string }>();
const emit = defineEmits<{ entered: [me: IMeDTO] }>();

const loginEl = ref<HTMLInputElement>();
const passwordEl = ref<InstanceType<typeof PasswordInput>>();

function focus(field: LoginField) {
  (field === 'login'
    ? loginEl
    : passwordEl).value?.focus();
}

const { loginName, password, error, isLoading, waitId, timeLeftText, submit, cancelWait } = useLogin({
  initialLogin: props.initialLogin,
  onEntered: me => emit('entered', me),
  focus,
});

onMounted(() => focus(loginName.value ? 'password' : 'login'));

// «Забыли пароль?» — логин переносим на экран сброса
const resetLink = computed(() => ({
  name: PageName.RESET_PAGE,
  query: loginName.value.trim()
    ? {
        login: loginName.value.trim(),
      }
    : {},
}));
</script>

<style scoped>
.tfa-timer {
  margin: 0 0 22px;
  font-size: 34px;
  font-variant-numeric: tabular-nums;
  color: var(--accent);
}
</style>
