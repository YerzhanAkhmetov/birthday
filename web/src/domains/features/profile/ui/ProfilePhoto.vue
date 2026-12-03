<!-- Верх «Моего профиля»: фото (камера → выбор файла, «Удалить фото»), имя, роль, семьи. -->
<template>
  <div class="pf-top">
    <div class="pf-ava">
      <div class="avatar">
        <img
          v-if="photoUrl"
          :src="photoUrl"
          alt="Ваше фото"
        >
        <template v-else>{{ initials(me.display_name) }}</template>
      </div>
      <button
        type="button"
        class="btn cam"
        aria-label="Загрузить фото"
        title="Загрузить фото"
        @click="fileEl?.click()"
      ><svg class="i"><use href="#i-camera" /></svg></button>
      <input
        ref="fileEl"
        type="file"
        accept="image/*"
        hidden
        @change="emit('pick', $event)"
      >
    </div>
    <div class="pf-meta">
      <b>{{ person ? person.name : me.display_name }}</b>
      <div class="tags">
        <span class="role-badge" :style="colorVars(ROLE_COLOR[me.role])">{{ ROLE[me.role] }}</span>
        <span
          v-for="fid in person?.fams ?? []"
          :key="fid"
          class="tag"
        >Семья {{ famName(fid) }}</span>
      </div>
      <button
        v-if="photoUrl"
        type="button"
        class="link-btn"
        @click="emit('remove')"
      >Удалить фото</button>
      <div v-if="fileError" class="err-text">{{ fileError }}</div>
    </div>
  </div>
</template>

<script setup lang="ts">
import type { IPerson } from 'domains/entities/person';
import type { IMeDTO } from 'shared/model/auth.dto';
import { usePersonService } from 'domains/entities/person';
import { colorVars, initials, ROLE, ROLE_COLOR } from 'shared/lib/ui';
import { ref } from 'vue';

// person — своя запись в календаре (если связан); photoUrl — что показать в круге ('' — букву имени)
defineProps<{ me: IMeDTO; person?: IPerson; photoUrl: string; fileError: string }>();
// pick — выбран файл; remove — «Удалить фото» (спрашивает и запоминает use-avatar-pick)
const emit = defineEmits<{ pick: [e: Event]; remove: [] }>();

const { famName } = usePersonService();
const fileEl = ref<HTMLInputElement>();
</script>
