import { ACK_TIMEOUT_MS, reconnectDelayMs, WS_URL } from '../config';
import { newId } from '../lib/uuid';
import type {
  AckResult,
  ApiErrorBody,
  RemovalEventType,
  State,
  WsClientCommand,
  WsCommandType,
  WsEnvelope,
} from '../types';
import { ApiError } from '../api/errors';

export type RemovalEvent = {
  type: RemovalEventType;
  room_code: string;
  message: string;
};

export type RoomSocketHandlers = {
  onState: (state: State) => void;
  onRemoval: (event: RemovalEvent) => void;
  onOpen: (reconnected: boolean) => void;
  onClose: (reason: 'removed' | 'error' | 'disconnect') => void;
  onReconnecting: (delayMs: number) => void;
};

type PendingAck = {
  resolve: (ack: AckResult) => void;
  reject: (err: ApiError) => void;
  timer: ReturnType<typeof setTimeout>;
};

function isState(value: unknown): value is State {
  if (!value || typeof value !== 'object') {
    return false;
  }
  const v = value as Record<string, unknown>;
  return !!v.room && typeof v.room === 'object' && !!v.me && Array.isArray(v.players);
}

function parseRemoval(type: RemovalEventType, payload: unknown): RemovalEvent {
  const p = payload && typeof payload === 'object' ? (payload as Record<string, unknown>) : {};
  return {
    type,
    room_code: typeof p.room_code === 'string' ? p.room_code : '',
    message: typeof p.message === 'string' ? p.message : defaultRemovalMessage(type),
  };
}

function defaultRemovalMessage(type: RemovalEventType): string {
  switch (type) {
    case 'kicked':
      return 'Создатель исключил вас из комнаты';
    case 'left':
      return 'Вы покинули комнату';
    case 'room_closed':
      return 'Создатель закрыл комнату';
  }
}

function buildWsUrl(token: string, roomCode: string | undefined, base: string): string {
  const url = `${base}?token=${encodeURIComponent(token)}`;
  if (roomCode) {
    return `${url}&room=${encodeURIComponent(roomCode)}`;
  }
  return url;
}

/**
 * React Native has no portable way to set Authorization on WebSocket, so the
 * token is passed as a query parameter (supported by the server).
 */
export class RoomSocket {
  private ws: WebSocket | null = null;
  private token = '';
  private roomCode: string | undefined;
  private closedByUser = false;
  private removed = false;
  private openedOnce = false;
  private attempt = 0;
  private reconnectTimer: ReturnType<typeof setTimeout> | null = null;
  private pending = new Map<string, PendingAck>();
  private readonly handlers: RoomSocketHandlers;
  private readonly wsBase: string;

  constructor(handlers: RoomSocketHandlers, wsBase: string = WS_URL) {
    this.handlers = handlers;
    this.wsBase = wsBase;
  }

  get connected(): boolean {
    return this.ws?.readyState === WebSocket.OPEN;
  }

  connect(token: string, roomCode?: string): void {
    this.token = token;
    this.roomCode = roomCode;
    this.closedByUser = false;
    this.removed = false;
    this.openedOnce = false;
    this.attempt = 0;
    this.clearReconnect();
    this.open();
  }

  disconnect(): void {
    this.closedByUser = true;
    this.clearReconnect();
    this.rejectAll('Соединение закрыто');
    this.closeSocket();
  }

  async send(
    type: WsCommandType,
    payload?: WsClientCommand['payload'],
    timeoutMs = ACK_TIMEOUT_MS,
  ): Promise<AckResult> {
    const id = newId();
    const frame: WsClientCommand =
      payload === undefined ? { id, type } : { id, type, payload };
    if (!this.ws || this.ws.readyState !== WebSocket.OPEN) {
      throw new ApiError('network', 'Нет соединения с комнатой', 0);
    }
    return new Promise<AckResult>((resolve, reject) => {
      const timer = setTimeout(() => {
        this.pending.delete(id);
        reject(new ApiError('internal', 'Сервер не ответил на команду', 0));
      }, timeoutMs);
      this.pending.set(id, { resolve, reject, timer });
      try {
        this.ws!.send(JSON.stringify(frame));
      } catch {
        clearTimeout(timer);
        this.pending.delete(id);
        reject(new ApiError('network', 'Не удалось отправить команду', 0));
      }
    });
  }

