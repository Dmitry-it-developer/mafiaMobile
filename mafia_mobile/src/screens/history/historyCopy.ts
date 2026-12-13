import type { GameStatus, HistoryRecord, HistoryResult, Role, RosterEntry } from '../../types';

export type HistoryBadgeTone = 'success' | 'gold' | 'danger' | 'neutral' | 'accent';

export const HISTORY_PAGE_SIZE = 20;

/** Outer offset after ScreenHeader before the empty card or history list. */
export const HISTORY_LIST_AFTER_HEADER = 16;
/** Outer offset before the device-bound notice card. */
export const HISTORY_NOTICE_OFFSET = 24;

export const HISTORY_LIST_CHROME = {
  afterHeader: { marginTop: HISTORY_LIST_AFTER_HEADER },
  list: { gap: 17, marginTop: HISTORY_LIST_AFTER_HEADER },
  notice: { marginTop: HISTORY_NOTICE_OFFSET },
} as const;

export const HISTORY_LIST_PAD = {
  card: { paddingHorizontal: 20, paddingVertical: 16 },
  notice: { paddingVertical: 16 },
} as const;

export const ROLE_LABELS: Record<Role, string> = {
  mafia: 'Мафия',
  doctor: 'Доктор',
  civilian: 'Мирный',
};

export const MONTHS_GENITIVE = [
  'января',
  'февраля',
  'марта',
  'апреля',
  'мая',
  'июня',
  'июля',
  'августа',
  'сентября',
  'октября',
  'ноября',
  'декабря',
] as const;

export const DEVICE_HISTORY_NOTICE = {
  title: 'История привязана к этому устройству',
  body: 'После удаления данных приложения она не восстановится',
} as const;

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

export function formatHistoryDate(iso: string, withYear = false): string {
  const then = Date.parse(iso);
  if (Number.isNaN(then)) {
    return '';
  }
  const d = new Date(then);
  const day = d.getDate();
  const month = MONTHS_GENITIVE[d.getMonth()] ?? '';
  if (withYear) {
    return `${day} ${month} ${d.getFullYear()}`;
  }
  return `${day} ${month}`;
}

export function formatRole(role?: Role, isHost = false): string {
  if (isHost) {
    return 'Ведущий';
  }
  return role ? ROLE_LABELS[role] : '';
}

export function isAborted(record: Pick<HistoryRecord, 'result' | 'status'>): boolean {
  return record.status === 'aborted' || record.result === 'aborted';
}

export type HistoryBadgeView = {
  label: string;
  tone: HistoryBadgeTone;
};

export function historyResultBadge(
  result: HistoryResult,
  status?: GameStatus,
): HistoryBadgeView {
  if (status === 'aborted' || result === 'aborted') {
    return { label: 'ПРЕРВАНА', tone: 'gold' };
  }
  if (result === 'win') {
    return { label: 'ПОБЕДА', tone: 'success' };
  }
  if (result === 'lose') {
    return { label: 'ПОРАЖЕНИЕ', tone: 'danger' };
  }
  if (result === 'host') {
    return { label: 'ВЕДУЩИЙ', tone: 'gold' };
  }
  return { label: 'ИТОГ', tone: 'gold' };
}

/** List card title (SVG 16): who won, not the personal verb. */
export function historyListTitle(record: HistoryRecord): string {
  if (isAborted(record)) {
    return 'Партия прервана';
  }
  if (record.winner === 'town') {
    return 'Мирные победили';
  }
  if (record.winner === 'mafia') {
    return 'Победа мафии';
  }
  return 'Партия завершена';
}

/** Detail hero title (SVG 17). */
export function historyDetailHeroTitle(record: HistoryRecord): string {
  if (isAborted(record)) {
    return 'Партия прервана';
  }
  if (record.winner === 'town') {
    return 'Победа мирных жителей';
  }
  if (record.winner === 'mafia') {
    return 'Победа мафии';
  }
  return 'Партия завершена';
}

export function historyListMeta(record: HistoryRecord): string {
  const role = record.result === 'host' ? 'Ведущий' : formatRole(record.role);
  return [formatHistoryDate(record.ended_at), formatDuration(record.duration_seconds), role]
    .filter(Boolean)
    .join(' · ');
}

export function historyDetailSubtitle(record: HistoryRecord): string {
  return [formatHistoryDate(record.ended_at, true), formatDuration(record.duration_seconds)]
    .filter(Boolean)
    .join(' · ');
}

export function personalResultVerb(record: HistoryRecord): string {
  if (isAborted(record)) {
    return 'Прервана';
  }
  if (record.result === 'win') {
    return 'Победа';
  }
  if (record.result === 'lose') {
    return 'Поражение';
  }
  return 'Ведущий';
}

export function personalResultLine(record: HistoryRecord): string {
  const role = record.result === 'host' ? 'Ведущий' : formatRole(record.role);
  const verb = personalResultVerb(record);
  if (!role || role === verb) {
    return verb;
  }
  return `${role} · ${verb}`;
}

export function personalResultTone(record: HistoryRecord): 'success' | 'danger' | 'gold' {
  if (record.result === 'win') {
    return 'success';
  }
  if (record.result === 'lose') {
    return 'danger';
  }
  return 'gold';
}

export type RosterStatusView = {
  label: string;
  tone: 'success' | 'danger' | 'gold';
};

export function rosterStatus(entry: RosterEntry): RosterStatusView {
  if (entry.is_host) {
    return { label: 'Ведущий', tone: 'gold' };
  }
  if (entry.alive) {
    return { label: 'Жив', tone: 'success' };
  }
  return { label: 'Выбыл', tone: 'danger' };
}

export function historyNotice(serverNotice?: string): { title: string; body: string } {
  const body = serverNotice?.trim();
  return {
    title: DEVICE_HISTORY_NOTICE.title,
    body: body && body.length > 0 ? body : DEVICE_HISTORY_NOTICE.body,
  };
}

export function canLoadMore(loadedCount: number, total: number): boolean {
  return loadedCount < total;
}

export function mergeHistoryPages(
  current: HistoryRecord[],
  incoming: HistoryRecord[],
): HistoryRecord[] {
  if (current.length === 0) {
    return incoming.slice();
  }
  const seen = new Set(current.map((item) => item.game_id));
  const extra = incoming.filter((item) => !seen.has(item.game_id));
  return extra.length === 0 ? current : [...current, ...extra];
}

export type HistoryCardView = {
  gameId: number;
  badge: HistoryBadgeView;
  title: string;
  meta: string;
};

export function mapHistoryCard(record: HistoryRecord): HistoryCardView {
  return {
    gameId: record.game_id,
    badge: historyResultBadge(record.result, record.status),
    title: historyListTitle(record),
    meta: historyListMeta(record),
  };
}

export type HistoryDetailView = {
  subtitle: string;
  badge: HistoryBadgeView;
  heroTitle: string;
  personalLine: string;
  personalTone: 'success' | 'danger' | 'gold';
  roster: RosterEntry[];
};

export function mapHistoryDetail(record: HistoryRecord): HistoryDetailView {
  return {
    subtitle: historyDetailSubtitle(record),
    badge: historyResultBadge(record.result, record.status),
    heroTitle: historyDetailHeroTitle(record),
    personalLine: personalResultLine(record),
    personalTone: personalResultTone(record),
    roster: record.roster,
  };
}
