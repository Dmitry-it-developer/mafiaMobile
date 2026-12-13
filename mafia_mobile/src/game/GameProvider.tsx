import { createContext, useContext, useEffect, useReducer, useRef, useState, type ReactNode } from 'react';

import { ApiClient } from '../api/client';
import { ApiError } from '../api/errors';
import { asSessionError, bootstrapSession } from '../session/bootstrap';
import type {
  CreateRoomRequest,
  HistoryListResponse,
  HistoryRecord,
  SettingsPatch,
  State,
  WsCommandType,
} from '../types';
import { RoomSocket } from '../ws/client';
import { isLegalTarget, wsCommandForAction } from './commands';
import {
  historyCacheAfterError,
  historyCacheAfterResult,
  lastHistoryForSession,
  lastHistoryLoadPlan,
  normalizePlayerName,
  pickLatestHistoryRecord,
  type HistoryCache,
} from './preferredName';
import { gameReducer, initialGameStore, type GameStore } from './reducer';
import { routeScreen, SCREEN_LABELS, type ScreenRoute } from './route';
import { deriveRemainingMs } from './timer';

export type GameContextValue = {
  store: GameStore;
  lastHistory: HistoryRecord | null;
  preferredName: string | null;
  screen: ScreenRoute;
  remainingMs: (nowMs?: number) => number;
  createRoom: (input: CreateRoomRequest) => Promise<State>;
  joinRoom: (code: string, name: string) => Promise<State>;
  updateRoom: (patch: SettingsPatch) => Promise<State>;
  rename: (name: string) => Promise<State>;
  leaveRoom: () => Promise<void>;
  kickMember: (userId: number) => Promise<State>;
  startGame: () => Promise<State>;
  confirmRole: () => Promise<void>;
  nightAction: (targetId: number) => Promise<void>;
  vote: (targetId: number) => Promise<void>;
  endPhase: () => Promise<void>;
  pause: () => Promise<void>;
  resume: () => Promise<void>;
  finishGame: () => Promise<void>;
  listHistory: (limit?: number, offset?: number) => Promise<HistoryListResponse>;
  getHistory: (gameId: number) => Promise<HistoryRecord>;
  dismissRemoval: () => void;
  dismissError: () => void;
  retryConnection: () => void;
  exitToHome: () => void;
  retryBootstrap: () => void;
};

const GameContext = createContext<GameContextValue | null>(null);

function requireCode(state: State | null): string {
  const code = state?.room.code;
  if (!code) {
    throw new ApiError('room_not_found', 'Вы не в комнате', 404);
  }
  return code;
}

