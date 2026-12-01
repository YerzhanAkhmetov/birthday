<!-- «Все люди» → «По семьям» (макет #tab-people): карточки семей + «Без семьи», ниже свои «Друзья» / «Коллеги»
     (два раздела, чтобы не путать общих родственников и свой личный список — решение 22). -->
<template>
  <div>
    <div class="group-head">
      <h2 class="display">Родственники</h2>
      <span class="count num">{{ people.length }}</span>
    </div>
    <div class="families">
      <article
        v-for="c in famCards"
        :key="c.key"
        class="panel family"
        :style="colorVars(c.color)"
      >
        <div class="family-head">
          <h2 class="display">{{ c.title }}</h2>
          <span class="count num">{{ c.members.length }}</span>
          <button
            v-if="c.fid && auth.isAdmin"
            class="btn btn-ghost btn-icon"
            :aria-label="`Удалить семью ${c.fname}`"
            title="Удалить семью (люди останутся)"
            @click="removeFamily(c.fid)"
          >
            <svg class="i"><use href="#i-trash" /></svg>
          </button>
        </div>
        <ul>
          <li v-for="p in c.members" :key="p.key">
            <div class="avatar">{{ initials(p.first) }}</div>
            <div class="who-line">
              <button
                class="name-btn"
                :disabled="!canOpen(p)"
                @click="openRow(p)"
              >{{ p.name }}</button>
              <small>{{ relText(p) ? `${relText(p)} · ` : "" }}{{ p.d }} {{ MON[p.m] }}{{ p.noYear ? "" : ` ${p.y}` }}</small>
            </div>
            <div class="when num">{{ whenText(p.days) }}<small v-if="!p.noYear">{{ yearsText(p.age) }}</small></div>
          </li>
          <li v-if="!c.members.length" class="muted">Пока никого</li>
        </ul>
      </article>
    </div>
    <div v-if="!famCards.length" class="panel empty-state">
      <svg class="i"><use href="#i-cake" /></svg>
      <h3>Пока никого нет</h3>
      <p>Здесь появятся все, чьи дни рождения внесены в календарь.</p>
      <button class="btn btn-primary need-edit" @click="router.push({ name: PageName.ADD_PAGE })"><svg class="i"><use href="#i-plus" /></svg>Добавить человека</button>
    </div>

    <div class="group-head own">
      <h2 class="display">Мои друзья и коллеги</h2>
      <span class="count num">{{ contacts.length }}</span>
      <span class="group-sub"><svg class="i" aria-hidden="true"><use href="#i-lock" /></svg>видите только вы</span>
    </div>
    <div class="families">
      <article
        v-for="c in ownCards"
        :key="c.kind"
        class="panel family own-card"
        :style="colorVars(c.color)"
      >
        <div class="family-head">
          <h2 class="display">{{ c.title }}</h2>
          <span class="count num">{{ c.members.length }}</span>
          <button
            class="btn btn-ghost btn-icon"
            :aria-label="`Добавить: ${CIRCLE[c.kind]}`"
            title="Добавить"
            @click="emit('editContact', null, c.kind)"
          >
            <svg class="i"><use href="#i-plus" /></svg>
          </button>
        </div>
        <ul>
          <li v-for="p in c.members" :key="p.key">
            <div class="avatar">{{ initials(p.first) }}</div>
            <div class="who-line">
              <button class="name-btn" @click="openRow(p)">{{ p.name }}</button>
              <small>{{ p.d }} {{ MON[p.m] }}{{ p.noYear ? "" : ` ${p.y}` }}{{ p.note ? ` · ${p.note}` : "" }}</small>
            </div>
            <div class="when num">{{ whenText(p.days) }}<small v-if="!p.noYear">{{ yearsText(p.age) }}</small></div>
          </li>
          <li v-if="!c.members.length" class="muted">Пока никого — нажмите «+»</li>
        </ul>
      </article>
    </div>
  </div>
</template>

<script setup lang="ts">
import type { IPeopleListEmits, IPersonRow } from '../model/use-people-rows';
import { CIRCLE, CIRCLE_COLOR, FAM_COLOR, usePersonService } from 'domains/entities/person';
import { useFamilyPick } from 'domains/features/family-pick';
import { MON, whenText, yearsText } from 'shared/lib/dates';
import { PageName } from 'shared/lib/types/app/pages';
import { colorVars, initials } from 'shared/lib/ui';
import { useAuthStore } from 'shared/stores/auth.store';
import { computed } from 'vue';
import { useRouter } from 'vue-router';
import { usePeopleRows } from '../model/use-people-rows';

const emit = defineEmits<IPeopleListEmits>();

const router = useRouter();
const auth = useAuthStore();
const { people, contacts, families, relText } = usePersonService();
const { removeFamily } = useFamilyPick();
const { list, canOpen } = usePeopleRows();

// старшие сверху
const byAge = (a: IPersonRow, b: IPersonRow) => a.y - b.y || a.name.localeCompare(b.name, 'ru');

// карточки семей; кто без семьи — отдельной карточкой
const famCards = computed(() => {
  const cards = families.value.map((f, i) => ({
    key: `f${f.id}`,
    title: `Семья ${f.name}`,
    fid: f.id,
    fname: f.name,
    color: FAM_COLOR[i % 4]!,
    members: list.value.filter(p => p.fams.includes(f.id)).sort(byAge),
  }));
  const noFam = list.value.filter(p => !p.own && !p.fams.length).sort(byAge);
  if (noFam.length) {
    cards.push({
      key: 'none',
      title: 'Без семьи',
      fid: 0,
      fname: '',
      color: 'surface',
      members: noFam,
    });
  }
  return cards;
});

const ownCards = computed(() =>
  (['friend', 'colleague'] as const).map(k => ({
    kind: k,
    title: k === 'friend'
      ? 'Друзья'
      : 'Коллеги',
    color: CIRCLE_COLOR[k],
    members: list.value.filter(p => p.own && p.kind === k).sort(byAge),
  })),
);

function openRow(p: IPersonRow) {
  if (p.own)
    emit('editContact', p.id, null);
  else if (auth.canEdit)
    emit('editPerson', p.id);
}
</script>
