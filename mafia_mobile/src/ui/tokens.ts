/**
 * Design tokens taken from Mafia_Mobile_Figma_Screens (390×844 SVGs).
 * Screen canvas is 390 wide with 24px gutters (content 342).
 */

import { FONT_FAMILIES } from './fonts';

export const fonts = FONT_FAMILIES;

export const colors = {
  bgStart: '#111A31',
  bgEnd: '#090D19',
  surface: '#151D33',
  surfaceAlt: '#1D2944',
  surfaceBar: '#0E1527',
  border: '#2B3856',
  accentStart: '#A78BFA',
  accentEnd: '#6D43D8',
  accent: '#8B5CF6',
  gold: '#F4C76A',
  goldStart: '#FFE6A3',
  goldEnd: '#D69D43',
  success: '#35C98A',
  danger: '#F06478',
  dangerSurface: '#351E31',
  dangerBorder: '#8C3D58',
  dangerText: '#FF9AAE',
  text: '#F7F7FB',
  textMuted: '#A7B0C5',
  textFaint: '#7E8AA5',
  textOnAccent: '#E9DFFF',
  textOnAccentSoft: '#EEE8FF',
  codeLabel: '#E8DDFF',
  avatar: '#34415F',
  circlePurple: '#6D43D8',
  circlePink: '#EC4899',
  headerIcon: '#D9DDF0',
} as const;

export const space = {
  gutter: 24,
  xs: 8,
  sm: 12,
  md: 16,
  lg: 20,
  xl: 24,
} as const;

export const layout = {
  /** Figma frame width. */
  maxWidth: 390,
  buttonHeight: 54,
  inputHeight: 52,
  codeInputHeight: 66,
  rowHeight: 54,
  tabBarHeight: 70,
  minHit: 44,
  radiusSm: 13,
  radiusMd: 16,
  radiusLg: 18,
  radiusXl: 22,
  radiusPill: 13,
} as const;

export const typography = {
  kicker: {
    fontFamily: fonts.semiBold,
    fontSize: 10,
    lineHeight: 14,
    letterSpacing: 1.6,
    fontWeight: '600' as const,
    color: colors.textFaint,
  },
  badge: {
    fontFamily: fonts.bold,
    fontSize: 10,
    lineHeight: 13,
    fontWeight: '700' as const,
    color: colors.text,
  },
  caption: {
    fontFamily: fonts.regular,
    fontSize: 12,
    lineHeight: 16,
    fontWeight: '400' as const,
    color: colors.textMuted,
  },
  hint: {
    fontFamily: fonts.regular,
    fontSize: 12,
    lineHeight: 16,
    fontWeight: '400' as const,
    color: colors.textMuted,
  },
  label: {
    fontFamily: fonts.regular,
    fontSize: 13,
    lineHeight: 18,
    fontWeight: '400' as const,
    color: colors.textMuted,
  },
  subtitle: {
    fontFamily: fonts.regular,
    fontSize: 13,
    lineHeight: 18,
    fontWeight: '400' as const,
    color: colors.textMuted,
  },
  body: {
    fontFamily: fonts.regular,
    fontSize: 15,
    lineHeight: 20,
    fontWeight: '400' as const,
    color: colors.text,
  },
  bodyStrong: {
    fontFamily: fonts.bold,
    fontSize: 15,
    lineHeight: 20,
    fontWeight: '700' as const,
    color: colors.text,
  },
  section: {
    fontFamily: fonts.bold,
    fontSize: 17,
    lineHeight: 22,
    fontWeight: '700' as const,
    color: colors.text,
  },
  title: {
    fontFamily: fonts.bold,
    fontSize: 27,
    lineHeight: 32,
    fontWeight: '700' as const,
    color: colors.text,
  },
  hero: {
    fontFamily: fonts.bold,
    fontSize: 30,
    lineHeight: 36,
    fontWeight: '700' as const,
    color: colors.text,
  },
  code: {
    fontFamily: fonts.extraBold,
    fontSize: 32,
    lineHeight: 40,
    fontWeight: '800' as const,
    color: colors.text,
    letterSpacing: 2,
  },
} as const;

export const accentGradient = [colors.accentStart, colors.accentEnd] as const;
export const bgGradient = [colors.bgStart, colors.bgEnd] as const;
export const goldGradient = [colors.goldStart, colors.goldEnd] as const;

export const hitSlop = { top: 8, bottom: 8, left: 8, right: 8 } as const;
