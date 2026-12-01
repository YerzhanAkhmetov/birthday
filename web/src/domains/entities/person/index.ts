// Публичный API слайса: люди календаря (родственники, свои друзья и коллеги, семьи).
// Repository нужен фичам person-edit, contact-edit, family-pick (изменения живут в сервисах фич).
export { PersonRepository } from './api/person.repository';
export { passWho } from './lib/who-filter';
export { CIRCLE, CIRCLE_COLOR, FAM_COLOR, LINK_KINDS } from './model/person.const';
export type { Circle, IContactSaveDTO, IFamily, IPerson, IPersonCreateDTO, IPersonUpdateDTO } from './model/person.dto';
export { usePersonService } from './model/person.service';
export { usePersonStoreOutside } from './model/person.store';
