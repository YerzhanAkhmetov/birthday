<!-- «Придумайте свой пароль» — после входа с паролем от администратора (решение 26).
     В макете такого окна нет: собрано из той же карточки входа и полей пароля из профиля. -->
<script setup lang="ts">
import { onMounted, ref } from "vue";
import { useRouter } from "vue-router";
import LoginArt from "../components/LoginArt.vue";
import ThemeToggle from "../components/ThemeToggle.vue";
import PasswordInput from "../components/PasswordInput.vue";
import { changePassword, logout } from "../lib/session";
import { commonError, fieldError } from "../lib/errors";

const router = useRouter();
const oldPwd = ref("");
const newPwd = ref("");
const newPwd2 = ref("");
const errs = ref<{ old?: string; new?: string; new2?: string; common?: string }>({});
const busy = ref(false);
const oldEl = ref<InstanceType<typeof PasswordInput>>();

onMounted(() => oldEl.value?.focus());

async function submit() {
  errs.value = {};
  if (!oldPwd.value) errs.value.old = "Введите пароль, который выдал администратор.";
  if ([...newPwd.value].length < 8) errs.value.new = "Не короче 8 символов.";
  else if (newPwd.value !== newPwd2.value) errs.value.new2 = "Пароли не совпадают.";
  if (Object.keys(errs.value).length) {
    focusFirstInvalid();
    return;
  }
  busy.value = true;
  try {
    await changePassword(oldPwd.value, newPwd.value);
    router.replace({ name: "calendar" });
  } catch (e) {
    errs.value = {
      old: fieldError(e, "current_password", { invalid: "Неверный текущий пароль." }),
      new: fieldError(e, "new_password"),
    };
    if (!errs.value.old && !errs.value.new) errs.value.common = commonError(e);
    focusFirstInvalid();
  } finally {
    busy.value = false;
  }
}

function focusFirstInvalid() {
  setTimeout(() => (document.querySelector(".login-form .invalid") as HTMLElement | null)?.focus());
}

async function onLogout() {
  await logout();
  router.replace({ name: "login" });
}
</script>

<template>
  <div class="login">
    <div class="panel login-card">
      <LoginArt />
      <form class="login-form" novalidate @submit.prevent="submit">
        <ThemeToggle extra-class="login-theme" />
        <div class="brand display"><svg class="i" style="color: var(--accent)"><use href="#i-cake" /></svg>Дни рождения</div>
        <h1 class="display">Придумайте свой пароль</h1>
        <p class="lead">Этот пароль выдал администратор. Смените его на свой — его будете знать только вы.</p>
        <div class="field">
          <label for="pwOld">Пароль от администратора</label>
          <PasswordInput id="pwOld" ref="oldEl" v-model="oldPwd" autocomplete="current-password" :class="{ invalid: errs.old }" />
          <div v-if="errs.old" class="err-text" role="alert">{{ errs.old }}</div>
        </div>
        <div class="field">
          <label for="pwNew">Новый пароль</label>
          <PasswordInput id="pwNew" v-model="newPwd" autocomplete="new-password" aria-describedby="pwHint" :class="{ invalid: errs.new }" />
          <div v-if="errs.new" class="err-text" role="alert">{{ errs.new }}</div>
          <div v-else id="pwHint" class="hint">Можно фразу из слов: мама-чай-2026 — легко запомнить, трудно подобрать. Забыли — админ сбросит.</div>
        </div>
        <div class="field">
          <label for="pwNew2">Ещё раз</label>
          <PasswordInput id="pwNew2" v-model="newPwd2" autocomplete="new-password" :class="{ invalid: errs.new2 }" />
          <div v-if="errs.new2" class="err-text" role="alert">{{ errs.new2 }}</div>
        </div>
        <div v-if="errs.common" class="err-text" role="alert" style="margin: 0 0 12px">{{ errs.common }}</div>
        <button class="btn btn-primary" style="width: 100%; min-height: 46px" type="submit" :disabled="busy">{{ busy ? "Сохраняем…" : "Сохранить и войти" }}</button>
        <p class="note"><button type="button" class="name-btn" @click="onLogout">Выйти</button> — если это не вы.</p>
      </form>
    </div>
  </div>
</template>
