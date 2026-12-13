import type { Announcement, State } from '../types';

export type ScreenId =
  | 'boot'
  | 'home'
  | 'lobby'
  | 'role_reveal'
  | 'night'
  | 'day'
  | 'vote'
  | 'paused'
  | 'results';

export type ScreenRoute = {
  id: ScreenId;
  isHost: boolean;
  /** Night/vote outcomes are banners, never their own phase. */
  banner: Announcement | null;
};

export const SCREEN_LABELS: Record<ScreenId, string> = {
  boot: 'Загрузка',
  home: 'Главная',
  lobby: 'Лобби',
  role_reveal: 'Роль',
  night: 'Ночь',
  day: 'День',
  vote: 'Голосование',
  paused: 'Пауза',
  results: 'Итоги',
};

const BANNER_TYPES = new Set(['night_result', 'vote_result', 'revote']);

export function latestBanner(state: State | null): Announcement | null {
  const log = state?.game?.log;
  if (!log || log.length === 0) {
    return null;
  }
  for (let i = log.length - 1; i >= 0; i -= 1) {
    if (BANNER_TYPES.has(log[i].type)) {
      return log[i];
    }
  }
  return null;
}

export function routeScreen(input: {
  bootstrapping: boolean;
  state: State | null;
}): ScreenRoute {
  if (input.bootstrapping) {
    return { id: 'boot', isHost: false, banner: null };
  }
  const state = input.state;
  if (!state || state.room.status === 'closed') {
    return { id: 'home', isHost: false, banner: null };
  }

  const isHost = state.me.is_host;
  const banner = latestBanner(state);
  const game = state.game;

  if (state.room.status === 'lobby') {
    return { id: 'lobby', isHost, banner: null };
  }

  if (
    state.room.status === 'finished' ||
    game?.status === 'finished' ||
    game?.status === 'aborted' ||
    game?.phase === 'finished' ||
    game?.phase === 'aborted'
  ) {
    return { id: 'results', isHost, banner };
  }

  if (game?.paused) {
    return { id: 'paused', isHost, banner };
  }

  switch (game?.phase) {
    case 'role_reveal':
      return { id: 'role_reveal', isHost, banner };
    case 'night':
      return { id: 'night', isHost, banner };
    case 'day':
      return { id: 'day', isHost, banner };
    case 'vote':
    case 'revote':
      return { id: 'vote', isHost, banner };
    default:
      return { id: 'lobby', isHost, banner };
  }
}
