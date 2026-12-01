<!-- Окно пользователя из макета (#userDrawer): имя, логин, пароль (при правке — сброс), роль, «Кто это в календаре». Только админ. -->
<script setup lang="ts">
import { computed, reactive, ref, watch } from "vue";
import AppDrawer from "shared/ui/AppDrawer.vue";
import AppSelect from "shared/ui/AppSelect.vue";
import type { Role } from "shared/model/auth.dto";
import { store } from "legacy/lib/data";
import { ROLE_OPTS_LONG, saveUser, unlockUser, userStore } from "legacy/lib/users";
import { commonError, fieldError } from "shared/lib/errors";
import { toast } from "shared/lib/overlay";

const props = defineProps<{ open: boolean; id: number | null }>();
const emit = defineEmits<{ close: [] }>();

const f = reactive({ name: "", login: "", pass: "", role: "viewer" as Role, person: "" });
const err = reactive({ name: "", login: "", pass: "", person: "" });
const busy = ref(false);
const nameEl = ref<HTMLInputElement>();
const loginEl = ref<HTMLInputElement>();
const passEl = ref<HTMLInputElement>();
const user = computed(() => userStore.users.find((u) => u.id === props.id));
const isMe = computed(() => !!user.value?.me);

// «Не связан» + люди по алфавиту; уже связанные с другими пользователями — недоступны
const personOpts = computed(() => {
  const taken = new Set(userStore.users.filter((u) => u.id !== props.id && u.personId).map((u) => u.personId));
  return [
    { value: "", label: "Не связан" },
    ...[...store.people]
      .sort((a, b) => a.name.localeCompare(b.name, "ru"))
      .map((p) => ({ value: String(p.id), label: p.name + (taken.has(p.id) ? " — уже у другого пользователя" : ""), disabled: taken.has(p.id) })),
  ];
});

watch(
  () => props.open,
  (v) => {
    if (!v) return;
    const u = user.value;
    Object.assign(f, u ? { name: u.name, login: u.login, pass: "", role: u.role, person: u.personId ? String(u.personId) : "" } : { name: "", login: "", pass: "", role: "viewer", person: "" });
    Object.assign(err, { name: "", login: "", pass: "", person: "" });
  },
);

async function save() {
  Object.assign(err, { name: "", login: "", pass: "", person: "" });
  f.name = f.name.trim();
  f.login = f.login.trim().toLowerCase();
  if (!f.name) err.name = "Укажите имя — чтобы вы понимали, чья это учётная запись.";
  if (!/^[a-z0-9_.-]{3,32}$/.test(f.login) || userStore.users.some((u) => u.login === f.login && u.id !== props.id))
    err.login = "Логин: латинские буквы и цифры, от 3 символов, без повторов.";
  if ((!props.id || f.pass) && f.pass.length < 8) err.pass = "Пароль короче 8 символов.";
  if (focusErr()) return;

  busy.value = true;
  try {
    await saveUser(props.id, { name: f.name, login: f.login, pass: f.pass, role: f.role, personId: +f.person || 0 }, isMe.value);
    toast(props.id ? (f.pass ? "Сохранено, пароль обновлён" : "Изменения сохранены") : `${f.name} — может входить`);
    emit("close");
  } catch (e) {
    err.name = fieldError(e, "display_name", { too_long: "Не длиннее 100 символов." });
    err.login = fieldError(e, "login", { taken: "Такой логин уже есть — придумайте другой.", invalid: "Логин: латинские буквы, цифры и . _ -, от 3 до 32 символов." });
    err.pass = fieldError(e, "password", { too_long: "Слишком длинный пароль." });
    err.person = fieldError(e, "person_id", { taken: "Этот человек уже связан с другим пользователем.", not_found: "Этого человека уже удалили — выберите другого." });
    if (!focusErr()) toast(commonError(e));
  } finally {
    busy.value = false;
  }
}

// Сервер не говорит, заблокирован ли человек, — кнопка видна всегда; нет блокировки — ничего не меняется.
const unlocking = ref(false);
async function unlock() {
  const u = user.value;
  if (!u) return;
  unlocking.value = true;
  try {
    await unlockUser(u.id);
    toast(`Блокировка снята — ${u.name} может входить`);
  } catch (e) {
    toast(commonError(e));
  } finally {
    unlocking.value = false;
  }
}

function focusErr(): boolean {
  if (err.name) nameEl.value?.focus();
  else if (err.login) loginEl.value?.focus();
  else if (err.pass) passEl.value?.focus();
  return !!(err.name || err.login || err.pass || err.person);
}
</script>

<template>
  <AppDrawer id="userDrawer" :open="open" labelledby="uTitle" @close="emit('close')">
    <div class="drawer-head">
      <h2 id="uTitle" class="display">{{ id ? "Изменить пользователя" : "Новый пользователь" }}</h2>
      <button class="btn btn-ghost btn-icon" aria-label="Закрыть" @click="emit('close')"><svg class="i"><use href="#i-x" /></svg></button>
    </div>
    <form id="userForm" class="drawer-body" novalidate @submit.prevent="save">
      <div class="field">
        <label for="uName">Имя</label>
        <input id="uName" ref="nameEl" v-model="f.name" :class="{ invalid: err.name }" autocomplete="off" maxlength="100" placeholder="Димаш" />
        <div v-if="err.name" class="err-text">{{ err.name }}</div>
      </div>
      <div class="field">
        <label for="uLogin">Логин</label>
        <input id="uLogin" ref="loginEl" v-model="f.login" :class="{ invalid: err.login }" autocomplete="off" autocapitalize="none" spellcheck="false" maxlength="32" placeholder="dimash" />
        <div v-if="err.login" class="err-text">{{ err.login }}</div>
      </div>
      <!-- себе пароль здесь не сбросить — свой меняют в профиле -->
      <div v-if="!isMe" class="field">
        <label id="uPassLabel" for="uPass">{{ id ? "Новый пароль" : "Пароль" }}</label>
        <input id="uPass" ref="passEl" v-model="f.pass" :class="{ invalid: err.pass }" type="text" autocomplete="off" spellcheck="false" maxlength="128" />
        <div id="uPassHint" class="hint">
          {{ id ? "Оставьте пустым, чтобы не менять. Не короче 8 символов." : "Не короче 8 символов. Передайте его человеку лично — потом он сможет сменить." }}
        </div>
        <div v-if="err.pass" class="err-text">{{ err.pass }}</div>
      </div>
      <div v-if="id && !isMe" class="field">
        <span class="label">Вход закрыт после ошибок?</span>
        <button id="uUnlock" type="button" class="btn" :disabled="unlocking" @click="unlock"><svg class="i"><use href="#i-lock" /></svg>Снять блокировку входа</button>
        <div class="hint">Если человек 3 раза ошибся паролем, вход закрывается на 15 минут, потом на час. Кнопка открывает его сразу.</div>
      </div>
      <div class="field">
        <label for="uRole">Роль</label>
        <AppSelect id="uRole" v-model="f.role" :options="ROLE_OPTS_LONG" :disabled="isMe" />
        <div v-if="isMe" class="hint">Себе роль поменять нельзя — так вы не останетесь без администратора.</div>
      </div>
      <div class="field">
        <label for="uPerson">Кто это в календаре</label>
        <AppSelect id="uPerson" v-model="f.person" :options="personOpts" :invalid="!!err.person" />
        <div class="hint">Нужно для личного поздравления: в свой день рождения человек увидит его при входе.</div>
        <div v-if="err.person" class="err-text">{{ err.person }}</div>
      </div>
    </form>
    <div class="drawer-foot">
      <button class="btn" @click="emit('close')">Отмена</button>
      <button class="btn btn-primary" form="userForm" type="submit" :disabled="busy">Сохранить</button>
    </div>
  </AppDrawer>
</template>
