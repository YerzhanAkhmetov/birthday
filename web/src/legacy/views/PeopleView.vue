<!-- «Все люди» — разметка и классы из макета (#tab-people).
     Два вида: «По семьям» (карточки семей + «Без семьи», ниже свои «Друзья»/«Коллеги») и «Списком» (поиск, фильтр, таблица).
     Два раздела, чтобы не путать: общие родственники и свой личный список (решение 22). -->
<script lang="ts">
// вид живёт, пока открыт сайт: вернулись на вкладку — тот же вид (как в макете)
let savedView: "families" | "list" = "families";
</script>

<script setup lang="ts">
import { computed, onMounted, ref, watch } from "vue";
import { useRouter } from "vue-router";
import AppSelect from "shared/ui/AppSelect.vue";
import ContactDrawer from "legacy/components/ContactDrawer.vue";
import PersonDrawer from "legacy/components/PersonDrawer.vue";
import { CIRCLE, CIRCLE_COLOR, FAM_COLOR, everyone, loadAll, passWho, relText, store, whoOptions, type Entry } from "legacy/lib/data";
import { delContact, delFamily, delPerson } from "legacy/lib/actions";
import { MCOLOR, MON, next, todayDate, whenText, yearsText, type Next } from "shared/lib/dates";
import { commonError } from "shared/lib/errors";
import { can } from "legacy/lib/session";
import { colorVars, initials, plural } from "shared/lib/ui";

type Row = Entry & Next;

const router = useRouter();
const today = todayDate();
const view = ref<"families" | "list">(savedView);
watch(view, (v) => (savedView = v));
const q = ref("");
const who = ref("");
const loading = ref(!store.loaded);
const loadErr = ref("");

// окна: человек (родственник) и свой контакт
const pOpen = ref(false);
const pId = ref<number | null>(null);
const cOpen = ref(false);
const cId = ref<number | null>(null);
const cKind = ref<"friend" | "colleague">("friend");

const list = computed<Row[]>(() =>
  everyone()
    .map((p) => ({ ...p, ...next(p.date, today) }))
    .sort((a, b) => a.days - b.days),
);

const nf = computed(() => store.contacts.filter((c) => c.kind === "friend").length);
const nc = computed(() => store.contacts.length - nf.value);
const note = computed(
  () =>
    `${store.people.length} ${plural(store.people.length, "родственник", "родственника", "родственников")} · ${nf.value} ${plural(nf.value, "друг", "друга", "друзей")} и ${nc.value} ${plural(nc.value, "коллега", "коллеги", "коллег")} — их видите только вы`,
);

// ---- По семьям: старшие сверху; кто без семьи — отдельной карточкой
const byAge = (a: Row, b: Row) => a.y - b.y || a.name.localeCompare(b.name, "ru");
const famCards = computed(() => {
  const cards = store.families.map((f, i) => ({
    key: "f" + f.id,
    title: "Семья " + f.name,
    fid: +f.id,
    fname: f.name,
    color: FAM_COLOR[i % 4],
    members: list.value.filter((p) => p.fams.includes(+f.id)).sort(byAge),
  }));
  const noFam = list.value.filter((p) => !p.own && !p.fams.length).sort(byAge);
  if (noFam.length) cards.push({ key: "none", title: "Без семьи", fid: 0, fname: "", color: "surface", members: noFam });
  return cards;
});
const ownCards = computed(() =>
  (["friend", "colleague"] as const).map((k) => ({
    kind: k,
    title: k === "friend" ? "Друзья" : "Коллеги",
    color: CIRCLE_COLOR[k],
    members: list.value.filter((p) => p.own && p.kind === k).sort(byAge),
  })),
);

// ---- Списком: тоже два блока, со строкой-заголовком
const rows = computed(() => {
  const s = q.value.trim().toLowerCase();
  return list.value.filter((p) => passWho(p, who.value) && p.name.toLowerCase().includes(s));
});
const relRows = computed(() => rows.value.filter((p) => !p.own));
const ownRows = computed(() => rows.value.filter((p) => p.own));
const filtered = computed(() => !!q.value.trim() || !!who.value);

const dateText = (p: Row) => `${p.d} ${MON[p.m]}${p.noYear ? "" : " " + p.y}`;
const canOpen = (p: Row) => p.own || can.edit();

function openRow(p: Row) {
  if (p.own) openContact(p.id, null);
  else if (can.edit()) {
    pId.value = p.id;
    pOpen.value = true;
  }
}
function openContact(id: number | null, kind: "friend" | "colleague" | null) {
  cId.value = id;
  if (kind) cKind.value = kind;
  cOpen.value = true;
}
const delRow = (p: Row) => (p.own ? delContact(p.id) : delPerson(p.id));

function resetFilters() {
  q.value = "";
  who.value = "";
}

async function load() {
  loadErr.value = "";
  try {
    await loadAll();
  } catch (e) {
    loadErr.value = commonError(e);
  } finally {
    loading.value = false;
  }
}
onMounted(load);
</script>

<template>
  <section id="tab-people">
    <div class="page-head">
      <div>
        <h1 class="display">Все люди</h1>
        <p class="muted">{{ store.loaded ? note : "" }}</p>
      </div>
      <div class="spacer"></div>
      <div class="seg" role="group" aria-label="Вид">
        <button :aria-pressed="view === 'families'" @click="view = 'families'">По семьям</button>
        <button :aria-pressed="view === 'list'" @click="view = 'list'">Списком</button>
      </div>
    </div>

    <div v-if="loadErr" class="panel empty-state">
      <svg class="i"><use href="#i-alert" /></svg>
      <h3>Не удалось загрузить список</h3>
      <p>{{ loadErr }}</p>
      <button class="btn" @click="load">Попробовать ещё раз</button>
    </div>

    <template v-else-if="!loading">
      <!-- По семьям -->
      <div v-if="view === 'families'">
        <div class="group-head">
          <h2 class="display">Родственники</h2>
          <span class="count num">{{ store.people.length }}</span>
        </div>
        <div class="families">
          <article v-for="c in famCards" :key="c.key" class="panel family" :style="colorVars(c.color)">
            <div class="family-head">
              <h2 class="display">{{ c.title }}</h2>
              <span class="count num">{{ c.members.length }}</span>
              <button
                v-if="c.fid && can.admin()"
                class="btn btn-ghost btn-icon"
                :aria-label="`Удалить семью ${c.fname}`"
                title="Удалить семью (люди останутся)"
                @click="delFamily(c.fid)"
              >
                <svg class="i"><use href="#i-trash" /></svg>
              </button>
            </div>
            <ul>
              <li v-for="p in c.members" :key="p.key">
                <div class="avatar">{{ initials(p.first) }}</div>
                <div class="who-line">
                  <button class="name-btn" :disabled="!canOpen(p)" @click="openRow(p)">{{ p.name }}</button>
                  <small>{{ relText(p) ? relText(p) + " · " : "" }}{{ p.d }} {{ MON[p.m] }}{{ p.noYear ? "" : " " + p.y }}</small>
                </div>
                <div class="when num">{{ whenText(p.days) }}<small v-if="!p.noYear">{{ yearsText(p.age) }}</small></div>
              </li>
              <li v-if="!c.members.length" class="muted">Пока никого</li>
            </ul>
          </article>
        </div>
        <div v-if="!famCards.length" class="panel empty-state">
          <svg class="i"><use href="#i-cake" /></svg>
          <h3>Пока никого нет</h3>
          <p>Здесь появятся все, чьи дни рождения внесены в календарь.</p>
          <button class="btn btn-primary need-edit" @click="router.push({ name: 'add' })"><svg class="i"><use href="#i-plus" /></svg>Добавить человека</button>
        </div>

        <div class="group-head own">
          <h2 class="display">Мои друзья и коллеги</h2>
          <span class="count num">{{ store.contacts.length }}</span>
          <span class="group-sub"><svg class="i" aria-hidden="true"><use href="#i-lock" /></svg>видите только вы</span>
        </div>
        <div class="families">
          <article v-for="c in ownCards" :key="c.kind" class="panel family own-card" :style="colorVars(c.color)">
            <div class="family-head">
              <h2 class="display">{{ c.title }}</h2>
              <span class="count num">{{ c.members.length }}</span>
              <button class="btn btn-ghost btn-icon" :aria-label="`Добавить: ${CIRCLE[c.kind]}`" title="Добавить" @click="openContact(null, c.kind)">
                <svg class="i"><use href="#i-plus" /></svg>
              </button>
            </div>
            <ul>
              <li v-for="p in c.members" :key="p.key">
                <div class="avatar">{{ initials(p.first) }}</div>
                <div class="who-line">
                  <button class="name-btn" @click="openRow(p)">{{ p.name }}</button>
                  <small>{{ p.d }} {{ MON[p.m] }}{{ p.noYear ? "" : " " + p.y }}{{ p.note ? " · " + p.note : "" }}</small>
                </div>
                <div class="when num">{{ whenText(p.days) }}<small v-if="!p.noYear">{{ yearsText(p.age) }}</small></div>
              </li>
              <li v-if="!c.members.length" class="muted">Пока никого — нажмите «+»</li>
            </ul>
          </article>
        </div>
      </div>

      <!-- Списком -->
      <div v-else class="panel">
        <div class="filters">
          <div class="field-icon">
            <svg class="i"><use href="#i-search" /></svg>
            <input v-model="q" type="search" placeholder="Найти по фамилии или имени" aria-label="Найти по фамилии или имени" />
          </div>
          <AppSelect v-model="who" :options="whoOptions()" aria-label="Кого показывать" :min-pop-width="220" />
        </div>
        <table v-if="rows.length">
          <thead>
            <tr>
              <th>Человек</th>
              <th class="hide-m">Дата рождения</th>
              <th>Через</th>
              <th class="col-act need-edit"><span class="sr">Действия</span></th>
            </tr>
          </thead>
          <tbody>
            <template v-for="(grp, gi) in [relRows, ownRows]" :key="gi">
              <tr v-if="grp.length && (gi === 1 || ownRows.length)" :class="['group-row', { own: gi === 1 }]">
                <td colspan="4">
                  <b>{{ gi ? "Мои друзья и коллеги" : "Родственники" }}</b>
                  <span><svg v-if="gi" class="i"><use href="#i-lock" /></svg>{{ gi ? "видите только вы · " : "" }}{{ grp.length }}</span>
                </td>
              </tr>
              <tr v-for="p in grp" :key="p.key" :class="{ 'own-row': p.own }">
                <td>
                  <div class="who" :style="colorVars(MCOLOR[p.m])">
                    <div class="avatar">{{ initials(p.name) }}</div>
                    <div style="min-width: 0">
                      <button class="name-btn" :disabled="!canOpen(p)" @click="openRow(p)">{{ p.name }}</button>
                      <small>
                        <span v-if="relText(p)" :class="['tag', p.own ? 'own' : 'rel']">{{ relText(p) }}</span>
                        <span class="show-m num">{{ dateText(p) }}</span>
                      </small>
                    </div>
                  </div>
                </td>
                <td class="hide-m num">
                  {{ dateText(p) }}
                  <div v-if="!p.noYear" class="muted" style="font-size: 13px">исполнится {{ yearsText(p.age) }}</div>
                </td>
                <td :class="['num', { 'when-today': p.days === 0 }]">{{ whenText(p.days) }}</td>
                <td class="col-act need-edit">
                  <div class="row-actions">
                    <button class="btn btn-ghost btn-icon" :aria-label="`Изменить ${p.name}`" title="Изменить" @click="openRow(p)">
                      <svg class="i"><use href="#i-pencil" /></svg>
                    </button>
                    <button
                      :class="['btn', 'btn-ghost', 'btn-icon', 'btn-danger', { 'need-admin': !p.own }]"
                      :aria-label="`Удалить ${p.name}`"
                      title="Удалить"
                      @click="delRow(p)"
                    >
                      <svg class="i"><use href="#i-trash" /></svg>
                    </button>
                  </div>
                </td>
              </tr>
            </template>
          </tbody>
        </table>
        <div v-else-if="store.people.length + store.contacts.length && filtered" class="empty-state">
          <svg class="i"><use href="#i-search" /></svg>
          <h3>Никого не нашли</h3>
          <p>Попробуйте другое имя или снимите фильтры.</p>
          <button class="btn" @click="resetFilters">Сбросить фильтры</button>
        </div>
        <div v-else class="empty-state">
          <svg class="i"><use href="#i-cake" /></svg>
          <h3>Пока никого нет</h3>
          <p>Здесь появятся все, чьи дни рождения внесены в календарь.</p>
          <button class="btn btn-primary need-edit" @click="router.push({ name: 'add' })"><svg class="i"><use href="#i-plus" /></svg>Добавить человека</button>
        </div>
      </div>
    </template>

    <PersonDrawer :open="pOpen" :id="pId" @close="pOpen = false" />
    <ContactDrawer :open="cOpen" :id="cId" :kind="cKind" @close="cOpen = false" />
  </section>
</template>
