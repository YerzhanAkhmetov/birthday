<!-- «Пароль» в «Моём профиле»: пусто — не меняем; меняется по общей «Сохранить» последним этапом. -->
<template>
  <div class="pf-sec">
    <h3 class="display">Пароль</h3>
    <div class="field">
      <label for="pfOld">Текущий пароль</label>
      <PasswordInput
        id="pfOld"
        ref="oldEl"
        v-model="old"
        :class="{ invalid: errors.old }"
        autocomplete="current-password"
        placeholder="Оставьте пустым, если не меняете"
      />
      <div v-if="errors.old" class="err-text">{{ errors.old }}</div>
    </div>
    <div class="row2">
      <div class="field">
        <label for="pfNew">Новый пароль</label>
        <PasswordInput
          id="pfNew"
          ref="new1El"
          v-model="new1"
          :class="{ invalid: errors.new1 }"
          autocomplete="new-password"
        />
        <div v-if="errors.new1" class="err-text">{{ errors.new1 }}</div>
      </div>
      <div class="field">
        <label for="pfNew2">Ещё раз</label>
        <PasswordInput
          id="pfNew2"
          ref="new2El"
          v-model="new2"
          :class="{ invalid: errors.new2 }"
          autocomplete="new-password"
        />
        <div v-if="errors.new2" class="err-text">{{ errors.new2 }}</div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import type { IProfileErrors } from '../model/use-profile-form';
import PasswordInput from 'shared/ui/PasswordInput.vue';
import { ref } from 'vue';

defineProps<{ errors: IProfileErrors }>();
const old = defineModel<string>('old', { required: true });
const new1 = defineModel<string>('new1', { required: true });
const new2 = defineModel<string>('new2', { required: true });

const oldEl = ref<InstanceType<typeof PasswordInput>>();
const new1El = ref<InstanceType<typeof PasswordInput>>();
const new2El = ref<InstanceType<typeof PasswordInput>>();

// focus — окно ставит фокус на первое поле с ошибкой
function focus(field: 'old' | 'new1' | 'new2') {
  ({ old: oldEl, new1: new1El, new2: new2El })[field].value?.focus();
}
defineExpose({ focus });
</script>
