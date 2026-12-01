// Публичный API слайса: окно своего друга / коллеги и удаление.
// saveContact — для старого экрана «Добавить» (до Ф4б).
export { saveContact } from './model/use-contact-edit';
export type { IContactForm } from './model/use-contact-edit';
export { useContactRemove } from './model/use-contact-remove';
export { default as ContactDrawer } from './ui/ContactDrawer.vue';
