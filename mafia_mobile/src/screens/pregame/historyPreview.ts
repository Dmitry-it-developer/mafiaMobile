import type { HistoryRecord, Role } from '../../types';

/** Outer offset above the home "last game" card. Inner pad stays on Card `style`. */
export const LAST_GAME_CARD_OFFSET = 32;

export const LAST_GAME_CHROME = { marginTop: LAST_GAME_CARD_OFFSET } as const;
export const LAST_GAME_PAD = { paddingVertical: 16 } as const;

export const ROLE_LABELS: Record<Role, string> = {
  mafia: 'Мафия',
  doctor: 'Доктор',
  civilian: 'Мирный житель',
};

export function pluralRu(n: number, one: string, few: string, many: string): string {
  const abs = Math.abs(n) % 100;
  const n1 = abs % 10;
  if (abs > 10 && abs < 20) {
    return many;
  }
  if (n1 > 1 && n1 < 5) {
    return few;
  }
  if (n1 === 1) {
    return one;
  }
  return many;
}

export function formatDuration(seconds: number): string {
  const minutes = Math.max(1, Math.round(seconds / 60));
  return `${minutes} ${pluralRu(minutes, 'минута', 'минуты', 'минут')}`;
}

function startOfLocalDay(ms: number): number {
  const d = new Date(ms);
  d.setHours(0, 0, 0, 0);
  return d.getTime();
}

export function formatRelativeDay(iso: string, nowMs = Date.now()): string {
  const then = Date.parse(iso);
  if (Number.isNaN(then)) {
    return '';
  }
  const days = Math.round((startOfLocalDay(nowMs) - startOfLocalDay(then)) / 86_400_000);
  if (days <= 0) {
    return 'Сегодня';
  }
  if (days === 1) {
    return 'Вчера';
  }
  return new Date(then).toLocaleDateString('ru-RU');
}

export type LastGamePreview = {
  title: string;
  badge: string;
  badgeTone: 'success' | 'danger' | 'gold';
  meta: string;
};

export function formatLastGame(record: HistoryRecord, nowMs = Date.now()): LastGamePreview {
  let title = 'Партия завершена';
  if (record.status === 'aborted' || record.result === 'aborted') {
    title = 'Партия прервана';
  } else if (record.winner === 'town') {
    title = 'Мирные победили';
  } else if (record.winner === 'mafia') {
    title = 'Мафия победила';
  }

  let badge = 'ИТОГ';
  let badgeTone: LastGamePreview['badgeTone'] = 'gold';
  if (record.result === 'win') {
    badge = 'ПОБЕДА';
    badgeTone = 'success';
  } else if (record.result === 'lose') {
    badge = 'ПОРАЖЕНИЕ';
    badgeTone = 'danger';
  } else if (record.result === 'aborted') {
    badge = 'ПРЕРВАНА';
    badgeTone = 'gold';
  } else if (record.result === 'host') {
    badge = 'ВЕДУЩИЙ';
    badgeTone = 'gold';
  }

  const role =
    record.result === 'host' ? 'Ведущий' : record.role ? ROLE_LABELS[record.role] : '';
  const day = formatRelativeDay(record.ended_at, nowMs);
  const duration = formatDuration(record.duration_seconds);
  const meta = [day, duration, role].filter(Boolean).join(' · ');

  return { title, badge, badgeTone, meta };
}
