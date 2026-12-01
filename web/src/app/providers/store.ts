import { createPinia } from 'pinia';

// Без pinia-plugin-persistedstate (решение 13): в localStorage ни ФИО, ни дат не кладём.
export const store = createPinia();