  private open(): void {
    this.closeSocket();
    const url = buildWsUrl(this.token, this.roomCode, this.wsBase);
    const ws = new WebSocket(url);
    this.ws = ws;
    ws.onopen = () => {
      const reconnected = this.openedOnce;
      this.openedOnce = true;
      this.attempt = 0;
      this.handlers.onOpen(reconnected);
      if (reconnected) {
        this.send('sync').catch(() => undefined);
      }
    };
    ws.onmessage = (ev) => {
      this.handleMessage(String(ev.data));
    };
    ws.onerror = () => undefined;
    ws.onclose = () => {
      if (this.ws === ws) {
        this.ws = null;
      }
      if (this.removed) {
        this.handlers.onClose('removed');
        return;
      }
      if (this.closedByUser) {
        this.handlers.onClose('disconnect');
        return;
      }
      this.handlers.onClose('error');
      this.scheduleReconnect();
    };
  }

  private handleMessage(raw: string): void {
    let env: WsEnvelope;
    try {
      env = JSON.parse(raw) as WsEnvelope;
    } catch {
      return;
    }
    switch (env.type) {
      case 'state':
        if (isState(env.payload)) {
          this.handlers.onState(env.payload);
        }
        return;
      case 'ack':
        this.resolveAck(env);
        return;
      case 'pong':
        if (env.id) {
          this.resolveAck({ ...env, ok: true });
        }
        return;
      case 'kicked':
      case 'left':
      case 'room_closed':
        this.removed = true;
        this.clearReconnect();
        this.rejectAll(parseRemoval(env.type, env.payload).message);
        this.handlers.onRemoval(parseRemoval(env.type, env.payload));
        return;
      case 'error':
        if (env.error) {
          this.handlers.onRemoval({
            type: 'room_closed',
            room_code: this.roomCode ?? '',
            message: env.error.message,
          });
        }
        return;
      default:
        return;
    }
  }

  private resolveAck(env: WsEnvelope): void {
    if (!env.id) {
      return;
    }
    const pending = this.pending.get(env.id);
    if (!pending) {
      return;
    }
    this.pending.delete(env.id);
    clearTimeout(pending.timer);
    pending.resolve({
      id: env.id,
      ok: env.ok === true,
      error: env.error as ApiErrorBody | undefined,
    });
  }

  private scheduleReconnect(): void {
    if (this.closedByUser || this.removed) {
      return;
    }
    this.clearReconnect();
    const delay = reconnectDelayMs(this.attempt);
    this.attempt += 1;
    this.handlers.onReconnecting(delay);
    this.reconnectTimer = setTimeout(() => {
      this.reconnectTimer = null;
      if (this.closedByUser || this.removed) {
        return;
      }
      this.open();
    }, delay);
  }

  private rejectAll(message: string): void {
    for (const [, pending] of this.pending) {
      clearTimeout(pending.timer);
      pending.reject(new ApiError('network', message, 0));
    }
    this.pending.clear();
  }

  private clearReconnect(): void {
    if (this.reconnectTimer) {
      clearTimeout(this.reconnectTimer);
      this.reconnectTimer = null;
    }
  }

  private closeSocket(): void {
    if (!this.ws) {
      return;
    }
    const ws = this.ws;
    this.ws = null;
    ws.onopen = null;
    ws.onmessage = null;
    ws.onerror = null;
    ws.onclose = null;
    try {
      ws.close();
    } catch {
      // ignore
    }
  }
}
