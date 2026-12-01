<!-- Окно шаблона из макета (#tplDrawer, решение 13): название, вид, текст с подстановками (кнопки вставки) + живой пример. -->
<script setup lang="ts">
import { computed, nextTick, reactive, ref, watch } from "vue";
import AppDrawer from "shared/ui/AppDrawer.vue";
import AppSelect from "shared/ui/AppSelect.vue";
import { KIND_OPTS, VARS, chatStore, fill, sample, saveTemplate } from "legacy/lib/chats";
import { commonError, fieldError } from "shared/lib/errors";
import { toast } from "shared/lib/overlay";

const props = defineProps<{ open: boolean; id: number | null }>();
const emit = defineEmits<{ close: [] }>();

const NEW_TEXT = "🎉 Сегодня день рождения: {фио}!\nТекст поздравления…";
const f = reactive({ name: "", kind: "day", text: "" });
const err = reactive({ name: "", text: "" });
const busy = ref(false);
const nameEl = ref<HTMLInputElement>();
const textEl = ref<HTMLTextAreaElement>();

watch(
  () => props.open,
  (v) => {
    if (!v) return;
    const t = chatStore.templates.find((x) => x.id === props.id);
    Object.assign(f, t ? { name: t.name, kind: t.kind, text: t.text } : { name: "", kind: "day", text: NEW_TEXT });
    Object.assign(err, { name: "", text: "" });
  },
);

const preview = computed(() => fill(f.text, sample(f.kind as "day" | "before"), f.kind === "day" ? 0 : 3) || "…");

// Вставить подстановку на место курсора
async function insertVar(v: string) {
  const ta = textEl.value;
  if (!ta) return;
  const a = ta.selectionStart;
  const b = ta.selectionEnd;
  f.text = f.text.slice(0, a) + v + f.text.slice(b);
  await nextTick();
  ta.focus();
  ta.selectionStart = ta.selectionEnd = a + v.length;
}

async function save() {
  Object.assign(err, { name: "", text: "" });
  f.name = f.name.trim();
  f.text = f.text.trim();
  if (!f.name) err.name = "Укажите название.";
  if (!f.text || !/\{(имя|фио)\}/.test(f.text)) err.text = "Напишите текст — минимум имя именинника: {имя} или {фио}.";
  if (focusErr()) return;

  busy.value = true;
  try {
    await saveTemplate(props.id, f);
    toast("Шаблон сохранён");
    emit("close");
  } catch (e) {
    err.name = fieldError(e, "name", { too_long: "Не длиннее 100 символов." });
    err.text = fieldError(e, "text", { too_long: "Не длиннее 2000 символов." });
    if (!focusErr()) toast(commonError(e));
  } finally {
    busy.value = false;
  }
}

function focusErr(): boolean {
  if (err.name) nameEl.value?.focus();
  else if (err.text) textEl.value?.focus();
  return !!(err.name || err.text);
}
</script>

<template>
  <AppDrawer id="tplDrawer" :open="open" labelledby="tTitle" @close="emit('close')">
    <div class="drawer-head">
      <h2 id="tTitle" class="display">{{ id ? "Изменить шаблон" : "Новый шаблон" }}</h2>
      <button class="btn btn-ghost btn-icon" aria-label="Закрыть" @click="emit('close')"><svg class="i"><use href="#i-x" /></svg></button>
    </div>
    <form id="tplForm" class="drawer-body" novalidate @submit.prevent="save">
      <div class="row2">
        <div class="field">
          <label for="tName">Название</label>
          <input id="tName" ref="nameEl" v-model="f.name" :class="{ invalid: err.name }" maxlength="100" placeholder="Тёплый" autocomplete="off" />
          <div v-if="err.name" class="err-text">{{ err.name }}</div>
        </div>
        <div class="field">
          <label for="tKind">Когда</label>
          <!-- вид после создания не меняется: шаблон может быть уже выбран в чатах -->
          <AppSelect id="tKind" v-model="f.kind" :options="KIND_OPTS" :disabled="!!id" />
        </div>
      </div>
      <div class="field">
        <label for="tText">Текст</label>
        <textarea id="tText" ref="textEl" v-model="f.text" :class="{ invalid: err.text }" rows="5" maxlength="2000"></textarea>
        <div id="vars" class="vars" aria-label="Вставить в текст">
          <button v-for="[v, l] in VARS" :key="v" type="button" :title="l" @click="insertVar(v)">{{ v }}</button>
        </div>
        <div class="hint">Имя подставляется как есть, без склонения: пишите «{имя} празднует», а не «у {имя}». Без года рождения {возраст} пропускается.</div>
        <div v-if="err.text" class="err-text">{{ err.text }}</div>
      </div>
      <div class="field">
        <span class="label">Пример</span>
        <div id="tplPreview"><div class="bubble">{{ preview }}</div></div>
      </div>
    </form>
    <div class="drawer-foot">
      <button class="btn" @click="emit('close')">Отмена</button>
      <button class="btn btn-primary" form="tplForm" type="submit" :disabled="busy">Сохранить</button>
    </div>
  </AppDrawer>
</template>
