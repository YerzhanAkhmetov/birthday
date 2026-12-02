<!-- Личное поздравление (решение 19): только вошедшему в его день рождения. party() — салют от кнопки. -->
<template>
  <section class="today" aria-label="Личное поздравление">
    <div class="cake"><svg class="i"><use href="#i-cake" /></svg></div>
    <div class="greeting-copy">
      <span class="greeting-kicker">Сегодня ваш праздник</span>
      <h2>С днём рождения, {{ p.first }}!</h2>
      <p>{{ p.noYear ? "" : `Сегодня вам ${yearsText(p.age)}. ` }}Пусть рядом будут любимые люди, тёплые встречи и много поводов улыбаться.</p>
    </div>
    <button
      ref="partyBtn"
      class="btn"
      @click="party"
    ><svg class="i"><use href="#i-party" /></svg>Салют!</button>
  </section>
</template>

<script setup lang="ts">
import type { IPersonNext } from 'domains/entities/person';
import { partyFrom } from 'shared/lib/confetti';
import { yearsText } from 'shared/lib/dates';
import { ref } from 'vue';

defineProps<{ p: IPersonNext }>();

const partyBtn = ref<HTMLButtonElement>();

function party() {
  if (partyBtn.value)
    partyFrom(partyBtn.value);
}

defineExpose({ party });
</script>
