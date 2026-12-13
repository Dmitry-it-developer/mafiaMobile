import { useState } from 'react';
import { StyleSheet, View } from 'react-native';

import { isLegalTarget, useGame } from '../../game';
import { AppText, Button, Card, colors, typography as typeScale } from '../../ui';
import { PHASE_BADGE } from './copy';
import { GameScreenFrame } from './GameScreenFrame';
import { OwnerControls } from './OwnerControls';
import { PlayerTargetList } from './PlayerTargetList';
import { usePhaseTimer } from './usePhaseTimer';

export function VoteScreen() {
  const { store, vote, remainingMs } = useGame();
  const state = store.state;
  const pending = store.pendingCommand;
  const ms = usePhaseTimer(remainingMs);

  const action = state?.me.action;
  const serverSelected = action?.selected ?? null;
  const epoch = `${state?.game?.phase ?? ''}|${state?.game?.round ?? 0}|${action?.type ?? ''}|${(action?.targets ?? []).join(',')}`;
  const [override, setOverride] = useState<{ epoch: string; id: number } | null>(null);
  const picked = override?.epoch === epoch ? override.id : serverSelected;
  const revote = state?.game?.phase === 'revote';

  if (!state?.game) {
    return (
      <GameScreenFrame title="Голосование" subtitle="Нет активной партии">
        {null}
      </GameScreenFrame>
    );
  }

  const { me } = state;
  const canVote = action?.type === 'vote' && me.alive;
  const legalPicked = picked != null && isLegalTarget(action?.targets, picked);
  const submitted = Boolean(action?.done && action.selected === picked);

  const footer = (
    <>
      {canVote ? (
        <Button
          label={revote ? 'Подтвердить голос' : 'Отправить голос'}
          onPress={() => {
            if (picked == null) {
              return;
            }
            void vote(picked).catch(() => undefined);
          }}
          disabled={pending || !legalPicked || submitted}
          loading={pending}
        />
      ) : (
        <AppText style={styles.hint}>{me.hint ?? 'Вы наблюдаете за голосованием'}</AppText>
      )}
      {submitted ? <AppText style={styles.hint}>Голос отправлен</AppText> : null}
      <AppText style={styles.hint}>Голоса других игроков скрыты</AppText>
      {me.is_owner ? <OwnerControls pending={pending} showPause showEndPhase /> : null}
    </>
  );

  return (
    <GameScreenFrame
      title={revote ? 'Повторное голосование' : 'Голосование'}
      subtitle={
        revote
          ? 'Ничья в первом туре. Выбираем только между лидерами.'
          : 'Выберите одного игрока'
      }
      phaseLabel={revote ? PHASE_BADGE.revote : PHASE_BADGE.vote}
      phaseTone={revote ? 'gold' : 'danger'}
      remainingMs={ms}
      footer={footer}
    >
      <Card>
        <AppText style={styles.kicker}>{revote ? 'В списке только лидеры первого тура' : 'Ваш голос'}</AppText>
        <AppText style={styles.prompt}>
          {canVote ? 'Выберите подозреваемого' : (me.hint ?? 'Ожидайте итогов')}
        </AppText>
      </Card>

      {canVote ? (
        <View style={styles.block}>
          <AppText style={styles.section}>{revote ? 'Выберите одного игрока' : 'Кого исключаем?'}</AppText>
          <PlayerTargetList
            players={state.players}
            targets={action?.targets}
            selectedId={picked}
            disabled={pending}
            myUserId={me.user_id}
            onSelect={(userId) => setOverride({ epoch, id: userId })}
          />
        </View>
      ) : null}

      {revote ? (
        <Card style={styles.note}>
          <AppText style={styles.noteTitle}>Важно</AppText>
          <AppText style={styles.noteBody}>При повторной ничьей никто не выбывает</AppText>
        </Card>
      ) : null}
    </GameScreenFrame>
  );
}

const styles = StyleSheet.create({
  kicker: {
    color: colors.textMuted,
    fontSize: 13,
  },
  prompt: {
    ...typeScale.bodyStrong,
    fontSize: 14,
    marginTop: 6,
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
  note: {
    marginTop: 20,
  },
  noteTitle: {
    color: colors.gold,
    fontSize: 13,
    lineHeight: 18,
    fontWeight: '700',
  },
  noteBody: {
    color: colors.textMuted,
    fontSize: 12,
    lineHeight: 16,
    marginTop: 6,
  },
  hint: {
    ...typeScale.hint,
    textAlign: 'center',
  },
});
