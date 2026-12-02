<!-- «Шаблоны сообщений» из макета (#templates): карточка — название, вид, пример с ближайшим именинником, в каких чатах выбран. -->
<template>
  <div class="section-title">
    <div style="flex: 1">
      <h2 class="display">Шаблоны сообщений</h2>
      <p>Текст, который бот отправит. В каждом чате выбирается свой шаблон.</p>
    </div>
    <button class="btn" @click="emit('edit', null)"><svg class="i"><use href="#i-plus" /></svg>Шаблон</button>
  </div>
  <div id="templates" class="templates">
    <article
      v-for="t in templates"
      :key="t.id"
      class="panel tpl"
      :style="colorVars(t.kind === 'day' ? 'pink' : 'blue')"
    >
      <div class="tpl-head">
        <h3 class="display">{{ t.name }}</h3>
        <span class="kind">{{ t.kind === "day" ? "в день" : "заранее" }}</span>
        <button
          class="btn btn-ghost btn-icon"
          :aria-label="`Изменить шаблон ${t.name}`"
          title="Изменить"
          @click="emit('edit', t.id)"
        ><svg class="i"><use href="#i-pencil" /></svg></button>
        <button
          class="btn btn-ghost btn-icon btn-danger"
          :aria-label="`Удалить шаблон ${t.name}`"
          title="Удалить"
          @click="removeTemplate(t.id)"
        ><svg class="i"><use href="#i-trash" /></svg></button>
      </div>
      <div class="bubble">{{ fill(t.text, pickSample(people, t.kind)) }}</div>
      <div class="used">{{ usedIn(t).length ? `Используется: ${usedIn(t).join(", ")}` : "Пока ни в одном чате" }}</div>
    </article>
  </div>
</template>

<script setup lang="ts">
import type { ITemplate } from 'domains/entities/template';
import type { Nullable } from 'shared/lib/types/app/app';
import { useChatService } from 'domains/entities/chat';
import { usePersonService } from 'domains/entities/person';
import { fill, pickSample, useTemplateService } from 'domains/entities/template';
import { useTemplateRemove } from 'domains/features/template-edit';
import { colorVars } from 'shared/lib/ui';

// edit — открыть окно шаблона (null — новый)
const emit = defineEmits<{ edit: [id: Nullable<number>] }>();

const { templates } = useTemplateService();
const { chats } = useChatService();
const { people } = usePersonService();
const { removeTemplate } = useTemplateRemove();

// в каких чатах выбран шаблон
function usedIn(t: ITemplate): string[] {
  return chats.value.filter(c => c.tplDay === t.id || c.tplBefore === t.id).map(c => c.name);
}
</script>
