import { Pressable, StyleSheet, View } from 'react-native';

import { AppText } from './AppText';
import { Avatar } from './Avatar';
import { colors, layout } from './tokens';

export type PlayerRowProps = {
  name: string;
  connected: boolean;
  isYou?: boolean;
  isOwner?: boolean;
  isHost?: boolean;
  /** Owner-only kick. Hidden when omitted. */
  onKick?: () => void;
};

export function playerStatusLabel(input: {
  isOwner?: boolean;
  isHost?: boolean;
  connected: boolean;
}): string {
  const role = input.isHost ? 'Ведущий' : input.isOwner ? 'Создатель' : null;
  const net = input.connected ? 'В сети' : 'Не в сети';
  return role ? `${role} · ${net}` : net;
}

export function formatPlayerName(name: string, isYou: boolean): string {
  return isYou ? `${name} (вы)` : name;
}

export function PlayerRow({
  name,
  connected,
  isYou = false,
  isOwner = false,
  isHost = false,
  onKick,
}: PlayerRowProps) {
  const display = formatPlayerName(name, isYou);
  const status = playerStatusLabel({ isOwner, isHost, connected });

  return (
    <View style={[styles.row, !connected && styles.offline]}>
      <Avatar name={name} />
      <AppText style={styles.name} numberOfLines={1}>
        {display}
      </AppText>
      <AppText
        style={[styles.status, !connected && styles.statusOff]}
      >
        {status}
      </AppText>
      {onKick ? (
        <Pressable
          onPress={onKick}
          accessibilityRole="button"
          accessibilityLabel={`Исключить ${name}`}
          style={styles.kick}
        >
          <AppText style={styles.kickText}>✕</AppText>
        </Pressable>
      ) : null}
    </View>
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
  offline: {
    opacity: 0.72,
  },
  name: {
    flex: 1,
    color: colors.text,
    fontSize: 14,
    lineHeight: 18,
    fontWeight: '600',
  },
  status: {
    flexShrink: 1,
    color: colors.gold,
    fontSize: 12,
    lineHeight: 16,
    fontWeight: '600',
    textAlign: 'right',
  },
  statusOff: {
    color: colors.dangerText,
  },
  kick: {
    minWidth: layout.minHit,
    minHeight: layout.minHit,
    alignItems: 'center',
    justifyContent: 'center',
    marginRight: -8,
  },
  kickText: {
    color: colors.dangerText,
    fontSize: 16,
    lineHeight: 20,
    fontWeight: '700',
  },
});
