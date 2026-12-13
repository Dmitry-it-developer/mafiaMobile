import { describe, expect, test } from '@jest/globals';

import {
  DEFAULT_MAX_FONT_SIZE_MULTIPLIER,
  FONT_FAMILIES,
  FONT_FILE_PATHS,
  FONT_LOAD_TIMEOUT_MS,
  defaultLineHeight,
  resolveFontFamily,
  shouldRevealUi,
} from '../fonts';

describe('Inter face mapping', () => {
  test('maps 400/600/700/800 onto named static files', () => {
    expect(resolveFontFamily(400)).toBe(FONT_FAMILIES.regular);
    expect(resolveFontFamily('400')).toBe(FONT_FAMILIES.regular);
    expect(resolveFontFamily('normal')).toBe(FONT_FAMILIES.regular);
    expect(resolveFontFamily(600)).toBe(FONT_FAMILIES.semiBold);
    expect(resolveFontFamily('600')).toBe(FONT_FAMILIES.semiBold);
    expect(resolveFontFamily('semibold')).toBe(FONT_FAMILIES.semiBold);
    expect(resolveFontFamily(700)).toBe(FONT_FAMILIES.bold);
    expect(resolveFontFamily('bold')).toBe(FONT_FAMILIES.bold);
    expect(resolveFontFamily(800)).toBe(FONT_FAMILIES.extraBold);
    expect(resolveFontFamily('800')).toBe(FONT_FAMILIES.extraBold);
    expect(resolveFontFamily('extrabold')).toBe(FONT_FAMILIES.extraBold);
  });

  test('keeps an already named Inter family and defaults unknown weights', () => {
    expect(resolveFontFamily(400, FONT_FAMILIES.bold)).toBe(FONT_FAMILIES.bold);
    expect(resolveFontFamily(undefined)).toBe(FONT_FAMILIES.regular);
    expect(resolveFontFamily('undefined')).toBe(FONT_FAMILIES.regular);
    expect(resolveFontFamily(550 as never)).toBe(FONT_FAMILIES.regular);
  });

  test('points each face at a local TTF, not a CDN URL', () => {
    expect(FONT_FILE_PATHS[FONT_FAMILIES.regular]).toBe('assets/fonts/Inter-Regular.ttf');
    expect(FONT_FILE_PATHS[FONT_FAMILIES.semiBold]).toBe('assets/fonts/Inter-SemiBold.ttf');
    expect(FONT_FILE_PATHS[FONT_FAMILIES.bold]).toBe('assets/fonts/Inter-Bold.ttf');
    expect(FONT_FILE_PATHS[FONT_FAMILIES.extraBold]).toBe('assets/fonts/Inter-ExtraBold.ttf');
    for (const path of Object.values(FONT_FILE_PATHS)) {
      expect(path.startsWith('http')).toBe(false);
      expect(path.endsWith('.ttf')).toBe(true);
    }
  });
});

describe('font loading gate', () => {
  test('hides UI only while loading without error or timeout', () => {
    expect(shouldRevealUi({ loaded: false, error: null, timedOut: false })).toBe(false);
    expect(shouldRevealUi({ loaded: true, error: null, timedOut: false })).toBe(true);
    expect(shouldRevealUi({ loaded: false, error: new Error('missing'), timedOut: false })).toBe(
      true,
    );
    expect(shouldRevealUi({ loaded: false, error: null, timedOut: true })).toBe(true);
  });

  test('caps accessibility scaling instead of disabling it', () => {
    expect(DEFAULT_MAX_FONT_SIZE_MULTIPLIER).toBeGreaterThan(1);
    expect(DEFAULT_MAX_FONT_SIZE_MULTIPLIER).toBeLessThanOrEqual(1.5);
    expect(FONT_LOAD_TIMEOUT_MS).toBeGreaterThan(0);
    expect(FONT_LOAD_TIMEOUT_MS).toBeLessThanOrEqual(8000);
  });
});

describe('Cyrillic-safe line heights', () => {
  test('gives descenders room at UI sizes including Щ/Й/Д', () => {
    expect(defaultLineHeight(10)).toBeGreaterThanOrEqual(13);
    expect(defaultLineHeight(12)).toBe(16);
    expect(defaultLineHeight(15)).toBe(20);
    expect(defaultLineHeight(27)).toBe(32);
    expect(defaultLineHeight(32)).toBe(40);
  });
});
