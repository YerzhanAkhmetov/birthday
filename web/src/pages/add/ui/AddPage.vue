<!-- «Добавить человека» (макет #tab-add, решение 15). Форма видна сразу; ошибка загрузки — над ней, без «Попробовать ещё раз» (как было). -->
<template>
  <section id="tab-add">
    <div class="page-head">
      <div>
        <h1 class="display">Добавить человека</h1>
        <p class="muted">{{ circle === 'family' ? "Новый человек сразу появится в календаре у всех родственников." : "Друг или коллега появится только в вашем календаре." }}</p>
      </div>
    </div>

    <div v-if="loadError" class="panel empty-state">
      <svg class="i"><use href="#i-alert" /></svg>
      <h3>Не удалось загрузить данные</h3>
      <p>{{ loadError }}</p>
    </div>

    <PersonAdd v-model:circle="circle" />
  </section>
</template>

<script setup lang="ts">
import { usePersonService } from 'domains/entities/person';
import { initialCircle, PersonAdd } from 'domains/widgets/person-add';
import { commonError } from 'shared/lib/errors';
import { useAuthStore } from 'shared/stores/auth.store';
import { onMounted, shallowRef } from 'vue';

const auth = useAuthStore();
const { fetchAll } = usePersonService();

const circle = shallowRef(initialCircle(auth.canEdit));
const loadError = shallowRef('');

// люди и семьи — для «Кому», семей и «Недавно добавленных»
onMounted(async () => {
  const result = await fetchAll({ ignoreError: true });
  if (!result.ok)
    loadError.value = commonError(result.error);
});
</script>
