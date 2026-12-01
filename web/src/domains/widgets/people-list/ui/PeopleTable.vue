<!-- «Все люди» → «Списком» (макет #tab-people): поиск, фильтр «Кого показывать», таблица из двух блоков
     (родственники и свой список) со строкой-заголовком. -->
<template>
  <div class="panel">
    <div class="filters">
      <div class="field-icon">
        <svg class="i"><use href="#i-search" /></svg>
        <input
          v-model="q"
          type="search"
          placeholder="Найти по фамилии или имени"
          aria-label="Найти по фамилии или имени"
        >
      </div>
      <AppSelect
        v-model="who"
        :options="whoOptions()"
        aria-label="Кого показывать"
        :min-pop-width="220"
      />
    </div>
    <table v-if="rows.length">
      <thead>
        <tr>
          <th>Человек</th>
          <th class="hide-m">Дата рождения</th>
          <th>Через</th>
          <th class="col-act need-edit"><span class="sr">Действия</span></th>
        </tr>
      </thead>
      <tbody>
        <template v-for="(grp, gi) in [relRows, ownRows]" :key="gi">
          <tr
            v-if="grp.length && (gi === 1 || ownRows.length)"
            class="group-row"
            :class="[{ own: gi === 1 }]"
          >
            <td colspan="4">
              <b>{{ gi ? "Мои друзья и коллеги" : "Родственники" }}</b>
              <span><svg v-if="gi" class="i"><use href="#i-lock" /></svg>{{ gi ? "видите только вы · " : "" }}{{ grp.length }}</span>
            </td>
          </tr>
          <tr
            v-for="p in grp"
            :key="p.key"
            :class="{ 'own-row': p.own }"
          >
            <td>
              <div class="who" :style="colorVars(MCOLOR[p.m]!)">
                <div class="avatar">{{ initials(p.name) }}</div>
                <div style="min-width: 0">
                  <button
                    class="name-btn"
                    :disabled="!canOpen(p)"
                    @click="openRow(p)"
                  >{{ p.name }}</button>
                  <small>
                    <span
                      v-if="relText(p)"
                      class="tag"
                      :class="[p.own ? 'own' : 'rel']"
                    >{{ relText(p) }}</span>
                    <span class="show-m num">{{ dateText(p) }}</span>
                  </small>
                </div>
              </div>
            </td>
            <td class="hide-m num">
              {{ dateText(p) }}
              <div
                v-if="!p.noYear"
                class="muted"
                style="font-size: 13px"
              >исполнится {{ yearsText(p.age) }}</div>
            </td>
            <td class="num" :class="[{ 'when-today': p.days === 0 }]">{{ whenText(p.days) }}</td>
            <td class="col-act need-edit">
              <div class="row-actions">
                <button
                  class="btn btn-ghost btn-icon"
                  :aria-label="`Изменить ${p.name}`"
                  title="Изменить"
                  @click="openRow(p)"
                >
                  <svg class="i"><use href="#i-pencil" /></svg>
                </button>
                <button
                  class="btn btn-ghost btn-icon btn-danger"
                  :class="[{ 'need-admin': !p.own }]"
                  :aria-label="`Удалить ${p.name}`"
                  title="Удалить"
                  @click="removeRow(p)"
                >
                  <svg class="i"><use href="#i-trash" /></svg>
                </button>
              </div>
            </td>
          </tr>
        </template>
      </tbody>
    </table>
    <div v-else-if="people.length + contacts.length && filtered" class="empty-state">
      <svg class="i"><use href="#i-search" /></svg>
      <h3>Никого не нашли</h3>
      <p>Попробуйте другое имя или снимите фильтры.</p>
      <button class="btn" @click="resetFilters">Сбросить фильтры</button>
    </div>
    <div v-else class="empty-state">
      <svg class="i"><use href="#i-cake" /></svg>
      <h3>Пока никого нет</h3>
      <p>Здесь появятся все, чьи дни рождения внесены в календарь.</p>
      <button class="btn btn-primary need-edit" @click="router.push({ name: PageName.ADD_PAGE })"><svg class="i"><use href="#i-plus" /></svg>Добавить человека</button>
    </div>
  </div>
</template>

<script setup lang="ts">
import type { IPeopleListEmits, IPersonRow } from '../model/use-people-rows';
import { passWho, usePersonService } from 'domains/entities/person';
import { useContactRemove } from 'domains/features/contact-edit';
import { usePersonRemove } from 'domains/features/person-edit';
import { MCOLOR, whenText, yearsText } from 'shared/lib/dates';
import { PageName } from 'shared/lib/types/app/pages';
import { colorVars, initials } from 'shared/lib/ui';
import { useAuthStore } from 'shared/stores/auth.store';
import AppSelect from 'shared/ui/AppSelect.vue';
import { computed } from 'vue';
import { useRouter } from 'vue-router';
import { usePeopleRows } from '../model/use-people-rows';

const emit = defineEmits<IPeopleListEmits>();

// поиск и фильтр живут на странице: переключили вид и вернулись — они те же
const q = defineModel<string>('q', { required: true });
const who = defineModel<string>('who', { required: true });

const router = useRouter();
const auth = useAuthStore();
const { people, contacts, relText, whoOptions } = usePersonService();
const { removePerson } = usePersonRemove();
const { removeContact } = useContactRemove();
const { list, canOpen, dateText } = usePeopleRows();

const rows = computed(() => {
  const s = q.value.trim().toLowerCase();
  return list.value.filter(p => passWho(p, who.value) && p.name.toLowerCase().includes(s));
});
const relRows = computed(() => rows.value.filter(p => !p.own));
const ownRows = computed(() => rows.value.filter(p => p.own));
const filtered = computed(() => !!q.value.trim() || !!who.value);

function openRow(p: IPersonRow) {
  if (p.own)
    emit('editContact', p.id, null);
  else if (auth.canEdit)
    emit('editPerson', p.id);
}

function removeRow(p: IPersonRow) {
  return p.own
    ? removeContact(p.id)
    : removePerson(p.id);
}

function resetFilters() {
  q.value = '';
  who.value = '';
}
</script>
