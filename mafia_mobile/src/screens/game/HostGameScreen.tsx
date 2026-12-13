import { StyleSheet, View } from 'react-native';

import { useGame } from '../../game';
import { AppText, Card, colors, typography as typeScale } from '../../ui';
import { aliveTrailing, PHASE_BADGE } from './copy';
import { GameRosterRow } from './GameRosterRow';
import { GameScreenFrame } from './GameScreenFrame';
import { OwnerControls } from './OwnerControls';
import { formatActorTargetLines, tablePlayers } from './targets';
import { usePhaseTimer } from './usePhaseTimer';

export function HostGameScreen() {
  const { store, remainingMs } = useGame();
  const state = store.state;
  const pending = store.pendingCommand;
  const ms = usePhaseTimer(remainingMs);

  if (!state?.game) {
    return (
      <GameScreenFrame title="Панель ведущего" subtitle="Нет активной партии">
        {null}
      </GameScreenFrame>
    );
  }

  const { me, players, game } = state;
  const phase = game.phase;
  const badge = PHASE_BADGE[phase] ?? 'ИГРА';
  const roster = tablePlayers(players);
  const mafiaLines = formatActorTargetLines(game.mafia_targets, players);
  const healLines = formatActorTargetLines(game.heals, players);
  const voteLines = formatActorTargetLines(game.votes, players);
  const showNight = phase === 'night';
  const showVotes = phase === 'vote' || phase === 'revote';
  const owner = me.is_owner;

  return (
    <GameScreenFrame
      title="Панель ведущего"
      subtitle="Полная информация о партии"
      phaseLabel={badge}
      phaseTone={phase === 'vote' ? 'danger' : phase === 'revote' ? 'gold' : 'accent'}
      remainingMs={ms}
      footer={
        owner ? (
          <OwnerControls
            pending={pending}
            showEndPhase
            showPause
            showFinish
            endPhaseLabel="Завершить фазу"
          />
        ) : (
          <AppText style={styles.hint}>{me.hint ?? 'Вы ведущий: наблюдайте за ходом игры'}</AppText>
        )
      }
    >
      <Card>
        <AppText style={styles.promptTitle}>{actionTitle(phase)}</AppText>
        {showNight ? (
          <>
            <AppText style={styles.line}>
              Мафия: {mafiaLines.length > 0 ? mafiaLines.join(' · ') : 'пока нет выбора'}
            </AppText>
            <AppText style={styles.line}>
              Лечение: {healLines.length > 0 ? healLines.join(' · ') : 'пока нет выбора'}
            </AppText>
          </>
        ) : null}
        {showVotes ? (
          <AppText style={styles.line}>
            Голоса: {voteLines.length > 0 ? voteLines.join(' · ') : 'пока нет голосов'}
          </AppText>
        ) : null}
        {phase === 'role_reveal' ? (
          <AppText style={styles.line}>Подтвердили роль: {game.acted_count}</AppText>
        ) : null}
        {phase === 'day' ? (
          <AppText style={styles.line}>{me.hint ?? 'Обсуждение. Голосование начнётся после таймера'}</AppText>
        ) : null}
        {game.acted_count > 0 && (showVotes || phase === 'role_reveal') ? (
          <AppText style={styles.meta}>Сделали ход: {game.acted_count}</AppText>
        ) : null}
      </Card>

      <View style={styles.block}>
        <AppText style={styles.section}>Игроки и роли</AppText>
        {roster.map((player) => (
          <GameRosterRow
            key={player.user_id}
            name={player.name}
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

function actionTitle(phase: string): string {
  switch (phase) {
    case 'night':
      return 'Действия этой ночи';
    case 'vote':
    case 'revote':
      return 'Текущие голоса';
    case 'role_reveal':
      return 'Раскрытие ролей';
    case 'day':
      return 'Обсуждение';
    default:
      return 'Ход партии';
  }
}

const styles = StyleSheet.create({
  promptTitle: {
    ...typeScale.bodyStrong,
    fontSize: 14,
  },
  line: {
    color: colors.textMuted,
    fontSize: 12,
    lineHeight: 16,
    marginTop: 8,
  },
  meta: {
    color: colors.textFaint,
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
  hint: {
    ...typeScale.hint,
    textAlign: 'center',
  },
});
