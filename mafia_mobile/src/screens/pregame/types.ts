/**
 * Public navigation contracts for pregame screens.
 *
 * Room/session data always comes from `useGame()` (store + actions).
 * These callbacks are only for local stack navigation that the shell owns
 * (home ↔ create/join). Lobby does not accept a local room snapshot.
 */
import type { ApiErrorBody } from '../../types';

/** Splash while `store.status === 'boot'` (SVG 01). */
export type LoadingScreenProps = {
  /** Defaults to `retryBootstrap` from GameProvider. */
  onRetry?: () => void;
};

/**
 * Landing (SVG 02). Create/join/history are local routes — this screen
 * does not create a room itself.
 */
export type HomeScreenProps = {
  onCreate: () => void;
  onJoin: () => void;
  onHistory?: () => void;
};

/** Create-room form (SVG 03 + full TZ settings). */
export type CreateRoomScreenProps = {
  onBack: () => void;
};

/** Join by 6-character code (SVG 04). */
export type JoinRoomScreenProps = {
  onBack: () => void;
  initialCode?: string;
  onValidationError?: (error: ApiErrorBody, enteredCode: string) => void;
};

/**
 * Owner and player lobby (SVG 05/06) in one screen.
 * Reads `store.state`; do not pass a local room copy.
 */
export type LobbyScreenProps = {
  /** Optional hook after a successful leave. Routing follows `store.state`. */
  onLeft?: () => void;
};
