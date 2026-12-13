import { StyleSheet, View } from 'react-native';

import { legalTargetPlayers } from './targets';
import { GameRosterRow } from './GameRosterRow';
import type { PlayerTargetListProps } from './types';

export function PlayerTargetList({
  players,
  targets,
  selectedId,
  disabled = false,
  myUserId,
  onSelect,
}: PlayerTargetListProps) {
  const rows = legalTargetPlayers(players, targets);

  return (
    <View style={styles.list} accessibilityRole="list">
      {rows.map((player) => {
        const selected = player.user_id === selectedId;
        return (
          <GameRosterRow
            key={player.user_id}
            name={player.name}
            isYou={player.user_id === myUserId}
            connected={player.connected}
            alive={player.alive}
            role={player.role}
            trailing={selected ? 'Выбран' : 'Выбрать'}
            trailingTone="gold"
            selected={selected}
            disabled={disabled}
            onPress={() => onSelect(player.user_id)}
            accessibilityLabel={
              selected ? `Выбран ${player.name}` : `Выбрать ${player.name}`
            }
          />
        );
      })}
    </View>
  );
}

const styles = StyleSheet.create({
  list: {
    gap: 8,
  },
});
