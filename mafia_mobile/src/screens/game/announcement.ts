import type { Announcement, AnnouncementType, PlayerView } from '../../types';
import { shortRoleLabel } from './copy';
import type { BannerCopy } from './types';

const BANNER_TYPES = new Set<AnnouncementType>(['night_result', 'vote_result', 'revote']);

/** Stable id so each phase result is shown once. Does not use host-only detail. */
export function announcementKey(announcement: {
  round: number;
  type: string;
  at: string;
  text?: string;
}): string {
  return `${announcement.round}|${announcement.type}|${announcement.at}|${announcement.text ?? ''}`;
}

export function isPhaseResultBanner(type: AnnouncementType | string): boolean {
  return BANNER_TYPES.has(type as AnnouncementType);
}

export function shouldShowBanner(
  banner: Announcement | null | undefined,
  seenKeys: Iterable<string>,
): boolean {
  if (!banner || !isPhaseResultBanner(banner.type)) {
    return false;
  }
  const seen = seenKeys instanceof Set ? seenKeys : new Set(seenKeys);
  return !seen.has(announcementKey(banner));
}

export function markBannerSeen(seenKeys: Iterable<string>, banner: Announcement): Set<string> {
  const next = new Set(seenKeys);
  next.add(announcementKey(banner));
  return next;
}

/**
 * Copy for the interstitial. Uses public Announcement fields only.
 * Never reads `detail` / `saved` and never infers a doctor save.
 */
export function bannerCopy(announcement: Announcement, players: PlayerView[] = []): BannerCopy {
  const key = announcementKey(announcement);
  const tallyLines = tallyLinesFrom(announcement, players);

  switch (announcement.type) {
    case 'night_result':
      if (announcement.eliminated_id) {
        const revealed = shortRoleLabel(announcement.revealed_role);
        return {
          key,
          title: announcement.text,
          subtitle: revealed ? `Роль: ${revealed}` : 'Наступает новый день',
          badge: 'ВЫБЫЛ',
          badgeTone: 'danger',
          dismissLabel: 'К обсуждению',
          tallyLines,
        };
      }
      return {
        key,
        title: announcement.text,
        subtitle: 'Наступает новый день',
        badge: 'ВСЕ ЖИВЫ',
        badgeTone: 'success',
        dismissLabel: 'К обсуждению',
        tallyLines,
      };
    case 'revote':
      return {
        key,
        title: announcement.text,
        subtitle: 'Выбираем только между лидерами',
        badge: 'НИЧЬЯ',
        badgeTone: 'gold',
        dismissLabel: 'К голосованию',
        tallyLines,
      };
    case 'vote_result':
      if (announcement.eliminated_id) {
        const revealed = shortRoleLabel(announcement.revealed_role);
        return {
          key,
          title: announcement.text,
          subtitle: revealed ? `Роль: ${revealed}` : 'Итоги голосования',
          badge: 'ВЫБЫЛ',
          badgeTone: 'danger',
          dismissLabel: 'Продолжить',
          tallyLines,
        };
      }
      return {
        key,
        title: announcement.text,
        subtitle: 'Итоги голосования',
        badge: 'НИКТО',
        badgeTone: 'gold',
        dismissLabel: 'Продолжить',
        tallyLines,
      };
    default:
      return {
        key,
        title: announcement.text,
        subtitle: '',
        badge: 'ИТОГ',
        badgeTone: 'accent',
        dismissLabel: 'Продолжить',
        tallyLines,
      };
  }
}

function tallyLinesFrom(announcement: Announcement, players: PlayerView[]): string[] {
  const tally = announcement.tally;
  if (!tally || tally.length === 0) {
    return [];
  }
  const names = new Map(players.map((player) => [player.user_id, player.name]));
  return tally.map((entry) => {
    const name = names.get(entry.user_id) ?? `#${entry.user_id}`;
    return `${name}: ${entry.votes}`;
  });
}
