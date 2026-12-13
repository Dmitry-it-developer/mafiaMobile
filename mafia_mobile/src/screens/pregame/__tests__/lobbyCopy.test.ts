import { describe, expect, test } from '@jest/globals';

import type { PlayerView } from '../../../types';
import {
  canKick,
  capacityBadge,
  lobbySubtitle,
  playerCountLabel,
  roleSettingsLine,
} from '../lobbyCopy';

function player(over: Partial<PlayerView> & Pick<PlayerView, 'user_id' | 'name'>): PlayerView {
  return {
    is_owner: false,
    is_host: false,
    connected: true,
    status: 'in_lobby',
    alive: true,
    role_confirmed: false,
    ...over,
  };
}

describe('lobby copy', () => {
  test('owner vs player subtitle and host mode', () => {
    expect(lobbySubtitle(true, 'player')).toBe('Ожидаем игроков · Создатель-игрок');
    expect(lobbySubtitle(true, 'host')).toBe('Ожидаем игроков · Создатель-ведущий');
    expect(lobbySubtitle(false, 'player')).toBe('Ожидаем начала игры');
  });

  test('player count, capacity badge, role line', () => {
    expect(playerCountLabel(true, 5, 12)).toBe('Игроки  5/12');
    expect(playerCountLabel(false, 5, 12)).toBe('Участники  5/12');
    expect(capacityBadge(4)).toEqual({ label: 'НУЖНО 5', ready: false });
    expect(capacityBadge(5)).toEqual({ label: 'МИНИМУМ 5', ready: true });
    expect(roleSettingsLine(2, 1)).toBe('Настройки ролей: 2 мафии · 1 доктор');
  });

  test('owner can kick others, never self; 12-player roster is intact', () => {
    const roster: PlayerView[] = Array.from({ length: 12 }, (_, i) =>
      player({
        user_id: i + 1,
        name: `Игрок ${i + 1}`,
        is_owner: i === 0,
        connected: i !== 11,
      }),
    );
    expect(roster).toHaveLength(12);
    expect(canKick(true, roster[0]!, 1)).toBe(false);
    expect(canKick(true, roster[1]!, 1)).toBe(true);
    expect(canKick(false, roster[1]!, 2)).toBe(false);
    expect(roster.filter((p) => p.connected)).toHaveLength(11);
  });
});
