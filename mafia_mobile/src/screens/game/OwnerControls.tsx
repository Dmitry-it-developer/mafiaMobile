import { useState } from 'react';
import { StyleSheet, View } from 'react-native';

import { useGame } from '../../game';
import { AppText, Button, colors, typography as typeScale } from '../../ui';
import type { OwnerControlsProps } from './types';

export function OwnerControls({
  pending,
  showResume = false,
  showPause = false,
  showEndPhase = false,
  showFinish = false,
  endPhaseLabel = 'Завершить текущую фазу',
}: OwnerControlsProps) {
  const { resume, pause, endPhase, finishGame } = useGame();
  const [confirm, setConfirm] = useState<'endPhase' | 'finish' | null>(null);

  const run = (fn: () => Promise<void>) => {
    void fn()
      .catch(() => undefined)
      .finally(() => setConfirm(null));
  };

  if (confirm === 'finish') {
    return (
      <View style={styles.wrap} accessibilityLabel="Подтверждение завершения партии">
        <AppText style={styles.confirmTitle}>Завершить партию?</AppText>
        <AppText style={styles.confirmBody}>Партия будет прервана для всех игроков.</AppText>
        <Button
          label="Подтвердить завершение"
          onPress={() => run(finishGame)}
          disabled={pending}
          loading={pending}
          accessibilityLabel="Подтвердить завершение партии"
        />
        <Button
          label="Отмена"
          variant="secondary"
          onPress={() => setConfirm(null)}
          disabled={pending}
        />
      </View>
    );
  }

  if (confirm === 'endPhase') {
    return (
      <View style={styles.wrap} accessibilityLabel="Подтверждение завершения фазы">
        <AppText style={styles.confirmTitle}>Завершить текущую фазу?</AppText>
        <AppText style={styles.confirmBody}>Таймер будет закрыт досрочно.</AppText>
        <Button
          label="Завершить фазу"
          onPress={() => run(endPhase)}
          disabled={pending}
          loading={pending}
        />
        <Button
          label="Отмена"
          variant="secondary"
          onPress={() => setConfirm(null)}
          disabled={pending}
        />
      </View>
    );
  }

  return (
    <View style={styles.wrap}>
      {showResume ? (
        <Button
          label="Продолжить игру"
          onPress={() => run(resume)}
          disabled={pending}
          loading={pending}
        />
      ) : null}
      {showEndPhase ? (
        <Button
          label={endPhaseLabel}
          variant={showResume ? 'secondary' : 'primary'}
          onPress={() => setConfirm('endPhase')}
          disabled={pending}
        />
      ) : null}
      {showPause ? (
        <Button label="Пауза" variant="secondary" onPress={() => run(pause)} disabled={pending} />
      ) : null}
      {showFinish ? (
        <Button
          label="Завершить партию"
          variant="secondary"
          onPress={() => setConfirm('finish')}
          disabled={pending}
        />
      ) : null}
    </View>
  );
}

const styles = StyleSheet.create({
  wrap: {
    gap: 12,
  },
  confirmTitle: {
    ...typeScale.bodyStrong,
    textAlign: 'center',
  },
  confirmBody: {
    color: colors.textMuted,
    fontSize: 12,
    lineHeight: 16,
    textAlign: 'center',
    marginBottom: 4,
  },
});
