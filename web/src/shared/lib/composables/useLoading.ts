import type { LoadingService } from 'shared/lib/types/app/app';
import type { Ref } from 'vue';
import { computed, reactive, ref, toRef } from 'vue';

const state = reactive({ globalLoadingCount: 0 });

function useLoadingControls(count: Ref<number>): LoadingService {
  return {
    isLoading: computed(() => count.value > 0),
    startLoading: () => {
      count.value += 1;
    },
    stopLoading: () => {
      if (count.value > 0)
        count.value -= 1;
    },
  };
}

// useLoading — своя загрузка (кнопка «Сохраняем…», скелет списка).
export function useLoading(): LoadingService {
  return useLoadingControls(ref(0));
}

// useGlobalLoading — общая загрузка приложения (если запрос не передал свою).
export function useGlobalLoading(): LoadingService {
  return useLoadingControls(toRef(state, 'globalLoadingCount'));
}
