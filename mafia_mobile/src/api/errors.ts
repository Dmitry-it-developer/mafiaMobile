import type { ApiErrorBody } from '../types';

export class ApiError extends Error {
  readonly code: string;
  readonly field?: string;
  readonly status: number;
  readonly body?: ApiErrorBody;

  constructor(code: string, message: string, status: number, field?: string) {
    super(message);
    this.name = 'ApiError';
    this.code = code;
    this.field = field;
    this.status = status;
    this.body = field ? { code, message, field } : { code, message };
  }

  get isUnauthorized(): boolean {
    return this.status === 401 || this.code === 'unauthorized';
  }
}

export function isApiError(err: unknown): err is ApiError {
  return err instanceof ApiError;
}

export function parseErrorEnvelope(data: unknown, status: number): ApiError {
  if (data && typeof data === 'object' && 'error' in data) {
    const err = (data as { error?: unknown }).error;
    if (err && typeof err === 'object') {
      const body = err as Record<string, unknown>;
      const code = typeof body.code === 'string' ? body.code : 'internal';
      const message =
        typeof body.message === 'string' ? body.message : 'Ошибка сервера';
      const field = typeof body.field === 'string' ? body.field : undefined;
      return new ApiError(code, message, status, field);
    }
  }
  return new ApiError('internal', 'Некорректный ответ сервера', status);
}
