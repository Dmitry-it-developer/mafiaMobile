import type { HistoryRecord } from '../types';

export type HistoryCache = {
  token: string;
  record: HistoryRecord | null;
};

export type LastHistoryLoadPlan = 'idle-clear' | 'skip' | 'fetch';

export function normalizePlayerName(raw?: string | null): string | null {
  const name = raw?.trim() ?? '';
  return name ? name : null;
}

export function pickLatestHistoryRecord(
  items: readonly HistoryRecord[] | null | undefined,
): HistoryRecord | null {
  return items?.[0] ?? null;
}

/** Newest-first list: only the latest record's name counts. No username fallback. */
export function nameFromLatestHistory(
  items: readonly Pick<HistoryRecord, 'name'>[] | null | undefined,
): string | null {
  return normalizePlayerName(items?.[0]?.name);
}

export function lastHistoryLoadPlan(input: {
  status: 'boot' | 'ready' | 'error';
  token: string | null;
  hasRoom: boolean;
}): LastHistoryLoadPlan {
  if (input.status !== 'ready' || !input.token) {
    return 'idle-clear';
  }
  if (input.hasRoom) {
    return 'skip';
  }
  return 'fetch';
}

/** Cached record is visible only for the current session token. */
export function lastHistoryForSession(
  cache: HistoryCache | null,
  token: string | null,
): HistoryRecord | null {
  if (!token || cache?.token !== token) {
    return null;
  }
  return cache.record;
}

export function historyCacheAfterResult(
  token: string,
  record: HistoryRecord | null,
): HistoryCache {
  return { token, record };
}

/** History API errors must not wipe a good cache for the same token. */
export function historyCacheAfterError(
  cache: HistoryCache | null,
  token: string,
): HistoryCache {
  if (cache?.token === token) {
    return cache;
  }
  return { token, record: null };
}
