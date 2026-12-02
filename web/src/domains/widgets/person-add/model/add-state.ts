import { shallowRef } from 'vue';

// Кого добавляем: родственника (в общий календарь) или своего друга / коллегу (решение 22).
export type AddCircle = 'family' | 'friend' | 'colleague';

// Выбор вида и семей живёт, пока открыт сайт: вернулись на вкладку — тот же выбор (как в макете).
// Отдельный модуль, а не переменная в <script setup>: та создаётся заново при каждом заходе на страницу.
export const savedCircle = shallowRef<AddCircle>('family');
export const savedFams = shallowRef<number[]>([]);

// initialCircle — с чего начать: «Просмотр» добавляет только своих, поэтому вместо «Родственник» — «Друг».
export function initialCircle(canEdit: boolean): AddCircle {
  return !canEdit && savedCircle.value === 'family'
    ? 'friend'
    : savedCircle.value;
}
