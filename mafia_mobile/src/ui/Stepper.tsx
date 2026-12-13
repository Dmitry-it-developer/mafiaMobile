import { Pressable, StyleSheet, View } from 'react-native';

import { AppText } from './AppText';
import { colors, layout, typography as typeScale } from './tokens';

export type StepperProps = {
  label: string;
  value: number;
  onChange: (next: number) => void;
  min: number;
  max: number;
  step?: number;
  suffix?: string;
  valueColor?: string;
  compact?: boolean;
  disabled?: boolean;
  error?: boolean;
  accessibilityLabel?: string;
};

export function Stepper({
  label,
  value,
  onChange,
  min,
  max,
  step = 1,
  suffix,
  valueColor = colors.text,
  compact = false,
  disabled = false,
  error = false,
  accessibilityLabel,
}: StepperProps) {
  const decDisabled = disabled || value <= min;
  const incDisabled = disabled || value >= max;
  const name = accessibilityLabel ?? label;

  const bump = (dir: -1 | 1) => {
    const next = value + dir * step;
    onChange(Math.min(max, Math.max(min, next)));
  };

  return (
    <View
      style={[styles.row, compact && styles.compact, error && styles.error]}
      accessibilityLabel={name}
    >
      <AppText style={styles.label} numberOfLines={2}>
        {label}
      </AppText>
      <View style={styles.controls}>
        <AppText style={[styles.value, { color: valueColor }]}>
          {value}
          {suffix ? ` ${suffix}` : ''}
        </AppText>
        <Pressable
          onPress={() => bump(-1)}
          disabled={decDisabled}
          accessibilityRole="button"
          accessibilityLabel={`${name}, уменьшить`}
          accessibilityState={{ disabled: decDisabled }}
          style={[styles.hit, decDisabled && styles.hitDisabled]}
        >
          <AppText style={styles.glyph}>−</AppText>
        </Pressable>
        <Pressable
          onPress={() => bump(1)}
          disabled={incDisabled}
          accessibilityRole="button"
          accessibilityLabel={`${name}, увеличить`}
          accessibilityState={{ disabled: incDisabled }}
          style={[styles.hit, incDisabled && styles.hitDisabled]}
        >
          <AppText style={styles.glyph}>＋</AppText>
        </Pressable>
      </View>
    </View>
  );
}

const styles = StyleSheet.create({
  row: {
    minHeight: 58,
    borderRadius: layout.radiusMd,
    backgroundColor: colors.surface,
    borderWidth: 1,
    borderColor: colors.border,
    paddingLeft: 20,
    paddingRight: 8,
    flexDirection: 'row',
    alignItems: 'center',
    justifyContent: 'space-between',
    gap: 12,
  },
  compact: {
    minHeight: 48,
    borderRadius: layout.radiusSm,
  },
  error: {
    borderColor: colors.dangerBorder,
    backgroundColor: colors.dangerSurface,
  },
  label: {
    flex: 1,
    color: colors.text,
    fontSize: 14,
    lineHeight: 18,
    fontWeight: '600',
  },
  controls: {
    flexDirection: 'row',
    alignItems: 'center',
  },
  value: {
    fontSize: 14,
    lineHeight: 18,
    fontWeight: '700',
    minWidth: 36,
    textAlign: 'right',
    marginRight: 4,
  },
  hit: {
    minWidth: layout.minHit,
    minHeight: layout.minHit,
    alignItems: 'center',
    justifyContent: 'center',
  },
  hitDisabled: {
    opacity: 0.35,
  },
  glyph: {
    ...typeScale.bodyStrong,
    color: colors.textMuted,
    fontSize: 18,
  },
});
