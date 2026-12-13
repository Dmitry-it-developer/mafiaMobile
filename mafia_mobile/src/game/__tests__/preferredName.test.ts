import { describe, expect, test } from '@jest/globals';

import type { HistoryRecord } from '../../types';
import {
  historyCacheAfterError,
  historyCacheAfterResult,
  lastHistoryForSession,
  lastHistoryLoadPlan,
  nameFromLatestHistory,
  normalizePlayerName,
  pickLatestHistoryRecord,
} from '../preferredName';

const record = (over: Partial<HistoryRecord> = {}): HistoryRecord => ({
  game_id: 41,
  user_id: 12,
  room_code: 'K7Q2MX',
  name: 'Олег',
  role: 'civilian',
  result: 'win',
  winner: 'town',
  status: 'finished',
  rounds: 3,
  started_at: '2026-12-06T18:00:00Z',
  ended_at: '2026-12-07T18:00:00Z',
  duration_seconds: 1680,
  roster: [],
  ...over,
});

describe('normalizePlayerName', () => {
  test('trims and rejects empty or whitespace', () => {
    expect(normalizePlayerName('  Олег  ')).toBe('Олег');
    expect(normalizePlayerName('')).toBeNull();
    expect(normalizePlayerName('   ')).toBeNull();
    expect(normalizePlayerName(undefined)).toBeNull();
    expect(normalizePlayerName(null)).toBeNull();
  });
});

describe('name from latest history', () => {
  test('uses the first record of a newest-first list', () => {
    expect(nameFromLatestHistory([record({ name: 'Олег' }), record({ name: 'Анна' })])).toBe(
      'Олег',
    );
    expect(pickLatestHistoryRecord([record({ game_id: 9 }), record({ game_id: 1 })])?.game_id).toBe(
      9,
    );
  });

  test('does not fall back to an older name or username', () => {
    expect(nameFromLatestHistory([record({ name: '' }), record({ name: 'Анна' })])).toBeNull();
    expect(nameFromLatestHistory([record({ name: '   ' })])).toBeNull();
    expect(nameFromLatestHistory([])).toBeNull();
    expect(nameFromLatestHistory(undefined)).toBeNull();
    expect(nameFromLatestHistory(null)).toBeNull();
  });
});

describe('last history load plan and session cache', () => {
  test('fetches only after a ready guest session with no room', () => {
    expect(lastHistoryLoadPlan({ status: 'boot', token: 't', hasRoom: false })).toBe('idle-clear');
    expect(lastHistoryLoadPlan({ status: 'error', token: null, hasRoom: false })).toBe(
      'idle-clear',
    );
    expect(lastHistoryLoadPlan({ status: 'ready', token: null, hasRoom: false })).toBe(
      'idle-clear',
    );
    expect(lastHistoryLoadPlan({ status: 'ready', token: 't', hasRoom: true })).toBe('skip');
    expect(lastHistoryLoadPlan({ status: 'ready', token: 't', hasRoom: false })).toBe('fetch');
  });

  test('hides cache when the session token changes or is missing', () => {
    const cache = historyCacheAfterResult('token-a', record({ name: 'Олег' }));
    expect(lastHistoryForSession(cache, 'token-a')?.name).toBe('Олег');
    expect(lastHistoryForSession(cache, 'token-b')).toBeNull();
    expect(lastHistoryForSession(cache, null)).toBeNull();
    expect(lastHistoryForSession(null, 'token-a')).toBeNull();
  });

  test('history API errors keep the same-token cache and do not invent a name', () => {
    const cache = historyCacheAfterResult('token-a', record({ name: 'Олег' }));
    expect(historyCacheAfterError(cache, 'token-a')).toBe(cache);
    expect(historyCacheAfterError(null, 'token-a')).toEqual({ token: 'token-a', record: null });
    expect(historyCacheAfterError(cache, 'token-b')).toEqual({ token: 'token-b', record: null });
  });
});
