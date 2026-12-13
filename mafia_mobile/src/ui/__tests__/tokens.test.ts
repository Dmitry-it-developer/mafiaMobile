import { describe, expect, test } from '@jest/globals';

import { FONT_FAMILIES } from '../fonts';
import { accentGradient, bgGradient, colors, fonts, layout, space, typography } from '../tokens';
import { avatarInitial } from '../Avatar';
import { formatMmSs } from '../PhaseBadge';
import { formatPlayerName, playerStatusLabel } from '../PlayerRow';

describe('design tokens match SVG palette', () => {
  test('background, surface, accent, gold, success, danger', () => {
    expect(colors.bgStart).toBe('#111A31');
    expect(colors.bgEnd).toBe('#090D19');
    expect(colors.surface).toBe('#151D33');
    expect(colors.accentStart).toBe('#A78BFA');
    expect(colors.accentEnd).toBe('#6D43D8');
    expect(colors.gold).toBe('#F4C76A');
    expect(colors.success).toBe('#35C98A');
    expect(colors.danger).toBe('#F06478');
    expect(bgGradient).toEqual(['#111A31', '#090D19']);
    expect(accentGradient).toEqual(['#A78BFA', '#6D43D8']);
  });

  test('390 canvas, 24 gutters, and SVG control heights', () => {
    expect(layout.maxWidth).toBe(390);
    expect(space.gutter).toBe(24);
    expect(layout.minHit).toBeGreaterThanOrEqual(44);
    expect(layout.buttonHeight).toBe(54);
    expect(layout.inputHeight).toBe(52);
    expect(layout.codeInputHeight).toBe(66);
  });
});

describe('typography scale', () => {
  test('keeps SVG font sizes and adds explicit line heights', () => {
    expect(typography.kicker).toMatchObject({
      fontSize: 10,
      lineHeight: 14,
      letterSpacing: 1.6,
      fontWeight: '600',
      fontFamily: FONT_FAMILIES.semiBold,
    });
    expect(typography.badge).toMatchObject({
      fontSize: 10,
      lineHeight: 13,
      fontWeight: '700',
      fontFamily: FONT_FAMILIES.bold,
    });
    expect(typography.caption).toMatchObject({ fontSize: 12, lineHeight: 16, fontWeight: '400' });
    expect(typography.label).toMatchObject({ fontSize: 13, lineHeight: 18, fontWeight: '400' });
    expect(typography.subtitle).toMatchObject({ fontSize: 13, lineHeight: 18, fontWeight: '400' });
    expect(typography.body).toMatchObject({ fontSize: 15, lineHeight: 20, fontWeight: '400' });
    expect(typography.bodyStrong).toMatchObject({
      fontSize: 15,
      lineHeight: 20,
      fontWeight: '700',
      fontFamily: FONT_FAMILIES.bold,
    });
    expect(typography.section).toMatchObject({ fontSize: 17, lineHeight: 22, fontWeight: '700' });
    expect(typography.title).toMatchObject({ fontSize: 27, lineHeight: 32, fontWeight: '700' });
    expect(typography.hero).toMatchObject({ fontSize: 30, lineHeight: 36, fontWeight: '700' });
    expect(typography.code).toMatchObject({
      fontSize: 32,
      lineHeight: 40,
      letterSpacing: 2,
      fontWeight: '800',
      fontFamily: FONT_FAMILIES.extraBold,
    });
  });

  test('exposes one named Inter family per static weight', () => {
    expect(fonts).toEqual(FONT_FAMILIES);
    expect(new Set(Object.values(fonts)).size).toBe(4);
  });
});

describe('player row copy', () => {
  test('uses connected, not a fake ready state', () => {
    expect(playerStatusLabel({ connected: true })).toBe('В сети');
    expect(playerStatusLabel({ connected: false })).toBe('Не в сети');
    expect(playerStatusLabel({ isOwner: true, connected: true })).toBe('Создатель · В сети');
    expect(playerStatusLabel({ isHost: true, connected: false })).toBe('Ведущий · Не в сети');
    expect(formatPlayerName('Аня', true)).toBe('Аня (вы)');
    expect(formatPlayerName('Аня', false)).toBe('Аня');
  });

  test('avatar initial is first character', () => {
    expect(avatarInitial('алекс')).toBe('А');
    expect(avatarInitial('  Мария')).toBe('М');
    expect(avatarInitial('')).toBe('?');
  });
});

describe('phase badge timer', () => {
  test('formats remaining milliseconds as m:ss', () => {
    expect(formatMmSs(0)).toBe('0:00');
    expect(formatMmSs(1000)).toBe('0:01');
    expect(formatMmSs(61_000)).toBe('1:01');
    expect(formatMmSs(180_000)).toBe('3:00');
  });
});
