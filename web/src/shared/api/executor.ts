// Executor — как в шаблоне Mechta (решение 7): загрузка, ошибка → тост, onResult / onError / onComplete.
// Отличия: наш fetch (без axios), тосты — наш AppToast, тексты ошибок — shared/lib/errors.
// Как в шаблоне, run не бросает, а возвращает результат — после await проверяй ok (решение 24).
import type { LoadingService } from 'shared/lib/types/app/app';
import { ApiError } from 'shared/api/http';
import { useGlobalLoading } from 'shared/lib/composables/useLoading';
import { commonError } from 'shared/lib/errors';
import { toast } from 'shared/lib/overlay';

export interface ExecutorOptions<T> {
  request: Promise<T>; // как в шаблоне: запрос уже запущен (Repository.readX())
  loadingState?: LoadingService;
  // не показывать тост (ошибку покажет сама форма — под полями)
  ignoreError?: boolean;
  onResult?: (data: T) => void;
  onError?: (error: unknown) => void;
  onComplete?: () => void;
}

// ExecutorResult — успех с данными или ошибка (уже показана тостом / передана в onError).
export type ExecutorResult<T> = { ok: true; data: T } | { ok: false; error: unknown };

const globalLoadingState = useGlobalLoading();

export abstract class Executor {
  static async run<T>(options: ExecutorOptions<T>): Promise<ExecutorResult<T>> {
    const { request, onResult, onError, onComplete, ignoreError } = options;
    const loadingState = options.loadingState ?? globalLoadingState;
    loadingState.startLoading();
    try {
      const data = await request;
      onResult?.(data);
      return { ok: true, data };
    } catch (error) {
      // 401 — уже увёл на вход обработчик в http.ts, тост не нужен
      if (!ignoreError && !(error instanceof ApiError && error.status === 401))
        toast(commonError(error));
      onError?.(error);
      return { ok: false, error };
    } finally {
      loadingState.stopLoading();
      onComplete?.();
    }
  }
}
