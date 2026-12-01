<!-- Окно месяца из макета (#monthDrawer): сетка Пн–Вс, дни с именинниками в цвете месяца,
     клик по дню — кто празднует. Листается ‹ › по месяцам. Учитывает фильтр «Кого показывать». -->
<script setup lang="ts">
import { computed, nextTick, ref, watch } from "vue";
import AppDrawer from "shared/ui/AppDrawer.vue";
import PersonRow from "legacy/components/PersonRow.vue";
import { everyone, passWho, whoLabel } from "legacy/lib/data";
import { MCOLOR, MONTHS, MONTHS_GEN, WD, WD_FULL, birthdaysText, dayIn, next, todayDate } from "shared/lib/dates";
import { colorVars } from "shared/lib/ui";

const props = defineProps<{ open: boolean; month: number; viewYear: number; who: string }>();
const emit = defineEmits<{ close: []; go: [month: number] }>();

const today = todayDate();
const sel = ref(0);
const body = ref<HTMLElement>();
const dayBox = ref<HTMLElement>();

const m = computed(() => ((props.month % 12) + 12) % 12);
const colors = computed(() => colorVars(MCOLOR[m.value]));
const isNow = computed(() => props.viewYear === today.getFullYear() && m.value === today.getMonth());
const people = computed(() =>
  everyone()
    .map((p) => ({ ...p, ...next(p.date) }))
    .filter((p) => p.m === m.value && passWho(p, props.who))
    .map((p) => ({ ...p, cd: dayIn(p.m, p.d, props.viewYear) })),
);

const days = computed(() => new Date(props.viewYear, m.value + 1, 0).getDate());
const lead = computed(() => (new Date(props.viewYear, m.value, 1).getDay() + 6) % 7);
const cells = computed(() =>
  Array.from({ length: days.value }, (_, i) => {
    const d = i + 1;
    const ps = people.value.filter((p) => p.cd === d).sort((a, b) => a.name.localeCompare(b.name, "ru"));
    const wd = (lead.value + d - 1) % 7;
    return { d, ps, wd, label: `${d} ${MONTHS_GEN[m.value]}, ${WD_FULL[wd].toLowerCase()}${ps.length ? ": " + ps.map((p) => p.name).join(", ") : ""}` };
  }),
);
const selPeople = computed(() => people.value.filter((p) => p.cd === sel.value));

// по умолчанию — сегодняшний день, если в нём праздник, иначе ближайший предстоящий, иначе первый с именинниками
function pickDefault() {
  const sorted = [...people.value].sort((a, b) => a.cd - b.cd);
  const upcoming = sorted.find((p) => !isNow.value || p.cd >= today.getDate());
  sel.value = isNow.value && people.value.some((p) => p.cd === today.getDate()) ? today.getDate() : (upcoming ?? sorted[0])?.cd ?? 0;
  if (body.value) body.value.scrollTop = 0;
}
watch(() => [props.open, m.value, props.viewYear, props.who], () => props.open && pickDefault(), { immediate: true });

async function selDay(d: number, e: Event) {
  sel.value = d;
  (e.currentTarget as HTMLElement).focus({ preventScroll: true });
  await nextTick();
  dayBox.value?.scrollIntoView({ block: "nearest", behavior: matchMedia("(prefers-reduced-motion: reduce)").matches ? "auto" : "smooth" });
}
</script>

<template>
  <AppDrawer id="monthDrawer" :open="open" labelledby="mTitle" @close="emit('close')">
    <div class="drawer-head mhead" :style="colors">
      <h2 id="mTitle" class="display">
        {{ MONTHS[m] }} {{ viewYear }}<small>{{ people.length ? birthdaysText(people.length) : "Именинников нет" }}{{ who ? " · " + whoLabel(who) : "" }}</small>
      </h2>
      <button class="btn btn-ghost btn-icon" aria-label="Закрыть" @click="emit('close')"><svg class="i"><use href="#i-x" /></svg></button>
    </div>
    <div ref="body" class="drawer-body">
      <div class="mcal" role="grid" :style="colors">
        <div v-for="(w, i) in WD" :key="w" :class="['wd', { we: i > 4 }]" role="columnheader">{{ w }}</div>
        <div v-for="b in lead" :key="'b' + b" class="cell blank" aria-hidden="true"></div>
        <template v-for="c in cells" :key="c.d">
          <button
            v-if="c.ps.length"
            :class="['cell', 'has', { we: c.wd > 4, today: isNow && c.d === today.getDate(), sel: c.d === sel }]"
            role="gridcell"
            :aria-label="c.label"
            :aria-pressed="c.d === sel"
            @click="selDay(c.d, $event)"
          >
            <span class="dn num">{{ c.d }}</span>
            <span v-for="p in c.ps.slice(0, 2)" :key="p.key" class="nm-chip">{{ p.first }}</span>
            <span v-if="c.ps.length > 2" class="more-n">+{{ c.ps.length - 2 }}</span>
            <span class="cnt num">{{ c.ps.length }}</span>
          </button>
          <div v-else :class="['cell', { we: c.wd > 4, today: isNow && c.d === today.getDate() }]" role="gridcell" :aria-label="c.label">
            <span class="dn num">{{ c.d }}</span>
          </div>
        </template>
      </div>
      <div ref="dayBox" class="mday" aria-live="polite" :style="colors">
        <p v-if="!people.length" class="hint">В этом месяце дней рождения нет.</p>
        <p v-else-if="!selPeople.length" class="hint">Нажмите на день с именами, чтобы увидеть, кто празднует.</p>
        <template v-else>
          <h3 class="display">
            {{ WD_FULL[(lead + sel - 1) % 7] }}, {{ sel }} {{ MONTHS_GEN[m] }}<small>{{ selPeople.length > 1 ? birthdaysText(selPeople.length) : "" }}</small>
          </h3>
          <ul class="mlist">
            <li v-for="p in selPeople" :key="p.key" :style="colors"><PersonRow :p="p" :view-year="viewYear" full /></li>
          </ul>
        </template>
      </div>
    </div>
    <div class="drawer-foot">
      <div class="mnav">
        <button class="btn" @click="emit('go', m - 1)"><svg class="i" aria-hidden="true"><use href="#i-left" /></svg>{{ MONTHS[(m + 11) % 12] }}</button>
        <button class="btn" @click="emit('go', m + 1)">{{ MONTHS[(m + 1) % 12] }}<svg class="i" aria-hidden="true"><use href="#i-right" /></svg></button>
      </div>
    </div>
  </AppDrawer>
</template>
