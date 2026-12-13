/**
 * MVP API shapes matching go_mafia/docs/API.md, internal/game/view.go
 * and internal/httpapi/ws.go.
 *
 * Go JSON notes:
 * - time.Time is RFC 3339 UTC string
 * - omitempty fields are optional
 * - map[int64]int64 becomes a JSON object with string keys
 * - personalized State never includes secrets the viewer must not see
 *
 * Intentionally omitted from the client surface (not from JSON we may receive):
 * login/register/upgrade, profile, stats, rematch, suspicions UI, TTS, balance.
 * HostDetail.saved is not typed: it would leak whether the doctor saved.
 */

export type Role = 'mafia' | 'doctor' | 'civilian';
export type Side = 'mafia' | 'town';
export type OwnerMode = 'player' | 'host';
export type RoomStatus = 'lobby' | 'playing' | 'finished' | 'closed';
export type Phase =
  | 'role_reveal'
  | 'night'
  | 'day'
  | 'vote'
  | 'revote'
  | 'finished'
  | 'aborted';
export type GameStatus = 'active' | 'finished' | 'aborted';
export type PauseReason = 'manual' | 'owner_disconnected' | 'player_disconnected';
export type PlayerStatus = 'in_lobby' | 'alive' | 'eliminated' | 'host';
export type PersonalResult = 'win' | 'lose' | 'aborted' | 'host';
export type ActionType = 'confirm_role' | 'night_kill' | 'heal' | 'vote';
export type AnnouncementType =
  | 'night_result'
  | 'vote_result'
  | 'revote'
  | 'game_over'
  | 'game_aborted';
export type HistoryResult = PersonalResult;
export type ErrorField =
  | 'name'
  | 'username'
  | 'password'
  | 'max_players'
  | 'mafia_count'
  | 'doctor_count'
  | 'players'
  | 'night_seconds'
  | 'discussion_seconds'
  | 'vote_seconds'
  | 'revote_seconds'
  | string;

/** JSON object for Go map[int64]int64 (keys are always strings). */
export type IdMap = Record<string, number>;

export type ApiErrorBody = {
  code: string;
  message: string;
  field?: string;
};

export type ErrorEnvelope = {
  error: ApiErrorBody;
};

export type User = {
  id: number;
  username: string;
  is_guest?: boolean;
  created_at: string;
};

export type AuthResponse = {
  token: string;
  expires_at: string;
  user: User;
};

export type Settings = {
  max_players: number;
  mafia_count: number;
  doctor_count: number;
  night_seconds: number;
  discussion_seconds: number;
  vote_seconds: number;
  revote_seconds: number;
  reveal_role_on_death: boolean;
};

export type SettingsPatch = {
  max_players?: number;
  mafia_count?: number;
  doctor_count?: number;
  night_seconds?: number;
  discussion_seconds?: number;
  vote_seconds?: number;
  revote_seconds?: number;
  reveal_role_on_death?: boolean;
  owner_mode?: OwnerMode;
};

export type CreateRoomRequest = {
  name: string;
  mode?: OwnerMode;
  max_players?: number;
  settings?: SettingsPatch;
};

export type JoinRoomRequest = {
  name: string;
};

export type RenameRequest = {
  name: string;
};

export type Action = {
  type: ActionType;
  targets?: number[];
  selected?: number;
  done: boolean;
};

export type MeInfo = {
  user_id: number;
  name: string;
  is_owner: boolean;
  is_host: boolean;
  role?: Role;
  role_title?: string;
  role_description?: string;
  alive: boolean;
  role_confirmed: boolean;
  action?: Action;
  hint?: string;
  result?: PersonalResult;
};

export type PlayerView = {
  user_id: number;
  name: string;
  is_owner: boolean;
  is_host: boolean;
  connected: boolean;
  status: PlayerStatus;
  alive: boolean;
  role?: Role;
  role_confirmed: boolean;
  eliminated_round?: number;
  eliminated_cause?: 'night' | 'vote' | string;
};

export type TallyEntry = {
  user_id: number;
  votes: number;
};

/**
 * Host-only phase detail. `saved` is deliberately not modeled so UI never
 * shows the doctor-save leak to players.
 */
export type HostDetail = {
  mafia_targets?: IdMap;
  heals?: IdMap;
  votes?: IdMap;
  mafia_choice?: number;
};

export type Announcement = {
  round: number;
  type: AnnouncementType;
  text: string;
  eliminated_id?: number;
  revealed_role?: Role;
  tally?: TallyEntry[];
  candidates?: number[];
  winner?: Side;
  at: string;
  detail?: HostDetail;
};

export type GameView = {
  id: number;
  status: GameStatus;
  phase: Phase;
  round: number;
  phase_started_at: string;
  phase_ends_at?: string;
  remaining_ms: number;
  paused: boolean;
  pause_reason?: PauseReason;
  revote_candidates?: number[];
  winner?: Side;
  started_at: string;
  ended_at?: string;
  log: Announcement[];
  mafia_targets?: IdMap;
  heals?: IdMap;
  votes?: IdMap;
  narration?: string;
  acted_count: number;
};

export type RoomInfo = {
  id: number;
  code: string;
  owner_id: number;
  owner_mode: OwnerMode;
  status: RoomStatus;
  settings: Settings;
  version: number;
  player_count: number;
  can_start: boolean;
  can_rematch: boolean;
  invite_url?: string;
  start_error?: ApiErrorBody;
};

/** Personalized room state. Always replace locally; never merge. */
export type State = {
  room: RoomInfo;
  me: MeInfo;
  players: PlayerView[];
  game?: GameView;
  server_time: string;
};

export type ActiveRoomResponse = {
  room: State | null;
};

export type RosterEntry = {
  user_id: number;
  name: string;
  role?: Role;
  is_host: boolean;
  alive: boolean;
  eliminated_round?: number;
  eliminated_cause?: string;
};

export type HistoryRecord = {
  game_id: number;
  user_id: number;
  room_code: string;
  name: string;
  role?: Role;
  result: HistoryResult;
  winner?: Side;
  status: GameStatus;
  rounds: number;
  started_at: string;
  ended_at: string;
  duration_seconds: number;
  roster: RosterEntry[];
};

export type HistoryListResponse = {
  items: HistoryRecord[];
  total: number;
  limit: number;
  offset: number;
  notice?: string;
};

export type WsCommandType =
  | 'update_settings'
  | 'rename'
  | 'kick'
  | 'leave'
  | 'start_game'
  | 'confirm_role'
  | 'night_action'
  | 'vote'
  | 'end_phase'
  | 'pause'
  | 'resume'
  | 'finish_game'
  | 'sync'
  | 'ping';

export type WsClientCommand = {
  id: string;
  type: WsCommandType;
  payload?: Record<string, unknown>;
};

export type TargetPayload = {
  target_id: number;
};

export type KickPayload = {
  user_id: number;
};

export type FinishGamePayload = {
  confirm: true;
};

export type WsServerType = 'state' | 'ack' | 'kicked' | 'left' | 'room_closed' | 'pong' | 'error';

export type RemovalEventType = 'kicked' | 'left' | 'room_closed';

export type RemovalPayload = {
  room_code: string;
  message: string;
};

export type WsEnvelope = {
  type: WsServerType | string;
  id?: string;
  ok?: boolean;
  error?: ApiErrorBody;
  payload?: unknown;
};

export type AckResult = {
  id: string;
  ok: boolean;
  error?: ApiErrorBody;
};

export type ConnectionStatus = 'idle' | 'connecting' | 'open' | 'reconnecting' | 'closed';
