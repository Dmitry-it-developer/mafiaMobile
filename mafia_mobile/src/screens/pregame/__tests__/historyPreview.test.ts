import { describe, expect, test } from '@jest/globals';

import type { HistoryRecord } from '../../../types';
import {
  formatDuration,
  formatLastGame,
  formatRelativeDay,
  LAST_GAME_CARD_OFFSET,
  LAST_GAME_CHROME,
  LAST_GAME_PAD,
  pluralRu,
} from '../historyPreview';

const base: HistoryRecord = {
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
};

describe('history preview', () => {
  test('keeps last-game offset on chrome, not inner pad', () => {
    expect(LAST_GAME_CARD_OFFSET).toBe(32);
    expect(LAST_GAME_CHROME.marginTop).toBe(32);
    expect(LAST_GAME_PAD).not.toHaveProperty('marginTop');
    expect(LAST_GAME_PAD.paddingVertical).toBe(16);
  });

  test('formats last game card for a town win', () => {
    const now = Date.parse('2026-12-08T12:00:00+07:00');
    const preview = formatLastGame(base, now);
    expect(preview.title).toBe('Мирные победили');
    expect(preview.badge).toBe('ПОБЕДА');
    expect(preview.badgeTone).toBe('success');
    expect(preview.meta).toContain('Мирный житель');
    expect(preview.meta).toContain('28 минут');
  });

  test('aborted host game', () => {
    const preview = formatLastGame({
      ...base,
      result: 'aborted',
      status: 'aborted',
      winner: undefined,
      role: undefined,
    });
    expect(preview.title).toBe('Партия прервана');
    expect(preview.badge).toBe('ПРЕРВАНА');
  });

  test('relative day and Russian plural', () => {
    const now = Date.parse('2026-12-08T12:00:00+07:00');
    expect(formatRelativeDay('2026-12-08T01:00:00+07:00', now)).toBe('Сегодня');
    expect(formatRelativeDay('2026-12-07T18:00:00+07:00', now)).toBe('Вчера');
    expect(pluralRu(1, 'минута', 'минуты', 'минут')).toBe('минута');
    expect(pluralRu(2, 'минута', 'минуты', 'минут')).toBe('минуты');
    expect(pluralRu(5, 'минута', 'минуты', 'минут')).toBe('минут');
    expect(formatDuration(60)).toBe('1 минута');
  });
});
