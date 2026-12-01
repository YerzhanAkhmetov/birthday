<!-- Таблица пользователей — разметка из макета (#tab-users): кто, роль, «Вход разрешён», изменить / удалить. -->
<template>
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
        <tr v-for="u in users" :key="u.id">
          <td>
            <div class="who" :style="colorVars(ROLE_COLOR[u.role])">
              <div class="avatar">
                <img
                  v-if="avatarUrl(u.id, u.avatarVersion)"
                  :src="avatarUrl(u.id, u.avatarVersion)"
                  alt=""
                >
                <template v-else>{{ initials(u.name) }}</template>
              </div>
              <div style="min-width: 0">
                <button class="name-btn" @click="emit('edit', u.id)">{{ u.name }}</button>
                <template v-if="u.me">{{ " " }}<span class="tag">это вы</span></template>
                <small class="num">{{ u.login }}{{ u.active ? "" : " · вход закрыт" }}</small>
              </div>
            </div>
          </td>
          <td>
            <AppSelect
              :model-value="u.role"
              :options="ROLE_OPTIONS"
              :aria-label="`Роль ${u.name}`"
              :disabled="u.me"
              @update:model-value="setRole(u, $event as Role)"
            />
          </td>
          <td class="u-hide-m">
            <label class="switch" :title="u.me ? 'Себя отключить нельзя' : u.active ? 'Вход разрешён' : 'Вход закрыт'">
              <input
                type="checkbox"
                :checked="u.active"
                :disabled="u.me"
                :aria-label="`Вход для ${u.name}`"
                @change="onActiveChange(u, $event)"
              ><span class="track" /><span class="thumb" />
            </label>
          </td>
          <td class="col-act">
            <div class="row-actions">
              <button
                class="btn btn-ghost btn-icon"
                :aria-label="`Изменить ${u.name}`"
                title="Изменить, задать новый пароль"
                @click="emit('edit', u.id)"
              ><svg class="i"><use href="#i-pencil" /></svg></button>
              <button
                v-if="!u.me"
                class="btn btn-ghost btn-icon btn-danger"
                :aria-label="`Удалить ${u.name}`"
                title="Удалить"
                @click="removeUser(u)"
              ><svg class="i"><use href="#i-trash" /></svg></button>
            </div>
          </td>
        </tr>
      </tbody>
    </table>
  </div>
</template>

<script setup lang="ts">
import type { IUser } from 'domains/entities/user';
import type { Role } from 'shared/model/auth.dto';
import { ROLE_OPTIONS, useUserService } from 'domains/entities/user';
import { useUserAccess } from 'domains/features/user-access';
import { avatarUrl, colorVars, initials, ROLE_COLOR } from 'shared/lib/ui';
import AppSelect from 'shared/ui/AppSelect.vue';

// edit — открыть окно пользователя (имя или карандаш)
const emit = defineEmits<{ edit: [id: number] }>();

const { users } = useUserService();
const { setRole, setActive, removeUser } = useUserAccess();

async function onActiveChange(user: IUser, ev: Event) {
  const el = ev.target as HTMLInputElement;
  const active = el.checked;
  if (!await setActive(user, active))
    el.checked = !active; // не получилось — переключатель назад
}
</script>
