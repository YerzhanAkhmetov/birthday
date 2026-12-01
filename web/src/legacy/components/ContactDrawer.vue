<!-- Окно своего друга/коллеги из макета (#contactDrawer, решение 22). Видит и меняет только владелец — любая роль. -->
<script setup lang="ts">
import { computed, reactive, ref, watch } from "vue";
import AppDrawer from "shared/ui/AppDrawer.vue";
import DatePicker from "shared/ui/DatePicker.vue";
import { CIRCLE, CIRCLE_COLOR, saveContact, store, type ContactForm } from "legacy/lib/data";
import { delContact } from "legacy/lib/actions";
import { commonError, fieldError } from "shared/lib/errors";
import { toast } from "shared/lib/overlay";
import { colorVars } from "shared/lib/ui";

const props = defineProps<{ open: boolean; id: number | null; kind?: "friend" | "colleague" }>();
const emit = defineEmits<{ close: [] }>();

const empty = (): ContactForm => ({ kind: "friend", last: "", first: "", middle: "", date: "", noYear: false, note: "" });
const f = reactive<ContactForm>(empty());
const err = reactive({ last: "", first: "", date: "", note: "" });
const busy = ref(false);
const openNo = ref(0);
const color = ref<Record<string, string>>({}); // цвет — по виду на момент открытия (как в макете)
const lastEl = ref<HTMLInputElement>();
const firstEl = ref<HTMLInputElement>();
const dateEl = ref<InstanceType<typeof DatePicker>>();

watch(
  () => props.open,
  (v) => {
    if (!v) return;
    const c = store.contacts.find((x) => x.id === props.id);
    Object.assign(
      f,
      c ? { kind: c.kind || "friend", last: c.last, first: c.first, middle: c.middle, date: c.date, noYear: c.noYear, note: c.note } : { ...empty(), kind: props.kind ?? "friend" },
    );
    Object.assign(err, { last: "", first: "", date: "", note: "" });
    color.value = colorVars(CIRCLE_COLOR[f.kind]);
    openNo.value++;
  },
);

const title = computed(() => (props.id ? "Изменить запись" : f.kind === "friend" ? "Новый друг" : "Новый коллега"));

async function save() {
  Object.assign(err, { last: "", first: "", date: "", note: "" });
  Object.assign(f, { last: f.last.trim(), first: f.first.trim(), middle: f.middle.trim(), note: f.note.trim() });
  if (!f.last) err.last = "Укажите фамилию.";
  if (!f.first) err.first = "Укажите имя.";
  if (!f.date) err.date = "Выберите день, месяц и год (или «Не знаю»).";
  if (focusErr()) return;

  busy.value = true;
  try {
    await saveContact(props.id, f);
    toast(props.id ? "Изменения сохранены" : `${f.last} ${f.first} — в вашем списке (${CIRCLE[f.kind]})`);
    emit("close");
  } catch (e) {
    err.last = fieldError(e, "last_name");
    err.first = fieldError(e, "first_name");
    err.date = fieldError(e, "birth_date", { invalid: "Проверьте дату: год не раньше 1900 и не в будущем." });
    err.note = fieldError(e, "note", { too_long: "Не длиннее 500 символов." });
    if (!focusErr()) toast(commonError(e));
  } finally {
    busy.value = false;
  }
}

function focusErr(): boolean {
  if (err.last) lastEl.value?.focus();
  else if (err.first) firstEl.value?.focus();
  else if (err.date) dateEl.value?.focus();
  return !!(err.last || err.first || err.date || err.note);
}

async function onDelete() {
  if (props.id && (await delContact(props.id))) emit("close");
}
</script>

<template>
  <AppDrawer id="contactDrawer" :open="open" labelledby="ctTitle" :vars="color" @close="emit('close')">
    <div class="drawer-head">
      <h2 id="ctTitle" class="display">{{ title }}</h2>
      <button class="btn btn-ghost btn-icon" aria-label="Закрыть" @click="emit('close')"><svg class="i"><use href="#i-x" /></svg></button>
    </div>
    <form id="contactForm" class="drawer-body" novalidate @submit.prevent="save">
      <div class="seg circle-seg" role="group" aria-label="Кто это">
        <button type="button" :aria-pressed="f.kind === 'friend'" @click="f.kind = 'friend'">Друг</button>
        <button type="button" :aria-pressed="f.kind === 'colleague'" @click="f.kind = 'colleague'">Коллега</button>
      </div>
      <div class="field">
        <label for="ctLast">Фамилия</label>
        <input id="ctLast" ref="lastEl" v-model="f.last" :class="{ invalid: err.last }" autocomplete="off" maxlength="100" placeholder="Кунанбаев" />
        <div v-if="err.last" class="err-text">{{ err.last }}</div>
      </div>
      <div class="row2">
        <div class="field">
          <label for="ctFirst">Имя</label>
          <input id="ctFirst" ref="firstEl" v-model="f.first" :class="{ invalid: err.first }" autocomplete="off" maxlength="100" placeholder="Абай" />
          <div v-if="err.first" class="err-text">{{ err.first }}</div>
        </div>
        <div class="field">
          <label for="ctMiddle">Отчество</label>
          <input id="ctMiddle" v-model="f.middle" autocomplete="off" maxlength="100" placeholder="Необязательно" />
        </div>
      </div>
      <div class="field">
        <span class="label">Дата рождения</span>
        <DatePicker :key="openNo" ref="dateEl" v-model:date="f.date" v-model:no-year="f.noYear" :invalid="!!err.date" />
        <div class="hint">Год не знаете — выберите «Не знаю»: возраст не покажем.</div>
        <div v-if="err.date" class="err-text">{{ err.date }}</div>
      </div>
      <div class="field">
        <label for="ctNote">Заметка</label>
        <textarea id="ctNote" v-model="f.note" :class="{ invalid: err.note }" rows="3" maxlength="500" placeholder="Где работает, что любит, что подарить"></textarea>
        <div class="hint">Необязательно, до 500 символов.</div>
        <div v-if="err.note" class="err-text">{{ err.note }}</div>
      </div>
      <p class="private-note">
        <svg class="i" aria-hidden="true"><use href="#i-lock" /></svg><span>Видите только вы — ни родственники, ни администратор этот список не видят.</span>
      </p>
    </form>
    <div class="drawer-foot">
      <button v-if="id" class="btn btn-ghost btn-danger" style="margin-right: auto" @click="onDelete">Удалить</button>
      <button class="btn" @click="emit('close')">Отмена</button>
      <button class="btn btn-primary" form="contactForm" type="submit" :disabled="busy">Сохранить</button>
    </div>
  </AppDrawer>
</template>
