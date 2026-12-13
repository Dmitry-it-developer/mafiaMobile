import { describe, expect, test } from '@jest/globals';

import type { PlayerView } from '../../../types';
import { allyPlayers, formatActorTargetLines, legalTargetPlayers, tablePlayers } from '../targets';

function player(over: Partial<PlayerView> & Pick<PlayerView, 'user_id' | 'name'>): PlayerView {
  return {
    is_owner: false,
    is_host: false,
    connected: true,
    status: 'alive',
    alive: true,
    role_confirmed: true,
    ...over,
  };
}

describe('legal target filtering', () => {
  const roster: PlayerView[] = [
    player({ user_id: 1, name: 'Хост', is_host: true, status: 'host', alive: false }),
    ...Array.from({ length: 12 }, (_, i) =>
      player({
        user_id: i + 2,
        name: `Игрок ${i + 2}`,
        role: i < 2 ? 'mafia' : i === 2 ? 'doctor' : 'civilian',
      }),
    ),
  ];

  test('keeps server target order and drops unknown ids', () => {
    expect(legalTargetPlayers(roster, [5, 99, 3, 12]).map((row) => row.user_id)).toEqual([5, 3, 12]);
    expect(legalTargetPlayers(roster, undefined)).toEqual([]);
    expect(legalTargetPlayers(roster, [])).toEqual([]);
  });

  test('12 seated players stay intact; host is not a table player', () => {
    const seated = tablePlayers(roster);
    expect(seated).toHaveLength(12);
    expect(seated.some((row) => row.is_host)).toBe(false);
  });

  test('allies are visible-role matches other than self', () => {
    const mafia = allyPlayers(roster, 2, 'mafia');
    expect(mafia.map((row) => row.user_id)).toEqual([3]);
    expect(allyPlayers(roster, 2, undefined)).toEqual([]);
  });

  test('formats host-only actor → target maps by name', () => {
    expect(formatActorTargetLines({ '3': 5, '4': 2 }, roster)).toEqual([
      'Игрок 3 → Игрок 5',
      'Игрок 4 → Игрок 2',
    ]);
    expect(formatActorTargetLines(undefined, roster)).toEqual([]);
  });
});
