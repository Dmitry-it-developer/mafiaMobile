import { describe, expect, test } from '@jest/globals';

import { BOTTOM_TABS, tabPressHandler } from '../BottomTabs';

describe('bottom tabs', () => {
  test('exposes only Home and History', () => {
    expect(BOTTOM_TABS).toHaveLength(2);
    expect(BOTTOM_TABS.map((tab) => tab.id)).toEqual(['home', 'history']);
    expect(BOTTOM_TABS.map((tab) => tab.label)).toEqual(['Главная', 'История']);
    expect(BOTTOM_TABS.every((tab) => tab.glyph.length > 0)).toBe(true);
  });

  test('does not include Profile', () => {
    const ids: string[] = BOTTOM_TABS.map((tab) => tab.id);
    const labels = BOTTOM_TABS.map((tab) => tab.label);
    expect(ids).not.toContain('profile');
    expect(labels).not.toContain('Профиль');
  });

  test('maps press handlers and disables History without a callback', () => {
    const onHome = () => undefined;
    const onHistory = () => undefined;
    expect(tabPressHandler('home', { onHome, onHistory })).toBe(onHome);
    expect(tabPressHandler('history', { onHome, onHistory })).toBe(onHistory);
    expect(tabPressHandler('history', { onHome })).toBeUndefined();
  });
});
