import { describe, expect, test } from '@jest/globals';

import type { Announcement } from '../../../types';
import {
  announcementKey,
  bannerCopy,
  isPhaseResultBanner,
  markBannerSeen,
  shouldShowBanner,
} from '../announcement';

function announcement(over: Partial<Announcement> & Pick<Announcement, 'type' | 'text'>): Announcement {
  return {
    round: 1,
    at: '2026-12-06T18:01:00Z',
    ...over,
  };
}

describe('announcement key and dedupe', () => {
  test('same public fields share a key; different at/text do not', () => {
    const a = announcement({ type: 'night_result', text: 'Этой ночью никто не выбыл' });
    const same = announcement({ type: 'night_result', text: 'Этой ночью никто не выбыл' });
    const later = announcement({
      type: 'night_result',
      text: 'Этой ночью никто не выбыл',
      at: '2026-12-06T18:11:00Z',
    });
    expect(announcementKey(a)).toBe(announcementKey(same));
    expect(announcementKey(a)).not.toBe(announcementKey(later));
  });

  test('only night/vote/revote banners show, and each key once', () => {
    const night = announcement({ type: 'night_result', text: 'Этой ночью выбыл(а) Вика', eliminated_id: 21 });
    const over = announcement({ type: 'game_over', text: 'Победили мирные жители', winner: 'town' });
    expect(isPhaseResultBanner(night.type)).toBe(true);
    expect(isPhaseResultBanner(over.type)).toBe(false);
    expect(shouldShowBanner(night, [])).toBe(true);
    expect(shouldShowBanner(over, [])).toBe(false);
    const seen = markBannerSeen([], night);
    expect(shouldShowBanner(night, seen)).toBe(false);
    expect(shouldShowBanner(announcement({ type: 'revote', text: 'Ничья — повторное голосование между лидерами' }), seen)).toBe(
      true,
    );
  });
});

describe('banner copy from announcement text', () => {
  test('night death, night nobody, vote result, revote tie', () => {
    expect(bannerCopy(announcement({ type: 'night_result', text: 'Этой ночью выбыл(а) Вика', eliminated_id: 21 }))).toMatchObject({
      title: 'Этой ночью выбыл(а) Вика',
      badge: 'ВЫБЫЛ',
      dismissLabel: 'К обсуждению',
    });
    const nobody = bannerCopy(announcement({ type: 'night_result', text: 'Этой ночью никто не выбыл' }));
    expect(nobody.title).toBe('Этой ночью никто не выбыл');
    expect(nobody.badge).toBe('ВСЕ ЖИВЫ');
    expect(nobody.subtitle).toBe('Наступает новый день');
    expect(`${nobody.title} ${nobody.subtitle}`.toLowerCase()).not.toMatch(/доктор|спас/);

    expect(bannerCopy(announcement({ type: 'vote_result', text: 'По итогам голосования выбыл(а) Мария', eliminated_id: 2 }))).toMatchObject({
      title: 'По итогам голосования выбыл(а) Мария',
      badge: 'ВЫБЫЛ',
    });
    expect(
      bannerCopy(announcement({ type: 'vote_result', text: 'Повторное голосование закончилось ничьей — никто не выбыл' })),
    ).toMatchObject({
      title: 'Повторное голосование закончилось ничьей — никто не выбыл',
      badge: 'НИКТО',
    });
    expect(
      bannerCopy(announcement({ type: 'revote', text: 'Ничья — повторное голосование между лидерами', candidates: [2, 3] })),
    ).toMatchObject({
      title: 'Ничья — повторное голосование между лидерами',
      badge: 'НИЧЬЯ',
      dismissLabel: 'К голосованию',
    });
  });

  test('never infers a doctor save from missing death or host detail', () => {
    const copy = bannerCopy(
      announcement({
        type: 'night_result',
        text: 'Этой ночью никто не выбыл',
        detail: { mafia_choice: 21, heals: { '4': 21 } },
      }),
    );
    expect(copy.title).toBe('Этой ночью никто не выбыл');
    expect(JSON.stringify(copy).toLowerCase()).not.toMatch(/доктор|спас|saved/);
  });

  test('tally lines use names when the roster is known', () => {
    const copy = bannerCopy(
      announcement({
        type: 'vote_result',
        text: 'По итогам голосования выбыл(а) Мария',
        eliminated_id: 2,
        tally: [
          { user_id: 2, votes: 4 },
          { user_id: 3, votes: 2 },
        ],
      }),
      [
        {
          user_id: 2,
          name: 'Мария',
          is_owner: false,
          is_host: false,
          connected: true,
          status: 'eliminated',
          alive: false,
          role_confirmed: true,
        },
        {
          user_id: 3,
          name: 'Денис',
          is_owner: false,
          is_host: false,
          connected: true,
          status: 'alive',
          alive: true,
          role_confirmed: true,
        },
      ],
    );
    expect(copy.tallyLines).toEqual(['Мария: 4', 'Денис: 2']);
  });
});
