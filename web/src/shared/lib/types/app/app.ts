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

// Nullable — «значения может не быть» (как в шаблоне) вместо ad-hoc T | null | undefined.
export type Nullable<T> = T | null | undefined;
