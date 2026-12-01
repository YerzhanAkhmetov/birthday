import { shallowRef } from 'vue';

export type PeopleView = 'families' | 'list';

// Вид «По семьям» / «Списком» живёт, пока открыт сайт: вернулись на вкладку — тот же вид (как в макете).
// Отдельный модуль, а не переменная в <script setup>: та создаётся заново при каждом заходе на страницу.
export const peopleView = shallowRef<PeopleView>('families');
