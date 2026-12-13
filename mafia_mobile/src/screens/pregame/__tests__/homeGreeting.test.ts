import { describe, expect, test } from '@jest/globals';

import { homeGreeting } from '../homeGreeting';

describe('home greeting', () => {
  test('shows the latest history name under a comma greeting', () => {
    expect(homeGreeting('Олег')).toEqual({
      title: 'Добро пожаловать,',
      name: 'Олег',
    });
    expect(homeGreeting('  Анна  ')).toEqual({
      title: 'Добро пожаловать,',
      name: 'Анна',
    });
  });

  test('without a history name shows only Добро пожаловать', () => {
    expect(homeGreeting(null)).toEqual({ title: 'Добро пожаловать', name: null });
    expect(homeGreeting(undefined)).toEqual({ title: 'Добро пожаловать', name: null });
    expect(homeGreeting('')).toEqual({ title: 'Добро пожаловать', name: null });
    expect(homeGreeting('   ')).toEqual({ title: 'Добро пожаловать', name: null });
  });

  test('never falls back to username or игрок', () => {
    const empty = homeGreeting(null);
    expect(empty.title).toBe('Добро пожаловать');
    expect(empty.title.endsWith(',')).toBe(false);
    expect(empty.name).toBeNull();
    expect(JSON.stringify(empty)).not.toMatch(/игрок/i);
    expect(JSON.stringify(empty)).not.toMatch(/username/i);
  });
});
