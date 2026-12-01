<!-- «Все люди» — разметка и классы из макета (#tab-people).
     Два вида: «По семьям» (карточки семей + «Без семьи», ниже свои «Друзья»/«Коллеги») и «Списком» (поиск, фильтр, таблица).
     Два раздела, чтобы не путать: общие родственники и свой личный список (решение 22). -->
<template>
  <section id="tab-people">
    <div class="page-head">
      <div>
        <h1 class="display">Все люди</h1>
        <p class="muted">{{ loaded ? note : "" }}</p>
      </div>
      <div class="spacer" />
      <div
        class="seg"
        role="group"
        aria-label="Вид"
      >
        <button :aria-pressed="view === 'families'" @click="view = 'families'">По семьям</button>
        <button :aria-pressed="view === 'list'" @click="view = 'list'">Списком</button>
      </div>
    </div>

    <div v-if="loadError" class="panel empty-state">
      <svg class="i"><use href="#i-alert" /></svg>
      <h3>Не удалось загрузить список</h3>
      <p>{{ loadError }}</p>
      <button class="btn" @click="load">Попробовать ещё раз</button>
    </div>

    <template v-else-if="!isFirstLoad">
      <PeopleFamilies
        v-if="view === 'families'"
        @edit-person="openPerson"
        @edit-contact="openContact"
      />
      <PeopleTable
        v-else
        v-model:q="q"
        v-model:who="who"
        @edit-person="openPerson"
        @edit-contact="openContact"
      />
    </template>

    <PersonDrawer
      :id="personId"
      :open="personOpen"
      @close="personOpen = false"
    />
    <ContactDrawer
      :id="contactId"
      :open="contactOpen"
      :kind="contactKind"
      @close="contactOpen = false"
    />
  </section>
</template>

<script setup lang="ts">
import type { Circle } from 'domains/entities/person';
import type { Nullable } from 'shared/lib/types/app/app';
import { usePersonService } from 'domains/entities/person';
import { ContactDrawer } from 'domains/features/contact-edit';
import { PersonDrawer } from 'domains/features/person-edit';
import { PeopleFamilies, PeopleTable, peopleView as view } from 'domains/widgets/people-list';
import { commonError } from 'shared/lib/errors';
import { plural } from 'shared/lib/ui';
import { computed, onMounted, shallowRef } from 'vue';

const { people, contacts, loaded, fetchAll } = usePersonService();

const q = shallowRef('');
const who = shallowRef('');

// Пока (впервые) грузим — пусто, как было; при возврате на вкладку список виден сразу (решение 23).
const isFirstLoad = shallowRef(!loaded.value);
const loadError = shallowRef('');

// окна: человек (родственник) и свой контакт
const personOpen = shallowRef(false);
const personId = shallowRef<Nullable<number>>(null);
const contactOpen = shallowRef(false);
const contactId = shallowRef<Nullable<number>>(null);
const contactKind = shallowRef<Circle>('friend');

const note = computed(() => {
  const np = people.value.length;
  const nf = contacts.value.filter(c => c.kind === 'friend').length;
  const nc = contacts.value.length - nf;
  return `${np} ${plural(np, 'родственник', 'родственника', 'родственников')} · ${nf} ${plural(nf, 'друг', 'друга', 'друзей')} и ${nc} ${plural(nc, 'коллега', 'коллеги', 'коллег')} — их видите только вы`;
});

function openPerson(id: number) {
  personId.value = id;
  personOpen.value = true;
}

// kind — вид нового контакта (кнопка «+» в карточке «Друзья» / «Коллеги»)
function openContact(id: Nullable<number>, kind: Nullable<Circle>) {
  contactId.value = id;
  if (kind)
    contactKind.value = kind;
  contactOpen.value = true;
}

async function load() {
  loadError.value = '';
  const result = await fetchAll({ ignoreError: true });
  if (!result.ok)
    loadError.value = commonError(result.error);
  isFirstLoad.value = false;
}

onMounted(load);
</script>
