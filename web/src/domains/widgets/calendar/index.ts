export { useCalendarList } from './model/use-calendar';
// Публичный API слайса: календарь — шапка (год, фильтр), личное поздравление, «Дни рождения в …», 12 карточек месяцев.
// Окно месяца — фича month-view, соединяет их страница.
export { useCalendarIntro } from './model/use-calendar-intro';
export { default as CalendarGreeting } from './ui/CalendarGreeting.vue';
export { default as CalendarHero } from './ui/CalendarHero.vue';
export { default as MonthCards } from './ui/MonthCards.vue';
export { default as MonthPeople } from './ui/MonthPeople.vue';
