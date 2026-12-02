// Публичный API слайса: родственник — окно, удаление, семьи (выбор таблетками, создать, удалить).
// createPerson, personFieldErrors, LINK_KIND_OPTIONS, FamilyPicker — для формы «Добавить» (виджет person-add).
export { useFamilyPick } from './model/use-family-pick';
export { createPerson, LINK_KIND_OPTIONS, personFieldErrors } from './model/use-person-edit';
export type { IPersonErrors, IPersonForm } from './model/use-person-edit';
export { usePersonRemove } from './model/use-person-remove';
export { default as FamilyPicker } from './ui/FamilyPicker.vue';
export { default as PersonDrawer } from './ui/PersonDrawer.vue';
