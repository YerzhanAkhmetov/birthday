<!-- Карточки чатов из макета (#chats): время, «заранее», шаблоны, получатели, статус доставки, «Получатели» / «Тест».
     Пусто — подсказка, как добавить бота. Только админ (решения 11–13). -->
<template>
  <div id="chats" class="chats">
    <article
      v-for="(c, i) in chats"
      :key="c.id"
      class="panel chat"
      :style="colorVars(CHAT_COLOR[i % 4])"
    >
      <div class="chat-head">
        <div class="avatar">{{ initials(c.name) }}</div>
        <h2 class="display">{{ c.name }}<small class="num">ID {{ c.ext }}</small></h2>
        <button
          class="btn btn-ghost btn-icon"
          :aria-label="`Изменить чат ${c.name}`"
          title="Изменить"
          @click="emit('edit', c.id)"
        ><svg class="i"><use href="#i-pencil" /></svg></button>
        <button
          class="btn btn-ghost btn-icon btn-danger"
          :aria-label="`Удалить чат ${c.name}`"
          title="Удалить"
          @click="removeChat(c.id)"
        ><svg class="i"><use href="#i-trash" /></svg></button>
      </div>
      <div class="facts">
        <div><svg class="i"><use href="#i-clock" /></svg><span>Каждый день в <b class="num">{{ c.time }}</b></span></div>
        <div>
          <svg class="i"><use href="#i-bell" /></svg>
          <span v-if="c.before">Напоминание за <b>{{ days(c.before) }}</b> и в сам день</span><span v-else>Только в сам день</span>
        </div>
        <div>
          <svg class="i"><use href="#i-chat" /></svg>
          <span>Шаблон: <b>{{ templateName(c.tplDay) }}</b><template v-if="c.before"> · <b>{{ templateName(c.tplBefore) }}</b></template></span>
        </div>
      </div>
      <div>
        <div class="facts" style="margin-bottom: 6px">
          <div><svg class="i"><use href="#i-users" /></svg><span>Получают: <b>{{ recipientsOf(c).length }}</b> {{ humans(recipientsOf(c).length) }}</span></div>
        </div>
        <div class="recips">
          <span
            v-for="p in recipientsOf(c).slice(0, 5)"
            :key="p.id"
            class="tag"
          >{{ p.first }}</span>
          <span v-if="recipientsOf(c).length > 5" class="more">и ещё {{ recipientsOf(c).length - 5 }}</span>
          <span
            v-if="!recipientsOf(c).length"
            class="muted"
            style="font-size: 13px"
          >Пока никого — бот ничего не отправит</span>
        </div>
      </div>
      <div v-if="c.err" class="status err"><svg class="i"><use href="#i-alert" /></svg><span>{{ c.err }}</span></div>
      <div v-else class="status ok">
        <svg class="i"><use href="#i-check" /></svg><span>{{ c.lastSent ? `Последнее сообщение доставлено ${sentText(c.lastSent)}` : "Сообщений ещё не было" }}</span>
      </div>
      <div class="chat-actions">
        <button class="btn" @click="emit('recipients', c.id)"><svg class="i"><use href="#i-users" /></svg>Получатели</button>
        <button
          class="btn"
          :disabled="!botOn || isTesting(c.id)"
          :title="botOn ? 'Отправить тестовое сообщение в чат' : 'Бот не настроен: нет TELEGRAM_BOT_TOKEN на сервере'"
          @click="runTest(c)"
        >
          <svg class="i"><use href="#i-send" /></svg><span>{{ isTesting(c.id) ? "Отправляем…" : c.err ? "Проверить" : "Тест" }}</span>
        </button>
      </div>
    </article>

    <div
      v-if="!chats.length"
      class="panel empty-state"
      style="grid-column: 1/-1"
    >
      <svg class="i"><use href="#i-chat" /></svg>
      <h3>Чатов пока нет</h3>
      <ol class="steps">
        <li>Создайте бота у @BotFather, токен — в .env на сервере</li>
        <li>Добавьте бота в нужный чат</li>
        <li>Напишите в чате /id и вставьте номер сюда</li>
      </ol>
      <p />
      <button class="btn btn-primary" @click="emit('edit', null)"><svg class="i"><use href="#i-plus" /></svg>Добавить чат</button>
    </div>
  </div>
</template>

<script setup lang="ts">
import type { IChat } from 'domains/entities/chat';
import type { Nullable } from 'shared/lib/types/app/app';
import { CHAT_COLOR, sentText, useChatService } from 'domains/entities/chat';
import { usePersonService } from 'domains/entities/person';
import { useTemplateService } from 'domains/entities/template';
import { useChatActions } from 'domains/features/chat-actions';
import { colorVars, initials, plural } from 'shared/lib/ui';
import { useAuthStore } from 'shared/stores/auth.store';
import { computed } from 'vue';

// edit — открыть окно чата (null — новый); recipients — окно «Кто получает»
const emit = defineEmits<{ edit: [id: Nullable<number>]; recipients: [id: number] }>();

const auth = useAuthStore();
const { chats } = useChatService();
const { templateName } = useTemplateService();
const { people } = usePersonService();
const { isTesting, runTest, removeChat } = useChatActions();

// «Тест» работает, только если на сервере есть TELEGRAM_BOT_TOKEN
const botOn = computed(() => !!auth.me?.bot_enabled);

const days = (n: number) => `${n} ${plural(n, 'день', 'дня', 'дней')}`;
const humans = (n: number) => plural(n, 'человек', 'человека', 'человек');

// получатели — по порядку внесения в календарь (как в макете)
function recipientsOf(c: IChat) {
  return people.value.filter(p => c.recips.includes(p.id)).sort((a, b) => a.id - b.id);
}
</script>
