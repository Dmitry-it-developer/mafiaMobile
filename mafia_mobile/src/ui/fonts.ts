/**
 * Inter static faces, one named family per weight.
 * Source: Inter 4.1 extras/ttf (https://github.com/rsms/inter/releases/tag/v4.1)
 * License: SIL Open Font License 1.1 (assets/fonts/OFL.txt)
 */

export const FONT_FAMILIES = {
  regular: 'Inter-Regular',
  semiBold: 'Inter-SemiBold',
  bold: 'Inter-Bold',
  extraBold: 'Inter-ExtraBold',
} as const;

export type FontFamilyName = (typeof FONT_FAMILIES)[keyof typeof FONT_FAMILIES];

export type AppFontWeight =
  | 100
  | 200
  | 300
  | 400
  | 500
  | 600
  | 700
  | 800
  | 900
  | '100'
  | '200'
  | '300'
  | '400'
  | '500'
  | '600'
  | '700'
  | '800'
  | '900'
  | 'normal'
  | 'bold'
  | 'ultralight'
  | 'thin'
  | 'light'
  | 'medium'
  | 'semibold'
  | 'extrabold'
  | 'heavy'
  | 'black';

const NAMED_FAMILIES = new Set<string>(Object.values(FONT_FAMILIES));

const WEIGHT_TO_FAMILY: Record<string, FontFamilyName> = {
  '100': FONT_FAMILIES.regular,
  '200': FONT_FAMILIES.regular,
  '300': FONT_FAMILIES.regular,
  '400': FONT_FAMILIES.regular,
  normal: FONT_FAMILIES.regular,
  ultralight: FONT_FAMILIES.regular,
  thin: FONT_FAMILIES.regular,
  light: FONT_FAMILIES.regular,
  '500': FONT_FAMILIES.semiBold,
  medium: FONT_FAMILIES.semiBold,
  '600': FONT_FAMILIES.semiBold,
  semibold: FONT_FAMILIES.semiBold,
  '700': FONT_FAMILIES.bold,
  bold: FONT_FAMILIES.bold,
  '800': FONT_FAMILIES.extraBold,
  '900': FONT_FAMILIES.extraBold,
  extrabold: FONT_FAMILIES.extraBold,
  heavy: FONT_FAMILIES.extraBold,
  black: FONT_FAMILIES.extraBold,
};

export const FONT_FILE_PATHS = {
  [FONT_FAMILIES.regular]: 'assets/fonts/Inter-Regular.ttf',
  [FONT_FAMILIES.semiBold]: 'assets/fonts/Inter-SemiBold.ttf',
  [FONT_FAMILIES.bold]: 'assets/fonts/Inter-Bold.ttf',
  [FONT_FAMILIES.extraBold]: 'assets/fonts/Inter-ExtraBold.ttf',
} as const;

/** Fail-open so a missing asset never blocks the UI forever. */
export const FONT_LOAD_TIMEOUT_MS = 4000;

/** Cap Dynamic Type without turning scaling off. */
export const DEFAULT_MAX_FONT_SIZE_MULTIPLIER = 1.4;

export function isNamedFontFamily(family?: string | null): family is FontFamilyName {
  return Boolean(family && NAMED_FAMILIES.has(family));
}

export function resolveFontFamily(
  weight?: AppFontWeight | string | number | null,
  explicitFamily?: string | null,
): FontFamilyName {
  if (isNamedFontFamily(explicitFamily)) {
    return explicitFamily;
  }
  if (weight == null || weight === '') {
    return FONT_FAMILIES.regular;
  }
  const key = String(weight).toLowerCase();
  return WEIGHT_TO_FAMILY[key] ?? FONT_FAMILIES.regular;
}

/**
 * Line height for ad-hoc sizes so Cyrillic Щ/Й/Д is not clipped.
 * Token styles should set an explicit lineHeight instead of relying on this.
 */
export function defaultLineHeight(fontSize: number): number {
  if (fontSize >= 32) {
    return fontSize + 8;
  }
  if (fontSize >= 27) {
    return fontSize + 5;
  }
  if (fontSize >= 20) {
    return fontSize + 6;
  }
  return Math.round((fontSize * 4) / 3);
}

export function shouldRevealUi(options: {
  loaded: boolean;
  error: unknown;
  timedOut: boolean;
}): boolean {
  return options.loaded || options.error != null || options.timedOut;
}
