import { StyleSheet, View } from 'react-native';

import { AppText } from './AppText';
import { colors, typography as typeScale } from './tokens';

export type BadgeTone = 'success' | 'gold' | 'danger' | 'neutral' | 'accent';

export type BadgeProps = {
  label: string;
  tone?: BadgeTone;
};

const TONE_BG: Record<BadgeTone, string> = {
  success: colors.success,
  gold: colors.gold,
  danger: colors.danger,
  neutral: colors.surfaceAlt,
  accent: colors.accent,
};

const TONE_FG: Record<BadgeTone, string> = {
  success: colors.text,
  gold: colors.bgEnd,
  danger: colors.text,
  neutral: colors.textMuted,
  accent: colors.text,
};

export function Badge({ label, tone = 'success' }: BadgeProps) {
  return (
    <View style={[styles.pill, { backgroundColor: TONE_BG[tone] }]}>
      <AppText style={[styles.text, { color: TONE_FG[tone] }]} numberOfLines={1}>
        {label}
      </AppText>
    </View>
  );
}

const styles = StyleSheet.create({
  pill: {
    minHeight: 26,
    paddingHorizontal: 12,
    borderRadius: 13,
    alignItems: 'center',
    justifyContent: 'center',
  },
  text: {
    ...typeScale.badge,
  },
});
