<!-- Шапка календаря из макета: звёзды, шары, заголовок, год ‹ › и фильтр «Кого показывать». -->
<template>
  <div class="hero">
    <span class="star" style="left: 8%; top: 18%; width: 18px; height: 18px"><svg><use href="#s-star" /></svg></span>
    <span class="star" style="left: 22%; top: 60%; width: 12px; height: 12px; animation-delay: -1s; color: var(--pink-d)"><svg><use href="#s-star" /></svg></span>
    <span class="star" style="right: 10%; top: 22%; width: 16px; height: 16px; animation-delay: -0.4s; color: var(--blue-d)"><svg><use href="#s-star" /></svg></span>
    <span class="star" style="right: 24%; top: 64%; width: 12px; height: 12px; animation-delay: -1.8s; color: var(--green-d)"><svg><use href="#s-star" /></svg></span>
    <span class="star" style="left: 36%; top: 6%; width: 10px; height: 10px; animation-delay: -0.9s"><svg><use href="#s-star" /></svg></span>
    <svg
      class="balloons"
      viewBox="0 -10 220 130"
      aria-hidden="true"
    >
      <path
        d="M70 62 Q66 90 110 118"
        fill="none"
        stroke="var(--muted)"
        stroke-width="1.5"
      />
      <path
        d="M110 52 Q112 85 110 118"
        fill="none"
        stroke="var(--muted)"
        stroke-width="1.5"
      />
      <path
        d="M150 64 Q156 92 110 118"
        fill="none"
        stroke="var(--muted)"
        stroke-width="1.5"
      />
      <g class="balloon b1"><svg
        x="50"
        y="8"
        width="40"
        height="80"
        viewBox="0 0 40 80"
        style="fill: var(--pink-d)"
      ><use href="#s-balloon" /></svg><ellipse
        cx="62"
        cy="22"
        rx="4"
        ry="7"
        fill="#fff"
        opacity=".45"
      /></g>
      <g class="balloon b2"><svg
        x="88"
        y="-2"
        width="44"
        height="80"
        viewBox="0 0 40 80"
        style="fill: var(--blue-d)"
      ><use href="#s-balloon" /></svg><ellipse
        cx="101"
        cy="13"
        rx="4"
        ry="8"
        fill="#fff"
        opacity=".45"
      /></g>
      <g class="balloon b3"><svg
        x="130"
        y="10"
        width="40"
        height="80"
        viewBox="0 0 40 80"
        style="fill: var(--green-d)"
      ><use href="#s-balloon" /></svg><ellipse
        cx="142"
        cy="24"
        rx="4"
        ry="7"
        fill="#fff"
        opacity=".45"
      /></g>
    </svg>
    <h1 class="ribbon display">Календарь дней рождения</h1>
    <div class="year-row">
      <div class="year">
        <button
          class="btn btn-ghost btn-icon"
          aria-label="Предыдущий год"
          @click="year--"
        ><svg class="i"><use href="#i-left" /></svg></button>
        <b class="display num">{{ year }}</b>
        <button
          class="btn btn-ghost btn-icon"
          aria-label="Следующий год"
          @click="year++"
        ><svg class="i"><use href="#i-right" /></svg></button>
      </div>
      <AppSelect
        v-model="who"
        :options="whoOptions()"
        aria-label="Кого показывать"
        :min-pop-width="220"
      />
    </div>
  </div>
</template>

<script setup lang="ts">
import { usePersonService } from 'domains/entities/person';
import AppSelect from 'shared/ui/AppSelect.vue';

const year = defineModel<number>('year', { required: true });
const who = defineModel<string>('who', { required: true });

const { whoOptions } = usePersonService();
</script>
