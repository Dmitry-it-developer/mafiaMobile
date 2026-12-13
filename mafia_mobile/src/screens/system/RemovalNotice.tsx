import { StyleSheet } from 'react-native';

import { useGame } from '../../game';
import { AppText, Button, Card, colors, ScreenBackground, ScreenHeader } from '../../ui';
import { applyRemovalDismiss, mapRemovalCopy, resolveRemovalEvent } from './errorCopy';
import type { RemovalNoticeProps } from './types';

export function RemovalNotice({
  event,
  type,
  message,
  roomCode,
  onDismiss,
  onHome,
}: RemovalNoticeProps) {
  const { store } = useGame();
  const resolved = resolveRemovalEvent({
    event,
    type,
    message,
    roomCode,
    storeEvent: store.lastRemoval,
  });
  const copy = mapRemovalCopy(
    resolved?.type ?? 'left',
    resolved?.message || message,
  );
  const code = resolved?.room_code || roomCode;

  const close = () => {
    applyRemovalDismiss(onDismiss, onHome);
  };

  return (
    <ScreenBackground
      footer={<Button label={copy.actionLabel} onPress={close} />}
    >
      <ScreenHeader title={copy.title} subtitle={copy.hint} onBack={close} />
      <Card style={styles.pad}>
        <AppText style={styles.message} accessibilityRole="alert">
          {copy.message}
        </AppText>
        {code ? (
          <AppText style={styles.code} accessibilityLabel={`Комната ${code}`}>
            Комната {code}
          </AppText>
        ) : null}
      </Card>
    </ScreenBackground>
  );
}

const styles = StyleSheet.create({
  pad: {
    paddingVertical: 20,
  },
  message: {
    color: colors.text,
    fontSize: 16,
    lineHeight: 22,
    fontWeight: '700',
  },
  code: {
    color: colors.textMuted,
    fontSize: 13,
    lineHeight: 18,
    marginTop: 10,
  },
});
