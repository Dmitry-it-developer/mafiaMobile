import type { RemovalEvent } from '../ws/client';
import type { ApiErrorBody, ConnectionStatus, State, User } from '../types';

export type GameStore = {
  status: 'boot' | 'ready' | 'error';
  token: string | null;
  user: User | null;
  /** Last confirmed server state. Replace, never merge. */
  state: State | null;
  connection: ConnectionStatus;
  lastRemoval: RemovalEvent | null;
  error: ApiErrorBody | null;
  pendingCommand: boolean;
};

export const initialGameStore: GameStore = {
  status: 'boot',
  token: null,
  user: null,
  state: null,
  connection: 'idle',
  lastRemoval: null,
  error: null,
  pendingCommand: false,
};

export type GameAction =
  | { type: 'BOOTSTRAP_OK'; token: string; user: User; room: State | null }
  | { type: 'BOOTSTRAP_ERR'; error: ApiErrorBody }
  | { type: 'REPLACE_STATE'; state: State }
  | { type: 'CLEAR_ROOM' }
  | { type: 'REMOVAL'; event: RemovalEvent }
  | { type: 'DISMISS_REMOVAL' }
  | { type: 'CONNECTION'; connection: ConnectionStatus }
  | { type: 'SET_ERROR'; error: ApiErrorBody | null }
  | { type: 'PENDING'; pending: boolean };

function isStale(current: State | null, incoming: State): boolean {
  if (!current) {
    return false;
  }
  if (current.room.code !== incoming.room.code) {
    return false;
  }
  return incoming.room.version <= current.room.version;
}

export function gameReducer(store: GameStore, action: GameAction): GameStore {
  switch (action.type) {
    case 'BOOTSTRAP_OK':
      return {
        ...store,
        status: 'ready',
        token: action.token,
        user: action.user,
        state: action.room,
        error: null,
        lastRemoval: null,
        connection: action.room ? 'connecting' : 'idle',
      };
    case 'BOOTSTRAP_ERR':
      return {
        ...store,
        status: 'error',
        error: action.error,
      };
    case 'REPLACE_STATE':
      if (isStale(store.state, action.state)) {
        return store;
      }
      return {
        ...store,
        state: action.state,
        error: null,
      };
    case 'CLEAR_ROOM':
      return {
        ...store,
        state: null,
        connection: 'closed',
        pendingCommand: false,
      };
    case 'REMOVAL':
      return {
        ...store,
        state: null,
        connection: 'closed',
        lastRemoval: action.event,
        pendingCommand: false,
      };
    case 'DISMISS_REMOVAL':
      return { ...store, lastRemoval: null };
    case 'CONNECTION':
      return { ...store, connection: action.connection };
    case 'SET_ERROR':
      return { ...store, error: action.error };
    case 'PENDING':
      return { ...store, pendingCommand: action.pending };
    default:
      return store;
  }
}
