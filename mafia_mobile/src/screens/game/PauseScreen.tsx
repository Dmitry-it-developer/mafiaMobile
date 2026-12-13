import { StyleSheet, View } from 'react-native';

import { useGame } from '../../game';
import { AppText, Badge, Card, colors, typography as typeScale } from '../../ui';
import { pauseCopy } from './copy';
import { GameScreenFrame } from './GameScreenFrame';
import { OwnerControls } from './OwnerControls';

export function PauseScreen() {
  const { store } = useGame();
  const state = store.state;
  const pending = store.pendingCommand;
  const copy = pauseCopy(state?.game?.pause_reason);
  const isOwner = Boolean(state?.me.is_owner);

  return (
    <GameScreenFrame
      title="Игра на паузе"
      subtitle="Таймер остановлен"
      footer={
        isOwner ? (
          <OwnerControls
            pending={pending}
            showResume
            showEndPhase
            showFinish
          />
        ) : (
          <AppText style={styles.hint}>
            {state?.me.hint ?? 'Управление доступно только создателю'}
          </AppText>
        )
      }
    >
      <Card style={styles.hero}>
        <AppText style={styles.mark} accessibilityLabel="Пауза">
          Ⅱ
        </AppText>
        <AppText style={styles.title}>{copy.title}</AppText>
        <AppText style={styles.body}>{copy.body}</AppText>
        <View style={styles.badge}>
          <Badge label={copy.badge} tone="gold" />
        </View>
      </Card>
      {!isOwner ? (
        <AppText style={styles.hint}>Управление доступно только создателю</AppText>
      ) : null}
    </GameScreenFrame>
  );
}

const styles = StyleSheet.create({
  hero: {
    alignItems: 'center',
    paddingVertical: 36,
    marginTop: 12,
  },
  mark: {
    color: colors.gold,
    fontSize: 60,
    fontWeight: '700',
    textAlign: 'center',
  },
  title: {
    ...typeScale.section,
    fontSize: 20,
    textAlign: 'center',
    marginTop: 16,
  },
  body: {
    ...typeScale.subtitle,
    fontSize: 12,
    textAlign: 'center',
    marginTop: 12,
  },
  badge: {
    marginTop: 18,
    alignItems: 'center',
  },
  hint: {
    ...typeScale.hint,
    textAlign: 'center',
    marginTop: 16,
  },
});
