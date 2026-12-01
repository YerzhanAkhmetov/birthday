<!-- Свой выпадающий список из макета (решение 16): кнопка .cs-btn + всплывающий .cs-pop.
     Клавиатура: ↑ ↓ Home End Enter Esc Tab, буква — к пункту. Поиск, если пунктов больше 8.
     Открывается вверх, если внизу мало места. -->
<template>
  <div class="cs">
    <button
      :id="id"
      ref="btn"
      type="button"
      class="cs-btn"
      :class="[{ invalid }]"
      aria-haspopup="listbox"
      :aria-expanded="open"
      :aria-label="btnLabel"
      :disabled="disabled"
      @click="open ? close(true) : openList()"
      @keydown="onBtnKey"
    >
      <span class="cs-val">{{ current?.label ?? "—" }}</span>
      <svg class="i cs-chev" aria-hidden="true"><use href="#i-chevron" /></svg>
    </button>
    <Teleport to="body">
      <div
        v-if="open"
        ref="pop"
        class="cs-pop"
        :class="[{ in: shown }]"
        :style="popStyle"
        tabindex="-1"
        @keydown="onKey"
      >
        <div v-if="withSearch" class="cs-search">
          <input
            ref="search"
            :value="q"
            type="search"
            placeholder="Найти"
            aria-label="Найти в списке"
            autocomplete="off"
            @input="q = ($event.target as HTMLInputElement).value.trim().toLowerCase()"
          >
        </div>
        <ul role="listbox">
          <li
            v-for="(o, k) in items"
            :key="o.value"
            role="option"
            :aria-selected="o.value === modelValue"
            :class="{ act: k === active, dis: o.disabled }"
            @click="choose(k)"
            @mousemove="active = k"
          >
            <svg class="i" aria-hidden="true"><use href="#i-check" /></svg><span>{{ o.label }}</span>
          </li>
          <li v-if="!items.length" class="cs-empty">Ничего не найдено</li>
        </ul>
      </div>
    </Teleport>
  </div>
</template>

<script setup lang="ts">
import { computed, nextTick, onBeforeUnmount, ref, watch } from 'vue';

export interface Option {
  value: string;
  label: string;
  disabled?: boolean;
}

const props = withDefaults(
  defineProps<{ options: Option[]; modelValue: string; ariaLabel?: string; id?: string; disabled?: boolean; minPopWidth?: number; invalid?: boolean }>(),
  {
    ariaLabel: '',
    id: undefined,
    disabled: false,
    minPopWidth: 0,
    invalid: false,
  },
);
const emit = defineEmits<{ 'update:modelValue': [value: string] }>();

const btn = ref<HTMLButtonElement>();
const pop = ref<HTMLDivElement>();
const search = ref<HTMLInputElement>();
const open = ref(false);
const shown = ref(false); // класс .in — анимация появления
const q = ref('');
const active = ref(0);
const popStyle = ref<Record<string, string>>({});

const current = computed(() => props.options.find(o => o.value === props.modelValue));
const items = computed(() => props.options.filter(o => !q.value || o.label.toLowerCase().includes(q.value)));
const withSearch = computed(() => props.options.length > 8);
const btnLabel = computed(() => (props.ariaLabel
  ? `${props.ariaLabel}: ${current.value?.label ?? ''}`
  : undefined));

function place() {
  if (!btn.value || !pop.value)
    return;
  const r = btn.value.getBoundingClientRect();
  const vh = innerHeight;
  const vw = innerWidth;
  const below = vh - r.bottom - 10;
  const above = r.top - 10;
  const up = below < 220 && above > below;
  const w = Math.min(vw - 16, Math.max(props.minPopWidth, r.width, Math.min(340, pop.value.scrollWidth + 4)));
  popStyle.value = {
    maxHeight: `${Math.max(160, Math.min(340, up ? above : below))}px`,
    width: `${w}px`,
    left: `${Math.max(8, Math.min(r.left, vw - w - 8))}px`,
    ...(up
      ? { bottom: `${vh - r.top + 6}px`, transformOrigin: 'bottom left' }
      : { top: `${r.bottom + 6}px`, transformOrigin: 'top left' }),
  };
}

async function openList() {
  if (props.disabled)
    return;
  q.value = '';
  open.value = true;
  shown.value = false;
  active.value = Math.max(0, items.value.findIndex(o => o.value === props.modelValue));
  popStyle.value = {};
  await nextTick();
  place();
  requestAnimationFrame(() => (shown.value = true));
  if (search.value)
    search.value.focus();
  else pop.value?.focus({ preventScroll: true });
  scrollActive();
}

function close(focus = false) {
  if (!open.value)
    return;
  open.value = false;
  shown.value = false;
  if (focus)
    btn.value?.focus();
}

function choose(k: number) {
  const o = items.value[k];
  if (!o || o.disabled)
    return;
  close(true);
  if (o.value !== props.modelValue)
    emit('update:modelValue', o.value);
}

function scrollActive() {
  nextTick(() => pop.value?.querySelector('li.act')?.scrollIntoView({ block: 'nearest' }));
}

function onKey(e: KeyboardEvent) {
  const k = e.key;
  const n = items.value.length;
  if (k === 'ArrowDown') {
    e.preventDefault();
    active.value = Math.min(n - 1, active.value + 1);
    scrollActive();
  } else if (k === 'ArrowUp') {
    e.preventDefault();
    active.value = Math.max(0, active.value - 1);
    scrollActive();
  } else if (k === 'Home' || k === 'End') {
    e.preventDefault();
    active.value = k === 'Home'
      ? 0
      : n - 1;
    scrollActive();
  } else if (k === 'Enter') {
    e.preventDefault();
    choose(active.value);
  } else if (k === 'Escape') {
    // окно под списком не закрываем
    e.preventDefault();
    e.stopPropagation();
    close(true);
  } else if (k === 'Tab') {
    close();
  } else if (!withSearch.value && k.length === 1) {
    const c = k.toLowerCase();
    const f = (from: number) => items.value.findIndex((o, i) => i >= from && o.label.toLowerCase().startsWith(c));
    const m = f(active.value + 1) >= 0
      ? f(active.value + 1)
      : f(0);
    if (m >= 0) {
      active.value = m;
      scrollActive();
    }
  }
}

function onBtnKey(e: KeyboardEvent) {
  if (['ArrowDown', 'ArrowUp', 'Enter', ' '].includes(e.key)) {
    e.preventDefault();
    openList();
  }
}

watch(q, () => {
  active.value = 0;
});

// клик мимо — закрыть; прокрутка — пересчитать место; ресайз — закрыть
function onDocDown(e: MouseEvent) {
  if (open.value && !pop.value?.contains(e.target as Node) && !btn.value?.contains(e.target as Node))
    close();
}
function onScroll(e: Event) {
  if (open.value && !pop.value?.contains(e.target as Node))
    place();
}
function onResize() {
  close();
}
watch(open, (v) => {
  if (v) {
    document.addEventListener('mousedown', onDocDown, true);
    document.addEventListener('scroll', onScroll, true);
    addEventListener('resize', onResize);
  } else {
    document.removeEventListener('mousedown', onDocDown, true);
    document.removeEventListener('scroll', onScroll, true);
    removeEventListener('resize', onResize);
  }
});
onBeforeUnmount(() => {
  open.value = false;
});

defineExpose({
  focus: () => btn.value?.focus(),
});
</script>
