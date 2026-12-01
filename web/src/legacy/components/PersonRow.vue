<!-- Строка именинника из макета (prowHtml): день · имя + связь · справа «сегодня!» / «через N» / возраст.
     full — подробно (окно месяца): возраст + «уже прошёл» / «через …». -->
<script setup lang="ts">
import { computed } from "vue";
import type { Entry } from "legacy/lib/data";
import { relText } from "legacy/lib/data";
import { todayDate, whenText, yearsText, type Next } from "shared/lib/dates";

const props = defineProps<{ p: Entry & Next; viewYear: number; full?: boolean }>();

const today = todayDate();
const isThisYear = computed(() => props.viewYear === today.getFullYear());
const todayRow = computed(() => isThisYear.value && props.p.days === 0);
const past = computed(() => isThisYear.value && props.p.m === today.getMonth() && props.p.d < today.getDate());
const age = computed(() => props.viewYear - props.p.y);
const rel = computed(() => relText(props.p));
const right = computed(() =>
  todayRow.value ? "сегодня!" : isThisYear.value && props.p.days <= 7 ? "через " + whenText(props.p.days).toLowerCase() : props.p.noYear ? "" : yearsText(age.value),
);
</script>

<template>
  <div :class="['prow', 'static', { 'is-today': todayRow, past: full && past }]">
    <span class="day num">{{ p.d }}</span>
    <span style="min-width: 0; display: grid">
      <span class="nm">{{ p.name }}</span>
      <span v-if="rel" :class="['rl', { own: p.own }]" :data-k="p.own ? p.kind : undefined">{{ rel }}</span>
    </span>
    <span v-if="full && !todayRow" class="rt num">
      {{ p.noYear ? "" : yearsText(age) }}<small>{{ past ? "уже прошёл" : isThisYear ? "через " + whenText(p.days).toLowerCase() : "" }}</small>
    </span>
    <span v-else class="rt num">{{ right }}</span>
  </div>
</template>
