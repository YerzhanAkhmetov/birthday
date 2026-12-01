<!-- Окно чата из макета (#chatDrawer): название, ID в Telegram, время, «заранее», шаблоны + живой пример. Только админ. -->
<script setup lang="ts">
import { computed, reactive, ref, watch } from "vue";
import AppDrawer from "shared/ui/AppDrawer.vue";
import AppSelect from "shared/ui/AppSelect.vue";
import { BEFORE_OPTS, chatStore, fill, sample, saveChat } from "legacy/lib/chats";
import { ApiError } from "shared/api/http";
import { commonError, fieldError } from "shared/lib/errors";
import { toast } from "shared/lib/overlay";

const props = defineProps<{ open: boolean; id: number | null }>();
const emit = defineEmits<{ close: [] }>();

const f = reactive({ name: "", ext: "", time: "09:00", before: "0", tplDay: "", tplBefore: "" });
const err = reactive({ name: "", ext: "", time: "", tplDay: "", tplBefore: "" });
const busy = ref(false);
const nameEl = ref<HTMLInputElement>();
const extEl = ref<HTMLInputElement>();

const opts = (kind: "day" | "before") => chatStore.templates.filter((t) => t.kind === kind).map((t) => ({ value: String(t.id), label: t.name }));
const dayOpts = computed(() => opts("day"));
const beforeTplOpts = computed(() => opts("before"));
const firstOf = (kind: "day" | "before") => String(chatStore.templates.find((t) => t.kind === kind)?.id ?? "");

watch(
  () => props.open,
  (v) => {
    if (!v) return;
    const c = chatStore.chats.find((x) => x.id === props.id);
    Object.assign(
      f,
      c
        ? { name: c.name, ext: c.ext, time: c.time, before: String(c.before), tplDay: String(c.tplDay), tplBefore: c.tplBefore ? String(c.tplBefore) : firstOf("before") }
        : { name: "", ext: "", time: "09:00", before: "0", tplDay: firstOf("day"), tplBefore: firstOf("before") },
    );
    Object.assign(err, { name: "", ext: "", time: "", tplDay: "", tplBefore: "" });
  },
);

// Так будет выглядеть сообщение: напоминание (если включено), потом — в сам день
const preview = computed(() => {
  const b = +f.before;
  const td = chatStore.templates.find((t) => t.id === +f.tplDay);
  const tb = chatStore.templates.find((t) => t.id === +f.tplBefore);
  return [...(b && tb ? [fill(tb.text, sample("before"), b)] : []), ...(td ? [fill(td.text, sample("day"), 0)] : [])];
});

async function save() {
  Object.assign(err, { name: "", ext: "", time: "", tplDay: "", tplBefore: "" });
  f.name = f.name.trim();
  f.ext = f.ext.trim();
  if (!f.name) err.name = "Укажите название.";
  if (!/^-?\d{5,}$/.test(f.ext)) err.ext = "Укажите ID: число, у групп начинается с «-100».";
  if (!f.tplDay) err.tplDay = "Создайте шаблон «в день рождения» в разделе ниже.";
  if (+f.before && !f.tplBefore) err.tplBefore = "Создайте шаблон напоминания в разделе ниже.";
  if (focusErr()) return;

  busy.value = true;
  try {
    await saveChat(props.id, { name: f.name, ext: f.ext, time: f.time, before: +f.before, tplDay: +f.tplDay, tplBefore: +f.tplBefore });
    toast("Чат сохранён");
    emit("close");
  } catch (e) {
    err.name = fieldError(e, "name", { too_long: "Не длиннее 100 символов." });
    err.ext = fieldError(e, "external_id", { required: "Укажите ID: число, у групп начинается с «-100»." });
    err.time = fieldError(e, "notify_time", { invalid: "Укажите время, например 09:00." });
    err.tplDay = fieldError(e, "template_day_id");
    err.tplBefore = fieldError(e, "template_before_id");
    if (e instanceof ApiError && e.code === "chat_external_id_exists") err.ext = "Чат с таким ID уже добавлен.";
    if (!focusErr()) toast(commonError(e));
  } finally {
    busy.value = false;
  }
}

function focusErr(): boolean {
  if (err.name) nameEl.value?.focus();
  else if (err.ext) extEl.value?.focus();
  return !!(err.name || err.ext || err.time || err.tplDay || err.tplBefore);
}
</script>

<template>
  <AppDrawer id="chatDrawer" :open="open" labelledby="cTitle" @close="emit('close')">
    <div class="drawer-head">
      <h2 id="cTitle" class="display">{{ id ? "Изменить чат" : "Новый чат" }}</h2>
      <button class="btn btn-ghost btn-icon" aria-label="Закрыть" @click="emit('close')"><svg class="i"><use href="#i-x" /></svg></button>
    </div>
    <form id="chatForm" class="drawer-body" novalidate @submit.prevent="save">
      <div class="field">
        <label for="cName">Название</label>
        <input id="cName" ref="nameEl" v-model="f.name" :class="{ invalid: err.name }" maxlength="100" placeholder="Семья" autocomplete="off" />
        <div v-if="err.name" class="err-text">{{ err.name }}</div>
      </div>
      <div class="field">
        <label for="cExt">ID чата в Telegram</label>
        <input id="cExt" ref="extEl" v-model="f.ext" :class="['num', { invalid: err.ext }]" inputmode="numeric" maxlength="20" placeholder="-1001234567890" autocomplete="off" />
        <div class="hint">Добавьте бота в чат и напишите в нём /id — бот ответит номером.</div>
        <div v-if="err.ext" class="err-text">{{ err.ext }}</div>
      </div>
      <div class="row2">
        <div class="field">
          <label for="cTime">Время отправки</label>
          <input id="cTime" v-model="f.time" type="time" :class="{ invalid: err.time }" />
          <div v-if="err.time" class="err-text">{{ err.time }}</div>
        </div>
        <div class="field"><label for="cBefore">Напомнить заранее</label><AppSelect id="cBefore" v-model="f.before" :options="BEFORE_OPTS" /></div>
      </div>
      <div class="field">
        <label for="cTplDay">Шаблон в день рождения</label>
        <AppSelect id="cTplDay" v-model="f.tplDay" :options="dayOpts" :invalid="!!err.tplDay" />
        <div v-if="err.tplDay" class="err-text">{{ err.tplDay }}</div>
      </div>
      <div v-if="+f.before" id="cTplBeforeWrap" class="field">
        <label for="cTplBefore">Шаблон напоминания</label>
        <AppSelect id="cTplBefore" v-model="f.tplBefore" :options="beforeTplOpts" :invalid="!!err.tplBefore" />
        <div v-if="err.tplBefore" class="err-text">{{ err.tplBefore }}</div>
      </div>
      <div class="field">
        <span class="label">Так будет выглядеть сообщение</span>
        <div id="preview"><div v-for="(t, i) in preview" :key="i" class="bubble">{{ t }}</div></div>
        <div class="hint">Получателей выбираете в карточке чата — кнопка «Получатели».</div>
      </div>
    </form>
    <div class="drawer-foot">
      <button class="btn" @click="emit('close')">Отмена</button>
      <button class="btn btn-primary" form="chatForm" type="submit" :disabled="busy">Сохранить</button>
    </div>
  </AppDrawer>
</template>
