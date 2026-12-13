import { describe, expect, test } from '@jest/globals';

import { routeScreen } from '../src/game/route';
import { makeState } from '../src/game/testFixtures';

describe('routeScreen', () => {
  test('bootstraps to boot regardless of leftover state', () => {
    const route = routeScreen({
      bootstrapping: true,
      state: makeState({ room: { status: 'lobby' } }),
    });
    expect(route.id).toBe('boot');
    expect(route.isHost).toBe(false);
  });

  test('home when there is no room', () => {
    expect(routeScreen({ bootstrapping: false, state: null }).id).toBe('home');
  });

  test('lobby from room.status', () => {
    const route = routeScreen({
      bootstrapping: false,
      state: makeState({ room: { status: 'lobby' }, me: { is_host: true } }),
    });
    expect(route.id).toBe('lobby');
    expect(route.isHost).toBe(true);
  });

  test('paused takes the screen while the game is active', () => {
    const route = routeScreen({
      bootstrapping: false,
      state: makeState({
        room: { status: 'playing' },
        game: { phase: 'night', paused: true, pause_reason: 'player_disconnected' },
        me: { is_host: true },
      }),
    });
    expect(route.id).toBe('paused');
    expect(route.isHost).toBe(true);
  });

  test('maps phases and treats night/vote results as banners', () => {
    const nightResult = {
      round: 1,
      type: 'night_result' as const,
      text: 'Этой ночью выбыл(а) Вика',
      at: '2026-12-06T18:01:00Z',
    };
    const day = routeScreen({
      bootstrapping: false,
      state: makeState({
        room: { status: 'playing' },
        game: { phase: 'day', paused: false, log: [nightResult] },
      }),
    });
    expect(day.id).toBe('day');
    expect(day.banner?.type).toBe('night_result');

    expect(
      routeScreen({
        bootstrapping: false,
        state: makeState({ room: { status: 'playing' }, game: { phase: 'role_reveal' } }),
      }).id,
    ).toBe('role_reveal');
    expect(
      routeScreen({
        bootstrapping: false,
        state: makeState({ room: { status: 'playing' }, game: { phase: 'night' } }),
      }).id,
    ).toBe('night');
    expect(
      routeScreen({
        bootstrapping: false,
        state: makeState({ room: { status: 'playing' }, game: { phase: 'vote' } }),
      }).id,
    ).toBe('vote');
    expect(
      routeScreen({
        bootstrapping: false,
        state: makeState({ room: { status: 'playing' }, game: { phase: 'revote' } }),
      }).id,
    ).toBe('vote');
  });

  test('finished and aborted go to results', () => {
    expect(
      routeScreen({
        bootstrapping: false,
        state: makeState({
          room: { status: 'finished' },
          game: { status: 'finished', phase: 'finished' },
        }),
      }).id,
    ).toBe('results');
    expect(
      routeScreen({
        bootstrapping: false,
        state: makeState({
          room: { status: 'playing' },
          game: { status: 'aborted', phase: 'aborted' },
        }),
      }).id,
    ).toBe('results');
  });
});
