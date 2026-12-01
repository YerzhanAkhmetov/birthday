<!-- «Забыли пароль?» (шаг 12а-1): код из 6 цифр в Telegram — только админу.
     В макете такого окна нет: собрано из карточки входа, как «Придумайте свой пароль». -->
<script setup lang="ts">
import { computed, nextTick, onBeforeUnmount, onMounted, ref } from "vue";
import { useRoute, useRouter } from "vue-router";
import LoginArt from "shared/ui/LoginArt.vue";
import ThemeToggle from "shared/ui/ThemeToggle.vue";
import PasswordInput from "shared/ui/PasswordInput.vue";
import { confirmReset, requestReset } from "legacy/lib/session";
import { commonError, fieldError } from "shared/lib/errors";
import { ApiError } from "shared/api/http";

const RESEND_SEC = 60; // на сервере — 1 код в минуту на логин

const route = useRoute();
const router = useRouter();
const step = ref<"login" | "code" | "done">("login");
const lgn = ref(typeof route.query.login === "string" ? route.query.login : "");
const code = ref("");
const newPwd = ref("");
const newPwd2 = ref("");
const errs = ref<{ login?: string; code?: string; new?: string; new2?: string; common?: string }>({});
const busy = ref(false);
const lgnEl = ref<HTMLInputElement>();
const codeEl = ref<HTMLInputElement>();

const resendLeft = ref(0);
let resendTimer = 0;
onBeforeUnmount(() => clearInterval(resendTimer));

onMounted(() => lgnEl.value?.focus());

function startResendTimer() {
  resendLeft.value = RESEND_SEC;
  clearInterval(resendTimer);
  resendTimer = window.setInterval(() => {
    resendLeft.value = Math.max(0, resendLeft.value - 1);
    if (!resendLeft.value) clearInterval(resendTimer);
  }, 1000);
}

// tooMany — свой текст: общий говорит про «вход закрыт», а здесь речь о кодах
function errText(e: unknown): string {
  if (e instanceof ApiError && e.code === "too_many_attempts") {
    const m = e.fields.retry_after_min;
    return `Слишком много запросов. Попробуйте через ${m || 1} мин.`;
  }
  return commonError(e);
}

async function sendCode() {
  errs.value = {};
  if (!lgn.value.trim()) {
    errs.value.login = "Введите логин.";
    lgnEl.value?.focus();
    return;
  }
  busy.value = true;
  try {
    await requestReset(lgn.value);
    step.value = "code";
    code.value = "";
    startResendTimer();
    await nextTick();
    codeEl.value?.focus();
  } catch (e) {
    errs.value = { login: fieldError(e, "login") };
    if (!errs.value.login) errs.value.common = errText(e);
  } finally {
    busy.value = false;
  }
}

const codeOk = computed(() => /^\d{6}$/.test(code.value));

async function save() {
  errs.value = {};
  if (!codeOk.value) errs.value.code = "Введите 6 цифр из Telegram.";
  if ([...newPwd.value].length < 8) errs.value.new = "Не короче 8 символов.";
  else if (newPwd.value !== newPwd2.value) errs.value.new2 = "Пароли не совпадают.";
  if (Object.keys(errs.value).length) return focusFirstInvalid();
  busy.value = true;
  try {
    await confirmReset(lgn.value, code.value, newPwd.value);
    newPwd.value = newPwd2.value = code.value = "";
    step.value = "done";
  } catch (e) {
    errs.value = {
      code: fieldError(e, "code", { invalid: "Неверный или устаревший код. Запросите новый." }),
      new: fieldError(e, "new_password"),
    };
    if (!errs.value.code && !errs.value.new) errs.value.common = errText(e);
    focusFirstInvalid();
  } finally {
    busy.value = false;
  }
}

// onCodeInput — только цифры (вставка «123 456» из Telegram тоже сработает)
function onCodeInput(ev: Event) {
  const el = ev.target as HTMLInputElement;
  code.value = el.value.replace(/\D/g, "").slice(0, 6);
  el.value = code.value; // буква не меняет code — без этого осталась бы в поле
}

function focusFirstInvalid() {
  setTimeout(() => (document.querySelector(".login-form .invalid") as HTMLElement | null)?.focus());
}

