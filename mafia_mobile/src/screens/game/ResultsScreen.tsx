import { StyleSheet, View } from 'react-native';

import { useGame } from '../../game';
import { AppText, Button, Card, colors, typography as typeScale } from '../../ui';
import { aliveTrailing, resultsCopy, roleTitle } from './copy';
import { GameRosterRow } from './GameRosterRow';
import { GameScreenFrame } from './GameScreenFrame';
import { tablePlayers } from './targets';
import type { ResultsScreenProps } from './types';

const TONE = {
  success: colors.success,
  danger: colors.danger,
  gold: colors.gold,
  muted: colors.textMuted,
} as const;

export function ResultsScreen({ onHome }: ResultsScreenProps) {
  const { store } = useGame();
  const state = store.state;

  if (!state) {
    return (
      <GameScreenFrame
        title="Итоги партии"
        subtitle="Игра завершена"
        footer={<Button label="На главный экран" onPress={() => onHome?.()} />}
      >
        {null}
      </GameScreenFrame>
    );
  }

  const { me, players, game } = state;
  const copy = resultsCopy({
    winner: game?.winner,
    status: game?.status,
    phase: game?.phase,
    result: me.result,
  });
  const roster = tablePlayers(players);
  const myRole = roleTitle(me.role, me.role_title);
  const showRole = Boolean(me.role) && me.result !== 'host';

  return (
    <GameScreenFrame
      title="Итоги партии"
      subtitle="Игра завершена"
      footer={<Button label="На главный экран" onPress={() => onHome?.()} />}
    >
      <Card accent style={styles.hero}>
        <AppText style={styles.mark}>✦</AppText>
        <AppText style={styles.headline}>{copy.headline}</AppText>
        <AppText style={styles.heroSub}>{copy.subtitle}</AppText>
      </Card>

      {showRole ? (
        <View style={styles.me}>
          <AppText style={styles.meLabel}>Ваша роль</AppText>
          <View style={styles.meRow}>
            <AppText style={[styles.meRole, { color: TONE[copy.personalTone] }]}>{myRole}</AppText>
            {copy.personal ? (
              <AppText style={[styles.meResult, { color: TONE[copy.personalTone] }]}>
                {copy.personal}
              </AppText>
            ) : null}
          </View>
        </View>
      ) : (
        <View style={styles.me}>
          <AppText style={[styles.meResult, { color: TONE[copy.personalTone] }]}>{copy.personal}</AppText>
        </View>
      )}

      <View style={styles.block}>
        <AppText style={styles.section}>Все роли</AppText>
        {roster.map((player) => (
          <GameRosterRow
            key={player.user_id}
            name={player.name}
            isYou={player.user_id === me.user_id}
            connected={player.connected}
            alive={player.alive}
            role={player.role}
            trailing={aliveTrailing(player.alive)}
            trailingTone={player.alive ? 'success' : 'danger'}
          />
        ))}
      </View>
    </GameScreenFrame>
  );
}

const styles = StyleSheet.create({
  hero: {
    alignItems: 'center',
    paddingVertical: 22,
  },
  mark: {
    color: colors.gold,
    fontSize: 35,
    lineHeight: 42,
    fontWeight: '700',
    textAlign: 'center',
  },
  headline: {
    color: colors.text,
    fontSize: 23,
    lineHeight: 28,
    fontWeight: '800',
    textAlign: 'center',
    marginTop: 10,
  },
  heroSub: {
    color: colors.textOnAccentSoft,
    fontSize: 12,
    lineHeight: 16,
    textAlign: 'center',
    marginTop: 10,
  },
  me: {
    marginTop: 24,
  },
  meLabel: {
    color: colors.textMuted,
    fontSize: 12,
    lineHeight: 16,
  },
  meRow: {
    flexDirection: 'row',
    flexWrap: 'wrap',
    alignItems: 'baseline',
    justifyContent: 'space-between',
    gap: 12,
    marginTop: 8,
  },
  meRole: {
    flexShrink: 1,
    fontSize: 21,
    lineHeight: 26,
    fontWeight: '700',
  },
  meResult: {
    flexShrink: 1,
    fontSize: 13,
    lineHeight: 18,
    fontWeight: '700',
  },
  block: {
    marginTop: 24,
    gap: 8,
  },
  section: {
    ...typeScale.section,
    marginBottom: 4,
  },
});
