<!-- «Дни рождения в …» — именинники текущего месяца с учётом фильтра «Кого показывать». -->
<template>
  <section class="month-people" aria-labelledby="monthPeopleTitle">
    <div class="month-people-heading">
      <span class="month-people-icon" aria-hidden="true">✦</span>
      <div><span class="section-kicker">Ваш календарь</span><h2 id="monthPeopleTitle">Дни рождения в {{ MONTHS_IN[curMonth] }}</h2></div>
      <span v-if="monthPeople.length" class="month-people-count">{{ birthdaysText(monthPeople.length) }}</span>
    </div>
    <ul class="month-people-list">
      <li
        v-for="p in monthPeople"
        :key="p.key"
        :class="{ 'is-today': p.d === today.getDate() }"
      >
        <span class="month-person-day num">{{ p.d }}</span>
        <span class="month-person-copy"><strong>{{ p.name }}</strong><small>{{ monthStatus(p) }}</small></span>
      </li>
      <li v-if="!monthPeople.length" class="month-people-empty">{{ who ? "Среди выбранных в этом месяце именинников нет." : "В этом месяце пока нет именинников." }}</li>
    </ul>
  </section>
</template>

<script setup lang="ts">
import { birthdaysText, MONTHS_IN } from 'shared/lib/dates';
import { toRef } from 'vue';
import { useMonthPeople } from '../model/use-calendar';

const props = defineProps<{ who: string }>();

const { today, curMonth, monthPeople, monthStatus } = useMonthPeople(toRef(props, 'who'));
</script>
