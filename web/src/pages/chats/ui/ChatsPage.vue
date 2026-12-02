<!-- «Чаты Telegram» — разметка и классы из макета (#tab-chats). Только админ (решения 11–13).
     Карточки чатов (время, «заранее», шаблоны, получатели, статус доставки) + раздел «Шаблоны сообщений». -->
<template>
  <section id="tab-chats">
    <div class="page-head">
      <div>
        <h1 class="display">Чаты Telegram</h1>
        <p class="muted">Куда бот присылает поздравления: кто получает, во сколько и каким текстом.</p>
      </div>
      <div class="head-actions">
        <button class="btn btn-primary" @click="openChat(null)"><svg class="i"><use href="#i-plus" /></svg>Чат</button>
      </div>
    </div>

    <div v-if="loadError" class="panel empty-state">
      <svg class="i"><use href="#i-alert" /></svg>
      <h3>Не удалось загрузить чаты</h3>
      <p>{{ loadError }}</p>
      <button class="btn" @click="load">Попробовать ещё раз</button>
    </div>

    <template v-else-if="!isFirstLoad">
      <ChatList @edit="openChat" @recipients="openRecipients" />
      <TemplateList @edit="openTemplate" />
    </template>

    <ChatDrawer
      :id="chatId"
      :open="chatOpen"
      @close="chatOpen = false"
    />
    <RecipientsDrawer
      :id="recipientsId"
      :open="recipientsOpen"
      @close="recipientsOpen = false"
    />
    <TemplateDrawer
      :id="templateId"
      :open="templateOpen"
      @close="templateOpen = false"
    />
  </section>
</template>

<script setup lang="ts">
import type { Nullable } from 'shared/lib/types/app/app';
import { useChatService } from 'domains/entities/chat';
import { usePersonService } from 'domains/entities/person';
import { useTemplateService } from 'domains/entities/template';
import { ChatDrawer } from 'domains/features/chat-edit';
import { RecipientsDrawer } from 'domains/features/recipients';
import { TemplateDrawer } from 'domains/features/template-edit';
import { ChatList } from 'domains/widgets/chat-list';
import { TemplateList } from 'domains/widgets/template-list';
import { commonError } from 'shared/lib/errors';
import { onMounted, shallowRef } from 'vue';

const { loaded: chatsLoaded, fetchChats } = useChatService();
const { loaded: templatesLoaded, fetchTemplates } = useTemplateService();
const { fetchAll: fetchPeople } = usePersonService();

// Пока (впервые) грузим — пусто, как было; при возврате на вкладку карточки видны сразу (решение 23).
const isFirstLoad = shallowRef(!(chatsLoaded.value && templatesLoaded.value));
const loadError = shallowRef('');

// окна: чат, получатели, шаблон
const chatOpen = shallowRef(false);
const chatId = shallowRef<Nullable<number>>(null);
const recipientsOpen = shallowRef(false);
const recipientsId = shallowRef<Nullable<number>>(null);
const templateOpen = shallowRef(false);
const templateId = shallowRef<Nullable<number>>(null);

function openChat(id: Nullable<number>) {
  chatId.value = id;
  chatOpen.value = true;
}

function openRecipients(id: number) {
  recipientsId.value = id;
  recipientsOpen.value = true;
}

function openTemplate(id: Nullable<number>) {
  templateId.value = id;
  templateOpen.value = true;
}

// люди и семьи — для получателей и примеров; чаты и шаблоны — свои. Ошибку показываем на экране, не тостом.
async function load() {
  loadError.value = '';
  const results = await Promise.all([
    fetchPeople({ ignoreError: true }),
    fetchChats({ ignoreError: true }),
    fetchTemplates({ ignoreError: true }),
  ]);
  const failed = results.find(r => !r.ok);
  if (failed && !failed.ok)
    loadError.value = commonError(failed.error);
  isFirstLoad.value = false;
}

onMounted(load);
</script>
