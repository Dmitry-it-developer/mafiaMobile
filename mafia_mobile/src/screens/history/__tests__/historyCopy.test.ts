import { describe, expect, test } from '@jest/globals';

import type { HistoryRecord, RosterEntry } from '../../../types';
import {
  canLoadMore,
  formatDuration,
  formatHistoryDate,
  formatRole,
  historyDetailHeroTitle,
  HISTORY_LIST_AFTER_HEADER,
  HISTORY_LIST_CHROME,
  HISTORY_LIST_PAD,
  HISTORY_NOTICE_OFFSET,
  historyListMeta,
  historyNotice,
  historyResultBadge,
  mapHistoryCard,
  mapHistoryDetail,
  mergeHistoryPages,
  personalResultLine,
  pluralRu,
  rosterStatus,
} from '../historyCopy';

function localIso(year: number, month: number, day: number): string {
  return new Date(year, month - 1, day, 12, 0, 0).toISOString();
}

const townWin: HistoryRecord = {
  game_id: 41,
  user_id: 12,
  room_code: 'K7Q2MX',
  name: 'Олег',
  role: 'doctor',
  result: 'win',
  winner: 'town',
  status: 'finished',
  rounds: 3,
  started_at: localIso(2026, 12, 6),
  ended_at: localIso(2026, 12, 6),
  duration_seconds: 1680,
  roster: [],
};

describe('history presentation', () => {
  test('maps a personal town win card to SVG 16 copy', () => {
    const card = mapHistoryCard(townWin);
    expect(card.badge).toEqual({ label: 'ПОБЕДА', tone: 'success' });
    expect(card.title).toBe('Мирные победили');
    expect(card.meta).toBe('6 декабря · 28 минут · Доктор');
  });

  test('maps a mafia victory loss card', () => {
    const card = mapHistoryCard({
      ...townWin,
      game_id: 42,
      role: 'civilian',
      result: 'lose',
      winner: 'mafia',
      ended_at: localIso(2026, 12, 5),
      duration_seconds: 1140,
    });
    expect(card.badge).toEqual({ label: 'ПОРАЖЕНИЕ', tone: 'danger' });
    expect(card.title).toBe('Победа мафии');
    expect(card.meta).toBe('5 декабря · 19 минут · Мирный');
  });

  test('maps an aborted game card', () => {
    const card = mapHistoryCard({
      ...townWin,
      role: 'mafia',
      result: 'aborted',
      winner: undefined,
      status: 'aborted',
      ended_at: localIso(2026, 12, 3),
      duration_seconds: 720,
    });
    expect(card.badge).toEqual({ label: 'ПРЕРВАНА', tone: 'gold' });
    expect(card.title).toBe('Партия прервана');
    expect(card.meta).toBe('3 декабря · 12 минут · Мафия');
  });

  test('maps a host record without a player role', () => {
    const card = mapHistoryCard({
      ...townWin,
      role: undefined,
      result: 'host',
      duration_seconds: 60,
    });
    expect(card.badge.label).toBe('ВЕДУЩИЙ');
    expect(card.meta).toContain('Ведущий');
    expect(personalResultLine({ ...townWin, result: 'host', role: undefined })).toBe('Ведущий');
  });

  test('detail hero uses the long town-win title and personal line', () => {
    const view = mapHistoryDetail(townWin);
    expect(historyDetailHeroTitle(townWin)).toBe('Победа мирных жителей');
    expect(view.heroTitle).toBe('Победа мирных жителей');
    expect(view.subtitle).toBe('6 декабря 2026 · 28 минут');
    expect(view.personalLine).toBe('Доктор · Победа');
    expect(view.personalTone).toBe('success');
    expect(historyResultBadge('lose')).toEqual({ label: 'ПОРАЖЕНИЕ', tone: 'danger' });
  });
});

describe('history dates and durations', () => {
  test('formats genitive Russian dates with and without year', () => {
    expect(formatHistoryDate(localIso(2026, 12, 6))).toBe('6 декабря');
    expect(formatHistoryDate(localIso(2026, 1, 1), true)).toBe('1 января 2026');
    expect(formatHistoryDate('not-a-date')).toBe('');
  });

  test('formats durations with Russian plurals', () => {
    expect(pluralRu(1, 'минута', 'минуты', 'минут')).toBe('минута');
    expect(pluralRu(2, 'минута', 'минуты', 'минут')).toBe('минуты');
    expect(pluralRu(5, 'минута', 'минуты', 'минут')).toBe('минут');
    expect(pluralRu(21, 'минута', 'минуты', 'минут')).toBe('минута');
    expect(formatDuration(60)).toBe('1 минута');
    expect(formatDuration(1680)).toBe('28 минут');
    expect(formatDuration(0)).toBe('1 минута');
  });

  test('list meta joins date, duration and short role', () => {
    expect(historyListMeta(townWin)).toContain('Доктор');
    expect(formatRole('civilian')).toBe('Мирный');
    expect(formatRole(undefined, true)).toBe('Ведущий');
  });
});

describe('history list outer spacing', () => {
  test('keeps header and notice offsets on chrome, not inner pad', () => {
    expect(HISTORY_LIST_AFTER_HEADER).toBe(16);
    expect(HISTORY_NOTICE_OFFSET).toBe(24);
    expect(HISTORY_LIST_CHROME.afterHeader.marginTop).toBe(16);
    expect(HISTORY_LIST_CHROME.list.marginTop).toBe(16);
    expect(HISTORY_LIST_CHROME.notice.marginTop).toBe(24);
    expect(HISTORY_LIST_PAD.card).not.toHaveProperty('marginTop');
    expect(HISTORY_LIST_PAD.notice).not.toHaveProperty('marginTop');
    expect(HISTORY_LIST_PAD.notice.paddingVertical).toBe(16);
  });
});

describe('history pagination and notice', () => {
  test('merges pages without duplicating game ids', () => {
    const next: HistoryRecord = { ...townWin, game_id: 99 };
    expect(mergeHistoryPages([townWin], [townWin, next]).map((item) => item.game_id)).toEqual([
      41, 99,
    ]);
    expect(canLoadMore(20, 21)).toBe(true);
    expect(canLoadMore(21, 21)).toBe(false);
  });

  test('prefers the server notice body and falls back to device copy', () => {
    expect(historyNotice('История видна только вам').body).toBe('История видна только вам');
    expect(historyNotice(undefined).title).toBe('История привязана к этому устройству');
    expect(historyNotice('  ').body).toContain('удаления данных приложения');
  });
});

describe('roster status', () => {
  const alive: RosterEntry = {
    user_id: 1,
    name: 'Алекс',
    role: 'civilian',
    is_host: false,
    alive: true,
  };

  test('labels alive, eliminated and host states', () => {
    expect(rosterStatus(alive)).toEqual({ label: 'Жив', tone: 'success' });
    expect(rosterStatus({ ...alive, alive: false, eliminated_round: 2 })).toEqual({
      label: 'Выбыл',
      tone: 'danger',
    });
    expect(rosterStatus({ ...alive, is_host: true, role: undefined })).toEqual({
      label: 'Ведущий',
      tone: 'gold',
    });
  });
});
