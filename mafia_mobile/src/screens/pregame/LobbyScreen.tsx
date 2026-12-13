import { StyleSheet, View } from 'react-native';

import { useGame } from '../../game';
import { confirmDestructive } from '../../lib/confirm';
import {
  AppText,
  Button,
  Card,
  colors,
  ErrorBanner,
  PhaseBadge,
  PlayerRow,
  RoomCodeCard,
  ScreenBackground,
  ScreenHeader,
  typography as typeScale,
} from '../../ui';
import {
  canKick,
  capacityBadge,
  lobbySubtitle,
  OWNER_LEAVE_MESSAGE,
  OWNER_LEAVE_TITLE,
  playerCountLabel,
  roleSettingsLine,
} from './lobbyCopy';
import type { LobbyScreenProps } from './types';

export function LobbyScreen({ onLeft }: LobbyScreenProps) {
  const { store, kickMember, startGame, leaveRoom } = useGame();
  const state = store.state;
  const busy = store.pendingCommand;

  if (!state) {
    return (
      <ScreenBackground>
        <ScreenHeader title="Комната" subtitle="Нет активного лобби" />
      </ScreenBackground>
    );
  }

  const { room, me, players } = state;
  const isOwner = me.is_owner;
  const cap = capacityBadge(room.player_count);
  const connecting =
    store.connection === 'connecting' || store.connection === 'reconnecting';
  const disconnected = store.connection === 'closed';
  const startError = room.start_error?.message;
  const banner = store.error?.message;

  const confirmLeave = () => {
    if (!isOwner) {
      void doLeave();
      return;
    }
    confirmDestructive(
      {
        title: OWNER_LEAVE_TITLE,
        message: OWNER_LEAVE_MESSAGE,
        cancelLabel: 'Отмена',
        confirmLabel: 'Выйти',
      },
      () => {
        void doLeave();
      },
    );
  };

  const doLeave = async () => {
    try {
      await leaveRoom();
      onLeft?.();
    } catch {
      // store.error
    }
  };

  const confirmKick = (userId: number, name: string) => {
    confirmDestructive(
      {
        title: 'Исключить игрока?',
        message: `${name} сможет войти снова по коду.`,
        cancelLabel: 'Отмена',
        confirmLabel: 'Исключить',
      },
      () => {
        void kickMember(userId).catch(() => undefined);
      },
    );
  };

  const onStart = () => {
    void startGame().catch(() => undefined);
  };

  return (
    <ScreenBackground
      footer={
        <>
          {banner ? <ErrorBanner message={banner} /> : null}
          {isOwner ? (
            <>
              <Button
                label="Начать игру"
                onPress={onStart}
                disabled={!room.can_start || busy}
                loading={busy}
              />
              {startError && !room.can_start ? (
                <AppText style={styles.startError}>{startError}</AppText>
              ) : (
                <AppText style={styles.hint}>Игроки смогут войти до старта</AppText>
              )}
            </>
          ) : (
            <Card>
              <AppText style={styles.waitTitle}>Вы в комнате</AppText>
              <AppText style={styles.waitBody}>Ожидайте, пока создатель запустит игру</AppText>
            </Card>
          )}
          <Button
            label="Покинуть комнату"
            variant="secondary"
            onPress={confirmLeave}
            disabled={busy}
          />
        </>
      }
    >
      <ScreenHeader
        title="Комната"
        subtitle={lobbySubtitle(isOwner, room.owner_mode)}
        onBack={confirmLeave}
        backAccessibilityLabel="Покинуть комнату"
      />

      {connecting ? (
        <AppText style={styles.conn}>Подключаемся к комнате…</AppText>
      ) : null}
      {disconnected ? (
        <ErrorBanner message="Нет соединения с комнатой. Подтверждённое состояние сохранено." />
      ) : null}

      <RoomCodeCard code={room.code} />

      <View style={styles.countRow}>
        <AppText style={styles.count}>
          {playerCountLabel(isOwner, room.player_count, room.settings.max_players)}
        </AppText>
        <PhaseBadge label={cap.label} tone={cap.ready ? 'success' : 'gold'} />
      </View>

      <View style={styles.list}>
        {players.map((player) => (
          <PlayerRow
            key={player.user_id}
            name={player.name}
            connected={player.connected}
            isYou={player.user_id === me.user_id}
            isOwner={player.is_owner}
            isHost={player.is_host}
            onKick={
              canKick(isOwner, player, me.user_id)
                ? () => confirmKick(player.user_id, player.name)
                : undefined
            }
          />
        ))}
      </View>

      <AppText style={styles.roles}>
        {roleSettingsLine(room.settings.mafia_count, room.settings.doctor_count)}
      </AppText>
    </ScreenBackground>
  );
}

const styles = StyleSheet.create({
  conn: {
    ...typeScale.caption,
    marginBottom: 12,
  },
  countRow: {
    flexDirection: 'row',
    alignItems: 'center',
    justifyContent: 'space-between',
    marginTop: 20,
    marginBottom: 12,
    gap: 12,
  },
  count: {
    ...typeScale.section,
    flex: 1,
  },
  list: {
    gap: 8,
  },
  roles: {
    ...typeScale.caption,
    marginTop: 16,
  },
  hint: {
    ...typeScale.hint,
    textAlign: 'center',
  },
  startError: {
    color: colors.dangerText,
    fontSize: 12,
    lineHeight: 16,
    fontWeight: '600',
    textAlign: 'center',
  },
  waitTitle: {
    color: colors.success,
    fontSize: 14,
    lineHeight: 18,
    fontWeight: '700',
  },
  waitBody: {
    color: colors.textMuted,
    fontSize: 12,
    lineHeight: 16,
    marginTop: 6,
  },
});
