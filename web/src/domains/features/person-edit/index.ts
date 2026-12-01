// Публичный API слайса: окно человека (родственника) и удаление.
// savePerson, personFieldErrors, LINK_KIND_OPTIONS — для старого экрана «Добавить» (до Ф4б).
export { LINK_KIND_OPTIONS, personFieldErrors, savePerson } from './model/use-person-edit';
export type { IPersonForm } from './model/use-person-edit';
export { usePersonRemove } from './model/use-person-remove';
export { default as PersonDrawer } from './ui/PersonDrawer.vue';
