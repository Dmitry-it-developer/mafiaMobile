import { Pressable, StyleSheet, Switch, View } from 'react-native';

import { AppText } from './AppText';
import { colors, layout, typography as typeScale } from './tokens';

export type ToggleRowProps = {
  label: string;
  value: boolean;
  onValueChange: (next: boolean) => void;
  hint?: string;
  error?: boolean;
};

export function ToggleRow({ label, value, onValueChange, hint, error }: ToggleRowProps) {
  return (
    <Pressable
      onPress={() => onValueChange(!value)}
      accessibilityRole="switch"
      accessibilityState={{ checked: value }}
      accessibilityLabel={label}
      style={[styles.row, error && styles.error]}
    >
      <View style={styles.copy}>
        <AppText style={styles.label}>{label}</AppText>
        {hint ? <AppText style={styles.hint}>{hint}</AppText> : null}
      </View>
      <Switch
        value={value}
        onValueChange={onValueChange}
        trackColor={{ false: colors.border, true: colors.accentEnd }}
        thumbColor={value ? colors.accentStart : colors.textMuted}
        accessibilityLabel={label}
      />
    </Pressable>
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
    paddingRight: 12,
    flexDirection: 'row',
    alignItems: 'center',
    gap: 12,
  },
  error: {
    borderColor: colors.dangerBorder,
    backgroundColor: colors.dangerSurface,
  },
  copy: {
    flex: 1,
    paddingVertical: 10,
  },
  label: {
    color: colors.text,
    fontSize: 14,
    lineHeight: 18,
    fontWeight: '600',
  },
  hint: {
    ...typeScale.hint,
    marginTop: 4,
  },
});
