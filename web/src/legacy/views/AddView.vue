<!-- «Добавить человека» — разметка и классы из макета (#tab-add, решение 15).
     Родственник (редактор/админ) → общий календарь; Друг/Коллега (любая роль) → только свой список (решение 22).
     После добавления форма очищается, выбранная семья остаётся (часто вносят семью подряд), фокус — в «Фамилию».
     Справа — «Недавно добавленные» (по дате создания) с кнопкой «Изменить». -->
<script lang="ts">
// живут, пока открыт сайт (как в макете): вернулись на вкладку — тот же выбор
let savedCircle: "family" | "friend" | "colleague" = "family";
let savedFams: number[] = [];
</script>

<script setup lang="ts">
import { computed, onMounted, reactive, ref, watch } from "vue";
import AppSelect from "shared/ui/AppSelect.vue";
import ContactDrawer from "legacy/components/ContactDrawer.vue";
import DatePicker from "shared/ui/DatePicker.vue";
import FamilyPicker from "legacy/components/FamilyPicker.vue";
import PersonDrawer from "legacy/components/PersonDrawer.vue";
import { CIRCLE, LINK_KINDS, everyone, famName, loadAll, saveContact, savePerson, store, type Entry } from "legacy/lib/data";
import { MCOLOR, MON, parseDate } from "shared/lib/dates";
import { commonError, fieldError } from "shared/lib/errors";
import { toast } from "shared/lib/overlay";
import { can } from "legacy/lib/session";
import { colorVars, initials } from "shared/lib/ui";

const circle = ref<"family" | "friend" | "colleague">(!can.edit() && savedCircle === "family" ? "friend" : savedCircle); // «Просмотр» добавляет только своих
watch(circle, (v) => (savedCircle = v));
const own = computed(() => circle.value !== "family");

const f = reactive({ last: "", first: "", middle: "", date: "", noYear: false, linkKind: "", linkTo: 0, fams: [...savedFams], note: "" });
watch(
  () => f.fams,
  (v) => (savedFams = [...v]),
);
const err = reactive({ last: "", first: "", date: "", link: "", fams: "", note: "" });
const busy = ref(false);
const formNo = ref(0); // ключ DatePicker/FamilyPicker: очистка формы — чистые списки
const fresh = ref("");
const loadErr = ref("");

const lastEl = ref<HTMLInputElement>();
const firstEl = ref<HTMLInputElement>();
const dateEl = ref<InstanceType<typeof DatePicker>>();
const toEl = ref<InstanceType<typeof AppSelect>>();

const kindOpts = [{ value: "", label: "Не указано" }, ...LINK_KINDS.map((k) => ({ value: k, label: k }))];
const toOpts = computed(() => [
  { value: "", label: "Кому" },
  ...[...store.people].sort((a, b) => a.name.localeCompare(b.name, "ru")).map((x) => ({ value: String(x.id), label: x.name })),
]);
const toVal = computed({ get: () => (f.linkTo ? String(f.linkTo) : ""), set: (v: string) => (f.linkTo = +v) });

// Недавно добавленные: свои — всем, родственники — тем, кто может их менять (как в макете)
const recent = computed(() =>
  everyone()
    .filter((p) => p.own || can.edit())
    .sort((a, b) => b.created - a.created || b.id - a.id)
    .slice(0, 6),
);
function recentSub(p: Entry) {
  const d = parseDate(p.date);
  const tail = p.own ? " · " + CIRCLE[p.kind] : p.fams.length ? " · " + p.fams.map(famName).join(", ") : "";
  return `${d.d} ${MON[d.m]}${p.noYear ? "" : " " + d.y}${tail}`;
}

const clearErr = () => Object.assign(err, { last: "", first: "", date: "", link: "", fams: "", note: "" });

function reset(keepFams = false) {
  Object.assign(f, { last: "", first: "", middle: "", date: "", noYear: false, linkKind: "", linkTo: 0, note: "", fams: keepFams ? f.fams : [] });
  clearErr();
  formNo.value++;
}

function focusErr(): boolean {
  if (err.last) lastEl.value?.focus();
  else if (err.first) firstEl.value?.focus();
  else if (err.date) dateEl.value?.focus();
  else if (err.link) toEl.value?.focus();
  return !!(err.last || err.first || err.date || err.link || err.fams || err.note);
}

async function add() {
  clearErr();
  Object.assign(f, { last: f.last.trim(), first: f.first.trim(), middle: f.middle.trim(), note: f.note.trim() });
  if (!f.last) err.last = "Укажите фамилию.";
  if (!f.first) err.first = "Укажите имя.";
  if (!f.date) err.date = "Выберите день, месяц и год (или «Не знаю»).";
  if (!own.value && f.linkKind && !f.linkTo) err.link = "Выберите, кому человек приходится родственником.";
  if (focusErr()) return;

  busy.value = true;
  const name = `${f.last} ${f.first}`;
  try {
    if (own.value) {
      const kind = circle.value as "friend" | "colleague";
      const id = await saveContact(null, { kind, last: f.last, first: f.first, middle: f.middle, date: f.date, noYear: f.noYear, note: f.note });
      fresh.value = "c" + id;
      reset();
      toast(`${name} — в вашем списке (${CIRCLE[kind]})`);
    } else {
      const id = await savePerson(null, { last: f.last, first: f.first, middle: f.middle, date: f.date, noYear: f.noYear, linkKind: f.linkKind, linkTo: f.linkTo, fams: f.fams });
      fresh.value = "p" + id;
      reset(true); // семью оставляем: часто добавляют несколько человек подряд
      toast(`${name} — добавлено в календарь`);
    }
    lastEl.value?.focus();
  } catch (e) {
    err.last = fieldError(e, "last_name");
    err.first = fieldError(e, "first_name");
    err.date = fieldError(e, "birth_date", { invalid: "Проверьте дату: год не раньше 1900 и не в будущем." });
    err.link = fieldError(e, "link_person_id", { not_found: "Этого человека уже удалили — выберите другого." }) || fieldError(e, "link_kind");
    err.fams = fieldError(e, "family_ids", { invalid: "Одна из семей уже удалена — обновите страницу." });
    err.note = fieldError(e, "note", { too_long: "Не длиннее 500 символов." });
    if (!focusErr()) toast(commonError(e));
  } finally {
    busy.value = false;
  }
}

// «Изменить» в недавних — те же окна, что на «Людях»
const pOpen = ref(false);
const pId = ref<number | null>(null);
const cOpen = ref(false);
const cId = ref<number | null>(null);
function edit(p: Entry) {
  if (p.own) {
    cId.value = p.id;
    cOpen.value = true;
  } else {
    pId.value = p.id;
    pOpen.value = true;
  }
}

onMounted(async () => {
  try {
    await loadAll();
    // семья могла быть удалена, пока были на другой вкладке
    f.fams = f.fams.filter((id) => store.families.some((x) => +x.id === id));
  } catch (e) {
    loadErr.value = commonError(e);
  }
});
</script>

<template>
  <section id="tab-add">
    <div class="page-head">
      <div>
        <h1 class="display">Добавить человека</h1>
        <p class="muted">{{ own ? "Друг или коллега появится только в вашем календаре." : "Новый человек сразу появится в календаре у всех родственников." }}</p>
      </div>
    </div>

    <div v-if="loadErr" class="panel empty-state">
      <svg class="i"><use href="#i-alert" /></svg>
      <h3>Не удалось загрузить данные</h3>
      <p>{{ loadErr }}</p>
    </div>

    <div class="add-grid">
      <form :class="['panel', 'add-form', { own }]" novalidate @submit.prevent="add">
        <div class="seg circle-seg" role="group" aria-label="Кого добавляем">
          <button type="button" class="need-edit" :aria-pressed="circle === 'family'" @click="circle = 'family'">Родственник</button>
          <button type="button" :aria-pressed="circle === 'friend'" @click="circle = 'friend'">Друг</button>
          <button type="button" :aria-pressed="circle === 'colleague'" @click="circle = 'colleague'">Коллега</button>
        </div>
        <div class="row2">
          <div class="field">
            <label for="aLast">Фамилия</label>
            <input id="aLast" ref="lastEl" v-model="f.last" :class="{ invalid: err.last }" autocomplete="off" maxlength="100" placeholder="Байсеитова" />
            <div v-if="err.last" class="err-text">{{ err.last }}</div>
          </div>
          <div class="field">
            <label for="aFirst">Имя</label>
            <input id="aFirst" ref="firstEl" v-model="f.first" :class="{ invalid: err.first }" autocomplete="off" maxlength="100" placeholder="Куляш" />
            <div v-if="err.first" class="err-text">{{ err.first }}</div>
          </div>
        </div>
        <div class="row2">
          <div class="field"><label for="aMiddle">Отчество</label><input id="aMiddle" v-model="f.middle" autocomplete="off" maxlength="100" placeholder="Необязательно" /></div>
        </div>
        <div>
          <div class="field">
            <span class="label">Дата рождения</span>
            <DatePicker :key="formNo" ref="dateEl" v-model:date="f.date" v-model:no-year="f.noYear" :invalid="!!err.date" />
            <div class="hint">Год не знаете — выберите «Не знаю»: возраст не покажем.</div>
            <div v-if="err.date" class="err-text">{{ err.date }}</div>
          </div>
        </div>
        <div class="field rel-only">
          <span id="aLinkLabel" class="label">Кем приходится</span>
          <div class="row2" role="group" aria-labelledby="aLinkLabel" style="gap: 8px">
            <AppSelect v-model="f.linkKind" :options="kindOpts" aria-label="Кем приходится" />
            <AppSelect ref="toEl" v-model="toVal" :options="toOpts" aria-label="Кому" :disabled="!f.linkKind" :invalid="!!err.link" />
          </div>
          <div class="hint">Например: Мухтар — <b>сын</b> Маншук. Необязательно.</div>
          <div v-if="err.link" class="err-text">{{ err.link }}</div>
        </div>
        <div class="field rel-only">
          <span id="aFamLabel" class="label">Семья</span>
          <FamilyPicker :key="formNo" v-model="f.fams" labelledby="aFamLabel" />
          <div v-if="err.fams" class="err-text">{{ err.fams }}</div>
        </div>
        <div class="field own-only">
          <label for="aNote">Заметка</label>
          <textarea id="aNote" v-model="f.note" :class="{ invalid: err.note }" rows="3" maxlength="500" placeholder="Где работает, что любит, что подарить"></textarea>
          <div class="hint">Необязательно, до 500 символов.</div>
          <div v-if="err.note" class="err-text">{{ err.note }}</div>
        </div>
        <p class="private-note own-only">
          <svg class="i" aria-hidden="true"><use href="#i-lock" /></svg><span>Друзей и коллег видите только вы — ни родственники, ни администратор их не видят.</span>
        </p>
        <div class="add-actions">
          <button type="button" class="btn" @click="reset()">Очистить</button>
          <button class="btn btn-primary" type="submit" :disabled="busy">
            <svg class="i"><use href="#i-plus" /></svg><span>{{ own ? "Добавить в мой список" : "Добавить в календарь" }}</span>
          </button>
        </div>
      </form>

      <aside class="panel recent">
        <h2 class="display">Недавно добавленные</h2>
        <ul>
          <li v-for="p in recent" :key="p.key" :class="{ fresh: p.key === fresh }">
            <div class="avatar" :style="colorVars(MCOLOR[parseDate(p.date).m])">{{ initials(p.first) }}</div>
            <div class="who-line"><b>{{ p.name }}</b><small>{{ recentSub(p) }}</small></div>
            <button class="btn btn-ghost btn-icon" :aria-label="`Изменить ${p.name}`" title="Изменить" @click="edit(p)"><svg class="i"><use href="#i-pencil" /></svg></button>
          </li>
          <li v-if="!recent.length" class="muted">Пока никого</li>
        </ul>
      </aside>
    </div>

    <PersonDrawer :open="pOpen" :id="pId" @close="pOpen = false" />
    <ContactDrawer :open="cOpen" :id="cId" @close="cOpen = false" />
  </section>
</template>
