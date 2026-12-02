// Публичный API слайса: окно своего друга / коллеги и удаление.
// createContact, contactFieldErrors — для формы «Добавить» (виджет person-add).
export { contactFieldErrors, createContact } from './model/use-contact-edit';
export type { IContactErrors, IContactForm } from './model/use-contact-edit';
export { useContactRemove } from './model/use-contact-remove';
export { default as ContactDrawer } from './ui/ContactDrawer.vue';
