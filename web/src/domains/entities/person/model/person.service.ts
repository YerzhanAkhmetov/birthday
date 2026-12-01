import type { ExecutorResult } from 'shared/api/executor';
import type { IContactListDTO, IFamilyListDTO, IPersonListDTO } from './person.dto';
import { storeToRefs } from 'pinia';
import { Executor } from 'shared/api/executor';
import { useLoading } from 'shared/lib/composables/useLoading';
import { PersonRepository } from '../api/person.repository';
import { toContact, toFamily, toPerson } from './person.dto';
import { usePersonStore } from './person.store';

type AllDTO = [IPersonListDTO, IContactListDTO, IFamilyListDTO];

// Сервис сущности — чтение: запрос через Executor, состояние запроса, запись в store.
// Изменения (человек, контакт, семья) — в сервисах фич person-edit, contact-edit, family-pick.
export function usePersonService() {
  const loadingState = useLoading();
  const personStore = usePersonStore();
  const { people, contacts, families, loaded, everyone } = storeToRefs(personStore);

  // fetchAll — люди, свои контакты и семьи разом. ignoreError: экран сам покажет ошибку загрузки.
  async function fetchAll(options: { ignoreError?: boolean } = {}): Promise<ExecutorResult<AllDTO>> {
    return Executor.run({
      request: Promise.all([
        PersonRepository.fetchPeople(),
        PersonRepository.fetchContacts(),
        PersonRepository.fetchFamilies(),
      ]),
      loadingState,
      ignoreError: options.ignoreError,
      onResult([p, c, f]) {
        people.value = p.results.map(toPerson);
        contacts.value = c.results.map(toContact);
        families.value = f.results.map(toFamily);
        loaded.value = true;
      },
    });
  }

  return {
    people,
    contacts,
    families,
    loaded,
    everyone,
    findPerson: personStore.findPerson,
    findContact: personStore.findContact,
    famName: personStore.famName,
    relText: personStore.relText,
    whoOptions: personStore.whoOptions,
    whoLabel: personStore.whoLabel,
    isLoading: loadingState.isLoading,
    fetchAll,
  };
}
