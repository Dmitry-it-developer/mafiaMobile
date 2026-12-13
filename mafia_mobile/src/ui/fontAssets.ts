import { FONT_FAMILIES } from './fonts';

/** Metro `require` map consumed by `useFonts` on Expo Go and web. */
export const APP_FONT_MAP = {
  [FONT_FAMILIES.regular]: require('../../assets/fonts/Inter-Regular.ttf'),
  [FONT_FAMILIES.semiBold]: require('../../assets/fonts/Inter-SemiBold.ttf'),
  [FONT_FAMILIES.bold]: require('../../assets/fonts/Inter-Bold.ttf'),
  [FONT_FAMILIES.extraBold]: require('../../assets/fonts/Inter-ExtraBold.ttf'),
} as const;
