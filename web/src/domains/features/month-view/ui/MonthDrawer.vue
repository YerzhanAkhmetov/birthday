<!-- Окно месяца из макета (#monthDrawer): сетка Пн–Вс, дни с именинниками в цвете месяца,
     клик по дню — кто празднует. Листается ‹ › по месяцам. Учитывает фильтр «Кого показывать». -->
<template>
  <AppDrawer
    id="monthDrawer"
    :open="open"
    labelledby="mTitle"
    @close="emit('close')"
  >
    <div class="drawer-head mhead" :style="colors">
      <h2 id="mTitle" class="display">
        {{ MONTHS[m] }} {{ viewYear }}<small>{{ people.length ? birthdaysText(people.length) : "Именинников нет" }}{{ who ? ` · ${whoLabel(who)}` : "" }}</small>
      </h2>
      <button
        class="btn btn-ghost btn-icon"
        aria-label="Закрыть"
        @click="emit('close')"
      ><svg class="i"><use href="#i-x" /></svg></button>
    </div>
    <div ref="body" class="drawer-body">
      <div
        class="mcal"
        role="grid"
        :style="colors"
      >
        <div
          v-for="(w, i) in WD"
          :key="w"
          class="wd"
          :class="[{ we: i > 4 }]"
          role="columnheader"
        >{{ w }}</div>
        <div
          v-for="b in lead"
          :key="`b${b}`"
          class="cell blank"
          aria-hidden="true"
        />
        <template v-for="c in cells" :key="c.d">
          <button
            v-if="c.ps.length"
            class="cell has"
            :class="[{ we: c.wd > 4, today: isNow && c.d === today.getDate(), sel: c.d === sel }]"
            role="gridcell"
            :aria-label="c.label"
            :aria-pressed="c.d === sel"
            @click="selDay(c.d, $event)"
          >
            <span class="dn num">{{ c.d }}</span>
            <span
              v-for="p in c.ps.slice(0, 2)"
              :key="p.key"
              class="nm-chip"
            >{{ p.first }}</span>
            <span v-if="c.ps.length > 2" class="more-n">+{{ c.ps.length - 2 }}</span>
            <span class="cnt num">{{ c.ps.length }}</span>
          </button>
          <div
            v-else
            class="cell"
            :class="[{ we: c.wd > 4, today: isNow && c.d === today.getDate() }]"
            role="gridcell"
            :aria-label="c.label"
          >
            <span class="dn num">{{ c.d }}</span>
          </div>
        </template>
      </div>
      <div
        ref="dayBox"
        class="mday"
        aria-live="polite"
        :style="colors"
      >
        <p v-if="!people.length" class="hint">В этом месяце дней рождения нет.</p>
        <p v-else-if="!selPeople.length" class="hint">Нажмите на день с именами, чтобы увидеть, кто празднует.</p>
        <template v-else>
          <h3 class="display">
            {{ WD_FULL[(lead + sel - 1) % 7] }}, {{ sel }} {{ MONTHS_GEN[m] }}<small>{{ selPeople.length > 1 ? birthdaysText(selPeople.length) : "" }}</small>
          </h3>
          <ul class="mlist">
            <li
              v-for="p in selPeople"
              :key="p.key"
              :style="colors"
            ><PersonRow
              :p="p"
              :view-year="viewYear"
              full
            /></li>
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

<script setup lang="ts">
import { PersonRow, usePersonService } from 'domains/entities/person';
import { birthdaysText, MCOLOR, MONTHS, MONTHS_GEN, WD, WD_FULL } from 'shared/lib/dates';
import { colorVars } from 'shared/lib/ui';
import AppDrawer from 'shared/ui/AppDrawer.vue';
import { computed, nextTick, ref, toRef, watch } from 'vue';
import { useMonthDays } from '../model/use-month-days';

const props = defineProps<{ open: boolean; month: number; viewYear: number; who: string }>();
const emit = defineEmits<{ close: []; go: [month: number] }>();

const { whoLabel } = usePersonService();
const { today, sel, m, isNow, people, lead, cells, selPeople, pickDefault } = useMonthDays(toRef(props, 'month'), toRef(props, 'viewYear'), toRef(props, 'who'));

const body = ref<HTMLElement>();
const dayBox = ref<HTMLElement>();

const colors = computed(() => colorVars(MCOLOR[m.value]));

watch(() => [
  props.open,
  m.value,
  props.viewYear,
  props.who,
], () => {
  if (!props.open)
    return;
  pickDefault();
  if (body.value)
    body.value.scrollTop = 0;
}, { immediate: true });

async function selDay(d: number, e: Event) {
  sel.value = d;
  (e.currentTarget as HTMLElement).focus({ preventScroll: true });
  await nextTick();
  dayBox.value?.scrollIntoView({
    block: 'nearest',
    behavior: matchMedia('(prefers-reduced-motion: reduce)').matches
      ? 'auto'
      : 'smooth',
  });
}
</script>
