import type { ComputedRef } from 'vue';

export interface DefaultModule<T = Record<string, unknown>> {
  readonly default: T;
}

// Состояние загрузки запроса (Executor): несколько запросов подряд — счётчик.
export interface LoadingService {
  startLoading: () => void;
  stopLoading: () => void;
  isLoading: ComputedRef<boolean>;
}
