import { StyleSheet, View } from 'react-native';

import { useGame } from '../../game';
import { AppText, Card, colors, typography as typeScale } from '../../ui';
import { aliveTrailing, PHASE_BADGE } from './copy';
import { GameRosterRow } from './GameRosterRow';
import { GameScreenFrame } from './GameScreenFrame';
import { OwnerControls } from './OwnerControls';
import { aliveTablePlayers } from './targets';
import { usePhaseTimer } from './usePhaseTimer';

export function DiscussionScreen() {
  const { store, remainingMs } = useGame();
  const state = store.state;
  const pending = store.pendingCommand;
  const ms = usePhaseTimer(remainingMs);

  if (!state?.game) {
    return (
      <GameScreenFrame title="День · Обсуждение" subtitle="Нет активной партии">
        {null}
      </GameScreenFrame>
    );
  }

  const { me, players } = state;
  const roster = aliveTablePlayers(players);

  return (
    <GameScreenFrame
      title="День · Обсуждение"
      subtitle="Обсудите подозрения вслух"
      phaseLabel={PHASE_BADGE.day}
      phaseTone="accent"
      remainingMs={ms}
      footer={
        me.is_owner ? (
          <OwnerControls pending={pending} showEndPhase showPause />
        ) : (
          <Card>
            <AppText style={styles.wait}>
              {me.hint ?? 'Голосование начнётся автоматически'}
            </AppText>
          </Card>
        )
      }
    >
      <Card>
        <AppText style={styles.promptTitle}>Время обсудить</AppText>
        <AppText style={styles.promptSub}>Кто ведёт себя подозрительно?</AppText>
      </Card>

      <View style={styles.block}>
        <AppText style={styles.section}>Игроки</AppText>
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
  promptTitle: {
    ...typeScale.section,
  },
  promptSub: {
    color: colors.textMuted,
    fontSize: 12,
    lineHeight: 16,
    marginTop: 8,
  },
  block: {
    marginTop: 20,
    gap: 8,
  },
  section: {
    ...typeScale.section,
    fontSize: 16,
    marginBottom: 4,
  },
  wait: {
    ...typeScale.hint,
    textAlign: 'center',
  },
});
