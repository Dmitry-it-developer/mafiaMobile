import type { GameView, MeInfo, RoomInfo, Settings, State } from '../types';

const settings: Settings = {
  max_players: 8,
  mafia_count: 2,
  doctor_count: 1,
  night_seconds: 60,
  discussion_seconds: 180,
  vote_seconds: 60,
  revote_seconds: 30,
  reveal_role_on_death: false,
};

export function makeState(over: {
  room?: Partial<RoomInfo>;
  me?: Partial<MeInfo>;
  game?: Partial<GameView> | null;
  version?: number;
  server_time?: string;
}): State {
  const room: RoomInfo = {
    id: 1,
    code: 'K7Q2MX',
    owner_id: 12,
    owner_mode: 'player',
    status: 'lobby',
    settings,
    player_count: 5,
    can_start: true,
    can_rematch: false,
    ...over.room,
    version: over.version ?? over.room?.version ?? 1,
  };
  const me: MeInfo = {
    user_id: 15,
    name: 'Аня',
    is_owner: false,
    is_host: false,
    alive: true,
    role_confirmed: true,
    ...over.me,
  };
  const game =
    over.game === null
      ? undefined
      : over.game
        ? ({
            id: 41,
            status: 'active',
            phase: 'day',
            round: 1,
            phase_started_at: '2026-12-06T18:10:00Z',
            remaining_ms: 30_000,
            paused: false,
            started_at: '2026-12-06T18:00:00Z',
            log: [],
            acted_count: 0,
            ...over.game,
          } satisfies GameView)
        : undefined;
  return {
    room,
    me,
    players: [],
    game,
    server_time: over.server_time ?? '2026-12-06T18:10:00.000Z',
  };
}