export function GameProvider({ children }: { children: ReactNode }) {
  const [store, dispatch] = useReducer(gameReducer, initialGameStore);
  const [api] = useState(() => new ApiClient());
  const [historyCache, setHistoryCache] = useState<HistoryCache | null>(null);
  const socketRef = useRef<RoomSocket | null>(null);
  const connectedKeyRef = useRef<string | null>(null);
  const hasRoom = store.state != null;
  const lastHistory = lastHistoryForSession(historyCache, store.token);
  const preferredName = normalizePlayerName(lastHistory?.name);

  const boot = () => {
    dispatch({ type: 'SET_ERROR', error: null });
    bootstrapSession(api)
      .then((session) => {
        dispatch({
          type: 'BOOTSTRAP_OK',
          token: session.token,
          user: session.user,
          room: session.room,
        });
      })
      .catch((err: unknown) => {
        const apiErr = asSessionError(err);
        dispatch({
          type: 'BOOTSTRAP_ERR',
          error: { code: apiErr.code, message: apiErr.message, field: apiErr.field },
        });
      });
  };

  useEffect(() => {
    boot();
    // First mount only: session restore.
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, []);

  useEffect(() => {
    const socket = new RoomSocket({
      onState: (state) => dispatch({ type: 'REPLACE_STATE', state }),
      onRemoval: (event) => {
        connectedKeyRef.current = null;
        dispatch({ type: 'REMOVAL', event });
      },
      onOpen: () => dispatch({ type: 'CONNECTION', connection: 'open' }),
      onClose: (reason) => {
        dispatch({
          type: 'CONNECTION',
          connection: reason === 'error' ? 'reconnecting' : 'closed',
        });
      },
      onReconnecting: () => dispatch({ type: 'CONNECTION', connection: 'reconnecting' }),
    });
    socketRef.current = socket;
    return () => {
      socket.disconnect();
      socketRef.current = null;
      connectedKeyRef.current = null;
    };
  }, []);

  useEffect(() => {
    const plan = lastHistoryLoadPlan({
      status: store.status,
      token: store.token,
      hasRoom,
    });
    if (plan !== 'fetch' || !store.token) {
      return;
    }
    const token = store.token;
    let cancelled = false;
    api
      .listHistory(1, 0)
      .then((res) => {
        if (!cancelled) {
          setHistoryCache(historyCacheAfterResult(token, pickLatestHistoryRecord(res.items)));
        }
      })
      .catch(() => {
        if (!cancelled) {
          setHistoryCache((prev) => historyCacheAfterError(prev, token));
        }
      });
    return () => {
      cancelled = true;
    };
  }, [api, store.status, store.token, hasRoom]);

  useEffect(() => {
    if (store.status !== 'ready' || !store.token) {
      return;
    }
    const code = store.state?.room.code;
    const socket = socketRef.current;
    if (!code) {
      if (connectedKeyRef.current) {
        socket?.disconnect();
        connectedKeyRef.current = null;
      }
      return;
    }
    const key = `${store.token}:${code}`;
    if (connectedKeyRef.current === key) {
      return;
    }
    connectedKeyRef.current = key;
    dispatch({ type: 'CONNECTION', connection: 'connecting' });
    socket?.connect(store.token, code);
  }, [store.status, store.token, store.state?.room.code]);

  const fail = (err: unknown): never => {
    const apiErr = asSessionError(err);
    dispatch({
      type: 'SET_ERROR',
      error: { code: apiErr.code, message: apiErr.message, field: apiErr.field },
    });
    throw apiErr;
  };

  const runRestState = async (fn: () => Promise<State>): Promise<State> => {
    dispatch({ type: 'PENDING', pending: true });
    dispatch({ type: 'SET_ERROR', error: null });
    try {
      const state = await fn();
      dispatch({ type: 'REPLACE_STATE', state });
      return state;
    } catch (err) {
      return fail(err);
    } finally {
      dispatch({ type: 'PENDING', pending: false });
    }
  };

  const runWs = async (type: WsCommandType, payload?: Record<string, unknown>) => {
    dispatch({ type: 'PENDING', pending: true });
    dispatch({ type: 'SET_ERROR', error: null });
    try {
      const socket = socketRef.current;
      if (!socket) {
        throw new ApiError('network', 'Нет соединения с комнатой', 0);
      }
      const ack = await socket.send(type, payload);
      if (!ack.ok) {
        throw new ApiError(
          ack.error?.code ?? 'internal',
          ack.error?.message ?? 'Команда отклонена',
          0,
          ack.error?.field,
        );
      }
    } catch (err) {
      fail(err);
    } finally {
      dispatch({ type: 'PENDING', pending: false });
    }
  };

  const createRoom = (input: CreateRoomRequest) => runRestState(() => api.createRoom(input));
  const joinRoom = (code: string, name: string) =>
    runRestState(() => api.joinRoom(code, { name }));
  const updateRoom = (patch: SettingsPatch) =>
    runRestState(() => api.updateRoom(requireCode(store.state), patch));
  const rename = (name: string) =>
    runRestState(() => api.renameInRoom(requireCode(store.state), name));

  const leaveRoom = async () => {
    const code = requireCode(store.state);
    dispatch({ type: 'PENDING', pending: true });
    try {
      await api.leaveRoom(code);
      connectedKeyRef.current = null;
      socketRef.current?.disconnect();
      dispatch({ type: 'CLEAR_ROOM' });
    } catch (err) {
      fail(err);
    } finally {
      dispatch({ type: 'PENDING', pending: false });
    }
  };

  const kickMember = (userId: number) =>
    runRestState(() => api.kickMember(requireCode(store.state), userId));
  const startGame = () => runRestState(() => api.startGame(requireCode(store.state)));
  const confirmRole = () => runWs('confirm_role');

  const nightAction = async (targetId: number) => {
    const action = store.state?.me.action;
    if (!action || (action.type !== 'night_kill' && action.type !== 'heal')) {
      return fail(new ApiError('no_action', 'Сейчас нельзя ходить ночью', 0));
    }
    if (!isLegalTarget(action.targets, targetId)) {
      return fail(new ApiError('invalid_target', 'Недопустимая цель', 0));
    }
    await runWs(wsCommandForAction(action.type), { target_id: targetId });
  };

  const vote = async (targetId: number) => {
    const action = store.state?.me.action;
    if (!action || action.type !== 'vote') {
      return fail(new ApiError('no_action', 'Сейчас нельзя голосовать', 0));
    }
    if (!isLegalTarget(action.targets, targetId)) {
      return fail(new ApiError('invalid_target', 'Недопустимая цель', 0));
    }
    await runWs(wsCommandForAction(action.type), { target_id: targetId });
  };

  const endPhase = () => runWs('end_phase');
  const pause = () => runWs('pause');
  const resume = () => runWs('resume');
  const finishGame = () => runWs('finish_game', { confirm: true });
  const listHistory = (limit?: number, offset?: number) => api.listHistory(limit, offset);
  const getHistory = (gameId: number) => api.getHistory(gameId);
  const dismissRemoval = () => dispatch({ type: 'DISMISS_REMOVAL' });
  const dismissError = () => dispatch({ type: 'SET_ERROR', error: null });
  const retryConnection = () => {
    const token = store.token;
    const code = store.state?.room.code;
    const socket = socketRef.current;
    if (!token || !code || !socket) {
      boot();
      return;
    }
    const key = `${token}:${code}`;
    connectedKeyRef.current = key;
    dispatch({ type: 'CONNECTION', connection: 'connecting' });
    socket.connect(token, code);
  };
  const exitToHome = () => {
    connectedKeyRef.current = null;
    socketRef.current?.disconnect();
    dispatch({ type: 'CLEAR_ROOM' });
  };

  const remainingMs = (nowMs: number = Date.now()) => {
    const game = store.state?.game;
    if (!game || !store.state) {
      return 0;
    }
    return deriveRemainingMs({
      remainingMs: game.remaining_ms,
      serverTime: store.state.server_time,
      paused: game.paused,
      nowMs,
    });
  };

  const screen = routeScreen({
    bootstrapping: store.status === 'boot',
    state: store.state,
  });

  const value: GameContextValue = {
    store,
    lastHistory,
    preferredName,
    screen,
    remainingMs,
    createRoom,
    joinRoom,
    updateRoom,
    rename,
    leaveRoom,
    kickMember,
    startGame,
    confirmRole,
    nightAction,
    vote,
    endPhase,
    pause,
    resume,
    finishGame,
    listHistory,
    getHistory,
    dismissRemoval,
    dismissError,
    retryConnection,
    exitToHome,
    retryBootstrap: boot,
  };

  return <GameContext.Provider value={value}>{children}</GameContext.Provider>;
}

export function useGame(): GameContextValue {
  const ctx = useContext(GameContext);
  if (!ctx) {
    throw new Error('useGame must be used within GameProvider');
  }
  return ctx;
}

export { SCREEN_LABELS };
