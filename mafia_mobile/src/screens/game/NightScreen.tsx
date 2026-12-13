import { useState } from 'react';
import { StyleSheet, View } from 'react-native';

import { isLegalTarget, useGame } from '../../game';
import { AppText, Button, Card, colors, typography as typeScale } from '../../ui';
import { nightCardCopy, nightFooterKind, PHASE_BADGE, shortRoleLabel } from './copy';
import { GameRosterRow } from './GameRosterRow';
import { GameScreenFrame } from './GameScreenFrame';
import { OwnerControls } from './OwnerControls';
import { PlayerTargetList } from './PlayerTargetList';
import { aliveTablePlayers, allyPlayers, formatActorTargetLines } from './targets';
import { usePhaseTimer } from './usePhaseTimer';

export function NightScreen() {
  const { store, nightAction, remainingMs } = useGame();
  const state = store.state;
  const pending = store.pendingCommand;
  const ms = usePhaseTimer(remainingMs);

  const action = state?.me.action;
  const serverSelected = action?.selected ?? null;
  const epoch = `${state?.game?.phase ?? ''}|${state?.game?.round ?? 0}|${action?.type ?? ''}|${(action?.targets ?? []).join(',')}`;
  const [override, setOverride] = useState<{ epoch: string; id: number } | null>(null);
  const picked = override?.epoch === epoch ? override.id : serverSelected;

  if (!state?.game) {
    return (
      <GameScreenFrame title="Ночь" subtitle="Нет активной партии">
        {null}
      </GameScreenFrame>
    );
  }

  const { me, players, game } = state;
  const canAct = action?.type === 'night_kill' || action?.type === 'heal';
  const card = nightCardCopy(action?.type, me.hint);
  const footerKind = nightFooterKind({ canAct, isOwner: me.is_owner });
  const legalPicked = picked != null && isLegalTarget(action?.targets, picked);
  const submitted = Boolean(action?.done && action.selected === picked);
  const allies = allyPlayers(players, me.user_id, me.role);
  const mafiaLines =
    me.role === 'mafia' ? formatActorTargetLines(game.mafia_targets, players) : [];
  const observers = aliveTablePlayers(players);

  const footer =
    footerKind === 'action' ? (
      <>
        <Button
          label="Подтвердить выбор"
          onPress={() => {
            if (picked == null) {
              return;
            }
            void nightAction(picked).catch(() => undefined);
          }}
          disabled={pending || !legalPicked || submitted}
          loading={pending}
        />
        {submitted ? <AppText style={styles.hint}>Выбор отправлен</AppText> : null}
        {me.is_owner ? <OwnerControls pending={pending} showPause showEndPhase /> : null}
      </>
    ) : footerKind === 'owner' ? (
      <OwnerControls pending={pending} showPause showEndPhase />
    ) : null;

  return (
    <GameScreenFrame
      title="Ночь"
      subtitle="Мафия выбирает цель · Доктор выбирает, кого спасти"
      phaseLabel={PHASE_BADGE.night}
      phaseTone="accent"
      remainingMs={ms}
      footer={footer}
    >
      <Card>
        <AppText style={styles.promptTitle}>{card.title}</AppText>
        {card.subtitle ? <AppText style={styles.promptSub}>{card.subtitle}</AppText> : null}
      </Card>

      {allies.length > 0 ? (
        <View style={styles.block}>
          <AppText style={styles.section}>Союзники</AppText>
          {allies.map((player) => (
            <GameRosterRow
              key={player.user_id}
              name={player.name}
              connected={player.connected}
              alive={player.alive}
              role={player.role}
              trailing={shortRoleLabel(player.role) ?? 'Союзник'}
              trailingTone="gold"
            />
          ))}
        </View>
      ) : null}

      {mafiaLines.length > 0 ? (
        <AppText style={styles.meta}>Выборы мафии: {mafiaLines.join(' · ')}</AppText>
      ) : null}

      {canAct ? (
        <View style={styles.block}>
          <AppText style={styles.section}>Живые игроки</AppText>
          <PlayerTargetList
            players={players}
            targets={action?.targets}
            selectedId={picked}
            disabled={pending}
            myUserId={me.user_id}
            onSelect={(userId) => setOverride({ epoch, id: userId })}
          />
        </View>
      ) : (
        <View style={styles.block}>
          <AppText style={styles.section}>Живые игроки</AppText>
          {observers.map((player) => (
            <GameRosterRow
              key={player.user_id}
              name={player.name}
              isYou={player.user_id === me.user_id}
              connected={player.connected}
              alive={player.alive}
              role={player.role}
              trailing={player.alive ? 'Жив' : 'Выбыл'}
              trailingTone={player.alive ? 'success' : 'danger'}
            />
          ))}
        </View>
      )}
    </GameScreenFrame>
  );
}

const styles = StyleSheet.create({
  promptTitle: {
    ...typeScale.bodyStrong,
  },
  promptSub: {
    color: colors.textMuted,
    fontSize: 12,
    lineHeight: 16,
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
  meta: {
    ...typeScale.caption,
    marginTop: 12,
  },
  hint: {
    ...typeScale.hint,
    textAlign: 'center',
  },
});
