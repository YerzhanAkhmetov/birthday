import type {
  IContactListDTO,
  IContactSaveDTO,
  ICreatedDTO,
  IFamilyListDTO,
  IPersonCreateDTO,
  IPersonListDTO,
  IPersonUpdateDTO,
} from '../model/person.dto';
import { api, listQuery } from 'shared/api/http';

// Единственное место, где живут URL-ы /person, /me/contact, /family. Бизнес-логики, записи в store и тостов здесь нет.
// Права (редактор / админ / владелец контакта) проверяет бэкенд.
export class PersonRepository {
  static fetchPeople() {
    return api<IPersonListDTO>('GET', `/person${listQuery()}`);
  }

  static createPerson(body: IPersonCreateDTO) {
    return api<ICreatedDTO>('POST', '/person', body);
  }

  static updatePerson(id: number, body: IPersonUpdateDTO) {
    return api<void>('PUT', `/person/${id}`, body);
  }

  static deletePerson(id: number) {
    return api<void>('DELETE', `/person/${id}`);
  }

  // Свои друзья и коллеги — видит только владелец.
  static fetchContacts() {
    return api<IContactListDTO>('GET', `/me/contact${listQuery()}`);
  }

  static createContact(body: IContactSaveDTO) {
    return api<ICreatedDTO>('POST', '/me/contact', body);
  }

  static updateContact(id: number, body: IContactSaveDTO) {
    return api<void>('PUT', `/me/contact/${id}`, body);
  }

  static deleteContact(id: number) {
    return api<void>('DELETE', `/me/contact/${id}`);
  }

  // По порядку создания: цвет семьи — по номеру.
  static fetchFamilies() {
    return api<IFamilyListDTO>('GET', `/family${listQuery({ 'list_params.sort': 'id' })}`);
  }

  // То же название (без учёта регистра) вернёт ту же семью; «Семья » в начале бэк отрежет.
  static createFamily(name: string) {
    return api<ICreatedDTO>('POST', '/family', { name });
  }

  static deleteFamily(id: number) {
    return api<void>('DELETE', `/family/${id}`);
  }
}
