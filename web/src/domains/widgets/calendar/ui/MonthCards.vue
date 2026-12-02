<!-- 12 карточек месяцев: 5 ближайших дат, «Развернуть · ещё N». Клик по карточке — событие open-month (окно открывает страница). -->
<template>
  <div class="months" :class="[{ enter }]">
    <article
      v-for="mo in months"
      :key="mo.m"
      class="month"
      :class="[`c-${MCOLOR[mo.m]}`, `p-${MPAT[mo.m]}`, { now: mo.now }]"
      :style="{ '--i': mo.m }"
      tabindex="0"
      role="button"
      :aria-label="`${mo.name}: ${birthdaysText(mo.ps.length)}. Открыть весь месяц`"
      @click="emit('openMonth', mo.m)"
      @keydown.self.enter.prevent="emit('openMonth', mo.m)"
      @keydown.self.space.prevent="emit('openMonth', mo.m)"
    >
      <div class="month-head"><h2 class="display">{{ mo.name }}</h2><span class="month-ornament" aria-hidden="true">{{ MONTH_ORNAMENT[mo.m] }}</span></div>
      <ul class="rows">
        <li v-for="p in mo.top" :key="p.key"><PersonRow :p="p" :view-year="viewYear" /></li>
        <li
          v-for="k in MAX_ROWS - mo.top.length"
          :key="`s${k}`"
          class="slot"
          :class="[{ msg: !mo.ps.length && k === 1 }]"
        >{{ !mo.ps.length && k === 1 ? "Именинников нет" : "" }}</li>
      </ul>
      <div class="month-foot" :class="[{ off: !mo.more }]">
        <button
          v-if="mo.more"
          type="button"
          class="more-btn"
          :aria-label="`Развернуть ${mo.name}: ещё ${birthdaysText(mo.more)}`"
          @click.stop="emit('openMonth', mo.m)"
        >
          Развернуть · ещё {{ mo.more }}<svg class="i" aria-hidden="true"><use href="#i-chevron" /></svg>
        </button>
      </div>
    </article>
  </div>
</template>

<script setup lang="ts">
import { PersonRow } from 'domains/entities/person';
import { birthdaysText, MCOLOR, MONTH_ORNAMENT, MPAT } from 'shared/lib/dates';
import { toRef } from 'vue';
import { MAX_ROWS, useMonthCards } from '../model/use-calendar';

// enter — анимация появления карточек (один раз за открытие сайта)
const props = defineProps<{ viewYear: number; who: string; enter: boolean }>();
const emit = defineEmits<{ openMonth: [month: number] }>();

const { months } = useMonthCards(toRef(props, 'viewYear'), toRef(props, 'who'));
</script>
