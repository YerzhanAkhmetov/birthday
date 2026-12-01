<!-- «Пользователи» — разметка и классы из макета (#tab-users). Только админ.
     Таблица: фото/буква, имя («это вы»), логин, роль прямо в строке, «Вход разрешён», изменить/удалить. Ниже — что умеет каждая роль. -->
<script setup lang="ts">
import { onMounted, ref } from "vue";
import AppSelect from "shared/ui/AppSelect.vue";
import UserDrawer from "legacy/components/UserDrawer.vue";
import type { Role } from "shared/model/auth.dto";
import { loadAll } from "legacy/lib/data";
import { delUser } from "legacy/lib/actions";
import { commonError } from "shared/lib/errors";
import { toast } from "shared/lib/overlay";
import { ROLE, ROLE_COLOR, avatarUrl, colorVars, initials } from "shared/lib/ui";
import { ROLE_OPTS, loadUsers, patchUser, userStore, type AppUser } from "legacy/lib/users";

const loading = ref(!userStore.loaded);
const loadErr = ref("");
const uOpen = ref(false);
const uId = ref<number | null>(null);
const openUser = (id: number | null = null) => ((uId.value = id), (uOpen.value = true));

async function setRole(u: AppUser, r: string) {
  try {
    await patchUser(u.id, { role: r as Role });
    toast(`${u.name}: роль «${ROLE[r as Role]}»`);
  } catch (e) {
    toast(commonError(e));
  }
}

async function setActive(u: AppUser, ev: Event) {
  const el = ev.target as HTMLInputElement;
  const v = el.checked;
  try {
    await patchUser(u.id, { active: v });
    toast(v ? `${u.name} снова может входить` : `${u.name} больше не может войти`);
  } catch (e) {
    el.checked = !v; // не получилось — переключатель назад
    toast(commonError(e));
  }
}

async function load() {
  loadErr.value = "";
  try {
    // люди — для «Кто это в календаре»
    await Promise.all([loadUsers(), loadAll()]);
  } catch (e) {
    loadErr.value = commonError(e);
  } finally {
    loading.value = false;
  }
}
onMounted(load);
</script>

<template>
  <section id="tab-users">
    <div class="page-head">
      <div>
        <h1 class="display">Пользователи</h1>
        <p class="muted">Кто может входить в приложение и что ему разрешено. Логин и пароль вы передаёте человеку сами.</p>
      </div>
      <div class="head-actions">
        <button class="btn btn-primary" @click="openUser()"><svg class="i"><use href="#i-plus" /></svg>Пользователь</button>
      </div>
    </div>

    <div v-if="loadErr" class="panel empty-state">
      <svg class="i"><use href="#i-alert" /></svg>
      <h3>Не удалось загрузить пользователей</h3>
      <p>{{ loadErr }}</p>
      <button class="btn" @click="load">Попробовать ещё раз</button>
    </div>

    <template v-else-if="!loading">
      <div class="panel">
        <table>
          <thead>
            <tr>
              <th>Пользователь</th>
              <th>Роль</th>
              <th class="u-hide-m">Вход разрешён</th>
              <th class="col-act"><span class="sr">Действия</span></th>
            </tr>
          </thead>
          <tbody id="userRows">
            <tr v-for="u in userStore.users" :key="u.id">
              <td>
                <div class="who" :style="colorVars(ROLE_COLOR[u.role])">
                  <div class="avatar">
                    <img v-if="avatarUrl(u.id, u.avatarVersion)" :src="avatarUrl(u.id, u.avatarVersion)" alt="" />
                    <template v-else>{{ initials(u.name) }}</template>
                  </div>
                  <div style="min-width: 0">
                    <button class="name-btn" @click="openUser(u.id)">{{ u.name }}</button>
                    <template v-if="u.me">{{ " " }}<span class="tag">это вы</span></template>
                    <small class="num">{{ u.login }}{{ u.active ? "" : " · вход закрыт" }}</small>
                  </div>
                </div>
              </td>
              <td>
                <AppSelect :model-value="u.role" :options="ROLE_OPTS" :aria-label="`Роль ${u.name}`" :disabled="u.me" @update:model-value="setRole(u, $event)" />
              </td>
              <td class="u-hide-m">
                <label class="switch" :title="u.me ? 'Себя отключить нельзя' : u.active ? 'Вход разрешён' : 'Вход закрыт'">
                  <input type="checkbox" :checked="u.active" :disabled="u.me" :aria-label="`Вход для ${u.name}`" @change="setActive(u, $event)" /><span class="track"></span><span class="thumb"></span>
                </label>
              </td>
              <td class="col-act">
                <div class="row-actions">
                  <button class="btn btn-ghost btn-icon" :aria-label="`Изменить ${u.name}`" title="Изменить, задать новый пароль" @click="openUser(u.id)"><svg class="i"><use href="#i-pencil" /></svg></button>
                  <button v-if="!u.me" class="btn btn-ghost btn-icon btn-danger" :aria-label="`Удалить ${u.name}`" title="Удалить" @click="delUser(u.id)"><svg class="i"><use href="#i-trash" /></svg></button>
                </div>
              </td>
            </tr>
          </tbody>
        </table>
      </div>
      <div class="panel" style="padding: 16px 18px; margin-top: 18px">
        <ul class="role-help">
          <li><b>Просмотр</b> — видит календарь и список, ничего не меняет.</li>
          <li><b>Редактор</b> — ещё может добавлять людей и исправлять ФИО и дату.</li>
          <li><b>Админ</b> — всё: удаление, чаты и рассылка, пользователи и роли.</li>
        </ul>
      </div>
    </template>

    <UserDrawer :open="uOpen" :id="uId" @close="uOpen = false" />
  </section>
</template>