function toLogin() {
  router.replace({ name: "login", query: lgn.value.trim() ? { login: lgn.value.trim() } : {} });
}
</script>

<template>
  <div class="login">
    <div class="panel login-card">
      <LoginArt />

      <form v-if="step === 'login'" class="login-form" novalidate @submit.prevent="sendCode">
        <ThemeToggle extra-class="login-theme" />
        <div class="brand display"><svg class="i" style="color: var(--accent)"><use href="#i-cake" /></svg>Дни рождения</div>
        <h1 class="display">Забыли пароль?</h1>
        <p class="lead">Администратору пришлём код в Telegram. Остальным новый пароль задаёт администратор.</p>
        <div class="field">
          <label for="rLgn">Логин</label>
          <input id="rLgn" ref="lgnEl" v-model="lgn" autocomplete="username" autocapitalize="none" spellcheck="false" maxlength="64" :class="{ invalid: errs.login }" />
          <div v-if="errs.login" class="err-text" role="alert">{{ errs.login }}</div>
        </div>
        <div v-if="errs.common" class="err-text" role="alert" style="margin: 0 0 12px">{{ errs.common }}</div>
        <button class="btn btn-primary" style="width: 100%; min-height: 46px" type="submit" :disabled="busy">{{ busy ? "Отправляем…" : "Получить код" }}</button>
        <p class="note"><button type="button" class="name-btn" @click="toLogin">← Ко входу</button></p>
      </form>

      <form v-else-if="step === 'code'" class="login-form" novalidate @submit.prevent="save">
        <ThemeToggle extra-class="login-theme" />
        <div class="brand display"><svg class="i" style="color: var(--accent)"><use href="#i-cake" /></svg>Дни рождения</div>
        <h1 class="display">Введите код</h1>
        <p class="lead">Если для «{{ lgn.trim() }}» можно восстановить пароль, код уже в Telegram. Он действует 15 минут.</p>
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
            :class="{ invalid: errs.code }"
            @input="onCodeInput"
          />
          <div v-if="errs.code" class="err-text" role="alert">{{ errs.code }}</div>
        </div>
        <div class="field">
          <label for="rNew">Новый пароль</label>
          <PasswordInput id="rNew" v-model="newPwd" autocomplete="new-password" aria-describedby="rHint" :class="{ invalid: errs.new }" />
          <div v-if="errs.new" class="err-text" role="alert">{{ errs.new }}</div>
          <div v-else id="rHint" class="hint">Можно фразу из слов: мама-чай-2026 — легко запомнить, трудно подобрать.</div>
        </div>
        <div class="field">
          <label for="rNew2">Ещё раз</label>
          <PasswordInput id="rNew2" v-model="newPwd2" autocomplete="new-password" :class="{ invalid: errs.new2 }" />
          <div v-if="errs.new2" class="err-text" role="alert">{{ errs.new2 }}</div>
        </div>
        <div v-if="errs.common" class="err-text" role="alert" style="margin: 0 0 12px">{{ errs.common }}</div>
        <button class="btn btn-primary" style="width: 100%; min-height: 46px" type="submit" :disabled="busy">{{ busy ? "Сохраняем…" : "Сохранить пароль" }}</button>
        <p class="note">
          <button v-if="!resendLeft" type="button" class="name-btn" :disabled="busy" @click="sendCode">Отправить код ещё раз</button>
          <span v-else>Новый код — через {{ resendLeft }} с</span>
          · <button type="button" class="name-btn" @click="step = 'login'">Другой логин</button>
        </p>
      </form>

      <div v-else class="login-form" role="status" aria-live="polite">
        <ThemeToggle extra-class="login-theme" />
        <div class="brand display"><svg class="i" style="color: var(--accent)"><use href="#i-cake" /></svg>Дни рождения</div>
        <h1 class="display">Пароль изменён</h1>
        <p class="lead">Войдите с новым паролем. Входы на других устройствах закрыты.</p>
        <button class="btn btn-primary" style="width: 100%; min-height: 46px" type="button" @click="toLogin">Войти</button>
      </div>
    </div>
  </div>
</template>

<style scoped>
.reset-code {
  font-size: 22px;
  letter-spacing: 0.3em;
  font-variant-numeric: tabular-nums;
}
</style>
