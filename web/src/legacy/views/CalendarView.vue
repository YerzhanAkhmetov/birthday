<!-- Календарь (главная) — разметка и классы из макета (#tab-calendar).
     Только просмотр у всех ролей (решение 14): клик по месяцу — окно месяца сеткой. -->
<script lang="ts">
// уровень модуля: живёт, пока открыт сайт
// анимация появления карточек и салют — один раз за открытие сайта (как в макете)
let firstRender = true;
const MAX = 5; // на карточке — 5 ближайших дат месяца, остальные в окне месяца
</script>

<script setup lang="ts">
import { computed, nextTick, onMounted, ref } from "vue";
import AppSelect from "shared/ui/AppSelect.vue";
import MonthDrawer from "legacy/components/MonthDrawer.vue";
import PersonRow from "legacy/components/PersonRow.vue";
import { CIRCLE, everyone, loadAll, passWho, store, whoOptions } from "legacy/lib/data";
import { MCOLOR, MONTHS, MONTHS_GEN, MONTHS_IN, MONTH_ORNAMENT, MPAT, birthdaysText, next, todayDate, yearsText } from "shared/lib/dates";
import { commonError } from "shared/lib/errors";
import { partyFrom } from "shared/lib/confetti";
import { session } from "legacy/lib/session";
import { plural } from "shared/lib/ui";

const today = todayDate();
const viewYear = ref(today.getFullYear());
const who = ref("");
const loading = ref(!store.loaded);
const loadErr = ref("");
const enter = ref(false);
const monthOpen = ref(false);
const monthNo = ref(0);
const partyBtn = ref<HTMLButtonElement>();

const list = computed(() =>
  everyone()
    .map((p) => ({ ...p, ...next(p.date, today) }))
    .sort((a, b) => a.days - b.days),
);
const isThisYear = computed(() => viewYear.value === today.getFullYear());

const months = computed(() =>
  MONTHS.map((name, m) => {
    const ps = list.value.filter((p) => p.m === m && passWho(p, who.value)).sort((a, b) => a.d - b.d);
    return { m, name, ps, top: ps.slice(0, MAX), more: ps.length - Math.min(ps.length, MAX), now: isThisYear.value && m === today.getMonth() };
  }),
);

// Личное поздравление — только вошедшему, если сегодня его день рождения (решение 19)
const meP = computed(() => {
  const pid = +(session.me?.person_id ?? 0);
  return pid ? list.value.find((p) => !p.own && p.id === pid && p.days === 0) : undefined;
});

const curMonth = today.getMonth();
const monthPeople = computed(() => list.value.filter((p) => p.m === curMonth && passWho(p, who.value)).sort((a, b) => a.d - b.d));
function monthStatus(p: { d: number; own: boolean; kind: string }) {
  const td = today.getDate();
  const s = p.d === td ? "Сегодня праздник" : p.d > td ? `Через ${p.d - td} ${plural(p.d - td, "день", "дня", "дней")}` : `Отметили ${p.d} ${MONTHS_GEN[curMonth]}`;
  return s + (p.own ? " · " + CIRCLE[p.kind] : "");
}

function openMonth(m: number) {
  monthNo.value = ((m % 12) + 12) % 12;
  monthOpen.value = true;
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

onMounted(async () => {
  await load();
  if (firstRender && !matchMedia("(prefers-reduced-motion: reduce)").matches) {
    enter.value = true;
    setTimeout(() => (enter.value = false), 1200);
  }
  if (firstRender && meP.value) {
    await nextTick();
    setTimeout(() => partyBtn.value && partyFrom(partyBtn.value), 450);
  }
  firstRender = false;
});
</script>

<template>
  <section id="tab-calendar">
    <div class="hero">
      <span class="star" style="left: 8%; top: 18%; width: 18px; height: 18px"><svg><use href="#s-star" /></svg></span>
      <span class="star" style="left: 22%; top: 60%; width: 12px; height: 12px; animation-delay: -1s; color: var(--pink-d)"><svg><use href="#s-star" /></svg></span>
      <span class="star" style="right: 10%; top: 22%; width: 16px; height: 16px; animation-delay: -0.4s; color: var(--blue-d)"><svg><use href="#s-star" /></svg></span>
      <span class="star" style="right: 24%; top: 64%; width: 12px; height: 12px; animation-delay: -1.8s; color: var(--green-d)"><svg><use href="#s-star" /></svg></span>
      <span class="star" style="left: 36%; top: 6%; width: 10px; height: 10px; animation-delay: -0.9s"><svg><use href="#s-star" /></svg></span>
      <svg class="balloons" viewBox="0 -10 220 130" aria-hidden="true">
        <path d="M70 62 Q66 90 110 118" fill="none" stroke="var(--muted)" stroke-width="1.5" />
        <path d="M110 52 Q112 85 110 118" fill="none" stroke="var(--muted)" stroke-width="1.5" />
        <path d="M150 64 Q156 92 110 118" fill="none" stroke="var(--muted)" stroke-width="1.5" />
        <g class="balloon b1"><svg x="50" y="8" width="40" height="80" viewBox="0 0 40 80" style="fill: var(--pink-d)"><use href="#s-balloon" /></svg><ellipse cx="62" cy="22" rx="4" ry="7" fill="#fff" opacity=".45" /></g>
        <g class="balloon b2"><svg x="88" y="-2" width="44" height="80" viewBox="0 0 40 80" style="fill: var(--blue-d)"><use href="#s-balloon" /></svg><ellipse cx="101" cy="13" rx="4" ry="8" fill="#fff" opacity=".45" /></g>
        <g class="balloon b3"><svg x="130" y="10" width="40" height="80" viewBox="0 0 40 80" style="fill: var(--green-d)"><use href="#s-balloon" /></svg><ellipse cx="142" cy="24" rx="4" ry="7" fill="#fff" opacity=".45" /></g>
      </svg>
      <h1 class="ribbon display">Календарь дней рождения</h1>
      <div class="year-row">
        <div class="year">
          <button class="btn btn-ghost btn-icon" aria-label="Предыдущий год" @click="viewYear--"><svg class="i"><use href="#i-left" /></svg></button>
          <b class="display num">{{ viewYear }}</b>
          <button class="btn btn-ghost btn-icon" aria-label="Следующий год" @click="viewYear++"><svg class="i"><use href="#i-right" /></svg></button>
        </div>
        <AppSelect v-model="who" :options="whoOptions()" aria-label="Кого показывать" :min-pop-width="220" />
      </div>
    </div>

    <section v-if="meP" class="today" aria-label="Личное поздравление">
      <div class="cake"><svg class="i"><use href="#i-cake" /></svg></div>
      <div class="greeting-copy">
        <span class="greeting-kicker">Сегодня ваш праздник</span>
        <h2>С днём рождения, {{ meP.first }}!</h2>
        <p>{{ meP.noYear ? "" : "Сегодня вам " + yearsText(meP.age) + ". " }}Пусть рядом будут любимые люди, тёплые встречи и много поводов улыбаться.</p>
      </div>
      <button ref="partyBtn" class="btn" @click="partyFrom($event.currentTarget as HTMLElement)"><svg class="i"><use href="#i-party" /></svg>Салют!</button>
    </section>

    <div v-if="loadErr" class="panel empty-state">
      <svg class="i"><use href="#i-alert" /></svg>
      <h3>Не удалось загрузить календарь</h3>
      <p>{{ loadErr }}</p>
      <button class="btn" @click="load">Попробовать ещё раз</button>
    </div>

    <template v-else-if="!loading">
      <section class="month-people" aria-labelledby="monthPeopleTitle">
        <div class="month-people-heading">
          <span class="month-people-icon" aria-hidden="true">✦</span>
          <div><span class="section-kicker">Ваш календарь</span><h2 id="monthPeopleTitle">Дни рождения в {{ MONTHS_IN[curMonth] }}</h2></div>
          <span v-if="monthPeople.length" class="month-people-count">{{ birthdaysText(monthPeople.length) }}</span>
        </div>
        <ul class="month-people-list">
          <li v-for="p in monthPeople" :key="p.key" :class="{ 'is-today': p.d === today.getDate() }">
            <span class="month-person-day num">{{ p.d }}</span>
            <span class="month-person-copy"><strong>{{ p.name }}</strong><small>{{ monthStatus(p) }}</small></span>
          </li>
          <li v-if="!monthPeople.length" class="month-people-empty">{{ who ? "Среди выбранных в этом месяце именинников нет." : "В этом месяце пока нет именинников." }}</li>
        </ul>
      </section>

      <div :class="['months', { enter }]">
        <article
          v-for="mo in months"
          :key="mo.m"
          :class="['month', 'c-' + MCOLOR[mo.m], 'p-' + MPAT[mo.m], { now: mo.now }]"
          :style="{ '--i': mo.m }"
          tabindex="0"
          role="button"
          :aria-label="`${mo.name}: ${birthdaysText(mo.ps.length)}. Открыть весь месяц`"
          @click="openMonth(mo.m)"
          @keydown.self.enter.prevent="openMonth(mo.m)"
          @keydown.self.space.prevent="openMonth(mo.m)"
        >
          <div class="month-head"><h2 class="display">{{ mo.name }}</h2><span class="month-ornament" aria-hidden="true">{{ MONTH_ORNAMENT[mo.m] }}</span></div>
          <ul class="rows">
            <li v-for="p in mo.top" :key="p.key"><PersonRow :p="p" :view-year="viewYear" /></li>
            <li v-for="k in MAX - mo.top.length" :key="'s' + k" :class="['slot', { msg: !mo.ps.length && k === 1 }]">{{ !mo.ps.length && k === 1 ? "Именинников нет" : "" }}</li>
          </ul>
          <div :class="['month-foot', { off: !mo.more }]">
            <button
              v-if="mo.more"
              type="button"
              class="more-btn"
              :aria-label="`Развернуть ${mo.name}: ещё ${birthdaysText(mo.more)}`"
              @click.stop="openMonth(mo.m)"
            >
              Развернуть · ещё {{ mo.more }}<svg class="i" aria-hidden="true"><use href="#i-chevron" /></svg>
            </button>
          </div>
        </article>
      </div>
    </template>

    <MonthDrawer :open="monthOpen" :month="monthNo" :view-year="viewYear" :who="who" @close="monthOpen = false" @go="openMonth" />
  </section>
</template>
