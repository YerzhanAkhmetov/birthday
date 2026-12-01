<!-- «Кто получает» из макета (#recDrawer, решение 12): галочки, поиск, «Всех / Никого», «+ Семья …». Только админ. -->
<script setup lang="ts">
import { computed, ref, watch } from "vue";
import AppDrawer from "shared/ui/AppDrawer.vue";
import { chatStore, setRecipients } from "legacy/lib/chats";
import { FAM_COLOR, famName, store } from "legacy/lib/data";
import { MON, next } from "shared/lib/dates";
import { commonError } from "shared/lib/errors";
import { toast } from "shared/lib/overlay";
import { colorVars, plural } from "shared/lib/ui";

const props = defineProps<{ open: boolean; id: number | null }>();
const emit = defineEmits<{ close: [] }>();

const pick = ref<number[]>([]);
const q = ref("");
const busy = ref(false);
const chat = computed(() => chatStore.chats.find((c) => c.id === props.id));
const humans = (n: number) => `${n} ${plural(n, "человек", "человека", "человек")}`;

watch(
  () => props.open,
  (v) => {
    if (!v) return;
    // получатели — только те, кто есть в календаре (удалённых бэк уже убрал каскадом)
    pick.value = (chat.value?.recips ?? []).filter((id) => store.people.some((p) => p.id === id));
    q.value = "";
  },
);

const rows = computed(() => {
  const s = q.value.trim().toLowerCase();
  return [...store.people]
    .sort((a, b) => a.name.localeCompare(b.name, "ru"))
    .filter((p) => p.name.toLowerCase().includes(s))
    .map((p) => ({ ...p, n: next(p.date) }));
});

function toggle(id: number, on: boolean) {
  pick.value = on ? [...new Set([...pick.value, id])] : pick.value.filter((x) => x !== id);
}
function pickAll(on: boolean) {
  pick.value = on ? store.people.map((p) => p.id) : [];
}
function pickFamily(fid: number) {
  const ids = store.people.filter((p) => p.fams.includes(fid)).map((p) => p.id);
  pick.value = [...new Set([...pick.value, ...ids])];
  toast(`Добавлена семья ${famName(fid)}: ${humans(ids.length)}`);
}

async function save() {
  const c = chat.value;
  if (!c) return;
  busy.value = true;
  try {
    await setRecipients(c.id, pick.value);
    toast(`«${c.name}»: получают ${humans(pick.value.length)}`);
    emit("close");
  } catch (e) {
    toast(commonError(e));
  } finally {
    busy.value = false;
  }
}
</script>

<template>
  <AppDrawer id="recDrawer" :open="open" labelledby="rTitle" @close="emit('close')">
    <div class="drawer-head">
      <h2 id="rTitle" class="display">Кто получает — «{{ chat?.name }}»</h2>
      <button class="btn btn-ghost btn-icon" aria-label="Закрыть" @click="emit('close')"><svg class="i"><use href="#i-x" /></svg></button>
    </div>
    <div class="drawer-body">
      <p class="hint" style="margin: 0 0 12px">О дне рождения отмеченных людей бот напишет в этот чат.</p>
      <div class="pick-tools">
        <div class="field-icon">
          <svg class="i"><use href="#i-search" /></svg><input id="rq" v-model="q" type="search" placeholder="Найти" aria-label="Найти человека" />
        </div>
        <button class="btn" type="button" @click="pickAll(true)">Всех</button><button class="btn" type="button" @click="pickAll(false)">Никого</button>
      </div>
      <div id="famAdd" class="fam-add">
        <button v-for="(fm, i) in store.families" :key="fm.id" type="button" class="chip" :style="colorVars(FAM_COLOR[i % 4])" @click="pickFamily(+fm.id)">
          <svg class="i" style="display: block"><use href="#i-plus" /></svg><span style="display: inline">Семья {{ fm.name }}</span>
        </button>
      </div>
      <ul id="pickList" class="pick-list">
        <li v-for="p in rows" :key="p.id">
          <label>
            <input type="checkbox" :checked="pick.includes(p.id)" @change="toggle(p.id, ($event.target as HTMLInputElement).checked)" />
            <div class="who-line">
              <b>{{ p.name }}</b><small>{{ p.fams.map((f) => "Семья " + famName(f)).join(", ") || "Без семьи" }}</small>
            </div>
            <small class="num">{{ p.n.d }} {{ MON[p.n.m] }}</small>
          </label>
        </li>
        <li v-if="!rows.length" class="empty-state" style="padding: 20px"><p style="margin: 0">Никого не нашли</p></li>
      </ul>
    </div>
    <div class="drawer-foot">
      <span id="pickCount" class="pick-count num">Выбрано: {{ pick.length }}</span>
      <button class="btn" @click="emit('close')">Отмена</button>
      <button class="btn btn-primary" :disabled="busy" @click="save">Сохранить</button>
    </div>
  </AppDrawer>
</template>
