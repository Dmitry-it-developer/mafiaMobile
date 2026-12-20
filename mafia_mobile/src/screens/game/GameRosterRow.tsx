import { Pressable, StyleSheet, View } from 'react-native';

import { AppText, Avatar, colors, formatPlayerName, hitSlop, layout } from '../../ui';
import { shortRoleLabel } from './copy';
import type { GameRosterRowProps } from './types';

const TONE = {
  gold: colors.gold,
  success: colors.success,
  danger: colors.danger,
  muted: colors.textMuted,
} as const;

export function GameRosterRow({
  name,
  isYou = false,
  connected = true,
  alive = true,
  role,
  trailing,
  trailingTone = 'gold',
  selected = false,
  disabled = false,
  onPress,
  accessibilityLabel,
}: GameRosterRowProps) {
  const display = formatPlayerName(name, isYou);
  const roleText = shortRoleLabel(role);
  const body = (
    <View
      style={[
        styles.row,
        selected && styles.selected,
        (!alive || !connected) && styles.dim,
      ]}
    >
      <Avatar name={name} />
      <AppText style={styles.name} numberOfLines={1}>
        {display}
      </AppText>
      <View style={styles.trailing}>
        {trailing ? (
          <AppText style={[styles.trailingText, { color: TONE[trailingTone] }]}>
            {trailing}
          </AppText>
        ) : null}
        {roleText ? (
          <AppText style={styles.role}>
            {roleText}
          </AppText>
        ) : null}
      </View>
    </View>
  );

  if (!onPress) {
    return body;
  }

  return (
    <Pressable
      onPress={onPress}
      disabled={disabled}
      hitSlop={hitSlop}
      accessibilityRole="button"
      accessibilityLabel={accessibilityLabel ?? `${trailing ?? 'Выбрать'} ${name}`}
      accessibilityState={{ disabled, selected }}
      style={({ pressed }) => [pressed && !disabled && styles.pressed]}
    >
      {body}
    </Pressable>
  );
}

const styles = StyleSheet.create({
  row: {
    minHeight: layout.rowHeight,
    borderRadius: layout.radiusSm,
    backgroundColor: colors.surface,
    paddingLeft: 12,
    paddingRight: 12,
    paddingVertical: 8,
    flexDirection: 'row',
    alignItems: 'center',
    gap: 10,
  },
  selected: {
    backgroundColor: colors.surfaceAlt,
  },
  dim: {
    opacity: 0.72,
  },
  name: {
    flex: 1,
    color: colors.text,
    fontSize: 14,
    lineHeight: 18,
    fontWeight: '600',
  },
  trailing: {
    flexShrink: 1,
    alignItems: 'flex-end',
  },
  trailingText: {
    fontSize: 12,
    lineHeight: 16,
    fontWeight: '600',
    textAlign: 'right',
  },
  role: {
    color: colors.textMuted,
    fontSize: 12,
    lineHeight: 16,
    fontWeight: '400',
    marginTop: 2,
    textAlign: 'right',
  },
  pressed: {
    opacity: 0.86,
  },
});
