<template>
  <section id="tab-users">
    <div class="page-head">
      <div>
        <h1 class="display">Пользователи</h1>
        <p class="muted">Кто может входить в приложение и что ему разрешено. Логин и пароль вы передаёте человеку сами.</p>
      </div>
      <div class="head-actions">
        <button class="btn btn-primary" @click="openUser(null)"><svg class="i"><use href="#i-plus" /></svg>Пользователь</button>
      </div>
    </div>

    <div v-if="loadError" class="panel empty-state">
      <svg class="i"><use href="#i-alert" /></svg>
      <h3>Не удалось загрузить пользователей</h3>
      <p>{{ loadError }}</p>
      <button class="btn" @click="load">Попробовать ещё раз</button>
    </div>

    <template v-else-if="!isFirstLoad">
      <UsersTable @edit="openUser" />
      <div class="panel" style="padding: 16px 18px; margin-top: 18px">
        <ul class="role-help">
          <li><b>Просмотр</b> — видит календарь и список, ничего не меняет.</li>
          <li><b>Редактор</b> — ещё может добавлять людей и исправлять ФИО и дату.</li>
          <li><b>Админ</b> — всё: удаление, чаты и рассылка, пользователи и роли.</li>
        </ul>
      </div>
    </template>

    <UserDrawer
      :id="userId"
      :open="drawerOpen"
      :people="peopleStore.people"
      @close="drawerOpen = false"
    />
  </section>
</template>

<script setup lang="ts">
import type { Nullable } from 'shared/lib/types/app/app';
import { useUserService } from 'domains/entities/user';
import { UserDrawer } from 'domains/features/user-edit';
import { UsersTable } from 'domains/widgets/users-table';
// Люди — ещё в legacy (переезжают в Ф4); страница — единственное место связи с ними (решение 21).
import { loadAll, store as peopleStore } from 'legacy/lib/data';
import { Executor } from 'shared/api/executor';
import { commonError } from 'shared/lib/errors';
import { onMounted, shallowRef } from 'vue';

const { loaded, fetchUsers } = useUserService();

// Пока (впервые) грузим — пусто, как было; при возврате на вкладку таблица видна сразу (решение 23).
const isFirstLoad = shallowRef(!loaded.value);
const loadError = shallowRef('');

const drawerOpen = shallowRef(false);
const userId = shallowRef<Nullable<number>>(null);

function openUser(id: Nullable<number>) {
  userId.value = id;
  drawerOpen.value = true;
}

async function load() {
  loadError.value = '';
  // люди — для «Кто это в календаре»; ошибку показываем на экране, не тостом
  const results = await Promise.all([
    fetchUsers({ ignoreError: true }),
    Executor.run({
      request: loadAll(),
      ignoreError: true,
    }),
  ]);
  const failed = results.find(r => !r.ok);
  if (failed && !failed.ok)
    loadError.value = commonError(failed.error);
  isFirstLoad.value = false;
}

onMounted(load);
</script>
