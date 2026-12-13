import { Modal, StyleSheet, View } from 'react-native';

import { useGame } from '../../game';
import type { ConnectionStatus } from '../../types';
import {
  AppText,
  Button,
  Card,
  colors,
  ScreenBackground,
  ScreenHeader,
} from '../../ui';
import { mapConnectionCopy } from './errorCopy';
import type { ConnectionErrorOverlayProps, ConnectionErrorScreenProps } from './types';

function ConnectionErrorBody({
  status,
  onRetry,
  onBack,
  retrying = false,
}: {
  status: ConnectionStatus;
  onRetry: () => void;
  onBack?: () => void;
  retrying?: boolean;
}) {
  const copy = mapConnectionCopy(status);
  return (
    <ScreenBackground
      footer={
        <Button
          label={copy.retryLabel}
          onPress={onRetry}
          loading={retrying}
          disabled={retrying}
        />
      }
    >
      <ScreenHeader title={copy.title} subtitle={copy.subtitle} onBack={onBack} />
      <Card style={styles.heroPad}>
        <View style={styles.heroInner}>
          <AppText
            style={styles.glyph}
            accessibilityElementsHidden
            importantForAccessibility="no"
          >
            ⌁
          </AppText>
          <AppText style={styles.heading}>{copy.heading}</AppText>
          <AppText style={styles.line}>{copy.preserved}</AppText>
          <AppText style={styles.line}>{copy.noLocalPlay}</AppText>
        </View>
      </Card>
      <AppText
        style={styles.connection}
        accessibilityLabel={`Текущее соединение: ${copy.connectionLabel}`}
      >
        Сейчас: {copy.connectionLabel}
      </AppText>
      <AppText style={styles.hint}>{copy.autoReconnect}</AppText>
    </ScreenBackground>
  );
}

export function ConnectionErrorScreen({
  onRetry,
  onBack,
  retrying,
}: ConnectionErrorScreenProps) {
  const { store } = useGame();
  return (
    <ConnectionErrorBody
      status={store.connection}
      onRetry={onRetry}
      onBack={onBack}
      retrying={retrying}
    />
  );
}

export function ConnectionErrorOverlay({
  visible,
  onRetry,
  retrying,
  connection,
}: ConnectionErrorOverlayProps) {
  const { store } = useGame();
  const status = connection ?? store.connection;

  return (
    <Modal
      visible={visible}
      transparent
      animationType="fade"
      presentationStyle="overFullScreen"
      statusBarTranslucent
      onRequestClose={onRetry}
      accessibilityViewIsModal
    >
      <View
        style={styles.overlay}
        accessibilityRole="alert"
        accessibilityLiveRegion="assertive"
        accessibilityLabel="Нет соединения"
      >
        <ConnectionErrorBody status={status} onRetry={onRetry} retrying={retrying} />
      </View>
    </Modal>
  );
}

const styles = StyleSheet.create({
  overlay: {
    flex: 1,
  },
  heroPad: {
    minHeight: 220,
    paddingVertical: 28,
  },
  heroInner: {
    alignItems: 'center',
  },
  glyph: {
    color: colors.danger,
    fontSize: 54,
    lineHeight: 62,
    fontWeight: '700',
    textAlign: 'center',
  },
  heading: {
    color: colors.text,
    fontSize: 20,
    lineHeight: 26,
    fontWeight: '700',
    textAlign: 'center',
    marginTop: 12,
  },
  line: {
    color: colors.textMuted,
    fontSize: 12,
    lineHeight: 16,
    textAlign: 'center',
    marginTop: 8,
  },
  connection: {
    color: colors.textMuted,
    fontSize: 12,
    lineHeight: 16,
    textAlign: 'center',
    marginTop: 28,
  },
  hint: {
    color: colors.textMuted,
    fontSize: 12,
    lineHeight: 16,
    textAlign: 'center',
    marginTop: 16,
  },
});
