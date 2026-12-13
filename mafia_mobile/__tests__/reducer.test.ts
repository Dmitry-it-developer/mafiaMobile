import { describe, expect, test } from '@jest/globals';

import { gameReducer, initialGameStore } from '../src/game/reducer';
import { makeState } from '../src/game/testFixtures';

describe('gameReducer stale state', () => {
  const user = {
    id: 15,
    username: '',
    is_guest: true,
    created_at: '2026-12-06T12:00:00Z',
  };

  const ready = gameReducer(initialGameStore, {
    type: 'BOOTSTRAP_OK',
    token: 't',
    user,
    room: makeState({ version: 10, room: { status: 'playing' }, game: { phase: 'night' } }),
  });

  test('replaces when version is newer', () => {
    const next = makeState({
      version: 11,
      room: { status: 'playing' },
      game: { phase: 'day', remaining_ms: 180000 },
    });
    const out = gameReducer(ready, { type: 'REPLACE_STATE', state: next });
    expect(out.state).toBe(next);
    expect(out.state?.game?.phase).toBe('day');
  });

  test('rejects equal and older versions for the same room', () => {
    const same = makeState({
      version: 10,
      room: { status: 'playing' },
      game: { phase: 'day' },
    });
    expect(gameReducer(ready, { type: 'REPLACE_STATE', state: same })).toBe(ready);

    const older = makeState({
      version: 9,
      room: { status: 'playing' },
      game: { phase: 'day' },
    });
    expect(gameReducer(ready, { type: 'REPLACE_STATE', state: older })).toBe(ready);
    expect(ready.state?.game?.phase).toBe('night');
  });

  test('replaces entirely instead of merging fields', () => {
    const next = makeState({
      version: 12,
      room: { status: 'playing', player_count: 7 },
      game: { phase: 'vote', mafia_targets: undefined, log: [] },
      me: { hint: 'Проголосуйте' },
    });
    const out = gameReducer(ready, { type: 'REPLACE_STATE', state: next });
    expect(out.state).toEqual(next);
    expect(out.state?.room.player_count).toBe(7);
    expect(out.state?.me.hint).toBe('Проголосуйте');
  });

  test('accepts a different room code even with a lower version', () => {
    const other = makeState({
      version: 1,
      room: { code: 'OTHER1', status: 'lobby' },
      game: null,
    });
    const out = gameReducer(ready, { type: 'REPLACE_STATE', state: other });
    expect(out.state?.room.code).toBe('OTHER1');
  });
});
