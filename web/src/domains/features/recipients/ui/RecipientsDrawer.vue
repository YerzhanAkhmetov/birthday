<!-- «Кто получает» из макета (#recDrawer, решение 12): галочки, поиск, «Всех / Никого», «+ Семья …». Только админ. -->
<template>
  <AppDrawer
    id="recDrawer"
    :open="open"
    labelledby="rTitle"
    @close="emit('close')"
  >
    <div class="drawer-head">
      <h2 id="rTitle" class="display">Кто получает — «{{ chat?.name }}»</h2>
      <button
        class="btn btn-ghost btn-icon"
        aria-label="Закрыть"
        @click="emit('close')"
      ><svg class="i"><use href="#i-x" /></svg></button>
    </div>
    <div class="drawer-body">
      <p class="hint" style="margin: 0 0 12px">О дне рождения отмеченных людей бот напишет в этот чат.</p>
      <div class="pick-tools">
        <div class="field-icon">
          <svg class="i"><use href="#i-search" /></svg><input
            id="rq"
            v-model="query"
            type="search"
            placeholder="Найти"
            aria-label="Найти человека"
          >
        </div>
        <button
          class="btn"
          type="button"
          @click="pickAll(true)"
        >Всех</button><button
          class="btn"
          type="button"
          @click="pickAll(false)"
        >Никого</button>
      </div>
      <div id="famAdd" class="fam-add">
        <button
          v-for="(fm, i) in families"
          :key="fm.id"
          type="button"
          class="chip"
          :style="colorVars(FAM_COLOR[i % 4])"
          @click="pickFamily(fm.id)"
        >
          <svg class="i" style="display: block"><use href="#i-plus" /></svg><span style="display: inline">Семья {{ fm.name }}</span>
        </button>
      </div>
      <ul id="pickList" class="pick-list">
        <li v-for="p in rows" :key="p.id">
          <label>
            <input
              type="checkbox"
              :checked="picked.includes(p.id)"
              @change="toggle(p.id, ($event.target as HTMLInputElement).checked)"
            >
            <div class="who-line">
              <b>{{ p.name }}</b><small>{{ p.fams.map((f) => `Семья ${famName(f)}`).join(", ") || "Без семьи" }}</small>
            </div>
            <small class="num">{{ p.n.d }} {{ MON[p.n.m] }}</small>
          </label>
        </li>
        <li
          v-if="!rows.length"
          class="empty-state"
          style="padding: 20px"
        ><p style="margin: 0">Никого не нашли</p></li>
      </ul>
    </div>
    <div class="drawer-foot">
      <span id="pickCount" class="pick-count num">Выбрано: {{ picked.length }}</span>
      <button class="btn" @click="emit('close')">Отмена</button>
      <button
        class="btn btn-primary"
        :disabled="isLoading"
        @click="onSave"
      >Сохранить</button>
    </div>
  </AppDrawer>
</template>

<script setup lang="ts">
import type { Nullable } from 'shared/lib/types/app/app';
import { FAM_COLOR, usePersonService } from 'domains/entities/person';
import { MON } from 'shared/lib/dates';
import { colorVars } from 'shared/lib/ui';
import AppDrawer from 'shared/ui/AppDrawer.vue';
import { toRef, watch } from 'vue';
import { useRecipients } from '../model/use-recipients';

// id — чей список получателей правим
const props = defineProps<{ open: boolean; id: Nullable<number> }>();
const emit = defineEmits<{ close: [] }>();

const { families, famName } = usePersonService();
const { chat, picked, query, rows, isLoading, reset, toggle, pickAll, pickFamily, save } = useRecipients(toRef(props, 'id'));

watch(() => props.open, (open) => {
  if (open)
    reset();
});

async function onSave() {
  if (await save())
    emit('close');
}
</script>
