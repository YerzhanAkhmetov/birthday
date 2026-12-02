<!-- Календарь (главная) — разметка и классы из макета (#tab-calendar).
     Только просмотр у всех ролей (решение 14): клик по месяцу — окно месяца сеткой. -->
<template>
  <section id="tab-calendar">
    <CalendarHero v-model:year="viewYear" v-model:who="who" />

    <CalendarGreeting
      v-if="meP"
      ref="greeting"
      :p="meP"
    />

    <div v-if="loadError" class="panel empty-state">
      <svg class="i"><use href="#i-alert" /></svg>
      <h3>Не удалось загрузить календарь</h3>
      <p>{{ loadError }}</p>
      <button class="btn" @click="load">Попробовать ещё раз</button>
    </div>

    <template v-else-if="!isFirstLoad">
      <MonthPeople :who="who" />
      <MonthCards
        :view-year="viewYear"
        :who="who"
        :enter="enter"
        @open-month="openMonth"
      />
    </template>

    <MonthDrawer
      :open="monthOpen"
      :month="monthNo"
      :view-year="viewYear"
      :who="who"
      @close="monthOpen = false"
      @go="openMonth"
    />
  </section>
</template>

<script setup lang="ts">
import { usePersonService } from 'domains/entities/person';
import { MonthDrawer } from 'domains/features/month-view';
import { CalendarGreeting, CalendarHero, MonthCards, MonthPeople, useCalendarIntro, useCalendarList } from 'domains/widgets/calendar';
import { todayDate } from 'shared/lib/dates';
import { commonError } from 'shared/lib/errors';
import { onMounted, shallowRef, useTemplateRef } from 'vue';

const { loaded, fetchAll } = usePersonService();
const { meP } = useCalendarList();
const { enter, play } = useCalendarIntro();

// год и «Кого показывать» — общие для карточек и окна месяца; при каждом заходе — заново
const viewYear = shallowRef(todayDate().getFullYear());
const who = shallowRef('');

// Пока (впервые) грузим — пусто; при возврате на вкладку карточки видны сразу (решение 23).
const isFirstLoad = shallowRef(!loaded.value);
const loadError = shallowRef('');

const monthOpen = shallowRef(false);
const monthNo = shallowRef(0);
const greeting = useTemplateRef<InstanceType<typeof CalendarGreeting>>('greeting');

function openMonth(m: number) {
  monthNo.value = ((m % 12) + 12) % 12;
  monthOpen.value = true;
}

async function load() {
  loadError.value = '';
  const result = await fetchAll({ ignoreError: true });
  if (!result.ok)
    loadError.value = commonError(result.error);
  isFirstLoad.value = false;
}

onMounted(async () => {
  await load();
  await play(meP.value
    ? () => greeting.value?.party()
    : undefined);
});
</script>
