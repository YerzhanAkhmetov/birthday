<!-- Вход — разметка и классы из макета (#login). -->
<script setup lang="ts">
import { computed, nextTick, onBeforeUnmount, onMounted, ref } from "vue";
import { useRoute, useRouter } from "vue-router";
import LoginArt from "shared/ui/LoginArt.vue";
import ThemeToggle from "shared/ui/ThemeToggle.vue";
import PasswordInput from "shared/ui/PasswordInput.vue";
import { login, pollTwoFactor } from "legacy/lib/session";
import { commonError } from "shared/lib/errors";
import { ApiError } from "shared/api/http";
import type { Me } from "shared/model/auth.dto";

// 2FA админа (решение 29): ждём «Это я» в Telegram — опрос раз в 2 с, не дольше 5 минут
const POLL_MS = 2000;
const WAIT_SEC = 5 * 60;

const router = useRouter();
const route = useRoute();
const lgn = ref(typeof route.query.login === "string" ? route.query.login : ""); // после «Пароль изменён»
const pwd = ref("");
const err = ref("");
const busy = ref(false);
const lgnEl = ref<HTMLInputElement>();
const pwdEl = ref<InstanceType<typeof PasswordInput>>();

onMounted(() => (lgn.value ? pwdEl : lgnEl).value?.focus());

const waitId = ref(""); // не пусто — экран «Подтвердите вход в Telegram»
const left = ref(WAIT_SEC);
let pollTimer = 0;
let tickTimer = 0;
const leftText = computed(() => `${Math.floor(left.value / 60)}:${String(left.value % 60).padStart(2, "0")}`);

function stopWait() {
  clearTimeout(pollTimer);
  clearInterval(tickTimer);
  waitId.value = "";
}
onBeforeUnmount(stopWait);

function enter(me: Me) {
  router.replace(me.must_change_password ? { name: "password" } : { name: "calendar" });
}

// backToForm — отказ / время вышло / «Отмена»: снова форма входа с текстом причины
async function backToForm(text: string) {
  stopWait();
  err.value = text;
  await nextTick();
  pwdEl.value?.focus();
}

function startWait(id: string) {
  waitId.value = id;
  left.value = WAIT_SEC;
  const until = Date.now() + WAIT_SEC * 1000;
  tickTimer = window.setInterval(() => {
    left.value = Math.max(0, Math.round((until - Date.now()) / 1000));
  }, 1000);
  pollTimer = window.setTimeout(poll, POLL_MS);
}

async function poll() {
  const id = waitId.value;
  if (!id) return;
  try {
    const rep = await pollTwoFactor(id);
    if (waitId.value !== id) return; // пока ждали ответа, нажали «Отмена»
    if (rep.status === "ok" && rep.me) {
      stopWait();
      enter(rep.me);
      return;
    }
    if (rep.status === "denied") return backToForm("Вход отклонён в Telegram.");
    if (rep.status === "expired") return backToForm("Время вышло — войдите ещё раз.");
  } catch (e) {
    if (waitId.value !== id) return;
    // 404 — запрос устарел или сменилась сеть (IP); сбой сети — просто пробуем снова
    if (e instanceof ApiError && e.status >= 400 && e.status < 500 && e.code !== "too_many_attempts") {
      return backToForm(e.code === "object_not_found" ? "Запрос на вход устарел — войдите ещё раз." : commonError(e));
    }
  }
  pollTimer = window.setTimeout(poll, POLL_MS);
}

async function submit() {
  if (!lgn.value.trim() || !pwd.value) {
    err.value = "Введите логин и пароль.";
    (lgn.value.trim() ? pwdEl : lgnEl).value?.focus();
    return;
  }
  busy.value = true;
  err.value = "";
  try {
    const res = await login(lgn.value, pwd.value);
    pwd.value = "";
    if ("twoFactorId" in res) startWait(res.twoFactorId);
    else enter(res.me);
  } catch (e) {
    err.value = commonError(e);
    pwd.value = "";
    pwdEl.value?.focus();
  } finally {
    busy.value = false;
  }
}
</script>

<template>
  <div class="login">
    <div class="panel login-card">
      <LoginArt />
      <div v-if="waitId" class="login-form" role="status" aria-live="polite">
        <ThemeToggle extra-class="login-theme" />
        <div class="brand display"><svg class="i" style="color: var(--accent)"><use href="#i-cake" /></svg>Дни рождения</div>
        <h1 class="display">Подтвердите вход</h1>
        <p class="lead">Мы отправили сообщение в Telegram. Нажмите там «✅ Это я» — вход откроется сам.</p>
        <p class="tfa-timer" :aria-label="`Осталось ${leftText}`">{{ leftText }}</p>
        <button class="btn" style="width: 100%; min-height: 46px" type="button" @click="backToForm('')">Отмена</button>
        <p class="note">Если это были не вы — нажмите в Telegram «❌ Это не я» и смените пароль.</p>
      </div>
      <form v-else class="login-form" novalidate @submit.prevent="submit">
        <ThemeToggle extra-class="login-theme" />
        <div class="brand display"><svg class="i" style="color: var(--accent)"><use href="#i-cake" /></svg>Дни рождения</div>
        <h1 class="display">С возвращением!</h1>
        <p class="lead">Семейный календарь: все даты в одном месте. Логин и пароль выдаёт администратор.</p>
        <div class="field">
          <label for="lgn">Логин</label>
          <input id="lgn" ref="lgnEl" v-model="lgn" autocomplete="username" autocapitalize="none" spellcheck="false" maxlength="64" :class="{ invalid: err && !lgn.trim() }" />
        </div>
        <div class="field">
          <label for="pwd">Пароль</label>
          <PasswordInput id="pwd" ref="pwdEl" v-model="pwd" autocomplete="current-password" aria-describedby="pwdErr" :class="{ invalid: !!err }" />
          <div v-if="err" id="pwdErr" class="err-text" role="alert">{{ err }}</div>
        </div>
        <button class="btn btn-primary" style="width: 100%; min-height: 46px" type="submit" :disabled="busy">{{ busy ? "Входим…" : "Войти" }}</button>
        <p class="note">
          <RouterLink class="name-btn" :to="{ name: 'reset', query: lgn.trim() ? { login: lgn.trim() } : {} }">Забыли пароль?</RouterLink>
          Админу пришлём код в Telegram, остальным новый пароль задаёт администратор.
        </p>
      </form>
    </div>
  </div>
</template>

<style scoped>
.tfa-timer {
  margin: 0 0 22px;
  font-size: 34px;
  font-variant-numeric: tabular-nums;
  color: var(--accent);
}
</style>
