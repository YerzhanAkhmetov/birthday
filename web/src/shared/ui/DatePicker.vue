<!-- Дата рождения — три списка «день · месяц · год» (решение 17, datePicker из макета).
     Наружу — «YYYY-MM-DD» и noYear. «Не знаю» в годе → noYear, а год внутри 2000 (високосный: 29 февраля можно).
     Пока не выбраны все три — date = "". День больше, чем в месяце, — уменьшаем (31 → 30). -->
<template>
  <div class="dp">
    <AppSelect
      ref="dRef"
      v-model="d"
      :options="dayOpts"
      aria-label="День"
      :invalid="invalid && firstEmpty === 'd'"
    />
    <AppSelect
      ref="mRef"
      v-model="m"
      :options="monOpts"
      aria-label="Месяц"
      :invalid="invalid && firstEmpty === 'm'"
    />
    <AppSelect
      ref="yRef"
      v-model="y"
      :options="yearOpts"
      aria-label="Год"
      :invalid="invalid && firstEmpty === 'y'"
    />
  </div>
</template>

<script setup lang="ts">
import { MONTHS, todayDate } from 'shared/lib/dates';
import AppSelect from 'shared/ui/AppSelect.vue';
import { computed, ref, watch } from 'vue';

const props = withDefaults(defineProps<{ date: string; noYear: boolean; invalid?: boolean }>(), { invalid: false });
const emit = defineEmits<{ 'update:date': [v: string]; 'update:noYear': [v: boolean] }>();

const UNKNOWN_YEAR = 2000;
const d = ref('');
const m = ref('');
const y = ref('');
const dRef = ref<InstanceType<typeof AppSelect>>();
const mRef = ref<InstanceType<typeof AppSelect>>();
const yRef = ref<InstanceType<typeof AppSelect>>();

const Y = todayDate().getFullYear();
const dayOpts = [
  { value: '', label: 'День' },
  ...Array.from({ length: 31 }, (_, i) => ({
    value: String(i + 1),
    label: String(i + 1),
  })),
];
const monOpts = [
  { value: '', label: 'Месяц' },
  ...MONTHS.map((n, i) => ({
    value: String(i + 1),
    label: n,
  })),
];
const yearOpts = [
  { value: '', label: 'Год' },
  { value: 'none', label: 'Не знаю' },
  ...Array.from({ length: Y - 1919 }, (_, i) => ({
    value: String(Y - i),
    label: String(Y - i),
  })),
];

// снаружи пришло новое значение (открыли окно другого человека) → разложить по спискам
function load() {
  if (!props.date) {
    // пустая дата и все три выбраны — значит, это мы сами ещё не собрали; не сбрасываем частичный ввод
    if (d.value && m.value && y.value)
      d.value = m.value = y.value = '';
    return;
  }
  const [yy, mm, dd] = props.date.split('-');
  d.value = String(+dd);
  m.value = String(+mm);
  y.value = props.noYear
    ? 'none'
    : String(+yy);
}
watch(() => [props.date, props.noYear], load, { immediate: true });

function compose() {
  if (d.value && m.value) {
    const yy = y.value === 'none' || !y.value
      ? UNKNOWN_YEAR
      : +y.value;
    const max = new Date(yy, +m.value, 0).getDate();
    if (+d.value > max)
      d.value = String(max);
  }
  const date = d.value && m.value && y.value
    ? `${y.value === 'none'
      ? UNKNOWN_YEAR
      : y.value}-${m.value.padStart(2, '0')}-${d.value.padStart(2, '0')}`
    : '';
  emit('update:noYear', y.value === 'none');
  emit('update:date', date);
}
watch([d, m, y], compose);

// первый пустой список — его подсвечиваем при ошибке и в него ставим фокус
const firstEmpty = computed(() => (!d.value
  ? 'd'
  : !m.value
      ? 'm'
      : !y.value
          ? 'y'
          : 'd'));

defineExpose({
  focus: () => ({ d: dRef, m: mRef, y: yRef })[firstEmpty.value].value?.focus(),
});
</script>
