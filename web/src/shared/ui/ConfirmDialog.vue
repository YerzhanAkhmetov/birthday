<!-- Окно «Удалить …?» из макета (#confirm, решение 21): фокус на «Отмена», Esc и клик мимо — отмена. -->
<template>
  <!-- keydown.esc.stop: Esc закрывает только это окно, а не окно человека под ним -->
  <dialog
    ref="dlg"
    class="confirm"
    aria-labelledby="cfTitle"
    aria-describedby="cfText"
    @close="confirmState.open && answerDelete(false)"
    @keydown.esc.stop
    @click.self="answerDelete(false)"
  >
    <div class="confirm-ico"><svg class="i" aria-hidden="true"><use href="#i-trash" /></svg></div>
    <h2 id="cfTitle" class="display">{{ confirmState.title }}</h2>
    <p id="cfText">{{ confirmState.text }}</p>
    <div class="confirm-foot">
      <button
        ref="no"
        type="button"
        class="btn"
        @click="answerDelete(false)"
      >Отмена</button>
      <button
        type="button"
        class="btn btn-delete"
        @click="answerDelete(true)"
      >{{ confirmState.ok }}</button>
    </div>
  </dialog>
</template>

<script setup lang="ts">
import { answerDelete, confirmState } from 'shared/lib/overlay';
import { nextTick, ref, watch } from 'vue';

const dlg = ref<HTMLDialogElement>();
const no = ref<HTMLButtonElement>();

watch(
  () => confirmState.open,
  async (v) => {
    await nextTick();
    if (v && !dlg.value?.open) {
      dlg.value?.showModal();
      no.value?.focus();
    } else if (!v && dlg.value?.open) {
      dlg.value.close();
    }
  },
);
</script>
