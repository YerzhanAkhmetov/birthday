<!-- «Чаты Telegram» — разметка и классы из макета (#tab-chats). Только админ (решения 11–13).
     Карточки чатов (время, «заранее», шаблоны, получатели, статус доставки) + раздел «Шаблоны сообщений». -->
<script setup lang="ts">
import { computed, onMounted, reactive, ref } from "vue";
import ChatDrawer from "legacy/components/ChatDrawer.vue";
import RecipientsDrawer from "legacy/components/RecipientsDrawer.vue";
import TemplateDrawer from "legacy/components/TemplateDrawer.vue";
import { CHAT_COLOR, chatStore, fill, loadChats, recipients, sample, sentText, testChat, tplName, type Chat, type Template } from "legacy/lib/chats";
import { loadAll } from "legacy/lib/data";
import { delChat, delTemplate } from "legacy/lib/actions";
import { commonError } from "shared/lib/errors";
import { toast } from "shared/lib/overlay";
import { session } from "legacy/lib/session";
import { colorVars, initials, plural } from "shared/lib/ui";

const loading = ref(!chatStore.loaded);
const loadErr = ref("");

// окна: чат, получатели, шаблон
const cOpen = ref(false);
const cId = ref<number | null>(null);
const rOpen = ref(false);
const rId = ref<number | null>(null);
const tOpen = ref(false);
const tId = ref<number | null>(null);

const openChat = (id: number | null = null) => ((cId.value = id), (cOpen.value = true));
const openRecips = (id: number) => ((rId.value = id), (rOpen.value = true));
const openTpl = (id: number | null = null) => ((tId.value = id), (tOpen.value = true));

const days = (n: number) => `${n} ${plural(n, "день", "дня", "дней")}`;
const humans = (n: number) => plural(n, "человек", "человека", "человек");
const usedIn = (t: Template) => chatStore.chats.filter((c) => c.tplDay === t.id || c.tplBefore === t.id).map((c) => c.name);
const recips = (c: Chat) => recipients(c);

// «Тест» / «Проверить» (решение 27): как в макете — «Отправляем…», потом тост
const botOn = computed(() => !!session.me?.bot_enabled);
const testing = reactive(new Set<number>());
async function runTest(c: Chat) {
  testing.add(c.id);
  try {
    await testChat(c.id);
    toast(`Тест доставлен в «${c.name}»`);
  } catch (e) {
    toast(commonError(e));
  } finally {
    testing.delete(c.id);
  }
}

async function load() {
  loadErr.value = "";
  try {
    // люди и семьи — для получателей; чаты и шаблоны — свои
    await Promise.all([loadAll(), loadChats()]);
  } catch (e) {
    loadErr.value = commonError(e);
  } finally {
    loading.value = false;
  }
}
onMounted(load);
</script>

<template>
  <section id="tab-chats">
    <div class="page-head">
      <div>
        <h1 class="display">Чаты Telegram</h1>
        <p class="muted">Куда бот присылает поздравления: кто получает, во сколько и каким текстом.</p>
      </div>
      <div class="head-actions">
        <button class="btn btn-primary" @click="openChat()"><svg class="i"><use href="#i-plus" /></svg>Чат</button>
      </div>
    </div>

    <div v-if="loadErr" class="panel empty-state">
      <svg class="i"><use href="#i-alert" /></svg>
      <h3>Не удалось загрузить чаты</h3>
      <p>{{ loadErr }}</p>
      <button class="btn" @click="load">Попробовать ещё раз</button>
    </div>

    <template v-else-if="!loading">
      <div id="chats" class="chats">
        <article v-for="(c, i) in chatStore.chats" :key="c.id" class="panel chat" :style="colorVars(CHAT_COLOR[i % 4])">
          <div class="chat-head">
            <div class="avatar">{{ initials(c.name) }}</div>
            <h2 class="display">{{ c.name }}<small class="num">ID {{ c.ext }}</small></h2>
            <button class="btn btn-ghost btn-icon" :aria-label="`Изменить чат ${c.name}`" title="Изменить" @click="openChat(c.id)"><svg class="i"><use href="#i-pencil" /></svg></button>
            <button class="btn btn-ghost btn-icon btn-danger" :aria-label="`Удалить чат ${c.name}`" title="Удалить" @click="delChat(c.id)"><svg class="i"><use href="#i-trash" /></svg></button>
          </div>
          <div class="facts">
            <div><svg class="i"><use href="#i-clock" /></svg><span>Каждый день в <b class="num">{{ c.time }}</b></span></div>
            <div>
              <svg class="i"><use href="#i-bell" /></svg>
              <span v-if="c.before">Напоминание за <b>{{ days(c.before) }}</b> и в сам день</span><span v-else>Только в сам день</span>
            </div>
            <div>
              <svg class="i"><use href="#i-chat" /></svg>
              <span>Шаблон: <b>{{ tplName(c.tplDay) }}</b><template v-if="c.before"> · <b>{{ tplName(c.tplBefore) }}</b></template></span>
            </div>
          </div>
          <div>
            <div class="facts" style="margin-bottom: 6px">
              <div><svg class="i"><use href="#i-users" /></svg><span>Получают: <b>{{ recips(c).length }}</b> {{ humans(recips(c).length) }}</span></div>
            </div>
            <div class="recips">
              <span v-for="p in recips(c).slice(0, 5)" :key="p.id" class="tag">{{ p.first }}</span>
              <span v-if="recips(c).length > 5" class="more">и ещё {{ recips(c).length - 5 }}</span>
              <span v-if="!recips(c).length" class="muted" style="font-size: 13px">Пока никого — бот ничего не отправит</span>
            </div>
          </div>
          <div v-if="c.err" class="status err"><svg class="i"><use href="#i-alert" /></svg><span>{{ c.err }}</span></div>
          <div v-else class="status ok">
            <svg class="i"><use href="#i-check" /></svg><span>{{ c.lastSent ? "Последнее сообщение доставлено " + sentText(c.lastSent) : "Сообщений ещё не было" }}</span>
          </div>
          <div class="chat-actions">
            <button class="btn" @click="openRecips(c.id)"><svg class="i"><use href="#i-users" /></svg>Получатели</button>
            <button class="btn" :disabled="!botOn || testing.has(c.id)" :title="botOn ? 'Отправить тестовое сообщение в чат' : 'Бот не настроен: нет TELEGRAM_BOT_TOKEN на сервере'" @click="runTest(c)">
              <svg class="i"><use href="#i-send" /></svg><span>{{ testing.has(c.id) ? "Отправляем…" : c.err ? "Проверить" : "Тест" }}</span>
            </button>
          </div>
        </article>

        <div v-if="!chatStore.chats.length" class="panel empty-state" style="grid-column: 1/-1">
          <svg class="i"><use href="#i-chat" /></svg>
          <h3>Чатов пока нет</h3>
          <ol class="steps">
            <li>Создайте бота у @BotFather, токен — в .env на сервере</li>
            <li>Добавьте бота в нужный чат</li>
            <li>Напишите в чате /id и вставьте номер сюда</li>
          </ol>
          <p></p>
          <button class="btn btn-primary" @click="openChat()"><svg class="i"><use href="#i-plus" /></svg>Добавить чат</button>
        </div>
      </div>

      <div class="section-title">
        <div style="flex: 1">
          <h2 class="display">Шаблоны сообщений</h2>
          <p>Текст, который бот отправит. В каждом чате выбирается свой шаблон.</p>
        </div>
        <button class="btn" @click="openTpl()"><svg class="i"><use href="#i-plus" /></svg>Шаблон</button>
      </div>
      <div id="templates" class="templates">
        <article v-for="t in chatStore.templates" :key="t.id" class="panel tpl" :style="colorVars(t.kind === 'day' ? 'pink' : 'blue')">
          <div class="tpl-head">
            <h3 class="display">{{ t.name }}</h3>
            <span class="kind">{{ t.kind === "day" ? "в день" : "заранее" }}</span>
            <button class="btn btn-ghost btn-icon" :aria-label="`Изменить шаблон ${t.name}`" title="Изменить" @click="openTpl(t.id)"><svg class="i"><use href="#i-pencil" /></svg></button>
            <button class="btn btn-ghost btn-icon btn-danger" :aria-label="`Удалить шаблон ${t.name}`" title="Удалить" @click="delTemplate(t.id)"><svg class="i"><use href="#i-trash" /></svg></button>
          </div>
          <div class="bubble">{{ fill(t.text, sample(t.kind)) }}</div>
          <div class="used">{{ usedIn(t).length ? "Используется: " + usedIn(t).join(", ") : "Пока ни в одном чате" }}</div>
        </article>
      </div>
    </template>

    <ChatDrawer :open="cOpen" :id="cId" @close="cOpen = false" />
    <RecipientsDrawer :open="rOpen" :id="rId" @close="rOpen = false" />
    <TemplateDrawer :open="tOpen" :id="tId" @close="tOpen = false" />
  </section>
</template>
