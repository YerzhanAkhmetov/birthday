<!-- Окно человека из макета (#personDrawer): ФИО, дата из 3 списков, «Кем приходится · Кому», семьи таблетками
     + «Новая семья → Создать». Изменять — редактор и админ; «Удалить» — только админ (решение про роли).
     id = null — новый человек (fams — семья, выбранная в фильтре). -->
<script setup lang="ts">
import { computed, reactive, ref, watch } from "vue";
import AppDrawer from "shared/ui/AppDrawer.vue";
import AppSelect from "shared/ui/AppSelect.vue";
import DatePicker from "shared/ui/DatePicker.vue";
import FamilyPicker from "legacy/components/FamilyPicker.vue";
import { LINK_KINDS, savePerson, store, type PersonForm } from "legacy/lib/data";
import { delPerson } from "legacy/lib/actions";
import { commonError, fieldError } from "shared/lib/errors";
import { toast } from "shared/lib/overlay";
import { can } from "legacy/lib/session";

const props = defineProps<{ open: boolean; id: number | null; fams?: number[] }>();
const emit = defineEmits<{ close: [] }>();

const empty = (): PersonForm => ({ last: "", first: "", middle: "", date: "", noYear: false, linkKind: "", linkTo: 0, fams: [] });
const f = reactive<PersonForm>(empty());
const err = reactive({ last: "", first: "", date: "", link: "", fams: "" });
const busy = ref(false);
const openNo = ref(0); // ключ DatePicker: новое открытие — чистые списки
const lastEl = ref<HTMLInputElement>();
const firstEl = ref<HTMLInputElement>();
const dateEl = ref<InstanceType<typeof DatePicker>>();
const toEl = ref<InstanceType<typeof AppSelect>>();

watch(
  () => props.open,
  (v) => {
    if (!v) return;
    const p = store.people.find((x) => x.id === props.id);
    Object.assign(
      f,
      p
        ? { last: p.last, first: p.first, middle: p.middle, date: p.date, noYear: p.noYear, linkKind: p.linkTo ? p.linkKind : "", linkTo: p.linkTo, fams: [...p.fams] }
        : { ...empty(), fams: [...(props.fams ?? [])] },
    );
    Object.assign(err, { last: "", first: "", date: "", link: "", fams: "" });
    openNo.value++;
  },
);

const title = computed(() => (props.id ? "Изменить запись" : "Новый человек"));
const kindOpts = [{ value: "", label: "Не указано" }, ...LINK_KINDS.map((k) => ({ value: k, label: k }))];
const toOpts = computed(() => [
  { value: "", label: "Кому" },
  ...store.people
    .filter((x) => x.id !== props.id)
    .sort((a, b) => a.name.localeCompare(b.name, "ru"))
    .map((x) => ({ value: String(x.id), label: x.name })),
]);
const toVal = computed({ get: () => (f.linkTo ? String(f.linkTo) : ""), set: (v: string) => (f.linkTo = +v) });

async function save() {
  Object.assign(err, { last: "", first: "", date: "", link: "", fams: "" });
  Object.assign(f, { last: f.last.trim(), first: f.first.trim(), middle: f.middle.trim() });
  if (!f.last) err.last = "Укажите фамилию.";
  if (!f.first) err.first = "Укажите имя.";
  if (!f.date) err.date = "Выберите день, месяц и год (или «Не знаю»).";
  if (f.linkKind && !f.linkTo) err.link = "Выберите, кому человек приходится родственником.";
  if (focusErr()) return;

  busy.value = true;
  try {
    await savePerson(props.id, f);
    toast(props.id ? "Изменения сохранены" : `${f.last} ${f.first} — добавлено в календарь`);
    emit("close");
  } catch (e) {
    err.last = fieldError(e, "last_name");
    err.first = fieldError(e, "first_name");
    err.date = fieldError(e, "birth_date", { invalid: "Проверьте дату: год не раньше 1900 и не в будущем." });
    err.link = fieldError(e, "link_person_id", { not_found: "Этого человека уже удалили — выберите другого." }) || fieldError(e, "link_kind");
    err.fams = fieldError(e, "family_ids", { invalid: "Одна из семей уже удалена — обновите страницу." });
    if (!focusErr()) toast(commonError(e));
  } finally {
    busy.value = false;
  }
}

// фокус в первое поле с ошибкой; true — ошибки есть
function focusErr(): boolean {
  if (err.last) lastEl.value?.focus();
  else if (err.first) firstEl.value?.focus();
  else if (err.date) dateEl.value?.focus();
  else if (err.link) toEl.value?.focus();
  return !!(err.last || err.first || err.date || err.link || err.fams);
}

async function onDelete() {
  if (props.id && (await delPerson(props.id))) emit("close");
}
</script>

<template>
  <AppDrawer id="personDrawer" :open="open" labelledby="pTitle" @close="emit('close')">
    <div class="drawer-head">
      <h2 id="pTitle" class="display">{{ title }}</h2>
      <button class="btn btn-ghost btn-icon" aria-label="Закрыть" @click="emit('close')"><svg class="i"><use href="#i-x" /></svg></button>
    </div>
    <form id="personForm" class="drawer-body" novalidate @submit.prevent="save">
      <div class="field">
        <label for="fLast">Фамилия</label>
        <input id="fLast" ref="lastEl" v-model="f.last" :class="{ invalid: err.last }" autocomplete="off" maxlength="100" placeholder="Байсеитова" />
        <div v-if="err.last" class="err-text">{{ err.last }}</div>
      </div>
      <div class="row2">
        <div class="field">
          <label for="fFirst">Имя</label>
          <input id="fFirst" ref="firstEl" v-model="f.first" :class="{ invalid: err.first }" autocomplete="off" maxlength="100" placeholder="Куляш" />
          <div v-if="err.first" class="err-text">{{ err.first }}</div>
        </div>
        <div class="field">
          <label for="fMiddle">Отчество</label>
          <input id="fMiddle" v-model="f.middle" autocomplete="off" maxlength="100" placeholder="Необязательно" />
        </div>
      </div>
      <div class="field">
        <span class="label">Дата рождения</span>
        <DatePicker :key="openNo" ref="dateEl" v-model:date="f.date" v-model:no-year="f.noYear" :invalid="!!err.date" />
        <div class="hint">Год не знаете — выберите «Не знаю»: возраст не покажем.</div>
        <div v-if="err.date" class="err-text">{{ err.date }}</div>
      </div>
      <div class="field">
        <span id="fLinkLabel" class="label">Кем приходится</span>
        <div class="row2" role="group" aria-labelledby="fLinkLabel" style="gap: 8px">
          <AppSelect v-model="f.linkKind" :options="kindOpts" aria-label="Кем приходится" />
          <AppSelect ref="toEl" v-model="toVal" :options="toOpts" aria-label="Кому" :disabled="!f.linkKind" :invalid="!!err.link" />
        </div>
        <div class="hint">Например: Мухтар — <b>сын</b> Маншук. Необязательно.</div>
        <div v-if="err.link" class="err-text">{{ err.link }}</div>
      </div>
      <div class="field">
        <span id="fFamLabel" class="label">Семья</span>
        <FamilyPicker :key="openNo" v-model="f.fams" labelledby="fFamLabel">
          <div class="hint">Можно выбрать несколько: жена — и в семье мужа, и в родительской.</div>
        </FamilyPicker>
        <div v-if="err.fams" class="err-text">{{ err.fams }}</div>
      </div>
    </form>
    <div class="drawer-foot">
      <button v-if="id && can.admin()" class="btn btn-ghost btn-danger" style="margin-right: auto" @click="onDelete">Удалить</button>
      <button class="btn" @click="emit('close')">Отмена</button>
      <button class="btn btn-primary" form="personForm" type="submit" :disabled="busy">Сохранить</button>
    </div>
  </AppDrawer>
</template>
