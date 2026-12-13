import { describe, expect, test } from '@jest/globals';

import { nextPrefillValue } from '../prefillName';

describe('safe name prefill', () => {
  test('fills an empty untouched field from history', () => {
    expect(nextPrefillValue('', 'Олег', false)).toBe('Олег');
  });

  test('leaves the field empty when history has no name', () => {
    expect(nextPrefillValue('', null, false)).toBe('');
    expect(nextPrefillValue('', undefined, false)).toBe('');
  });

  test('does not overwrite text the user already typed', () => {
    expect(nextPrefillValue('Ан', 'Олег', true)).toBe('Ан');
    expect(nextPrefillValue('Ан', 'Олег', false)).toBe('Ан');
  });

  test('does not restore a name after the user cleared the field', () => {
    expect(nextPrefillValue('', 'Олег', true)).toBe('');
  });

  test('late async history must not replace a seeded or typed value', () => {
    expect(nextPrefillValue('Олег', 'Анна', false)).toBe('Олег');
    expect(nextPrefillValue('Олег', 'Анна', true)).toBe('Олег');
  });
});
