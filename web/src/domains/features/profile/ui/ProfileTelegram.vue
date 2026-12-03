<!-- «Напоминания в Telegram» в «Моём профиле»: подключить / отключить личку, о ком и когда напоминать, пример сообщения. -->
<template>
  <div class="pf-sec tg-box">
    <h3 class="display">Напоминания в Telegram</h3>
    <div v-if="!me.tg_linked">
      <div v-if="me.tg_blocked" class="status err"><svg class="i"><use href="#i-alert" /></svg><span>Telegram отключён: бот не смог написать вам — возможно, его остановили в Telegram. Подключите снова.</span></div>
      <p class="hint">Бот напишет вам в личку о днях рождения друзей и коллег. Подключается один раз.</p>
      <button
        id="tgBtn"
        type="button"
        class="btn btn-primary"
        :disabled="!me.bot_enabled || isLoading || waiting"
        :title="me.bot_enabled ? '' : 'Бот не настроен'"
        @click="link"
      ><svg class="i"><use href="#i-send" /></svg>Подключить Telegram</button>
      <p
        v-if="!me.bot_enabled"
        class="hint"
        style="margin-top: 10px"
      >Бот не настроен — подключение появится, когда администратор подключит бота.</p>
      <p
        v-else-if="waiting"
        id="tgWait"
        class="hint"
        style="margin-top: 10px"
      >
        Ждём нажатия <b>Start</b> в Telegram… Ссылка действует 15 минут.
        Бот не открылся? <a
          :href="url"
          target="_blank"
          rel="noopener noreferrer"
        >Открыть бота</a>
      </p>
    </div>
    <div v-else>
      <div class="status ok"><svg class="i"><use href="#i-check" /></svg><span>Подключено</span><button
        type="button"
        class="link-btn"
        @click="unlink"
      >Отключить</button></div>
      <span id="tgWhoLabel" class="label">О ком напоминать</span>
      <div
        class="chips"
        role="group"
        aria-labelledby="tgWhoLabel"
      >
        <button
          type="button"
          class="chip"
          :style="colorVars('pink')"
          :aria-pressed="dm.friends"
          @click="dm.friends = !dm.friends"
        ><svg class="i"><use href="#i-check" /></svg>Друзья</button>
        <button
          type="button"
          class="chip"
          :style="colorVars('blue')"
          :aria-pressed="dm.colleagues"
          @click="dm.colleagues = !dm.colleagues"
        ><svg class="i"><use href="#i-check" /></svg>Коллеги</button>
        <button
          type="button"
          class="chip"
          :style="colorVars('yellow')"
          :aria-pressed="dm.relatives"
          @click="dm.relatives = !dm.relatives"
        ><svg class="i"><use href="#i-check" /></svg>Родные</button>
      </div>
      <div class="row2">
        <div class="field">
          <label for="tgTime">Во сколько</label><input
            id="tgTime"
            v-model="dm.time"
            type="time"
          >
        </div>
        <div class="field">
          <label for="tgBefore">Напомнить заранее</label><AppSelect
            id="tgBefore"
            v-model="dm.before"
            :options="DM_BEFORE_OPTIONS"
          />
        </div>
      </div>
      <div class="field">
        <span class="label">Так придёт сообщение</span>
        <p v-if="preview === null" class="hint">Ничего не выбрано — бот писать не будет.</p>
        <div
          v-for="(t, i) in preview ?? []"
          :key="i"
          class="bubble"
        >{{ t }}</div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import type { IMeDTO } from 'shared/model/auth.dto';
import type { IDmSettings } from '../lib/tg-preview';
import { colorVars } from 'shared/lib/ui';
import AppSelect from 'shared/ui/AppSelect.vue';
import { DM_BEFORE_OPTIONS } from '../model/use-profile-form';
import { useTelegramLink } from '../model/use-telegram-link';

// preview — пример сообщения (null — ничего не выбрано)
defineProps<{ me: IMeDTO; preview: string[] | null }>();
// dm — о ком и когда напоминать; применяется по «Сохранить» окна
const dm = defineModel<IDmSettings>('dm', { required: true });

const { waiting, url, isLoading, stop, link, unlink } = useTelegramLink();

// окно закрыли — перестаём ждать нажатия Start
defineExpose({ stop });
</script>
