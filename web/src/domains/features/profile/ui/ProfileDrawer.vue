<!-- «Мой профиль» из макета (#profileDrawer, раунд 5 п.10, решение 22). Любая роль, только про себя.
     Фото, «Я в календаре» (если связан с человеком), контакты, личка Telegram, смена пароля.
     Всё применяется по «Сохранить»: профиль → фото → пароль. -->
<template>
  <AppDrawer
    id="profileDrawer"
    :open="open"
    labelledby="pfTitle"
    :vars="vars"
    @close="emit('close')"
  >
    <div class="drawer-head">
      <h2 id="pfTitle" class="display">Мой профиль</h2>
      <button
        class="btn btn-ghost btn-icon"
        aria-label="Закрыть"
        @click="emit('close')"
      ><svg class="i"><use href="#i-x" /></svg></button>
    </div>
    <form
      v-if="auth.me"
      id="profileForm"
      class="drawer-body"
      novalidate
      @submit.prevent="onSave"
    >
      <ProfilePhoto
        :me="me"
        :person="myPerson"
        :photo-url="photoUrl"
        :file-error="fileError"
        @pick="pick"
        @remove="remove"
      />
      <div class="ro">
        <div><small>Логин</small><b>{{ me.login }}</b></div>
        <div><small>Роль</small><b>{{ ROLE[me.role] }}</b></div>
      </div>
      <p class="hint" style="margin: -8px 0 16px">Логин и роль меняет администратор.</p>

      <div v-if="myPerson" class="pf-sec">
        <h3 class="display">Я в календаре</h3>
        <p class="hint">Если что-то записано неправильно — исправьте сами.</p>
        <div class="row2">
          <div class="field">
            <label for="pfLast">Фамилия</label>
            <input
              id="pfLast"
              ref="lastEl"
              v-model="form.last"
              :class="{ invalid: errors.last }"
              autocomplete="family-name"
              maxlength="100"
            >
            <div v-if="errors.last" class="err-text">{{ errors.last }}</div>
          </div>
          <div class="field">
            <label for="pfFirst">Имя</label>
            <input
              id="pfFirst"
              ref="firstEl"
              v-model="form.first"
              :class="{ invalid: errors.first }"
              autocomplete="given-name"
              maxlength="100"
            >
            <div v-if="errors.first" class="err-text">{{ errors.first }}</div>
          </div>
        </div>
        <div class="field">
          <label for="pfMiddle">Отчество</label>
          <input
            id="pfMiddle"
            v-model="form.middle"
            autocomplete="additional-name"
            placeholder="Необязательно"
            maxlength="100"
          >
        </div>
        <div class="field">
          <span class="label">Дата рождения</span>
          <DatePicker
            :key="openNo"
            ref="dateEl"
            v-model:date="form.date"
            v-model:no-year="form.noYear"
            :invalid="!!errors.date"
          />
          <div v-if="errors.date" class="err-text">{{ errors.date }}</div>
        </div>
      </div>
      <p
        v-else
        class="hint"
        style="margin-bottom: 16px"
      >
        Вы пока не связаны с записью в календаре — попросите администратора указать, кто вы, чтобы получить личное поздравление.
      </p>

      <div class="pf-sec">
        <h3 class="display">Контакты</h3>
        <div class="row2">
          <div class="field">
            <label for="pfPhone">Телефон</label>
            <input
              id="pfPhone"
              ref="phoneEl"
              :value="form.phone"
              :class="{ invalid: errors.phone }"
              type="tel"
              inputmode="tel"
              autocomplete="tel"
              placeholder="+7 (7__) ___-__-__"
              @input="form.phone = onPhoneInput($event.target as HTMLInputElement)"
              @keydown="onPhoneKeydown"
            >
            <div v-if="errors.phone" class="err-text">{{ errors.phone }}</div>
          </div>
          <div class="field">
            <label for="pfEmail">Почта</label>
            <input
              id="pfEmail"
              ref="emailEl"
              v-model="form.email"
              :class="{ invalid: errors.email }"
              type="email"
              inputmode="email"
              autocomplete="email"
              placeholder="name@mail.kz"
              maxlength="254"
            >
            <div v-if="errors.email" class="err-text">{{ errors.email }}</div>
          </div>
        </div>
        <p class="hint" style="margin-top: -6px">Видят только администраторы. Необязательно.</p>
      </div>

      <ProfileTelegram
        ref="tgEl"
        v-model:dm="form.dm"
        :me="me"
        :preview="preview"
      />

      <ProfilePassword
        ref="passwordEl"
        v-model:old="form.old"
        v-model:new1="form.new1"
        v-model:new2="form.new2"
        :errors="errors"
      />
    </form>
    <div class="drawer-foot">
      <button class="btn" @click="emit('close')">Отмена</button>
      <button
        class="btn btn-primary"
        form="profileForm"
        type="submit"
        :disabled="isLoading"
      >Сохранить</button>
    </div>
  </AppDrawer>
</template>

<script setup lang="ts">
import { onPhoneInput, onPhoneKey } from 'shared/lib/phone';
import { colorVars, ROLE, ROLE_COLOR } from 'shared/lib/ui';
import { useAuthStore } from 'shared/stores/auth.store';
import AppDrawer from 'shared/ui/AppDrawer.vue';
import DatePicker from 'shared/ui/DatePicker.vue';
import { computed, ref, shallowRef, watch } from 'vue';
import { useAvatarPick } from '../model/use-avatar-pick';
import { useProfileForm } from '../model/use-profile-form';
import ProfilePassword from './ProfilePassword.vue';
import ProfilePhoto from './ProfilePhoto.vue';
import ProfileTelegram from './ProfileTelegram.vue';

const props = defineProps<{ open: boolean }>();
const emit = defineEmits<{ close: [] }>();

const auth = useAuthStore();
const avatar = useAvatarPick();
const { photoUrl, fileError, pick, remove } = avatar;
const { me, myPerson, form, errors, preview, isLoading, firstError, reset, save } = useProfileForm(avatar);

const vars = computed(() => colorVars(ROLE_COLOR[me.value.role]));

const openNo = shallowRef(0); // ключ DatePicker: новое открытие — чистые списки
const lastEl = ref<HTMLInputElement>();
const firstEl = ref<HTMLInputElement>();
const dateEl = ref<InstanceType<typeof DatePicker>>();
const phoneEl = ref<HTMLInputElement>();
const emailEl = ref<HTMLInputElement>();
const tgEl = ref<InstanceType<typeof ProfileTelegram>>();
const passwordEl = ref<InstanceType<typeof ProfilePassword>>();

watch(() => props.open, async (open) => {
  if (!open) {
    tgEl.value?.stop();
    return;
  }
  await reset();
  openNo.value++;
});

function onPhoneKeydown(e: KeyboardEvent) {
  const v = onPhoneKey(e);
  if (v !== null)
    form.phone = v;
}

// focusError — фокус на первое поле с ошибкой (по порядку в окне)
function focusError() {
  const k = firstError();
  if (k === 'last')
    lastEl.value?.focus();
  else if (k === 'first')
    firstEl.value?.focus();
  else if (k === 'date')
    dateEl.value?.focus();
  else if (k === 'phone')
    phoneEl.value?.focus();
  else if (k === 'email')
    emailEl.value?.focus();
  else if (k)
    passwordEl.value?.focus(k);
}

async function onSave() {
  if (await save())
    emit('close');
  else
    focusError();
}
</script>
