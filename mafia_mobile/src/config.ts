/**
 * REST base URL from EXPO_PUBLIC_API_URL.
 *
 * Local development:
 * - Android emulator talking to the host machine:  http://10.0.2.2:8080
 * - iOS simulator:                                 http://localhost:8080
 * - Physical device on the same LAN:               http://192.168.x.x:8080
 *   Phone and PC must share Wi-Fi. Allow TCP 8080 through the PC firewall.
 *
 * Expo loads EXPO_PUBLIC_* at bundle time. Example:
 *   EXPO_PUBLIC_API_URL=http://10.0.2.2:8080 npx expo start
 * or a project `.env` file with the same key.
 *
 * WebSocket URL is derived from this HTTP(S) origin: http→ws, https→wss,
 * always ending at /api/v1/ws.
 */

const DEFAULT_API_URL = 'http://localhost:8080';
const WS_PATH = '/api/v1/ws';

export function normalizeApiUrl(raw: string): string {
  const trimmed = raw.trim();
  if (!trimmed) {
    return DEFAULT_API_URL;
  }
  return trimmed.replace(/\/+$/, '');
}

export function deriveWsUrl(apiUrl: string): string {
  const base = normalizeApiUrl(apiUrl);
  let ws = base;
  if (/^https:\/\//i.test(ws)) {
    ws = 'wss://' + ws.slice('https://'.length);
  } else if (/^http:\/\//i.test(ws)) {
    ws = 'ws://' + ws.slice('http://'.length);
  } else if (!/^wss?:\/\//i.test(ws)) {
    ws = 'ws://' + ws;
  }

  const noSlash = ws.replace(/\/+$/, '');
  if (noSlash.endsWith(WS_PATH)) {
    return noSlash;
  }
  if (noSlash.endsWith('/api/v1')) {
    return `${noSlash}/ws`;
  }
  return `${noSlash}${WS_PATH}`;
}

export const API_URL = normalizeApiUrl(
  process.env.EXPO_PUBLIC_API_URL ?? DEFAULT_API_URL,
);

export const WS_URL = deriveWsUrl(API_URL);

export const ACK_TIMEOUT_MS = 10_000;
export const RECONNECT_MIN_MS = 1_000;
export const RECONNECT_MAX_MS = 10_000;

/** Exponential backoff: 1s, 2s, 4s, 8s, then capped at 10s. */
export function reconnectDelayMs(attempt: number): number {
  const exp = RECONNECT_MIN_MS * 2 ** Math.max(0, attempt);
  return Math.min(RECONNECT_MAX_MS, exp);
}
