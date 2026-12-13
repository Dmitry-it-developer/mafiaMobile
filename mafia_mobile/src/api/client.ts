import { API_URL } from '../config';
import { newId } from '../lib/uuid';
import type {
  ActiveRoomResponse,
  AuthResponse,
  CreateRoomRequest,
  HistoryListResponse,
  HistoryRecord,
  JoinRoomRequest,
  SettingsPatch,
  State,
} from '../types';
import { ApiError, parseErrorEnvelope } from './errors';

type Method = 'GET' | 'POST' | 'PATCH' | 'DELETE';

type RequestOptions = {
  method?: Method;
  body?: unknown;
  auth?: boolean;
  idempotent?: boolean;
  query?: Record<string, string | number | undefined>;
};

function joinUrl(base: string, path: string): string {
  return `${base.replace(/\/+$/, '')}${path}`;
}

export class ApiClient {
  private token: string | null = null;

  constructor(private readonly baseUrl: string = API_URL) {}

  setToken(token: string | null): void {
    this.token = token;
  }

  getToken(): string | null {
    return this.token;
  }

  async guest(): Promise<AuthResponse> {
    return this.request<AuthResponse>('/api/v1/auth/guest', {
      method: 'POST',
      auth: false,
    });
  }

  async refresh(): Promise<AuthResponse> {
    return this.request<AuthResponse>('/api/v1/auth/refresh', {
      method: 'POST',
    });
  }

  async getActiveRoom(): Promise<ActiveRoomResponse> {
    return this.request<ActiveRoomResponse>('/api/v1/me/active-room');
  }

  async createRoom(input: CreateRoomRequest): Promise<State> {
    return this.request<State>('/api/v1/rooms', {
      method: 'POST',
      body: input,
      idempotent: true,
    });
  }

  async joinRoom(code: string, input: JoinRoomRequest): Promise<State> {
    return this.request<State>(`/api/v1/rooms/${encodeURIComponent(code)}/join`, {
      method: 'POST',
      body: input,
      idempotent: true,
    });
  }

  async updateRoom(code: string, patch: SettingsPatch): Promise<State> {
    return this.request<State>(`/api/v1/rooms/${encodeURIComponent(code)}`, {
      method: 'PATCH',
      body: patch,
      idempotent: true,
    });
  }

  async renameInRoom(code: string, name: string): Promise<State> {
    return this.request<State>(`/api/v1/rooms/${encodeURIComponent(code)}/me`, {
      method: 'PATCH',
      body: { name },
      idempotent: true,
    });
  }

  async leaveRoom(code: string): Promise<void> {
    await this.request<void>(`/api/v1/rooms/${encodeURIComponent(code)}/leave`, {
      method: 'POST',
      idempotent: true,
    });
  }

  async kickMember(code: string, userId: number): Promise<State> {
    return this.request<State>(
      `/api/v1/rooms/${encodeURIComponent(code)}/members/${userId}`,
      { method: 'DELETE', idempotent: true },
    );
  }

  async startGame(code: string): Promise<State> {
    return this.request<State>(`/api/v1/rooms/${encodeURIComponent(code)}/start`, {
      method: 'POST',
      idempotent: true,
    });
  }

  async listHistory(limit = 20, offset = 0): Promise<HistoryListResponse> {
    return this.request<HistoryListResponse>('/api/v1/history', {
      query: { limit, offset },
    });
  }

  async getHistory(gameId: number): Promise<HistoryRecord> {
    return this.request<HistoryRecord>(`/api/v1/history/${gameId}`);
  }

  private async request<T>(path: string, opts: RequestOptions = {}): Promise<T> {
    const method = opts.method ?? 'GET';
    const url = new URL(joinUrl(this.baseUrl, path));
    if (opts.query) {
      for (const [key, value] of Object.entries(opts.query)) {
        if (value !== undefined) {
          url.searchParams.set(key, String(value));
        }
      }
    }

    const headers: Record<string, string> = {};
    const auth = opts.auth !== false;
    if (auth) {
      if (!this.token) {
        throw new ApiError('unauthorized', 'Требуется вход в аккаунт', 401);
      }
      headers.Authorization = `Bearer ${this.token}`;
    }
    if (opts.body !== undefined) {
      headers['Content-Type'] = 'application/json; charset=utf-8';
    }
    if (opts.idempotent) {
      headers['Idempotency-Key'] = newId();
    }

    let res: Response;
    try {
      res = await fetch(url.toString(), {
        method,
        headers,
        body: opts.body === undefined ? undefined : JSON.stringify(opts.body),
      });
    } catch {
      throw new ApiError(
        'network',
        'Не удалось подключиться к серверу. Проверьте сеть и адрес backend',
        0,
      );
    }

    if (res.status === 204) {
      return undefined as T;
    }

    const text = await res.text();
    let data: unknown = undefined;
    if (text) {
      try {
        data = JSON.parse(text) as unknown;
      } catch {
        throw new ApiError('internal', 'Некорректный ответ сервера', res.status);
      }
    }

    if (!res.ok) {
      throw parseErrorEnvelope(data, res.status);
    }

    return data as T;
  }
}

export { ApiError } from './errors';
